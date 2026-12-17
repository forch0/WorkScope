package ai

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store persists conversations + messages (org + user scoped) and applies
// the configured retention window.
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

type Conversation struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type StoredMessage struct {
	ID        int64           `json:"id"`
	Role      string          `json:"role"`
	Content   json.RawMessage `json:"content"`
	CreatedAt time.Time       `json:"created_at"`
}

var ErrNotFound = errors.New("conversation not found")

// CreateConversation opens a thread titled by the first question.
func (s *Store) CreateConversation(ctx context.Context, orgID, userID, title string) (string, error) {
	if len(title) > 120 {
		title = title[:120]
	}
	var id string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO intelligence_conversations (organisation_id, user_id, title)
		VALUES ($1, $2, $3) RETURNING id`, orgID, userID, title).Scan(&id)
	return id, err
}

// ConversationBelongs verifies org+user scope before reads/writes (§12.6:
// cross-org isolation is structural, not convention).
func (s *Store) ConversationBelongs(ctx context.Context, orgID, userID, convID string) bool {
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM intelligence_conversations
			WHERE id = $1 AND organisation_id = $2 AND user_id = $3)`,
		convID, orgID, userID).Scan(&ok)
	return err == nil && ok
}

// AddMessage appends one message; content is stored as jsonb so structured
// answers persist verbatim.
func (s *Store) AddMessage(ctx context.Context, convID, role string, content any) error {
	b, err := json.Marshal(content)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO intelligence_messages (conversation_id, seq, role, content)
		VALUES ($1, (SELECT COALESCE(max(seq), 0) + 1 FROM intelligence_messages WHERE conversation_id = $1), $2, $3)`,
		convID, role, b)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `UPDATE intelligence_conversations SET updated_at = now() WHERE id = $1`, convID)
	return err
}

func (s *Store) ListConversations(ctx context.Context, orgID, userID string) ([]Conversation, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, title, created_at, updated_at FROM intelligence_conversations
		WHERE organisation_id = $1 AND user_id = $2
		ORDER BY updated_at DESC LIMIT 100`, orgID, userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Conversation, error) {
		var c Conversation
		err := row.Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt)
		return c, err
	})
}

func (s *Store) GetConversation(ctx context.Context, orgID, userID, convID string) (*Conversation, []StoredMessage, error) {
	var c Conversation
	err := s.pool.QueryRow(ctx, `
		SELECT id, title, created_at, updated_at FROM intelligence_conversations
		WHERE id = $1 AND organisation_id = $2 AND user_id = $3`,
		convID, orgID, userID).Scan(&c.ID, &c.Title, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, nil, ErrNotFound
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, role, content, created_at FROM intelligence_messages
		WHERE conversation_id = $1 ORDER BY seq`, convID)
	if err != nil {
		return nil, nil, err
	}
	msgs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (StoredMessage, error) {
		var m StoredMessage
		err := row.Scan(&m.ID, &m.Role, &m.Content, &m.CreatedAt)
		return m, err
	})
	return &c, msgs, err
}

// ApplyRetention deletes conversations (and their messages via CASCADE)
// older than the configured window. Called on each query — retention is
// enforced at write time so old data expires even without a sweeper.
func (s *Store) ApplyRetention(ctx context.Context, days int) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM intelligence_conversations WHERE updated_at < now() - make_interval(days => $1)`, days)
	return tag.RowsAffected(), err
}

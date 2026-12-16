package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGSessionStore is the Postgres-backed SessionStore.
type PGSessionStore struct {
	pool *pgxpool.Pool
}

func NewSessionStore(pool *pgxpool.Pool) *PGSessionStore {
	return &PGSessionStore{pool: pool}
}

func (s *PGSessionStore) Create(ctx context.Context, tokenHash, userID, organisationID string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (token_hash, user_id, organisation_id, expires_at)
		VALUES ($1, $2, $3, $4)`, tokenHash, userID, organisationID, expiresAt)
	return err
}

func (s *PGSessionStore) Lookup(ctx context.Context, tokenHash string) (Session, error) {
	var sess Session
	err := s.pool.QueryRow(ctx, `
		SELECT user_id, organisation_id, expires_at
		FROM sessions
		WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash).
		Scan(&sess.UserID, &sess.OrganisationID, &sess.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrInvalidSession
	}
	if err != nil {
		return Session{}, fmt.Errorf("lookup session: %w", err)
	}
	return sess, nil
}

func (s *PGSessionStore) Revoke(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE sessions SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`,
		tokenHash)
	return err
}

// PGAuditor writes audit_log rows (spec §11.12).
type PGAuditor struct {
	pool *pgxpool.Pool
}

func NewAuditor(pool *pgxpool.Pool) *PGAuditor {
	return &PGAuditor{pool: pool}
}

func (a *PGAuditor) Record(ctx context.Context, orgID, actorID, action, resourceType, resourceID string, metadata map[string]any) error {
	_, err := a.pool.Exec(ctx, `
		INSERT INTO audit_logs (organisation_id, actor_id, action, resource_type, resource_id, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)`, orgID, actorID, action, resourceType, resourceID, metadata)
	return err
}

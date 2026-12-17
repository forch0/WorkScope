// Package datasources is the shared persistence layer for integration
// sources, external_record staging, sync runs and the sync job queue.
// It is imported by both the API (CRUD + enqueue) and the ingestion worker
// (claim + persist), so it lives under backend/internal rather than a
// service-internal package (D-012).
package datasources

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DataSource struct {
	ID                  string          `json:"id"`
	OrganisationID      string          `json:"organisation_id"`
	Provider            string          `json:"provider"`
	Name                string          `json:"name"`
	Status              string          `json:"status"`
	Configuration       json.RawMessage `json:"configuration"`
	CredentialsEnc      []byte          `json:"-"` // never serialised
	SyncIntervalMinutes int             `json:"sync_interval_minutes"`
	LastSyncedAt        *time.Time      `json:"last_synced_at"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

type SyncRun struct {
	ID               int64      `json:"id"`
	DataSourceID     string     `json:"data_source_id"`
	Status           string     `json:"status"`
	StartedAt        time.Time  `json:"started_at"`
	CompletedAt      *time.Time `json:"completed_at"`
	RecordsProcessed int        `json:"records_processed"`
	RecordsFailed    int        `json:"records_failed"`
	CursorBefore     *string    `json:"cursor_before"`
	CursorAfter      *string    `json:"cursor_after"`
	ErrorSummary     *string    `json:"error_summary"`
}

// Sync states, matching migration 000004's CHECK list.
const (
	RunScheduled          = "SCHEDULED"
	RunRunning            = "RUNNING"
	RunFetching           = "FETCHING"
	RunValidating         = "VALIDATING"
	RunNormalising        = "NORMALISING"
	RunPersisting         = "PERSISTING"
	RunCompleted          = "COMPLETED"
	RunFailed             = "FAILED"
	RunRetrying           = "RETRYING"
	RunCancelled          = "CANCELLED"
	RunPartiallyCompleted = "PARTIALLY_COMPLETED"
)

type ExternalRecord struct {
	EntityType  string
	ExternalID  string
	Payload     []byte
	ContentHash string
}

var ErrSourceNotFound = errors.New("data source not found")
var ErrInvalidStatus = errors.New("invalid sync run status transition")

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) CreateSource(ctx context.Context, orgID, provider, name string, config, credEnc []byte, intervalMin int) (DataSource, error) {
	var d DataSource
	err := s.pool.QueryRow(ctx, `
		INSERT INTO data_sources (organisation_id, provider, name, configuration, credentials_enc, sync_interval_minutes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, organisation_id, provider, name, status, configuration,
		          credentials_enc, sync_interval_minutes, last_synced_at, created_at, updated_at`,
		orgID, provider, name, config, credEnc, intervalMin,
	).Scan(&d.ID, &d.OrganisationID, &d.Provider, &d.Name, &d.Status, &d.Configuration,
		&d.CredentialsEnc, &d.SyncIntervalMinutes, &d.LastSyncedAt, &d.CreatedAt, &d.UpdatedAt)
	return d, err
}

func (s *Store) ListSources(ctx context.Context, orgID string) ([]DataSource, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, organisation_id, provider, name, status, configuration,
		       credentials_enc, sync_interval_minutes, last_synced_at, created_at, updated_at
		FROM data_sources WHERE organisation_id = $1 ORDER BY created_at`, orgID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (DataSource, error) {
		var d DataSource
		err := r.Scan(&d.ID, &d.OrganisationID, &d.Provider, &d.Name, &d.Status, &d.Configuration,
			&d.CredentialsEnc, &d.SyncIntervalMinutes, &d.LastSyncedAt, &d.CreatedAt, &d.UpdatedAt)
		return d, err
	})
}

func (s *Store) GetSource(ctx context.Context, orgID, id string) (DataSource, error) {
	var d DataSource
	err := s.pool.QueryRow(ctx, `
		SELECT id, organisation_id, provider, name, status, configuration,
		       credentials_enc, sync_interval_minutes, last_synced_at, created_at, updated_at
		FROM data_sources WHERE organisation_id = $1 AND id = $2`, orgID, id,
	).Scan(&d.ID, &d.OrganisationID, &d.Provider, &d.Name, &d.Status, &d.Configuration,
		&d.CredentialsEnc, &d.SyncIntervalMinutes, &d.LastSyncedAt, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrSourceNotFound
	}
	return d, err
}

// GetSourceByID is the worker path: no org filter (job references are trusted).
func (s *Store) GetSourceByID(ctx context.Context, id string) (DataSource, error) {
	var d DataSource
	err := s.pool.QueryRow(ctx, `
		SELECT id, organisation_id, provider, name, status, configuration,
		       credentials_enc, sync_interval_minutes, last_synced_at, created_at, updated_at
		FROM data_sources WHERE id = $1`, id,
	).Scan(&d.ID, &d.OrganisationID, &d.Provider, &d.Name, &d.Status, &d.Configuration,
		&d.CredentialsEnc, &d.SyncIntervalMinutes, &d.LastSyncedAt, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrSourceNotFound
	}
	return d, err
}

func (s *Store) UpdateSource(ctx context.Context, orgID, id string, name *string, config []byte, credEnc []byte, status *string, intervalMin *int) (DataSource, error) {
	var d DataSource
	err := s.pool.QueryRow(ctx, `
		UPDATE data_sources SET
			name = COALESCE($3, name),
			configuration = COALESCE($4, configuration),
			credentials_enc = COALESCE($5, credentials_enc),
			status = COALESCE($6, status),
			sync_interval_minutes = COALESCE($7, sync_interval_minutes),
			updated_at = now()
		WHERE organisation_id = $1 AND id = $2
		RETURNING id, organisation_id, provider, name, status, configuration,
		          credentials_enc, sync_interval_minutes, last_synced_at, created_at, updated_at`,
		orgID, id, name, config, credEnc, status, intervalMin,
	).Scan(&d.ID, &d.OrganisationID, &d.Provider, &d.Name, &d.Status, &d.Configuration,
		&d.CredentialsEnc, &d.SyncIntervalMinutes, &d.LastSyncedAt, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return d, ErrSourceNotFound
	}
	return d, err
}

// DeleteSource removes the source; credentials go with it (§12.4).
func (s *Store) DeleteSource(ctx context.Context, orgID, id string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM data_sources WHERE organisation_id = $1 AND id = $2`, orgID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSourceNotFound
	}
	return nil
}

func (s *Store) MarkSynced(ctx context.Context, id string, at time.Time) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE data_sources SET last_synced_at = $2, status = 'active', updated_at = now() WHERE id = $1`,
		id, at)
	return err
}

func (s *Store) MarkError(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE data_sources SET status = 'error', updated_at = now() WHERE id = $1`, id)
	return err
}

// --- sync jobs ---------------------------------------------------------------

func (s *Store) EnqueueJob(ctx context.Context, sourceID string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sync_jobs (data_source_id) VALUES ($1)`, sourceID)
	return err
}

type ClaimedJob struct {
	ID           int64
	DataSourceID string
	Attempt      int
}

// ClaimJob atomically claims the oldest due pending job; nil result = none.
func (s *Store) ClaimJob(ctx context.Context, workerID string) (*ClaimedJob, error) {
	row := s.pool.QueryRow(ctx, `
		UPDATE sync_jobs SET status = 'claimed', claimed_by = $1, claimed_at = now(),
			attempt = attempt + 1
		WHERE id = (
			SELECT id FROM sync_jobs
			WHERE status = 'pending' AND run_after <= now()
			ORDER BY id LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, data_source_id, attempt`, workerID)
	var j ClaimedJob
	err := row.Scan(&j.ID, &j.DataSourceID, &j.Attempt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (s *Store) FinishJob(ctx context.Context, jobID int64, ok bool) error {
	status := "done"
	if !ok {
		status = "failed"
	}
	_, err := s.pool.Exec(ctx,
		`UPDATE sync_jobs SET status = $2 WHERE id = $1`, jobID, status)
	return err
}

// RequeueJob puts the job back to pending with a delay (retry).
func (s *Store) RequeueJob(ctx context.Context, jobID int64, delay time.Duration) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE sync_jobs SET status = 'pending', run_after = now() + $2 * interval '1 second'
		 WHERE id = $1`, jobID, delay.Seconds())
	return err
}

// EnqueueDueSources inserts a job for every active source whose sync interval
// has elapsed since last_synced_at (or that has never synced).
func (s *Store) EnqueueDueSources(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO sync_jobs (data_source_id)
		SELECT id FROM data_sources ds
		WHERE ds.status = 'active'
		  AND (ds.last_synced_at IS NULL
		       OR ds.last_synced_at + (ds.sync_interval_minutes * interval '1 minute') <= now())
		  AND NOT EXISTS (
		      SELECT 1 FROM sync_jobs j
		      WHERE j.data_source_id = ds.id AND j.status IN ('pending', 'claimed')
		  )`)
	return tag.RowsAffected(), err
}

// --- sync runs ---------------------------------------------------------------

func (s *Store) CreateRun(ctx context.Context, sourceID string, cursorBefore *string) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO sync_runs (data_source_id, status, cursor_before)
		VALUES ($1, 'RUNNING', $2) RETURNING id`, sourceID, cursorBefore).Scan(&id)
	return id, err
}

// allowedTransitions is the spec §10.4 state machine.
var allowedTransitions = map[string]map[string]bool{
	RunRunning:     {RunFetching: true, RunFailed: true, RunCancelled: true},
	RunFetching:    {RunValidating: true, RunFailed: true, RunRetrying: true, RunCancelled: true},
	RunValidating:  {RunNormalising: true, RunFailed: true, RunCancelled: true},
	RunNormalising: {RunPersisting: true, RunFailed: true, RunCancelled: true},
	RunPersisting:  {RunCompleted: true, RunPartiallyCompleted: true, RunFailed: true, RunCancelled: true},
}

// TransitionRun moves a run to a new state, enforcing the state machine.
func (s *Store) TransitionRun(ctx context.Context, runID int64, to string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE sync_runs SET status = $2
		WHERE id = $1 AND status IN (
			SELECT unnest($3::text[])
		)`, runID, to, fromStates(to))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvalidStatus
	}
	return nil
}

func fromStates(to string) []string {
	var from []string
	for state, tos := range allowedTransitions {
		if tos[to] {
			from = append(from, state)
		}
	}
	return from
}

func (s *Store) FinishRun(ctx context.Context, runID int64, final string, processed, failed int, cursorAfter, errSummary *string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE sync_runs SET status = $2, completed_at = now(),
			records_processed = $3, records_failed = $4,
			cursor_after = $5, error_summary = $6
		WHERE id = $1`, runID, final, processed, failed, cursorAfter, errSummary)
	return err
}

func (s *Store) ListRuns(ctx context.Context, sourceID string, limit int) ([]SyncRun, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, data_source_id, status, started_at, completed_at,
		       records_processed, records_failed, cursor_before, cursor_after, error_summary
		FROM sync_runs WHERE data_source_id = $1
		ORDER BY started_at DESC LIMIT $2`, sourceID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (SyncRun, error) {
		var run SyncRun
		err := r.Scan(&run.ID, &run.DataSourceID, &run.Status, &run.StartedAt, &run.CompletedAt,
			&run.RecordsProcessed, &run.RecordsFailed, &run.CursorBefore, &run.CursorAfter, &run.ErrorSummary)
		return run, err
	})
}

// --- staging + canonical -----------------------------------------------------

// UpsertExternalRecord returns whether the row was created or changed.
// Unchanged payloads (same content hash) only bump last_seen_at and do not
// count as processed — this is the idempotency mechanism.
func (s *Store) UpsertExternalRecord(ctx context.Context, orgID, sourceID string, rec ExternalRecord) (changed bool, err error) {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO external_records (organisation_id, data_source_id, entity_type, external_id, payload, content_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (data_source_id, entity_type, external_id) DO UPDATE SET
			payload = EXCLUDED.payload,
			content_hash = EXCLUDED.content_hash,
			last_seen_at = now(),
			updated_at = now()
		WHERE external_records.content_hash IS DISTINCT FROM EXCLUDED.content_hash`,
		orgID, sourceID, rec.EntityType, rec.ExternalID, rec.Payload, rec.ContentHash,
	)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() > 0 {
		return true, nil
	}
	// Unchanged: refresh last_seen_at only.
	_, err = s.pool.Exec(ctx, `
		UPDATE external_records SET last_seen_at = now()
		WHERE data_source_id = $1 AND entity_type = $2 AND external_id = $3`,
		sourceID, rec.EntityType, rec.ExternalID)
	return false, err
}

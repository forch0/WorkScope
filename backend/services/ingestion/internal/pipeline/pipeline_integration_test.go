//go:build integration

// Pipeline integration tests run against real Postgres (compose stack) with
// scripted fake connectors. Requires INTEGRATION_DATABASE_URL — same env as
// the API suite; see `make test-integration`.
package pipeline

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/connectors"
	"workscope/internal/datasources"
	"workscope/internal/db"
	"workscope/services/api/migrations"
)

const testDBName = "workscope_test_ingestion"

func provision(t *testing.T) (*pgxpool.Pool, context.Context) {
	t.Helper()
	ctx := context.Background()
	adminURL := os.Getenv("INTEGRATION_DATABASE_URL")
	if adminURL == "" {
		t.Skip("INTEGRATION_DATABASE_URL not set")
	}
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("admin connect: %v", err)
	}
	var exists bool
	if err := admin.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)",
		testDBName).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if !exists {
		if _, err := admin.Exec(ctx, "CREATE DATABASE "+testDBName); err != nil {
			t.Fatal(err)
		}
	}
	admin.Close(ctx)

	u, _ := url.Parse(adminURL)
	u.Path = "/" + testDBName
	pool, err := db.Connect(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(u.String(), migrations.FS); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool, ctx
}

// fakeConnector emits a scripted page sequence for a run.
type fakeConnector struct {
	pages   []connectors.FetchResult
	idx     int
	fetchErr error // returned on every Fetch when set
}

func (f *fakeConnector) Validate(ctx context.Context) error    { return nil }
func (f *fakeConnector) HealthCheck(ctx context.Context) error { return nil }
func (f *fakeConnector) Fetch(ctx context.Context, cursor string) (connectors.FetchResult, error) {
	if f.fetchErr != nil {
		return connectors.FetchResult{}, f.fetchErr
	}
	if f.idx >= len(f.pages) {
		return connectors.FetchResult{HasMore: false}, nil
	}
	fr := f.pages[f.idx]
	f.idx++
	return fr, nil
}

func makeSource(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (string, datasources.DataSource) {
	t.Helper()
	var orgID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO organisations (name, slug) VALUES ('Pipeline Org', 'pipe')
		 RETURNING id`).Scan(&orgID); err != nil {
		t.Fatal(err)
	}
	store := datasources.NewStore(pool)
	ds, err := store.CreateSource(ctx, orgID, "csv", "pipe-src", []byte(`{}`), nil, 15)
	if err != nil {
		t.Fatal(err)
	}
	return orgID, ds
}

func payload(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func TestPipelineLifecycleAndIdempotency(t *testing.T) {
	pool, ctx := provision(t)
	store := datasources.NewStore(pool)
	runner := NewRunner(pool, store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	orgID, ds := makeSource(t, ctx, pool)

	conn := &fakeConnector{pages: []connectors.FetchResult{{
		Records: []connectors.Record{
			{EntityType: connectors.EntityMember, ExternalID: "ana@pipe.test",
				Payload: payload(map[string]string{
					"email": "ana@pipe.test", "name": "Ana",
					"department": "Engineering", "team": "Platform"})},
			{EntityType: connectors.EntityOperationalRequest, ExternalID: "REQ-9",
				Payload: payload(map[string]string{
					"request_id": "REQ-9", "category": "access", "status": "open",
					"department": "Engineering", "created_at": "2025-01-10T09:00:00Z"})},
			{EntityType: connectors.EntityRepository, ExternalID: "1001",
				Payload: payload(map[string]string{
					"name": "app", "full_name": "acme/app", "default_branch": "main"})},
			{EntityType: connectors.EntityIssue, ExternalID: "1001:1",
				Payload: payload(map[string]any{
					"repo_external_id": 1001, "number": 1, "title": "bug",
					"state": "open", "created_at": "2025-01-01T00:00:00Z"})},
			{EntityType: connectors.EntityPullRequest, ExternalID: "1001:1",
				Payload: payload(map[string]any{
					"repo_external_id": 1001, "number": 1, "state": "closed",
					"created_at": "2025-01-01T00:00:00Z",
					"merged_at":      "2025-01-02T00:00:00Z"})},
		},
		HasMore: false,
	}}}

	res := runner.Run(ctx, ds, conn)
	if res.Final != datasources.RunCompleted {
		t.Fatalf("final=%s err=%v", res.Final, res.Err)
	}
	if res.Processed != 5 || res.Failed != 0 {
		t.Fatalf("processed=%d failed=%d", res.Processed, res.Failed)
	}

	// Canonical rows landed.
	counts := map[string]int{}
	for table, want := range map[string]int{
		"external_records": 5, "members": 1, "departments": 1, "teams": 1,
		"operational_requests": 1, "repositories": 1, "issues": 1, "pull_requests": 1,
	} {
		var n int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		counts[table] = n
		if n != want {
			t.Fatalf("table %s: got %d rows, want %d", table, n, want)
		}
	}

	// sync_runs recorded COMPLETED.
	var status string
	if err := pool.QueryRow(ctx,
		`SELECT status FROM sync_runs ORDER BY id DESC LIMIT 1`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != datasources.RunCompleted {
		t.Fatalf("run status %q", status)
	}

	// Re-run identical payloads → idempotent: zero processed, no dupes.
	conn2 := &fakeConnector{pages: []connectors.FetchResult{{
		Records: conn.pages[0].Records, HasMore: false,
	}}}
	ds, _ = store.GetSourceByID(ctx, ds.ID)
	res2 := runner.Run(ctx, ds, conn2)
	if res2.Final != datasources.RunCompleted || res2.Processed != 0 {
		t.Fatalf("re-run: final=%s processed=%d (want COMPLETED/0)", res2.Final, res2.Processed)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM members WHERE organisation_id = $1", orgID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("duplicate member rows after re-sync: %d", n)
	}
}

func TestPipelineRateLimitMarksRetrying(t *testing.T) {
	pool, ctx := provision(t)
	store := datasources.NewStore(pool)
	runner := NewRunner(pool, store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	_, ds := makeSource(t, ctx, pool)

	conn := &fakeConnector{fetchErr: &connectors.ErrRateLimited{RetryAfter: 42 * time.Second}}
	res := runner.Run(ctx, ds, conn)
	if res.Final != datasources.RunRetrying {
		t.Fatalf("final=%s, want RETRYING", res.Final)
	}
	if res.RetryHint != 42*time.Second {
		t.Fatalf("hint=%s", res.RetryHint)
	}
	var status string
	if err := pool.QueryRow(ctx,
		`SELECT status FROM sync_runs ORDER BY id DESC LIMIT 1`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != datasources.RunRetrying {
		t.Fatalf("run status %q", status)
	}
}

func TestPipelineBadRecordsCountAsPartialFailures(t *testing.T) {
	pool, ctx := provision(t)
	store := datasources.NewStore(pool)
	runner := NewRunner(pool, store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	_, ds := makeSource(t, ctx, pool)

	conn := &fakeConnector{pages: []connectors.FetchResult{{
		Records: []connectors.Record{
			{EntityType: connectors.EntityMember, ExternalID: "ok@pipe.test",
				Payload: payload(map[string]string{"email": "ok@pipe.test", "name": "Ok"})},
			// member with empty email → normalisation failure counted, run continues
			{EntityType: connectors.EntityMember, ExternalID: "bad",
				Payload: payload(map[string]string{"email": "", "name": "NoEmail"})},
		},
		HasMore: false,
	}}}
	res := runner.Run(ctx, ds, conn)
	if res.Final != datasources.RunPartiallyCompleted {
		t.Fatalf("final=%s, want PARTIALLY_COMPLETED", res.Final)
	}
	if res.Processed != 1 || res.Failed != 1 {
		t.Fatalf("processed=%d failed=%d", res.Processed, res.Failed)
	}
	// the good record still landed
	var n int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM members`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("members=%d", n)
	}
	if _, err := store.ListRuns(ctx, ds.ID, 10); err != nil {
		t.Fatal(err)
	}
}

//go:build integration || perf

// Shared test harness for the integration (§14.2), security (§14.4) and
// performance (§14.5) packs — provisions a fresh schema on workscope_test,
// applies all migrations, seeds demo data, and serves the real API via
// httptest. Requires INTEGRATION_DATABASE_URL pointing at a maintenance DB.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/db"
	"workscope/services/api/internal/auth"
	"workscope/services/api/internal/platform/config"
	"workscope/services/api/migrations"
)

const testDBName = "workscope_test"

// testServer provisions a fresh schema on workscope_test, applies all
// migrations, seeds demo data, and serves the real API via httptest.
type testServer struct {
	ts   *httptest.Server
	pool *pgxpool.Pool
	ctx  context.Context
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	ctx := context.Background()

	adminURL := os.Getenv("INTEGRATION_DATABASE_URL")
	if adminURL == "" {
		t.Skip("INTEGRATION_DATABASE_URL not set")
	}

	// Ensure the test database exists.
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("admin connect: %v", err)
	}
	var exists bool
	if err := admin.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)",
		testDBName).Scan(&exists); err != nil {
		t.Fatalf("check db: %v", err)
	}
	if !exists {
		if _, err := admin.Exec(ctx, "CREATE DATABASE "+testDBName); err != nil {
			t.Fatalf("create db: %v", err)
		}
	}
	admin.Close(ctx)

	testURL := swapDB(t, adminURL, testDBName)
	pool, err := db.Connect(ctx, testURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	// Clean slate → migrations apply "clean from zero" (spec §14.2).
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatalf("reset schema: %v", err)
	}
	if err := db.Migrate(testURL, migrations.FS); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	cfg := config.Config{
		Env: "test", Port: 0, SessionTTL: time.Hour,
		HTTPTimeout: 5 * time.Second, ShutdownGracePeriod: time.Second,
		CredentialKey: "dGVzdC1jcmVkZW50aWFsLWtleQ==", UploadDir: t.TempDir(),
	}
	srv := newServer(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)), pool)
	ts := httptest.NewServer(srv.Handler)
	t.Cleanup(ts.Close)

	if err := seed(ctx, pool); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return &testServer{ts: ts, pool: pool, ctx: ctx}
}

func swapDB(t *testing.T, rawURL, dbName string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	u.Path = "/" + dbName
	return u.String()
}

// req is a tiny JSON-aware HTTP helper returning status + decoded body.
func (s *testServer) req(t *testing.T, method, path string, body any, token string) (int, map[string]any) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, s.ts.URL+path, rdr)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (s *testServer) login(t *testing.T, org, email, password string) string {
	t.Helper()
	status, body := s.req(t, http.MethodPost, "/api/v1/auth/login",
		map[string]string{"organisation": org, "email": email, "password": password}, "")
	if status != http.StatusOK {
		t.Fatalf("login %s: status %d body %v", email, status, body)
	}
	token, _ := body["token"].(string)
	if token == "" {
		t.Fatalf("login %s: empty token", email)
	}
	return token
}

func mustHash(t *testing.T, pw string) string {
	t.Helper()
	h, err := auth.HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

//go:build integration

// Integration tests run against a real Postgres (the compose stack) with an
// in-process httptest server. Excluded from unit runs by the `integration`
// build tag; see `make test-integration`.
//
// Requires INTEGRATION_DATABASE_URL pointing at a maintenance DB on the
// postgres server, e.g.
// postgres://workscope:pw@localhost:5432/postgres?sslmode=disable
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
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/services/api/internal/auth"
	"workscope/services/api/internal/organisation"
	"workscope/services/api/internal/platform/config"
	"workscope/internal/db"
	"workscope/services/api/internal/users"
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

func TestAPIIntegration(t *testing.T) {
	s := newTestServer(t)

	t.Run("health and readiness", func(t *testing.T) {
		if code, _ := s.req(t, http.MethodGet, "/healthz", nil, ""); code != 200 {
			t.Fatalf("healthz: %d", code)
		}
		if code, _ := s.req(t, http.MethodGet, "/readyz", nil, ""); code != 200 {
			t.Fatalf("readyz: %d", code)
		}
	})

	t.Run("migrations created org model", func(t *testing.T) {
		var n int
		if err := s.pool.QueryRow(s.ctx, `
			SELECT count(*) FROM information_schema.tables
			WHERE table_schema = 'public'
			AND table_name IN ('organisations','users','sessions','audit_logs',
			                   'departments','teams','members','roles','user_roles')`,
		).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 9 {
			t.Fatalf("expected 9 tables, got %d", n)
		}
	})

	t.Run("login flow end-to-end", func(t *testing.T) {
		token := s.login(t, "acme", "admin@acme.test", "workscope-dev")

		code, me := s.req(t, http.MethodGet, "/api/v1/auth/me", nil, token)
		if code != 200 || me["email"] != "admin@acme.test" {
			t.Fatalf("me: %d %v", code, me)
		}

		if code, _ := s.req(t, http.MethodPost, "/api/v1/auth/logout", nil, token); code != 204 {
			t.Fatalf("logout: %d", code)
		}
		if code, _ := s.req(t, http.MethodGet, "/api/v1/auth/me", nil, token); code != 401 {
			t.Fatalf("expected 401 after logout, got %d", code)
		}
	})

	t.Run("login writes audit row", func(t *testing.T) {
		s.login(t, "acme", "admin@acme.test", "workscope-dev")
		var n int
		if err := s.pool.QueryRow(s.ctx,
			"SELECT count(*) FROM audit_logs WHERE action = 'auth.login'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n < 1 {
			t.Fatal("expected audit_logs row for auth.login")
		}
	})

	t.Run("rbac: viewer denied admin route, admin allowed", func(t *testing.T) {
		viewerToken := s.login(t, "acme", "viewer@acme.test", "workscope-dev")
		if code, _ := s.req(t, http.MethodGet, "/api/v1/admin/users", nil, viewerToken); code != 403 {
			t.Fatalf("viewer → /admin/users: expected 403, got %d", code)
		}
		adminToken := s.login(t, "acme", "admin@acme.test", "workscope-dev")
		if code, _ := s.req(t, http.MethodGet, "/api/v1/admin/users", nil, adminToken); code != 200 {
			t.Fatalf("admin → /admin/users: expected 200, got %d", code)
		}
	})

	t.Run("security: malformed and forged tokens rejected", func(t *testing.T) {
		for _, tok := range []string{"", "not-a-token", "b10E3IG-3l4UajxBwg4JgAuzCHLDypL5cHNwoeez08Q"} {
			code, _ := s.req(t, http.MethodGet, "/api/v1/auth/me", nil, tok)
			if code != 401 {
				t.Fatalf("token %q: expected 401, got %d", tok, code)
			}
		}
	})

	t.Run("integrations: create, list, trigger, RBAC, secret hygiene", func(t *testing.T) {
		adminToken := s.login(t, "acme", "admin@acme.test", "workscope-dev")
		viewerToken := s.login(t, "acme", "viewer@acme.test", "workscope-dev")

		// viewer cannot create integrations
		code, _ := s.req(t, http.MethodPost, "/api/v1/integrations",
			map[string]any{"provider": "csv", "name": "x"}, viewerToken)
		if code != 403 {
			t.Fatalf("viewer create: expected 403, got %d", code)
		}

		// bad provider rejected
		code, _ = s.req(t, http.MethodPost, "/api/v1/integrations",
			map[string]any{"provider": "carrier-pigeon", "name": "x"}, adminToken)
		if code != 400 {
			t.Fatalf("bad provider: expected 400, got %d", code)
		}

		// github source with token credential
		code, body := s.req(t, http.MethodPost, "/api/v1/integrations",
			map[string]any{
				"provider": "github", "name": "acme-gh",
				"configuration": map[string]any{"owner": "acme", "repos": []string{"app"}},
				"credentials":   map[string]any{"token": "ghp_supersecret"},
			}, adminToken)
		if code != 201 {
			t.Fatalf("create github source: %d %v", code, body)
		}
		srcID, _ := body["id"].(string)
		if srcID == "" {
			t.Fatalf("no id in response: %v", body)
		}
		// credentials must never appear in API responses
		if raw, _ := json.Marshal(body); strings.Contains(string(raw), "ghp_supersecret") {
			t.Fatal("credential leaked in create response")
		}

		// initial sync job was enqueued
		var pending int
		if err := s.pool.QueryRow(s.ctx,
			`SELECT count(*) FROM sync_jobs WHERE data_source_id = $1 AND status = 'pending'`,
			srcID).Scan(&pending); err != nil {
			t.Fatal(err)
		}
		if pending != 1 {
			t.Fatalf("expected 1 pending job, got %d", pending)
		}

		// get + list
		code, body = s.req(t, http.MethodGet, "/api/v1/integrations/"+srcID, nil, adminToken)
		if code != 200 || body["provider"] != "github" {
			t.Fatalf("get: %d %v", code, body)
		}
		if raw, _ := json.Marshal(body); strings.Contains(string(raw), "ghp_supersecret") {
			t.Fatal("credential leaked in get response")
		}
		code, body = s.req(t, http.MethodGet, "/api/v1/integrations", nil, viewerToken)
		if code != 200 {
			t.Fatalf("viewer list: %d", code)
		}

		// manual sync trigger
		code, _ = s.req(t, http.MethodPost, "/api/v1/integrations/"+srcID+"/sync", nil, adminToken)
		if code != 202 {
			t.Fatalf("trigger sync: %d", code)
		}
		code, body = s.req(t, http.MethodGet, "/api/v1/integrations/"+srcID+"/sync-runs", nil, adminToken)
		if code != 200 {
			t.Fatalf("sync-runs: %d", code)
		}

		// disable → trigger rejected
		code, _ = s.req(t, http.MethodPatch, "/api/v1/integrations/"+srcID,
			map[string]any{"status": "disabled"}, adminToken)
		if code != 200 {
			t.Fatalf("disable: %d", code)
		}
		code, _ = s.req(t, http.MethodPost, "/api/v1/integrations/"+srcID+"/sync", nil, adminToken)
		if code != 409 {
			t.Fatalf("sync on disabled: expected 409, got %d", code)
		}

		// delete
		code, _ = s.req(t, http.MethodDelete, "/api/v1/integrations/"+srcID, nil, adminToken)
		if code != 204 {
			t.Fatalf("delete: %d", code)
		}
		code, _ = s.req(t, http.MethodGet, "/api/v1/integrations/"+srcID, nil, adminToken)
		if code != 404 {
			t.Fatalf("get deleted: expected 404, got %d", code)
		}
	})

	t.Run("cross-organisation isolation", func(t *testing.T) {
		// A second tenant: org beta with its own admin.
		orgStore := organisation.NewStore(s.pool)
		userStore := users.NewStore(s.pool)
		betaID, err := orgStore.Ensure(s.ctx, "Beta Industries", "beta")
		if err != nil {
			t.Fatal(err)
		}
		bu, err := userStore.Create(s.ctx, betaID, "boss@beta.test",
			mustHash(t, "beta-pw"), "Beta Boss")
		if err != nil {
			t.Fatal(err)
		}
		if err := userStore.AssignRole(s.ctx, bu.ID, "administrator"); err != nil {
			t.Fatal(err)
		}

		// beta admin's list contains only beta users.
		betaToken := s.login(t, "beta", "boss@beta.test", "beta-pw")
		code, body := s.req(t, http.MethodGet, "/api/v1/admin/users", nil, betaToken)
		if code != 200 {
			t.Fatalf("beta admin list: %d", code)
		}
		emails := userEmails(body)
		if len(emails) != 1 || emails[0] != "boss@beta.test" {
			t.Fatalf("beta saw wrong users: %v", emails)
		}

		// acme admin's list must not contain beta users.
		acmeToken := s.login(t, "acme", "admin@acme.test", "workscope-dev")
		code, body = s.req(t, http.MethodGet, "/api/v1/admin/users", nil, acmeToken)
		if code != 200 {
			t.Fatalf("acme admin list: %d", code)
		}
		for _, e := range userEmails(body) {
			if e == "boss@beta.test" {
				t.Fatal("cross-org leak: acme admin saw beta user")
			}
		}
	})
}

func userEmails(body map[string]any) []string {
	var out []string
	if arr, ok := body["users"].([]any); ok {
		for _, item := range arr {
			if u, ok := item.(map[string]any); ok {
				if e, ok := u["email"].(string); ok {
					out = append(out, e)
				}
			}
		}
	}
	return out
}

func mustHash(t *testing.T, pw string) string {
	t.Helper()
	h, err := auth.HashPassword(pw)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

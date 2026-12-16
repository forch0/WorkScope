package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"workscope/internal/connectors"
)

func cfg(owner string, repos []string) connectors.Config {
	s, _ := json.Marshal(map[string]any{"owner": owner, "repos": repos})
	c, _ := json.Marshal(map[string]string{"token": "test-token"})
	return connectors.Config{Provider: "github", Settings: s, Credentials: c}
}

// fakeGitHub serves one repo with paginated issues and pulls.
func fakeGitHub(t *testing.T, issueCount, pullCount int) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/acme/app", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(ghRepo{ID: 1001, Name: "app", FullName: "acme/app", DefaultBranch: "main"})
	})
	mux.HandleFunc("GET /repos/acme/app/issues", func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		start := (page - 1) * perPage
		end := min(start+perPage, issueCount)
		var items []map[string]any
		for i := start; i < end; i++ {
			it := map[string]any{
				"id": i + 1, "number": i + 1, "title": fmt.Sprintf("issue %d", i+1),
				"state": "open", "created_at": "2025-01-01T00:00:00Z",
			}
			// every 5th item is a PR — connector must filter these out
			if i%5 == 0 {
				it["pull_request"] = map[string]any{"url": "x"}
			}
			items = append(items, it)
		}
		if items == nil {
			items = []map[string]any{}
		}
		w.Header().Set("X-RateLimit-Remaining", "4990")
		json.NewEncoder(w).Encode(items)
	})
	mux.HandleFunc("GET /repos/acme/app/pulls", func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		start := (page - 1) * perPage
		end := min(start+perPage, pullCount)
		var items []map[string]any
		for i := start; i < end; i++ {
			items = append(items, map[string]any{
				"id": i + 1, "number": i + 1, "state": "closed",
				"created_at": "2025-01-01T00:00:00Z", "merged_at": "2025-01-02T00:00:00Z",
			})
		}
		if items == nil {
			items = []map[string]any{}
		}
		json.NewEncoder(w).Encode(items)
	})
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"login": "bot"})
	})
	mux.HandleFunc("GET /rate_limit", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"resources": map[string]any{}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestFetchWalksAllStages(t *testing.T) {
	srv := fakeGitHub(t, 7, 3)
	c, err := New(cfg("acme", []string{"app"}), srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	var repos, issues, pulls int
	cursor := ""
	for pages := 0; pages < 50; pages++ {
		fr, err := c.Fetch(ctx, cursor)
		if err != nil {
			t.Fatalf("fetch page %d: %v", pages, err)
		}
		for _, rec := range fr.Records {
			switch rec.EntityType {
			case connectors.EntityRepository:
				repos++
			case connectors.EntityIssue:
				issues++
			case connectors.EntityPullRequest:
				pulls++
			}
		}
		if !fr.HasMore {
			cursor = fr.NextCursor
			break
		}
		cursor = fr.NextCursor
	}
	// issues endpoint returned 7 items; #1 and #6 (i%5==0) carry pull_request → filtered.
	if repos != 1 || issues != 5 || pulls != 3 {
		t.Fatalf("repos=%d issues=%d pulls=%d", repos, issues, pulls)
	}
}

func TestValidateAndHealth(t *testing.T) {
	srv := fakeGitHub(t, 0, 0)
	c, err := New(cfg("acme", []string{"app"}), srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := c.HealthCheck(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestAuthFailure(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, _ := New(cfg("acme", []string{"app"}), srv.URL, nil)
	if err := c.Validate(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "authentication failed") {
		t.Fatalf("expected auth failure, got %v", err)
	}
}

func TestRateLimitMapsToTypedError(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/acme/app", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Minute).Unix(), 10))
		w.WriteHeader(http.StatusForbidden)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c, _ := New(cfg("acme", []string{"app"}), srv.URL, nil)
	_, err := c.Fetch(context.Background(), "")
	var rl *connectors.ErrRateLimited
	if !errors.As(err, &rl) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	if rl.RetryAfter <= 0 {
		t.Fatal("expected positive RetryAfter from reset header")
	}
}

func TestMissingOwnerRejected(t *testing.T) {
	s, _ := json.Marshal(map[string]any{"repos": []string{"x"}})
	c, _ := json.Marshal(map[string]string{"token": "t"})
	_, err := New(connectors.Config{Provider: "github", Settings: s, Credentials: c}, "", nil)
	var badCfg *connectors.ErrInvalidConfig
	if !errors.As(err, &badCfg) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}
}

func TestMissingTokenRejected(t *testing.T) {
	s, _ := json.Marshal(map[string]any{"owner": "acme"})
	c, _ := json.Marshal(map[string]string{})
	_, err := New(connectors.Config{Provider: "github", Settings: s, Credentials: c}, "", nil)
	var badCfg *connectors.ErrInvalidConfig
	if !errors.As(err, &badCfg) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}
}

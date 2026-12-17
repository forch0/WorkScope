package gitlab

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"workscope/internal/connectors"
)

func cfg(projects []int64) connectors.Config {
	s, _ := json.Marshal(map[string]any{"projects": projects})
	c, _ := json.Marshal(map[string]string{"token": "glpat-test"})
	return connectors.Config{Provider: "gitlab", Settings: s, Credentials: c}
}

// fakeGitLab serves one project with issues + MRs, X-Next-Page pagination.
func fakeGitLab(t *testing.T, issueCount, mrCount int) *httptest.Server {
	mux := http.NewServeMux()
	checkAuth := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("PRIVATE-TOKEN") != "glpat-test" {
			w.WriteHeader(http.StatusUnauthorized)
			return false
		}
		return true
	}
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(w, r) {
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"username": "bot"})
	})
	mux.HandleFunc("GET /projects/42", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(glProject{ID: 42, Name: "app", PathWithNS: "acme/app", DefaultBranch: "main"})
	})
	paged := func(w http.ResponseWriter, r *http.Request, total int, emit func(i int) map[string]any) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		start := (page - 1) * perPage
		end := min(start+perPage, total)
		items := []map[string]any{}
		for i := start; i < end; i++ {
			items = append(items, emit(i))
		}
		if end < total {
			w.Header().Set("X-Next-Page", strconv.Itoa(page+1))
		}
		_ = json.NewEncoder(w).Encode(items)
	}
	mux.HandleFunc("GET /projects/42/issues", func(w http.ResponseWriter, r *http.Request) {
		paged(w, r, issueCount, func(i int) map[string]any {
			return map[string]any{
				"id": i + 1, "iid": i + 1, "title": fmt.Sprintf("issue %d", i+1),
				"state": "opened", "created_at": "2025-01-01T00:00:00.000Z",
				"author":    map[string]any{"username": "alice"},
				"assignees": []map[string]any{{"username": "bob"}},
				"labels":    []string{"bug"},
			}
		})
	})
	mux.HandleFunc("GET /projects/42/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		paged(w, r, mrCount, func(i int) map[string]any {
			return map[string]any{
				"id": i + 1, "iid": i + 1, "state": "merged",
				"created_at": "2025-01-01T00:00:00.000Z", "merged_at": "2025-01-02T00:00:00.000Z",
				"author": map[string]any{"username": "alice"},
			}
		})
	})
	return httptest.NewServer(mux)
}

func TestFetchProjectsIssuesMRs(t *testing.T) {
	srv := fakeGitLab(t, 3, 2)
	defer srv.Close()
	c, err := New(cfg([]int64{42}), srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(context.Background()); err != nil {
		t.Fatalf("validate: %v", err)
	}

	res, err := c.Fetch(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Records) != 1 || res.Records[0].EntityType != connectors.EntityRepository {
		t.Fatalf("projects stage: %+v", res.Records)
	}
	var repo map[string]any
	if err := json.Unmarshal(res.Records[0].Payload, &repo); err != nil {
		t.Fatal(err)
	}
	if repo["full_name"] != "acme/app" {
		t.Fatalf("repo payload: %v", repo)
	}

	res, err = c.Fetch(context.Background(), res.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Records) != 3 {
		t.Fatalf("issues: %d", len(res.Records))
	}
	var issue map[string]any
	if err := json.Unmarshal(res.Records[0].Payload, &issue); err != nil {
		t.Fatal(err)
	}
	if issue["state"] != "open" || issue["repo_external_id"] != float64(42) {
		t.Fatalf("issue payload not translated to canonical shape: %v", issue)
	}
	user, _ := issue["user"].(map[string]any)
	if user["login"] != "alice" {
		t.Fatalf("author not mapped to user.login: %v", issue)
	}
	labels, _ := issue["labels"].([]any)
	if len(labels) != 1 || labels[0].(map[string]any)["name"] != "bug" {
		t.Fatalf("labels not mapped: %v", issue["labels"])
	}

	res, err = c.Fetch(context.Background(), res.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Records) != 2 || res.HasMore {
		t.Fatalf("mrs: %d hasMore=%v", len(res.Records), res.HasMore)
	}
	var mr map[string]any
	if err := json.Unmarshal(res.Records[0].Payload, &mr); err != nil {
		t.Fatal(err)
	}
	if mr["state"] != "merged" || mr["merged_at"] == nil {
		t.Fatalf("mr payload: %v", mr)
	}
}

func TestRateLimitMapping(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "45")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, _ := New(cfg([]int64{42}), srv.URL, nil)
	if rl, ok := connectors.AsRateLimited(c.Validate(context.Background())); !ok || rl.RetryAfter.Seconds() != 45 {
		t.Fatalf("expected 45s rate limit")
	}
}

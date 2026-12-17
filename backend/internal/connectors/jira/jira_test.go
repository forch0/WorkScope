package jira

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"workscope/internal/connectors"
)

func cfg(projects []string) connectors.Config {
	s, _ := json.Marshal(map[string]any{
		"base_url": "https://acme.atlassian.net", "projects": projects})
	c, _ := json.Marshal(map[string]string{"email": "bot@acme.test", "token": "tok"})
	return connectors.Config{Provider: "jira", Settings: s, Credentials: c}
}

// fakeJira serves /rest/api/3/project/search + /search with changelog.
func fakeJira(t *testing.T, issueCount int) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /myself", func(w http.ResponseWriter, r *http.Request) {
		u, p, _ := r.BasicAuth()
		if u != "bot@acme.test" || p != "tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"accountId": "abc"})
	})
	mux.HandleFunc("GET /project/search", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"isLast": true, "startAt": 0, "total": 2,
			"values": []map[string]any{
				{"id": "10000", "key": "PLAT", "name": "Platform"},
				{"id": "10001", "key": "SKIP", "name": "Not Configured"},
			},
		})
	})
	mux.HandleFunc("GET /search", func(w http.ResponseWriter, r *http.Request) {
		startAt, _ := strconv.Atoi(r.URL.Query().Get("startAt"))
		maxResults, _ := strconv.Atoi(r.URL.Query().Get("maxResults"))
		issues := []map[string]any{}
		for i := startAt; i < issueCount && i < startAt+maxResults; i++ {
			issues = append(issues, map[string]any{
				"id":  strconv.Itoa(20000 + i),
				"key": "PLAT-" + strconv.Itoa(i+1),
				"fields": map[string]any{
					"summary": "issue", "created": "2025-01-01T10:00:00.000+0000",
					"updated":        "2025-01-10T10:00:00.000+0000",
					"status":         map[string]any{"name": "Done", "statusCategory": map[string]any{"key": "done"}},
					"priority":       map[string]any{"name": "High"},
					"issuetype":      map[string]any{"name": "Task"},
					"resolutiondate": "2025-01-09T10:00:00.000+0000",
					"labels":         []string{"flagged"},
					"assignee": map[string]any{
						"accountId": "u-" + strconv.Itoa(i), "displayName": "U",
						"emailAddress": "u@acme.test"},
					"project": map[string]any{"id": "10000", "key": "PLAT", "name": "Platform"},
				},
				"changelog": map[string]any{
					"histories": []map[string]any{
						{"created": "2025-01-02T10:00:00.000+0000", "items": []map[string]any{
							{"field": "status", "fromString": "To Do", "toString": "In Progress"}}},
						{"created": "2025-01-09T10:00:00.000+0000", "items": []map[string]any{
							{"field": "status", "fromString": "In Progress", "toString": "Done"}}},
					},
				},
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"startAt": startAt, "maxResults": maxResults,
			"total": issueCount, "issues": issues,
		})
	})
	return httptest.NewServer(mux)
}

func TestValidateAndProjectFilter(t *testing.T) {
	srv := fakeJira(t, 0)
	defer srv.Close()
	c, err := New(cfg([]string{"PLAT"}), srv.URL, nil)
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
	if len(res.Records) != 1 {
		t.Fatalf("expected 1 configured project, got %d", len(res.Records))
	}
	if res.Records[0].EntityType != connectors.EntityProject {
		t.Fatalf("entity: %s", res.Records[0].EntityType)
	}
	var p jiraProject
	if err := json.Unmarshal(res.Records[0].Payload, &p); err != nil {
		t.Fatal(err)
	}
	if p.Key != "PLAT" {
		t.Fatalf("unconfigured project leaked: %s", p.Key)
	}
	if res.NextCursor != "issues:0" || !res.HasMore {
		t.Fatalf("cursor: %s hasMore=%v", res.NextCursor, res.HasMore)
	}
}

func TestIssuePaginationAndPayload(t *testing.T) {
	srv := fakeJira(t, 150) // > perPage=100 to force two pages
	defer srv.Close()
	c, _ := New(cfg([]string{"PLAT"}), srv.URL, nil)

	if _, err := c.Fetch(context.Background(), ""); err != nil { // projects stage
		t.Fatal(err)
	}
	res, err := c.Fetch(context.Background(), "issues:0")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Records) != 100 || !res.HasMore || res.NextCursor != "issues:100" {
		t.Fatalf("page1: %d records cursor=%s hasMore=%v",
			len(res.Records), res.NextCursor, res.HasMore)
	}
	var p workItemPayload
	if err := json.Unmarshal(res.Records[0].Payload, &p); err != nil {
		t.Fatal(err)
	}
	if p.Key != "PLAT-1" || p.ProjectID != "10000" || p.StatusCategory != "done" {
		t.Fatalf("payload: %+v", p)
	}
	if !p.Blocked {
		t.Fatal("flagged label should mark blocked")
	}
	if len(p.Transitions) != 2 || p.Transitions[1].To != "Done" {
		t.Fatalf("transitions: %+v", p.Transitions)
	}
	if !strings.HasPrefix(p.Created, "2025-01-01") || p.AssigneeEmail != "u@acme.test" {
		t.Fatalf("payload: %+v", p)
	}

	res, err = c.Fetch(context.Background(), res.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Records) != 50 || res.HasMore {
		t.Fatalf("page2: %d records hasMore=%v", len(res.Records), res.HasMore)
	}
}

func TestIncrementalJQL(t *testing.T) {
	srv := fakeJira(t, 0)
	defer srv.Close()
	since, err := time.Parse(time.RFC3339, "2025-06-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	c, _ := New(cfg([]string{"PLAT"}), srv.URL, &since)
	j := c.jql()
	if !strings.Contains(j, `updated >= "2025/06/01`) || !strings.Contains(j, "project in") {
		t.Fatalf("jql: %s", j)
	}
}

func TestRateLimitMapping(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /myself", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, _ := New(cfg([]string{"PLAT"}), srv.URL, nil)
	err := c.Validate(context.Background())
	if rl, ok := connectors.AsRateLimited(err); !ok || rl.RetryAfter.Seconds() != 30 {
		t.Fatalf("expected 30s rate limit, got %v", err)
	}
}

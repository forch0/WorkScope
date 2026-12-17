// Package gitlab implements the GitLab connector (Phase 7, spec §5.1 P2):
// projects, issues, merge requests. Mirrors the GitHub connector's shape —
// pagination via X-Next-Page, incremental sync via updated_after, PRIVATE-TOKEN
// auth (PAT or project token). Self-hosted instances work via settings.base_url.
package gitlab

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"workscope/internal/connectors"
)

const defaultBaseURL = "https://gitlab.com/api/v4"
const perPage = 100

type settings struct {
	BaseURL  string  `json:"base_url"` // default https://gitlab.com
	Group    string  `json:"group"`    // group path (optional; lists its projects)
	Projects []int64 `json:"projects"` // explicit project ids (optional)
}

type credentials struct {
	Token string `json:"token"` // PAT or project/group access token
}

type Connector struct {
	http    *http.Client
	baseURL string
	set     settings
	token   string
	since   *time.Time
}

// New builds a Connector. baseURL overrides settings.base_url (test hook).
func New(cfg connectors.Config, baseURL string, since *time.Time) (*Connector, error) {
	var s settings
	if err := json.Unmarshal(cfg.Settings, &s); err != nil {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings JSON: " + err.Error()}
	}
	var c credentials
	if err := json.Unmarshal(cfg.Credentials, &c); err != nil {
		return nil, &connectors.ErrInvalidConfig{Detail: "credentials JSON: " + err.Error()}
	}
	if c.Token == "" {
		return nil, &connectors.ErrInvalidConfig{Detail: "credentials.token is required"}
	}
	if baseURL == "" {
		baseURL = strings.TrimRight(s.BaseURL, "/") + "/api/v4"
		if s.BaseURL == "" {
			baseURL = defaultBaseURL
		}
	}
	if len(s.Projects) == 0 && s.Group == "" {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings.projects or settings.group is required"}
	}
	return &Connector{
		http:    &http.Client{Timeout: 30 * time.Second},
		baseURL: baseURL, set: s, token: c.Token, since: since,
	}, nil
}

func (c *Connector) get(ctx context.Context, path string, out any) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("PRIVATE-TOKEN", c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gitlab request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests {
		var after time.Duration
		if s := resp.Header.Get("Retry-After"); s != "" {
			if n, err := strconv.Atoi(s); err == nil {
				after = time.Duration(n) * time.Second
			}
		}
		return resp, &connectors.ErrRateLimited{RetryAfter: after}
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return resp, fmt.Errorf("gitlab: authentication failed (401)")
	}
	if resp.StatusCode == http.StatusNotFound {
		return resp, fmt.Errorf("gitlab: not found (404) %s", path)
	}
	if resp.StatusCode != http.StatusOK {
		return resp, fmt.Errorf("gitlab: unexpected status %d for %s", resp.StatusCode, path)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return resp, fmt.Errorf("gitlab: decode %s: %w", path, err)
		}
	}
	return resp, nil
}

// --- api payloads ------------------------------------------------------------

type glProject struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	PathWithNS    string `json:"path_with_namespace"`
	DefaultBranch string `json:"default_branch"`
}

type glUser struct {
	Username string `json:"username"`
}

type glIssue struct {
	ID        int64    `json:"id"`
	IID       int64    `json:"iid"`
	Title     string   `json:"title"`
	State     string   `json:"state"` // opened | closed
	CreatedAt *string  `json:"created_at"`
	ClosedAt  *string  `json:"closed_at"`
	UpdatedAt *string  `json:"updated_at"`
	Author    glUser   `json:"author"`
	Assignees []glUser `json:"assignees"`
	Labels    []string `json:"labels"`
}

type glMR struct {
	ID        int64    `json:"id"`
	IID       int64    `json:"iid"`
	State     string   `json:"state"` // opened | merged | closed
	CreatedAt *string  `json:"created_at"`
	MergedAt  *string  `json:"merged_at"`
	ClosedAt  *string  `json:"closed_at"`
	UpdatedAt *string  `json:"updated_at"`
	Author    glUser   `json:"author"`
	Assignees []glUser `json:"assignees"`
}

// --- cursor: "<stage>:<projectIndex>:<page>" -----------------------------------

type cursor struct {
	stage        string
	projectIndex int
	page         int
}

func parseCursor(s string) cursor {
	if s == "" {
		return cursor{stage: "projects", page: 1}
	}
	var c cursor
	parts := strings.SplitN(s, ":", 3)
	if len(parts) != 3 {
		return cursor{stage: "projects", page: 1}
	}
	c.stage = parts[0]
	c.projectIndex, _ = strconv.Atoi(parts[1])
	c.page, _ = strconv.Atoi(parts[2])
	if c.page < 1 {
		c.page = 1
	}
	switch c.stage {
	case "projects", "issues", "mrs":
	default:
		return cursor{stage: "projects", page: 1}
	}
	return c
}

func (c cursor) String() string {
	return fmt.Sprintf("%s:%d:%d", c.stage, c.projectIndex, c.page)
}

func (c cursor) nextStage(projectCount int) cursor {
	switch c.stage {
	case "projects":
		return cursor{stage: "issues", page: 1}
	case "issues":
		if c.projectIndex+1 < projectCount {
			return cursor{stage: "issues", projectIndex: c.projectIndex + 1, page: 1}
		}
		return cursor{stage: "mrs", page: 1}
	case "mrs":
		return cursor{stage: "mrs", projectIndex: c.projectIndex + 1, page: 1}
	}
	return c
}

// --- connector ---------------------------------------------------------------

// projects resolves the configured project list (explicit ids or group listing).
func (c *Connector) projects(ctx context.Context) ([]glProject, error) {
	if len(c.set.Projects) > 0 {
		out := make([]glProject, 0, len(c.set.Projects))
		for _, id := range c.set.Projects {
			var p glProject
			if _, err := c.get(ctx, fmt.Sprintf("/projects/%d", id), &p); err != nil {
				return nil, err
			}
			out = append(out, p)
		}
		return out, nil
	}
	var out []glProject
	for page := 1; ; page++ {
		var batch []glProject
		path := fmt.Sprintf("/groups/%s/projects?per_page=%d&page=%d&include_subgroups=true",
			url.PathEscape(c.set.Group), perPage, page)
		if _, err := c.get(ctx, path, &batch); err != nil {
			return nil, err
		}
		out = append(out, batch...)
		if len(batch) < perPage {
			break
		}
	}
	return out, nil
}

func (c *Connector) Validate(ctx context.Context) error {
	_, err := c.get(ctx, "/user", nil)
	return err
}

func (c *Connector) HealthCheck(ctx context.Context) error { return c.Validate(ctx) }

func (c *Connector) Fetch(ctx context.Context, rawCursor string) (connectors.FetchResult, error) {
	cur := parseCursor(rawCursor)
	projs, err := c.projects(ctx)
	if err != nil {
		return connectors.FetchResult{}, err
	}
	count := len(projs)

	switch cur.stage {
	case "projects":
		recs := make([]connectors.Record, 0, count)
		for _, p := range projs {
			b, _ := json.Marshal(map[string]any{
				"name": p.Name, "full_name": p.PathWithNS, "default_branch": p.DefaultBranch,
			})
			recs = append(recs, connectors.Record{
				EntityType: connectors.EntityRepository,
				ExternalID: strconv.FormatInt(p.ID, 10),
				Payload:    b,
			})
		}
		return connectors.FetchResult{Records: recs, NextCursor: cur.nextStage(count).String(), HasMore: true}, nil

	case "issues":
		if cur.projectIndex >= count {
			return connectors.FetchResult{
				NextCursor: cursor{stage: "mrs", page: 1}.String(), HasMore: true}, nil
		}
		proj := projs[cur.projectIndex]
		items, nextPage, err := c.pagedIssues(ctx, proj.ID, cur.page)
		if err != nil {
			return connectors.FetchResult{}, err
		}
		var recs []connectors.Record
		for _, it := range items {
			b, _ := json.Marshal(issuePayload(proj.ID, it))
			recs = append(recs, connectors.Record{
				EntityType: connectors.EntityIssue,
				ExternalID: fmt.Sprintf("%d:%d", proj.ID, it.IID),
				Payload:    b,
			})
		}
		next := cursor{stage: "issues", projectIndex: cur.projectIndex, page: nextPage}
		if nextPage == 0 {
			next = cur.nextStage(count)
		}
		return connectors.FetchResult{
			Records: recs, NextCursor: next.String(),
			HasMore: next.stage != "mrs" || cur.projectIndex < count || count > 0,
		}, nil

	case "mrs":
		if cur.projectIndex >= count {
			return connectors.FetchResult{HasMore: false}, nil
		}
		proj := projs[cur.projectIndex]
		mrs, nextPage, err := c.pagedMRs(ctx, proj.ID, cur.page)
		if err != nil {
			return connectors.FetchResult{}, err
		}
		var recs []connectors.Record
		for _, m := range mrs {
			b, _ := json.Marshal(mrPayload(proj.ID, m))
			recs = append(recs, connectors.Record{
				EntityType: connectors.EntityPullRequest,
				ExternalID: fmt.Sprintf("%d:%d", proj.ID, m.IID),
				Payload:    b,
			})
		}
		if nextPage == 0 {
			next := cur.nextStage(count)
			return connectors.FetchResult{
				Records: recs, NextCursor: next.String(), HasMore: next.projectIndex < count}, nil
		}
		return connectors.FetchResult{
			Records:    recs,
			NextCursor: cursor{stage: "mrs", projectIndex: cur.projectIndex, page: nextPage}.String(),
			HasMore:    true}, nil
	}
	return connectors.FetchResult{}, &connectors.ErrInvalidConfig{Detail: "unknown cursor stage"}
}

// issuePayload/mrPayload translate GitLab's shape into the canonical record
// schema the normaliser consumes (same shape GitHub emits): state opened→open,
// author/assignee usernames → user.login/assignees[].login, plain-string
// labels → labels[].name.
func issuePayload(projectID int64, i glIssue) map[string]any {
	state := map[string]string{"opened": "open", "closed": "closed"}[i.State]
	if state == "" {
		state = i.State
	}
	labels := make([]map[string]string, 0, len(i.Labels))
	for _, l := range i.Labels {
		labels = append(labels, map[string]string{"name": l})
	}
	assignees := make([]map[string]string, 0, len(i.Assignees))
	for _, a := range i.Assignees {
		assignees = append(assignees, map[string]string{"login": a.Username})
	}
	return map[string]any{
		"repo_external_id": projectID, "number": i.IID, "title": i.Title,
		"state": state, "created_at": i.CreatedAt, "closed_at": i.ClosedAt,
		"labels": labels, "user": map[string]string{"login": i.Author.Username},
		"assignees": assignees,
	}
}

func mrPayload(projectID int64, m glMR) map[string]any {
	state := map[string]string{"opened": "open", "merged": "merged", "closed": "closed"}[m.State]
	if state == "" {
		state = m.State
	}
	assignees := make([]map[string]string, 0, len(m.Assignees))
	for _, a := range m.Assignees {
		assignees = append(assignees, map[string]string{"login": a.Username})
	}
	return map[string]any{
		"repo_external_id": projectID, "number": m.IID,
		"state": state, "created_at": m.CreatedAt,
		"merged_at": m.MergedAt, "closed_at": m.ClosedAt,
		"user":      map[string]string{"login": m.Author.Username},
		"assignees": assignees,
	}
}

func (c *Connector) pagedIssues(ctx context.Context, projectID int64, page int) ([]glIssue, int, error) {
	path := fmt.Sprintf("/projects/%d/issues?scope=all&per_page=%d&page=%d", projectID, perPage, page)
	if c.since != nil {
		path += "&updated_after=" + url.QueryEscape(c.since.UTC().Format(time.RFC3339))
	}
	var items []glIssue
	resp, err := c.get(ctx, path, &items)
	if err != nil {
		return nil, 0, err
	}
	next, _ := strconv.Atoi(resp.Header.Get("X-Next-Page"))
	return items, next, nil
}

func (c *Connector) pagedMRs(ctx context.Context, projectID int64, page int) ([]glMR, int, error) {
	path := fmt.Sprintf("/projects/%d/merge_requests?scope=all&per_page=%d&page=%d", projectID, perPage, page)
	if c.since != nil {
		path += "&updated_after=" + url.QueryEscape(c.since.UTC().Format(time.RFC3339))
	}
	var items []glMR
	resp, err := c.get(ctx, path, &items)
	if err != nil {
		return nil, 0, err
	}
	next, _ := strconv.Atoi(resp.Header.Get("X-Next-Page"))
	return items, next, nil
}

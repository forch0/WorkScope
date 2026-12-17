// Package github implements the GitHub connector (spec §10.5: repositories,
// issues, pull requests; pagination, rate limits, incremental sync).
package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"workscope/internal/connectors"
)

const defaultBaseURL = "https://api.github.com"
const perPage = 100

type settings struct {
	Owner string   `json:"owner"`           // required: user or org login
	Repos []string `json:"repos,omitempty"` // empty = auto-discover all
	Org   bool     `json:"org,omitempty"`   // owner is an organisation
}

type credentials struct {
	Token string `json:"token"` // PAT or fine-grained token
}

type Connector struct {
	http    *http.Client
	baseURL string
	set     settings
	token   string
	since   *time.Time
}

// New builds a Connector. baseURL is a test hook; pass "" for the real API.
func New(cfg connectors.Config, baseURL string, since *time.Time) (*Connector, error) {
	var s settings
	if err := json.Unmarshal(cfg.Settings, &s); err != nil {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings JSON: " + err.Error()}
	}
	if s.Owner == "" {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings.owner is required"}
	}
	var c credentials
	if err := json.Unmarshal(cfg.Credentials, &c); err != nil {
		return nil, &connectors.ErrInvalidConfig{Detail: "credentials JSON: " + err.Error()}
	}
	if c.Token == "" {
		return nil, &connectors.ErrInvalidConfig{Detail: "credentials.token is required"}
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Connector{
		http:    &http.Client{Timeout: 30 * time.Second},
		baseURL: baseURL,
		set:     s,
		token:   c.Token,
		since:   since,
	}, nil
}

// Factory is the connectors.Registry entry point.
func Factory(baseURL string, since *time.Time) connectors.Factory {
	return func(cfg connectors.Config) (connectors.Connector, error) {
		return New(cfg, baseURL, since)
	}
}

func (c *Connector) get(ctx context.Context, path string, out any) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if rl := rateLimitErr(resp); rl != nil {
		return resp, rl
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return resp, fmt.Errorf("github: authentication failed (401)")
	}
	if resp.StatusCode == http.StatusNotFound {
		return resp, fmt.Errorf("github: not found (404) %s", path)
	}
	if resp.StatusCode != http.StatusOK {
		return resp, fmt.Errorf("github: unexpected status %d for %s", resp.StatusCode, path)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return resp, fmt.Errorf("github: decode %s: %w", path, err)
		}
	}
	return resp, nil
}

func rateLimitErr(resp *http.Response) error {
	if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusTooManyRequests {
		return nil
	}
	rem, _ := strconv.Atoi(resp.Header.Get("X-RateLimit-Remaining"))
	if resp.StatusCode == http.StatusForbidden && rem != 0 {
		return nil // a real 403, not a rate limit
	}
	var after time.Duration
	if ts, err := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64); err == nil {
		after = time.Until(time.Unix(ts, 0))
	}
	return &connectors.ErrRateLimited{RetryAfter: after}
}

func rateLimitInfo(resp *http.Response) *connectors.RateLimitInfo {
	rem, _ := strconv.Atoi(resp.Header.Get("X-RateLimit-Remaining"))
	ts, _ := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64)
	if rem == 0 && ts == 0 {
		return nil
	}
	return &connectors.RateLimitInfo{Remaining: rem, ResetAt: time.Unix(ts, 0)}
}

// --- api payloads ------------------------------------------------------------

type ghRepo struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	FullName      string  `json:"full_name"`
	DefaultBranch string  `json:"default_branch"`
	CreatedAt     *string `json:"created_at"`
	UpdatedAt     *string `json:"updated_at"`
}

type ghUser struct {
	Login string `json:"login"`
}

type ghIssue struct {
	ID        int64    `json:"id"`
	Number    int      `json:"number"`
	Title     string   `json:"title"`
	State     string   `json:"state"`
	CreatedAt *string  `json:"created_at"`
	ClosedAt  *string  `json:"closed_at"`
	UpdatedAt *string  `json:"updated_at"`
	User      ghUser   `json:"user"`
	Assignees []ghUser `json:"assignees"`
	IsPR      bool     // derived from presence of "pull_request"
	Labels    []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

// UnmarshalJSON detects the "pull_request" key — /issues returns PRs mixed in.
func (i *ghIssue) UnmarshalJSON(b []byte) error {
	type alias ghIssue
	var raw struct {
		alias
		PullRequest json.RawMessage `json:"pull_request"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	*i = ghIssue(raw.alias)
	i.IsPR = len(raw.PullRequest) > 0 && string(raw.PullRequest) != "null"
	return nil
}

type ghPull struct {
	ID        int64    `json:"id"`
	Number    int      `json:"number"`
	State     string   `json:"state"`
	CreatedAt *string  `json:"created_at"`
	MergedAt  *string  `json:"merged_at"`
	ClosedAt  *string  `json:"closed_at"`
	UpdatedAt *string  `json:"updated_at"`
	User      ghUser   `json:"user"`
	Assignees []ghUser `json:"assignees"`
}

// --- cursor ------------------------------------------------------------------
// cursor = "<stage>:<repoIndex>:<page>" with stage ∈ repos|issues|pulls.
// "" starts at repos:0:1.

type cursor struct {
	stage     string
	repoIndex int
	page      int
}

func parseCursor(s string) cursor {
	if s == "" {
		return cursor{stage: "repos", repoIndex: 0, page: 1}
	}
	var c cursor
	parts := strings.SplitN(s, ":", 3)
	if len(parts) != 3 {
		return cursor{stage: "repos", repoIndex: 0, page: 1}
	}
	c.stage = parts[0]
	c.repoIndex, _ = strconv.Atoi(parts[1])
	c.page, _ = strconv.Atoi(parts[2])
	if c.page < 1 {
		c.page = 1
	}
	switch c.stage {
	case "repos", "issues", "pulls":
	default:
		return cursor{stage: "repos", repoIndex: 0, page: 1}
	}
	return c
}

func (c cursor) String() string {
	return fmt.Sprintf("%s:%d:%d", c.stage, c.repoIndex, c.page)
}

func (c cursor) nextStage(repoCount int) cursor {
	switch c.stage {
	case "repos":
		return cursor{stage: "issues", repoIndex: 0, page: 1}
	case "issues":
		if c.repoIndex+1 < repoCount {
			return cursor{stage: "issues", repoIndex: c.repoIndex + 1, page: 1}
		}
		return cursor{stage: "pulls", repoIndex: 0, page: 1}
	case "pulls":
		return cursor{stage: "pulls", repoIndex: c.repoIndex + 1, page: 1}
	}
	return c
}

func (c cursor) nextPage() cursor {
	return cursor{stage: c.stage, repoIndex: c.repoIndex, page: c.page + 1}
}

// --- connector ---------------------------------------------------------------

// reposFor caches the repo list across pages; the worker holds the connector
// for the run's duration so this stays consistent.
func (c *Connector) repos(ctx context.Context) ([]ghRepo, error) {
	if len(c.set.Repos) > 0 {
		out := make([]ghRepo, 0, len(c.set.Repos))
		for _, name := range c.set.Repos {
			var r ghRepo
			if _, err := c.get(ctx, fmt.Sprintf("/repos/%s/%s", c.set.Owner, name), &r); err != nil {
				return nil, err
			}
			out = append(out, r)
		}
		return out, nil
	}
	// auto-discover: org or user listing
	path := fmt.Sprintf("/users/%s/repos?per_page=%d&page=1", c.set.Owner, perPage)
	if c.set.Org {
		path = fmt.Sprintf("/orgs/%s/repos?per_page=%d&page=1", c.set.Owner, perPage)
	}
	var rs []ghRepo
	for page := 1; ; page++ {
		var batch []ghRepo
		p := strings.Replace(path, "page=1", fmt.Sprintf("page=%d", page), 1)
		if _, err := c.get(ctx, p, &batch); err != nil {
			return nil, err
		}
		rs = append(rs, batch...)
		if len(batch) < perPage {
			break
		}
	}
	return rs, nil
}

func (c *Connector) Validate(ctx context.Context) error {
	_, err := c.get(ctx, "/user", nil)
	return err
}

func (c *Connector) HealthCheck(ctx context.Context) error {
	// /rate_limit does not count against the quota.
	_, err := c.get(ctx, "/rate_limit", nil)
	return err
}

func (c *Connector) Fetch(ctx context.Context, rawCursor string) (connectors.FetchResult, error) {
	cur := parseCursor(rawCursor)
	repos, err := c.repos(ctx)
	if err != nil {
		return connectors.FetchResult{}, err
	}
	repoCount := len(repos)

	switch cur.stage {
	case "repos":
		// Emit all repo records in one page; they are few.
		recs := make([]connectors.Record, 0, repoCount)
		for _, r := range repos {
			b, _ := json.Marshal(r)
			recs = append(recs, connectors.Record{
				EntityType: connectors.EntityRepository,
				ExternalID: strconv.FormatInt(r.ID, 10),
				Payload:    b,
			})
		}
		return connectors.FetchResult{Records: recs, NextCursor: cur.nextStage(repoCount).String(), HasMore: true}, nil

	case "issues":
		if cur.repoIndex >= repoCount {
			return connectors.FetchResult{NextCursor: cursor{stage: "pulls", repoIndex: 0, page: 1}.String(), HasMore: true}, nil
		}
		repo := repos[cur.repoIndex]
		items, resp, err := c.pagedIssues(ctx, repo.FullName, cur.page)
		if err != nil {
			return connectors.FetchResult{}, err
		}
		var recs []connectors.Record
		for _, it := range items {
			if it.IsPR {
				continue // covered by the pulls stage
			}
			b, _ := json.Marshal(issuePayload{RepoExternalID: repo.ID, ghIssue: it})
			recs = append(recs, connectors.Record{
				EntityType: connectors.EntityIssue,
				ExternalID: fmt.Sprintf("%d:%d", repo.ID, it.Number),
				Payload:    b,
			})
		}
		next := cur.nextPage()
		if len(items) < perPage {
			next = cur.nextStage(repoCount)
		}
		return connectors.FetchResult{
			Records: recs, NextCursor: next.String(),
			HasMore:   next.stage != "pulls" || repoCount != 0,
			RateLimit: rateLimitInfo(resp),
		}, nil

	case "pulls":
		if cur.repoIndex >= repoCount {
			return connectors.FetchResult{HasMore: false}, nil
		}
		repo := repos[cur.repoIndex]
		pulls, resp, err := c.pagedPulls(ctx, repo.FullName, cur.page)
		if err != nil {
			return connectors.FetchResult{}, err
		}
		var recs []connectors.Record
		for _, p := range pulls {
			b, _ := json.Marshal(pullPayload{RepoExternalID: repo.ID, ghPull: p})
			recs = append(recs, connectors.Record{
				EntityType: connectors.EntityPullRequest,
				ExternalID: fmt.Sprintf("%d:%d", repo.ID, p.Number),
				Payload:    b,
			})
		}
		if len(pulls) < perPage {
			next := cur.nextStage(repoCount)
			return connectors.FetchResult{
				Records: recs, NextCursor: next.String(),
				HasMore:   next.repoIndex < repoCount,
				RateLimit: rateLimitInfo(resp),
			}, nil
		}
		return connectors.FetchResult{
			Records: recs, NextCursor: cur.nextPage().String(), HasMore: true,
			RateLimit: rateLimitInfo(resp),
		}, nil
	}
	return connectors.FetchResult{}, &connectors.ErrInvalidConfig{Detail: "unknown cursor stage"}
}

// issuePayload / pullPayload embed repo external id so the normaliser can
// resolve repository_id without a second lookup pass.
type issuePayload struct {
	RepoExternalID int64 `json:"repo_external_id"`
	ghIssue
}
type pullPayload struct {
	RepoExternalID int64 `json:"repo_external_id"`
	ghPull
}

func (c *Connector) pagedIssues(ctx context.Context, fullName string, page int) ([]ghIssue, *http.Response, error) {
	path := fmt.Sprintf("/repos/%s/issues?state=all&per_page=%d&page=%d", fullName, perPage, page)
	if c.since != nil {
		path += "&since=" + c.since.UTC().Format(time.RFC3339)
	}
	var items []ghIssue
	resp, err := c.get(ctx, path, &items)
	return items, resp, err
}

func (c *Connector) pagedPulls(ctx context.Context, fullName string, page int) ([]ghPull, *http.Response, error) {
	var pulls []ghPull
	resp, err := c.get(ctx,
		fmt.Sprintf("/repos/%s/pulls?state=all&per_page=%d&page=%d", fullName, perPage, page), &pulls)
	return pulls, resp, err
}

// Package jira implements the Jira connector (Phase 7, spec §5.1 P1):
// projects + work items + status-transition history via /rest/api/3/search
// with expand=changelog. Incremental sync filters JQL on `updated >=`.
// Auth is email+API-token basic auth (Jira Cloud) or a bearer PAT (DC).
package jira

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

const perPage = 100

type settings struct {
	BaseURL  string   `json:"base_url"` // required: https://acme.atlassian.net
	Projects []string `json:"projects"` // required: project keys to sync
	JQL      string   `json:"jql"`      // optional extra JQL clause
}

type credentials struct {
	Email string `json:"email"` // cloud basic auth (email + token)
	Token string `json:"token"` // API token / PAT
}

type Connector struct {
	http    *http.Client
	baseURL string
	set     settings
	creds   credentials
	since   *time.Time
}

// New builds a Connector. apiBase is a test hook for the API root; pass ""
// to use settings.base_url + "/rest/api/3".
func New(cfg connectors.Config, apiBase string, since *time.Time) (*Connector, error) {
	var s settings
	if err := json.Unmarshal(cfg.Settings, &s); err != nil {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings JSON: " + err.Error()}
	}
	if s.BaseURL == "" && apiBase == "" {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings.base_url is required"}
	}
	if len(s.Projects) == 0 {
		return nil, &connectors.ErrInvalidConfig{Detail: "settings.projects is required"}
	}
	var c credentials
	if err := json.Unmarshal(cfg.Credentials, &c); err != nil {
		return nil, &connectors.ErrInvalidConfig{Detail: "credentials JSON: " + err.Error()}
	}
	if c.Token == "" {
		return nil, &connectors.ErrInvalidConfig{Detail: "credentials.token is required"}
	}
	if apiBase == "" {
		apiBase = strings.TrimRight(s.BaseURL, "/") + "/rest/api/3"
	}
	return &Connector{
		http:    &http.Client{Timeout: 30 * time.Second},
		baseURL: apiBase,
		set:     s,
		creds:   c,
		since:   since,
	}, nil
}

func (c *Connector) get(ctx context.Context, path string, out any) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if c.creds.Email != "" {
		req.SetBasicAuth(c.creds.Email, c.creds.Token)
	} else {
		req.Header.Set("Authorization", "Bearer "+c.creds.Token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jira request: %w", err)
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
		return resp, fmt.Errorf("jira: authentication failed (401)")
	}
	if resp.StatusCode != http.StatusOK {
		return resp, fmt.Errorf("jira: unexpected status %d for %s", resp.StatusCode, path)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return resp, fmt.Errorf("jira: decode %s: %w", path, err)
		}
	}
	return resp, nil
}

// --- api payloads ------------------------------------------------------------

type jiraProject struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

type jiraStatus struct {
	Name           string `json:"name"`
	StatusCategory struct {
		Key string `json:"key"` // new | indeterminate | done
	} `json:"statusCategory"`
}

type jiraIssue struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Fields struct {
		Summary  string     `json:"summary"`
		Status   jiraStatus `json:"status"`
		Priority *struct {
			Name string `json:"name"`
		} `json:"priority"`
		IssueType struct {
			Name string `json:"name"`
		} `json:"issuetype"`
		Created        string   `json:"created"`
		Updated        string   `json:"updated"`
		ResolutionDate *string  `json:"resolutiondate"`
		Labels         []string `json:"labels"`
		Assignee       *struct {
			AccountID   string `json:"accountId"`
			DisplayName string `json:"displayName"`
			Email       string `json:"emailAddress"`
		} `json:"assignee"`
		Project jiraProject `json:"project"`
	} `json:"fields"`
	Changelog struct {
		Histories []struct {
			Created string `json:"created"`
			Items   []struct {
				Field      string `json:"field"`
				FromString string `json:"fromString"`
				ToString   string `json:"toString"`
			} `json:"items"`
		} `json:"histories"`
	} `json:"changelog"`
}

type jiraSearchResp struct {
	StartAt    int         `json:"startAt"`
	MaxResults int         `json:"maxResults"`
	Total      int         `json:"total"`
	Issues     []jiraIssue `json:"issues"`
}

type jiraProjectResp struct {
	Values  []jiraProject `json:"values"`
	Total   int           `json:"total"`
	StartAt int           `json:"startAt"`
	IsLast  bool          `json:"isLast"`
}

// --- connector ---------------------------------------------------------------

func (c *Connector) Validate(ctx context.Context) error {
	_, err := c.get(ctx, "/myself", nil)
	return err
}

func (c *Connector) HealthCheck(ctx context.Context) error {
	return c.Validate(ctx)
}

// jql builds the issue query: configured projects + optional extra clause +
// incremental anchor.
func (c *Connector) jql() string {
	keys := make([]string, 0, len(c.set.Projects))
	for _, p := range c.set.Projects {
		keys = append(keys, `"`+p+`"`)
	}
	jql := "project in (" + strings.Join(keys, ",") + ")"
	if c.set.JQL != "" {
		jql += " AND (" + c.set.JQL + ")"
	}
	if c.since != nil {
		jql += fmt.Sprintf(` AND updated >= "%s"`, c.since.Format("2006/01/02 15:04"))
	}
	return jql + " ORDER BY created ASC"
}

// Fetch paginates: stage "projects" emits project records once, then
// "issues:<startAt>" pages the JQL search with changelog expansion.
func (c *Connector) Fetch(ctx context.Context, rawCursor string) (connectors.FetchResult, error) {
	if rawCursor == "" || rawCursor == "projects" {
		var resp jiraProjectResp
		if _, err := c.get(ctx, "/project/search?maxResults=100", &resp); err != nil {
			return connectors.FetchResult{}, err
		}
		wanted := make(map[string]bool, len(c.set.Projects))
		for _, k := range c.set.Projects {
			wanted[strings.ToUpper(k)] = true
		}
		recs := make([]connectors.Record, 0, len(resp.Values))
		for _, p := range resp.Values {
			if !wanted[strings.ToUpper(p.Key)] {
				continue
			}
			b, _ := json.Marshal(p)
			recs = append(recs, connectors.Record{
				EntityType: connectors.EntityProject,
				ExternalID: p.ID,
				Payload:    b,
			})
		}
		return connectors.FetchResult{
			Records: recs, NextCursor: "issues:0", HasMore: true,
		}, nil
	}

	if !strings.HasPrefix(rawCursor, "issues:") {
		return connectors.FetchResult{}, &connectors.ErrInvalidConfig{Detail: "unknown cursor " + rawCursor}
	}
	startAt, _ := strconv.Atoi(strings.TrimPrefix(rawCursor, "issues:"))

	q := url.Values{
		"jql":        {c.jql()},
		"startAt":    {strconv.Itoa(startAt)},
		"maxResults": {strconv.Itoa(perPage)},
		"expand":     {"changelog"},
		"fields":     {"summary,status,priority,issuetype,created,updated,resolutiondate,labels,assignee,project"},
	}
	var resp jiraSearchResp
	if _, err := c.get(ctx, "/search?"+q.Encode(), &resp); err != nil {
		return connectors.FetchResult{}, err
	}

	recs := make([]connectors.Record, 0, len(resp.Issues))
	for _, iss := range resp.Issues {
		b, _ := json.Marshal(issuePayload(iss))
		recs = append(recs, connectors.Record{
			EntityType: connectors.EntityWorkItem,
			ExternalID: iss.ID,
			Payload:    b,
		})
	}
	next := startAt + len(resp.Issues)
	return connectors.FetchResult{
		Records:    recs,
		NextCursor: fmt.Sprintf("issues:%d", next),
		HasMore:    next < resp.Total,
	}, nil
}

// issuePayload flattens the Jira issue into the shape the normaliser
// consumes — transitions extracted from the changelog (status items only),
// blocked derived from Flagged labels, assignee kept for identity linking.
type transition struct {
	From string `json:"from"`
	To   string `json:"to"`
	At   string `json:"at"`
}

type workItemPayload struct {
	Key            string       `json:"key"`
	ProjectID      string       `json:"project_id"`
	Title          string       `json:"title"`
	Status         string       `json:"status"`
	StatusCategory string       `json:"status_category"` // new|indeterminate|done
	Priority       string       `json:"priority"`
	ItemType       string       `json:"item_type"`
	Blocked        bool         `json:"blocked"`
	Created        string       `json:"created"`
	Updated        string       `json:"updated"`
	ResolutionDate *string      `json:"resolution_date"`
	AssigneeID     string       `json:"assignee_id"`
	AssigneeEmail  string       `json:"assignee_email"`
	Transitions    []transition `json:"transitions"`
}

// jiraTime normalises Jira's "2006-01-02T15:04:05.000+0000" to RFC3339 so
// downstream layers only deal with one timestamp format.
func jiraTime(s string) string {
	for _, f := range []string{"2006-01-02T15:04:05.000-0700", "2006-01-02T15:04:05.000Z07:00", time.RFC3339} {
		if t, err := time.Parse(f, s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	return s
}

func issuePayload(i jiraIssue) workItemPayload {
	p := workItemPayload{
		Key:            i.Key,
		ProjectID:      i.Fields.Project.ID,
		Title:          i.Fields.Summary,
		Status:         i.Fields.Status.Name,
		StatusCategory: i.Fields.Status.StatusCategory.Key,
		ItemType:       i.Fields.IssueType.Name,
		Created:        jiraTime(i.Fields.Created),
		Updated:        jiraTime(i.Fields.Updated),
		Transitions:    []transition{},
	}
	if i.Fields.ResolutionDate != nil {
		rd := jiraTime(*i.Fields.ResolutionDate)
		p.ResolutionDate = &rd
	}
	if i.Fields.Priority != nil {
		p.Priority = i.Fields.Priority.Name
	}
	for _, l := range i.Fields.Labels {
		ll := strings.ToLower(l)
		if ll == "blocked" || ll == "flagged" {
			p.Blocked = true
		}
	}
	if i.Fields.Assignee != nil {
		p.AssigneeID = i.Fields.Assignee.AccountID
		p.AssigneeEmail = i.Fields.Assignee.Email
	}
	for _, h := range i.Changelog.Histories {
		for _, it := range h.Items {
			if it.Field == "status" {
				p.Transitions = append(p.Transitions, transition{
					From: it.FromString, To: it.ToString, At: jiraTime(h.Created),
				})
			}
		}
	}
	return p
}

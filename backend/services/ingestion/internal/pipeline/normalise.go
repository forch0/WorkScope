package pipeline

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// normaliser projects staged external_records into canonical tables
// (repositories, issues, pull_requests, members, departments, teams,
// operational_requests). All upserts key on provider external ids, so
// re-syncing the same payload is a no-op — the second half of idempotency.
type normaliser struct {
	pool *pgxpool.Pool
	org  string
	src  string
}

func newNormaliser(pool *pgxpool.Pool, orgID, sourceID string) *normaliser {
	return &normaliser{pool: pool, org: orgID, src: sourceID}
}

// Repository maps a repository external_id to its canonical id.
func (n *normaliser) repoID(ctx context.Context, externalID string) (string, error) {
	var id string
	err := n.pool.QueryRow(ctx,
		`SELECT id FROM repositories WHERE data_source_id = $1 AND external_id = $2`,
		n.src, externalID).Scan(&id)
	return id, err
}

func (n *normaliser) upsertRepository(ctx context.Context, externalID string, payload []byte) error {
	var p struct {
		Name          string  `json:"name"`
		FullName      string  `json:"full_name"`
		DefaultBranch string  `json:"default_branch"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	_, err := n.pool.Exec(ctx, `
		INSERT INTO repositories (organisation_id, data_source_id, external_id, name, full_name, default_branch)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (data_source_id, external_id) DO UPDATE SET
			name = EXCLUDED.name, full_name = EXCLUDED.full_name,
			default_branch = EXCLUDED.default_branch, updated_at = now()`,
		n.org, n.src, externalID, p.Name, p.FullName, p.DefaultBranch)
	return err
}

// Issue / PR payloads carry repo_external_id embedded by the connector.
func (n *normaliser) upsertIssue(ctx context.Context, externalID string, payload []byte) error {
	var p struct {
		RepoExternalID int64   `json:"repo_external_id"`
		Number         int     `json:"number"`
		Title          string  `json:"title"`
		State          string  `json:"state"`
		CreatedAt      *string `json:"created_at"`
		ClosedAt       *string `json:"closed_at"`
		Labels         []struct {
			Name string `json:"name"`
		} `json:"labels"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	repoID, err := n.repoID(ctx, int64Str(p.RepoExternalID))
	if err != nil {
		return err
	}
	category := ""
	if len(p.Labels) > 0 {
		category = p.Labels[0].Name
	}
	_, err = n.pool.Exec(ctx, `
		INSERT INTO issues (repository_id, external_id, title, state, category, created_at, closed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (repository_id, external_id) DO UPDATE SET
			title = EXCLUDED.title, state = EXCLUDED.state,
			category = EXCLUDED.category, closed_at = EXCLUDED.closed_at,
			updated_at = now()`,
		repoID, externalID, p.Title, p.State, nilIfEmpty(category),
		parseTime(p.CreatedAt), parseTime(p.ClosedAt))
	return err
}

func (n *normaliser) upsertPullRequest(ctx context.Context, externalID string, payload []byte) error {
	var p struct {
		RepoExternalID int64   `json:"repo_external_id"`
		Number         int     `json:"number"`
		State          string  `json:"state"`
		CreatedAt      *string `json:"created_at"`
		MergedAt       *string `json:"merged_at"`
		ClosedAt       *string `json:"closed_at"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	repoID, err := n.repoID(ctx, int64Str(p.RepoExternalID))
	if err != nil {
		return err
	}
	_, err = n.pool.Exec(ctx, `
		INSERT INTO pull_requests (repository_id, external_id, state, created_at, merged_at, closed_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (repository_id, external_id) DO UPDATE SET
			state = EXCLUDED.state, merged_at = EXCLUDED.merged_at,
			closed_at = EXCLUDED.closed_at, updated_at = now()`,
		repoID, externalID, p.State,
		parseTime(p.CreatedAt), parseTime(p.MergedAt), parseTime(p.ClosedAt))
	return err
}

// CSV member rows: upsert department/team by name, then the member keyed on
// external_identity.email (unique index 000005).
func (n *normaliser) upsertMember(ctx context.Context, externalID string, payload []byte) error {
	var p struct {
		Email      string `json:"email"`
		Name       string `json:"name"`
		Department string `json:"department"`
		Team       string `json:"team"`
		Role       string `json:"role"`
		EmployeeID string `json:"employee_id"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	if p.Email == "" {
		return errMissingField("email")
	}
	var deptID *string
	if p.Department != "" {
		id, err := n.upsertDepartment(ctx, p.Department)
		if err != nil {
			return err
		}
		deptID = &id
	}
	var teamID *string
	if p.Team != "" {
		id, err := n.upsertTeam(ctx, p.Team, deptID)
		if err != nil {
			return err
		}
		teamID = &id
	}
	identity, _ := json.Marshal(map[string]string{"email": p.Email, "employee_id": p.EmployeeID, "role": p.Role})
	_, err := n.pool.Exec(ctx, `
		INSERT INTO members (organisation_id, team_id, display_name, external_identity)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (organisation_id, (external_identity ->> 'email'))
			WHERE external_identity ? 'email'
		DO UPDATE SET display_name = EXCLUDED.display_name, team_id = EXCLUDED.team_id`,
		n.org, teamID, firstNonEmpty(p.Name, p.Email), identity)
	return err
}

func (n *normaliser) upsertDepartment(ctx context.Context, name string) (string, error) {
	var id string
	err := n.pool.QueryRow(ctx, `
		INSERT INTO departments (organisation_id, name) VALUES ($1, $2)
		ON CONFLICT (organisation_id, name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`, n.org, name).Scan(&id)
	return id, err
}

func (n *normaliser) upsertTeam(ctx context.Context, name string, deptID *string) (string, error) {
	var id string
	err := n.pool.QueryRow(ctx, `
		INSERT INTO teams (organisation_id, department_id, name) VALUES ($1, $2, $3)
		ON CONFLICT (organisation_id, department_id, name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`, n.org, deptID, name).Scan(&id)
	return id, err
}

func (n *normaliser) upsertOperationalRequest(ctx context.Context, externalID string, payload []byte) error {
	var p struct {
		RequestID  string `json:"request_id"`
		Category   string `json:"category"`
		Status     string `json:"status"`
		Priority   string `json:"priority"`
		Department string `json:"department"`
		CreatedAt  string `json:"created_at"`
		ResolvedAt string `json:"resolved_at"`
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	if p.Category == "" || p.Status == "" {
		return errMissingField("category/status")
	}
	var deptID *string
	if p.Department != "" {
		err := n.pool.QueryRow(ctx,
			`SELECT id FROM departments WHERE organisation_id = $1 AND name = $2`,
			n.org, p.Department).Scan(&deptID)
		if err != nil {
			deptID = nil // unknown department name is not a hard failure
		}
	}
	_, err := n.pool.Exec(ctx, `
		INSERT INTO operational_requests (organisation_id, department_id, source_id, external_id, category, status, priority, created_at, resolved_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (source_id, external_id) DO UPDATE SET
			category = EXCLUDED.category, status = EXCLUDED.status,
			priority = EXCLUDED.priority, resolved_at = EXCLUDED.resolved_at`,
		n.org, deptID, n.src, externalID, p.Category, p.Status, nilIfEmpty(p.Priority),
		parseTime(&p.CreatedAt), parseTime(&p.ResolvedAt))
	return err
}

// --- helpers -----------------------------------------------------------------

func parseTime(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	for _, f := range []string{time.RFC3339, "2006-01-02T15:04:05Z"} {
		if t, err := time.Parse(f, *s); err == nil {
			return &t
		}
	}
	return nil
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func int64Str(v int64) string { return strconv.FormatInt(v, 10) }

type fieldError struct{ field string }

func (e *fieldError) Error() string { return "missing required field: " + e.field }
func errMissingField(f string) error { return &fieldError{field: f} }

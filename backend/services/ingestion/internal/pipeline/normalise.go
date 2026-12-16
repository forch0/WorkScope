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
// Every written row carries sync_run_id for lineage (§5.2).
type normaliser struct {
	pool  *pgxpool.Pool
	org   string
	src   string
	runID int64
}

func newNormaliser(pool *pgxpool.Pool, orgID, sourceID string, runID int64) *normaliser {
	return &normaliser{pool: pool, org: orgID, src: sourceID, runID: runID}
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
		INSERT INTO repositories (organisation_id, data_source_id, external_id, name, full_name, default_branch, sync_run_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (data_source_id, external_id) DO UPDATE SET
			name = EXCLUDED.name, full_name = EXCLUDED.full_name,
			default_branch = EXCLUDED.default_branch,
			sync_run_id = EXCLUDED.sync_run_id, updated_at = now()`,
		n.org, n.src, externalID, p.Name, p.FullName, p.DefaultBranch, n.runID)
	return err
}

// issueLogins extracts author + assignee logins embedded by the connector.
type ghLogins struct {
	User      struct{ Login string }   `json:"user"`
	Assignees []struct{ Login string } `json:"assignees"`
}

func (l ghLogins) all() []string {
	out := []string{}
	if l.User.Login != "" {
		out = append(out, l.User.Login)
	}
	for _, a := range l.Assignees {
		if a.Login != "" {
			out = append(out, a.Login)
		}
	}
	return out
}

func (n *normaliser) upsertIssue(ctx context.Context, externalID string, payload []byte) error {
	var p struct {
		RepoExternalID int64   `json:"repo_external_id"`
		Number         int     `json:"number"`
		Title          string  `json:"title"`
		State          string  `json:"state"`
		CreatedAt      *string `json:"created_at"`
		ClosedAt       *string `json:"closed_at"`
		ghLogins
		Labels []struct {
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
		INSERT INTO issues (repository_id, external_id, title, state, category, created_at, closed_at, sync_run_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (repository_id, external_id) DO UPDATE SET
			title = EXCLUDED.title, state = EXCLUDED.state,
			category = EXCLUDED.category, closed_at = EXCLUDED.closed_at,
			sync_run_id = EXCLUDED.sync_run_id, updated_at = now()`,
		repoID, externalID, p.Title, p.State, nilIfEmpty(category),
		parseTime(p.CreatedAt), parseTime(p.ClosedAt), n.runID)
	if err != nil {
		return err
	}
	return n.resolveIdentities(ctx, "github", p.ghLogins.all())
}

func (n *normaliser) upsertPullRequest(ctx context.Context, externalID string, payload []byte) error {
	var p struct {
		RepoExternalID int64   `json:"repo_external_id"`
		Number         int     `json:"number"`
		State          string  `json:"state"`
		CreatedAt      *string `json:"created_at"`
		MergedAt       *string `json:"merged_at"`
		ClosedAt       *string `json:"closed_at"`
		ghLogins
	}
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	repoID, err := n.repoID(ctx, int64Str(p.RepoExternalID))
	if err != nil {
		return err
	}
	_, err = n.pool.Exec(ctx, `
		INSERT INTO pull_requests (repository_id, external_id, state, created_at, merged_at, closed_at, sync_run_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (repository_id, external_id) DO UPDATE SET
			state = EXCLUDED.state, merged_at = EXCLUDED.merged_at,
			closed_at = EXCLUDED.closed_at,
			sync_run_id = EXCLUDED.sync_run_id, updated_at = now()`,
		repoID, externalID, p.State,
		parseTime(p.CreatedAt), parseTime(p.MergedAt), parseTime(p.ClosedAt), n.runID)
	if err != nil {
		return err
	}
	return n.resolveIdentities(ctx, "github", p.ghLogins.all())
}

// CSV member rows: upsert department/team by name, then the member keyed on
// external_identity.email (unique index 000005). A `github` field provides the
// verified identity mapping (§5.2).
func (n *normaliser) upsertMember(ctx context.Context, externalID string, payload []byte) error {
	var p struct {
		Email      string `json:"email"`
		Name       string `json:"name"`
		Department string `json:"department"`
		Team       string `json:"team"`
		Role       string `json:"role"`
		EmployeeID string `json:"employee_id"`
		GitHub     string `json:"github"`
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
	identity, _ := json.Marshal(map[string]string{
		"email": p.Email, "employee_id": p.EmployeeID,
		"role": p.Role, "github": p.GitHub,
	})
	var memberID string
	err := n.pool.QueryRow(ctx, `
		INSERT INTO members (organisation_id, team_id, display_name, external_identity, sync_run_id)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (organisation_id, (external_identity ->> 'email'))
			WHERE external_identity ? 'email'
		DO UPDATE SET display_name = EXCLUDED.display_name, team_id = EXCLUDED.team_id,
			external_identity = EXCLUDED.external_identity,
			sync_run_id = EXCLUDED.sync_run_id
		RETURNING id`,
		n.org, teamID, firstNonEmpty(p.Name, p.Email), identity, n.runID).Scan(&memberID)
	if err != nil {
		return err
	}
	// Verified identity path: CSV declared this member's github handle.
	if p.GitHub != "" {
		return n.linkIdentity(ctx, &memberID, "github", p.GitHub, "verified", 1.0)
	}
	return nil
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
		INSERT INTO operational_requests (organisation_id, department_id, source_id, external_id, category, status, priority, created_at, resolved_at, sync_run_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (source_id, external_id) DO UPDATE SET
			category = EXCLUDED.category, status = EXCLUDED.status,
			priority = EXCLUDED.priority, resolved_at = EXCLUDED.resolved_at,
			sync_run_id = EXCLUDED.sync_run_id`,
		n.org, deptID, n.src, externalID, p.Category, p.Status, nilIfEmpty(p.Priority),
		parseTime(&p.CreatedAt), parseTime(&p.ResolvedAt), n.runID)
	return err
}

// --- entity resolution (§5.2) -------------------------------------------------
//
// Deterministic rule (verified): member's external_identity.github equals the
// login — set during CSV member import (linkIdentity above).
// Suggestion rule: github login equals the local part of a member email —
// queued for admin review, never auto-merged.
// Otherwise: unmapped, plus a data-quality row so admins see the gap.

func (n *normaliser) resolveIdentities(ctx context.Context, provider string, logins []string) error {
	for _, login := range logins {
		memberID, status, conf, err := n.matchLogin(ctx, provider, login)
		if err != nil {
			return err
		}
		if err := n.linkIdentity(ctx, memberID, provider, login, status, conf); err != nil {
			return err
		}
		if status == "unmapped" {
			_, err := n.pool.Exec(ctx, `
				INSERT INTO data_quality_issues (organisation_id, data_source_id, entity_type, external_id, issue_type, detail)
				SELECT $1, $2, 'identity', $3, 'unmapped_identity', $4
				WHERE NOT EXISTS (
					SELECT 1 FROM data_quality_issues
					WHERE organisation_id = $1 AND data_source_id = $2
					  AND entity_type = 'identity' AND external_id = $3
					  AND issue_type = 'unmapped_identity' AND resolved_at IS NULL)`,
				n.org, n.src, login, "github identity "+login+" has no matching member")
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// matchLogin returns (memberID or nil, status, confidence) for a login.
func (n *normaliser) matchLogin(ctx context.Context, provider, login string) (*string, string, float64, error) {
	// 1. verified: CSV-declared github handle
	var id string
	err := n.pool.QueryRow(ctx,
		`SELECT id FROM members WHERE organisation_id = $1
		 AND external_identity ->> 'github' = $2`, n.org, login).Scan(&id)
	if err == nil {
		return &id, "verified", 1.0, nil
	}
	// 2. suggested: email local-part match (fuzzy — review queue, never auto-merge)
	err = n.pool.QueryRow(ctx, `
		SELECT id FROM members WHERE organisation_id = $1
		  AND lower(split_part(external_identity ->> 'email', '@', 1)) = lower($2)
		LIMIT 1`, n.org, login).Scan(&id)
	if err == nil {
		return &id, "suggested", 0.6, nil
	}
	return nil, "unmapped", 0, nil
}

// linkIdentity upserts the member_identities row. Human decisions
// (verified/rejected by an admin) are never overwritten by later syncs.
func (n *normaliser) linkIdentity(ctx context.Context, memberID *string, provider, login, status string, conf float64) error {
	_, err := n.pool.Exec(ctx, `
		INSERT INTO member_identities (organisation_id, member_id, provider, external_id, confidence, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (organisation_id, provider, external_id) DO UPDATE SET
			member_id = CASE WHEN member_identities.status IN ('verified','rejected')
			                 THEN member_identities.member_id
			                 ELSE COALESCE(EXCLUDED.member_id, member_identities.member_id) END,
			confidence = CASE WHEN member_identities.status IN ('verified','rejected')
			                  THEN member_identities.confidence
			                  ELSE EXCLUDED.confidence END,
			status = CASE WHEN member_identities.status IN ('verified','rejected')
			              THEN member_identities.status
			              ELSE EXCLUDED.status END,
			updated_at = now()`,
		n.org, memberID, provider, login, conf, status)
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

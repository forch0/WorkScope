// Package engineering serves the engineering analytics routes (spec §6.1,
// §10.5). All responses are aggregate-level only — per-person productivity
// queries do not exist here (§12.7 privacy guardrail, structural not
// advisory).
package engineering

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/services/api/internal/analytics"
	"workscope/services/api/internal/platform/httpx"
	"workscope/services/api/internal/users"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }

// repoScope is the org-scoped repository subquery used by every engineering
// query — a user can never see another org's engineering data (§12.3).
const repoScope = `repository_id IN (SELECT id FROM repositories WHERE organisation_id = $1)`

type issueRow struct {
	ExternalID string     `json:"external_id"`
	Title      string     `json:"title"`
	State      string     `json:"state"`
	Category   *string    `json:"category"`
	Repository string     `json:"repository"`
	CreatedAt  *time.Time `json:"created_at"`
	ClosedAt   *time.Time `json:"closed_at"`
}

func parseOr400(w http.ResponseWriter, r *http.Request) (analytics.Params, bool) {
	p, err := analytics.ParseParams(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_failed",
			"invalid from/to/granularity/page/page_size parameters")
		return p, false
	}
	return p, true
}

// Overview serves GET /api/v1/engineering/overview.
// Returns period counts, open-state snapshot, age buckets, and — with
// ?compare=true — the previous equal-length window alongside.
func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	ctx := r.Context()

	cur, err := h.periodStats(ctx, u.OrganisationID, p.Range.From, p.ToExclusive())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "overview query failed")
		return
	}
	data := map[string]any{
		"current":            cur,
		"open_issues_age":    h.ageBuckets(ctx, u.OrganisationID),
		"issue_states":       h.stateCounts(ctx, u.OrganisationID, "issues"),
		"pull_request_states": h.stateCounts(ctx, u.OrganisationID, "pull_requests"),
	}
	if p.Compare {
		prev, err := h.periodStats(ctx, u.OrganisationID, p.PreviousRange().From, p.Range.From)
		if err == nil {
			data["previous"] = prev
		}
	}
	meta := analytics.NewMeta(p, []string{
		"engineering.issue_volume", "engineering.issue_resolution",
		"engineering.pr_volume", "engineering.pr_merge_duration",
		"engineering.issue_age_buckets",
	})
	meta.Freshness = analytics.SourceFreshness(ctx, h.pool, u.OrganisationID, "github")
	httpx.JSON(w, http.StatusOK, map[string]any{"data": data, "meta": meta})
}

type periodStats struct {
	IssuesOpened       int      `json:"issues_opened"`
	IssuesClosed       int      `json:"issues_closed"`
	IssuesOpen         int      `json:"issues_open"`
	AvgResolutionDays  *float64 `json:"avg_resolution_days"`
	MedResolutionDays  *float64 `json:"median_resolution_days"`
	PRsOpened          int      `json:"prs_opened"`
	PRsMerged          int      `json:"prs_merged"`
	PRsOpen            int      `json:"prs_open"`
	AvgMergeDays       *float64 `json:"avg_merge_days"`
	Repositories       int      `json:"repositories"`
}

func (h *Handler) periodStats(ctx context.Context, org string, from, to time.Time) (periodStats, error) {
	var s periodStats
	err := h.pool.QueryRow(ctx, `
		WITH repos AS (SELECT id FROM repositories WHERE organisation_id = $1)
		SELECT
		 (SELECT count(*) FROM issues WHERE `+repoScope+` AND created_at >= $2 AND created_at < $3),
		 (SELECT count(*) FROM issues WHERE `+repoScope+` AND closed_at >= $2 AND closed_at < $3),
		 (SELECT count(*) FROM issues WHERE `+repoScope+` AND state = 'open'),
		 (SELECT avg(EXTRACT(EPOCH FROM closed_at - created_at)/86400)
		    FROM issues WHERE `+repoScope+` AND closed_at >= $2 AND closed_at < $3),
		 (SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM closed_at - created_at)/86400)
		    FROM issues WHERE `+repoScope+` AND closed_at >= $2 AND closed_at < $3),
		 (SELECT count(*) FROM pull_requests WHERE `+repoScope+` AND created_at >= $2 AND created_at < $3),
		 (SELECT count(*) FROM pull_requests WHERE `+repoScope+` AND merged_at >= $2 AND merged_at < $3),
		 (SELECT count(*) FROM pull_requests WHERE `+repoScope+` AND state = 'open'),
		 (SELECT avg(EXTRACT(EPOCH FROM merged_at - created_at)/86400)
		    FROM pull_requests WHERE `+repoScope+` AND merged_at >= $2 AND merged_at < $3),
		 (SELECT count(*) FROM repos)`,
		org, from, to).Scan(
		&s.IssuesOpened, &s.IssuesClosed, &s.IssuesOpen,
		&s.AvgResolutionDays, &s.MedResolutionDays,
		&s.PRsOpened, &s.PRsMerged, &s.PRsOpen, &s.AvgMergeDays, &s.Repositories)
	return s, err
}

func (h *Handler) ageBuckets(ctx context.Context, org string) map[string]int {
	rows, err := h.pool.Query(ctx, `
		SELECT CASE
			WHEN created_at > now() - interval '1 day'  THEN '0-1d'
			WHEN created_at > now() - interval '7 days' THEN '1-7d'
			WHEN created_at > now() - interval '30 days' THEN '7-30d'
			ELSE '30d+' END AS bucket, count(*)
		FROM issues WHERE `+repoScope+` AND state = 'open'
		GROUP BY bucket`, org)
	out := map[string]int{"0-1d": 0, "1-7d": 0, "7-30d": 0, "30d+": 0}
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var b string
		var n int
		if rows.Scan(&b, &n) == nil {
			out[b] = n
		}
	}
	return out
}

func (h *Handler) stateCounts(ctx context.Context, org, table string) map[string]int {
	rows, err := h.pool.Query(ctx, `
		SELECT state, count(*) FROM `+table+` WHERE `+repoScope+` GROUP BY state`, org)
	out := map[string]int{}
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var st string
		var n int
		if rows.Scan(&st, &n) == nil {
			out[st] = n
		}
	}
	return out
}

// Issues serves GET /api/v1/engineering/issues — paginated, filterable by
// state/category/repo. Aggregate row data, no person fields.
func (h *Handler) Issues(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	ctx := r.Context()
	q := r.URL.Query()

	where := repoScope + ` AND i.created_at >= $2 AND i.created_at < $3`
	args := []any{u.OrganisationID, p.Range.From, p.ToExclusive()}
	if v := q.Get("state"); v != "" {
		args = append(args, v)
		where += ` AND i.state = $` + itoa(len(args))
	}
	if v := q.Get("category"); v != "" {
		args = append(args, v)
		where += ` AND i.category = $` + itoa(len(args))
	}
	if v := q.Get("repo"); v != "" {
		args = append(args, v)
		where += ` AND i.repository_id IN (SELECT id FROM repositories WHERE organisation_id = $1 AND full_name = $` + itoa(len(args)) + `)`
	}

	var total int64
	err := h.pool.QueryRow(ctx, `SELECT count(*) FROM issues i WHERE `+where, args...).Scan(&total)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	listArgs := append(args, p.PageSize, p.Offset())
	rows, err := h.pool.Query(ctx, `
		SELECT i.external_id, i.title, i.state, i.category, r.full_name, i.created_at, i.closed_at
		FROM issues i JOIN repositories r ON r.id = i.repository_id
		WHERE `+where+` ORDER BY i.created_at DESC
		LIMIT $`+itoa(len(args)+1)+` OFFSET $`+itoa(len(args)+2), listArgs...)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (issueRow, error) {
		var it issueRow
		err := row.Scan(&it.ExternalID, &it.Title, &it.State, &it.Category, &it.Repository, &it.CreatedAt, &it.ClosedAt)
		return it, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	meta := analytics.NewMeta(p, []string{"engineering.issue_volume"})
	meta.Page = &analytics.PageMeta{Page: p.Page, PageSize: p.PageSize, Total: total}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
}

// IssueTrends serves GET /api/v1/engineering/issue-trends — opened/closed
// counts per granularity bucket.
func (h *Handler) IssueTrends(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	buckets, err := h.trend(r.Context(), u.OrganisationID, p)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "trend query failed")
		return
	}
	meta := analytics.NewMeta(p, []string{"engineering.issue_volume"})
	httpx.JSON(w, http.StatusOK, map[string]any{"data": buckets, "meta": meta})
}

type trendBucket struct {
	Bucket  time.Time `json:"bucket"`
	Opened  int       `json:"opened"`
	Closed  int       `json:"closed"`
}

func (h *Handler) trend(ctx context.Context, org string, p analytics.Params) ([]trendBucket, error) {
	rows, err := h.pool.Query(ctx, `
		WITH buckets AS (
			SELECT generate_series(date_trunc($4, $2::timestamptz),
			                       date_trunc($4, $3::timestamptz),
			                       ('1 '||$4)::interval) AS b)
		SELECT b.b,
			(SELECT count(*) FROM issues WHERE `+repoScope+`
			 AND created_at >= b.b AND created_at < b.b + ('1 '||$4)::interval),
			(SELECT count(*) FROM issues WHERE `+repoScope+`
			 AND closed_at >= b.b AND closed_at < b.b + ('1 '||$4)::interval)
		FROM buckets b ORDER BY b.b`,
		org, p.Range.From, p.ToExclusive(), p.Granularity.TruncExpr())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (trendBucket, error) {
		var t trendBucket
		err := row.Scan(&t.Bucket, &t.Opened, &t.Closed)
		return t, err
	})
}

// PullRequests serves GET /api/v1/engineering/pull-requests.
func (h *Handler) PullRequests(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	ctx := r.Context()
	q := r.URL.Query()

	where := repoScope + ` AND p.created_at >= $2 AND p.created_at < $3`
	args := []any{u.OrganisationID, p.Range.From, p.ToExclusive()}
	if v := q.Get("state"); v != "" {
		args = append(args, v)
		where += ` AND p.state = $` + itoa(len(args))
	}
	if v := q.Get("repo"); v != "" {
		args = append(args, v)
		where += ` AND p.repository_id IN (SELECT id FROM repositories WHERE organisation_id = $1 AND full_name = $` + itoa(len(args)) + `)`
	}

	var total int64
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM pull_requests p WHERE `+where, args...).Scan(&total); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	type prRow struct {
		ExternalID string     `json:"external_id"`
		State      string     `json:"state"`
		Repository string     `json:"repository"`
		CreatedAt  *time.Time `json:"created_at"`
		MergedAt   *time.Time `json:"merged_at"`
		ClosedAt   *time.Time `json:"closed_at"`
	}
	listArgs := append(args, p.PageSize, p.Offset())
	rows, err := h.pool.Query(ctx, `
		SELECT p.external_id, p.state, r.full_name, p.created_at, p.merged_at, p.closed_at
		FROM pull_requests p JOIN repositories r ON r.id = p.repository_id
		WHERE `+where+` ORDER BY p.created_at DESC
		LIMIT $`+itoa(len(args)+1)+` OFFSET $`+itoa(len(args)+2), listArgs...)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (prRow, error) {
		var it prRow
		err := row.Scan(&it.ExternalID, &it.State, &it.Repository, &it.CreatedAt, &it.MergedAt, &it.ClosedAt)
		return it, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	meta := analytics.NewMeta(p, []string{"engineering.pr_volume", "engineering.pr_merge_duration"})
	meta.Page = &analytics.PageMeta{Page: p.Page, PageSize: p.PageSize, Total: total}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
}

// ReviewMetrics serves GET /api/v1/engineering/review-metrics.
// Merge-duration + merge-rate statistics per repository — no per-person
// reviewer metrics exist (§12.7). True time-to-first-review requires a
// reviews fetch stage (recorded gap; reviews are not yet pulled).
func (h *Handler) ReviewMetrics(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())

	type repoStat struct {
		Repository      string   `json:"repository"`
		PRsMerged       int      `json:"prs_merged"`
		PRsClosedUnmerged int    `json:"prs_closed_unmerged"`
		AvgMergeDays    *float64 `json:"avg_merge_days"`
		MedMergeDays    *float64 `json:"median_merge_days"`
	}
	rows, err := h.pool.Query(r.Context(), `
		SELECT r.full_name,
			count(*) FILTER (WHERE p.merged_at >= $2 AND p.merged_at < $3),
			count(*) FILTER (WHERE p.closed_at >= $2 AND p.closed_at < $3 AND p.merged_at IS NULL),
			avg(EXTRACT(EPOCH FROM p.merged_at - p.created_at)/86400)
				FILTER (WHERE p.merged_at >= $2 AND p.merged_at < $3),
			percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM p.merged_at - p.created_at)/86400)
				FILTER (WHERE p.merged_at >= $2 AND p.merged_at < $3)
		FROM pull_requests p JOIN repositories r ON r.id = p.repository_id
		WHERE r.organisation_id = $1
		GROUP BY r.full_name ORDER BY r.full_name`,
		u.OrganisationID, p.Range.From, p.ToExclusive())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	stats, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (repoStat, error) {
		var s repoStat
		err := row.Scan(&s.Repository, &s.PRsMerged, &s.PRsClosedUnmerged, &s.AvgMergeDays, &s.MedMergeDays)
		return s, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	meta := analytics.NewMeta(p, []string{"engineering.pr_merge_duration", "engineering.pr_merge_rate"})
	meta.Freshness = analytics.SourceFreshness(r.Context(), h.pool, u.OrganisationID, "github")
	httpx.JSON(w, http.StatusOK, map[string]any{"data": stats, "meta": meta})
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

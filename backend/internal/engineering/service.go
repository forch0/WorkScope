// Package engineering is the shared engineering-analytics service (spec §6.1)
// used by the api HTTP handlers and the AI tool layer. All responses are
// aggregate-level only — per-person productivity queries do not exist here
// (§12.7 privacy guardrail, structural not advisory).
package engineering

import (
	"context"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/analytics"
)

type Service struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// repoScope is the org-scoped repository subquery used by every engineering
// query — a caller can never see another org's engineering data (§12.3).
const repoScope = `repository_id IN (SELECT id FROM repositories WHERE organisation_id = $1)`

type IssueRow struct {
	ExternalID string     `json:"external_id"`
	Title      string     `json:"title"`
	State      string     `json:"state"`
	Category   *string    `json:"category"`
	Repository string     `json:"repository"`
	CreatedAt  *time.Time `json:"created_at"`
	ClosedAt   *time.Time `json:"closed_at"`
}

type IssueFilters struct {
	State    string
	Category string
	Repo     string
}

type PRFilters struct {
	State string
	Repo  string
}

// PeriodStats are the issue/PR aggregate counts for a window.
type PeriodStats struct {
	IssuesOpened      int      `json:"issues_opened"`
	IssuesClosed      int      `json:"issues_closed"`
	IssuesOpen        int      `json:"issues_open"`
	AvgResolutionDays *float64 `json:"avg_resolution_days"`
	MedResolutionDays *float64 `json:"median_resolution_days"`
	PRsOpened         int      `json:"prs_opened"`
	PRsMerged         int      `json:"prs_merged"`
	PRsOpen           int      `json:"prs_open"`
	AvgMergeDays      *float64 `json:"avg_merge_days"`
	Repositories      int      `json:"repositories"`
}

// Overview returns period counts, open-state snapshot, age buckets, and —
// with p.Compare — the previous equal-length window alongside.
func (s *Service) Overview(ctx context.Context, org string, p analytics.Params) (map[string]any, analytics.Meta, error) {
	cur, err := s.PeriodStats(ctx, org, p.Range.From, p.ToExclusive())
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	data := map[string]any{
		"current":             cur,
		"open_issues_age":     s.AgeBuckets(ctx, org),
		"issue_states":        s.StateCounts(ctx, org, "issues"),
		"pull_request_states": s.StateCounts(ctx, org, "pull_requests"),
	}
	if p.Compare {
		if prev, err := s.PeriodStats(ctx, org, p.PreviousRange().From, p.Range.From); err == nil {
			data["previous"] = prev
		}
	}
	meta := analytics.NewMeta(p, []string{
		"engineering.issue_volume", "engineering.issue_resolution",
		"engineering.pr_volume", "engineering.pr_merge_duration",
		"engineering.issue_age_buckets",
	})
	meta.Freshness = analytics.SourceFreshness(ctx, s.pool, org, "github")
	return data, meta, nil
}

func (s *Service) PeriodStats(ctx context.Context, org string, from, to time.Time) (PeriodStats, error) {
	var st PeriodStats
	err := s.pool.QueryRow(ctx, `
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
		&st.IssuesOpened, &st.IssuesClosed, &st.IssuesOpen,
		&st.AvgResolutionDays, &st.MedResolutionDays,
		&st.PRsOpened, &st.PRsMerged, &st.PRsOpen, &st.AvgMergeDays, &st.Repositories)
	return st, err
}

func (s *Service) AgeBuckets(ctx context.Context, org string) map[string]int {
	rows, err := s.pool.Query(ctx, `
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

func (s *Service) StateCounts(ctx context.Context, org, table string) map[string]int {
	rows, err := s.pool.Query(ctx, `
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

// Issues returns the paginated, filterable issue list — aggregate row data,
// no person fields.
func (s *Service) Issues(ctx context.Context, org string, p analytics.Params, f IssueFilters) ([]IssueRow, analytics.Meta, error) {
	where := repoScope + ` AND i.created_at >= $2 AND i.created_at < $3`
	args := []any{org, p.Range.From, p.ToExclusive()}
	if f.State != "" {
		args = append(args, f.State)
		where += ` AND i.state = $` + itoa(len(args))
	}
	if f.Category != "" {
		args = append(args, f.Category)
		where += ` AND i.category = $` + itoa(len(args))
	}
	if f.Repo != "" {
		args = append(args, f.Repo)
		where += ` AND i.repository_id IN (SELECT id FROM repositories WHERE organisation_id = $1 AND full_name = $` + itoa(len(args)) + `)`
	}

	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM issues i WHERE `+where, args...).Scan(&total); err != nil {
		return nil, analytics.Meta{}, err
	}
	listArgs := append(args, p.PageSize, p.Offset())
	rows, err := s.pool.Query(ctx, `
		SELECT i.external_id, i.title, i.state, i.category, r.full_name, i.created_at, i.closed_at
		FROM issues i JOIN repositories r ON r.id = i.repository_id
		WHERE `+where+` ORDER BY i.created_at DESC
		LIMIT $`+itoa(len(args)+1)+` OFFSET $`+itoa(len(args)+2), listArgs...)
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (IssueRow, error) {
		var it IssueRow
		err := row.Scan(&it.ExternalID, &it.Title, &it.State, &it.Category, &it.Repository, &it.CreatedAt, &it.ClosedAt)
		return it, err
	})
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	meta := analytics.NewMeta(p, []string{"engineering.issue_volume"})
	meta.Page = &analytics.PageMeta{Page: p.Page, PageSize: p.PageSize, Total: total}
	return items, meta, nil
}

type TrendBucket struct {
	Bucket time.Time `json:"bucket"`
	Opened int       `json:"opened"`
	Closed int       `json:"closed"`
}

// IssueTrend returns opened/closed counts per granularity bucket.
func (s *Service) IssueTrend(ctx context.Context, org string, p analytics.Params) ([]TrendBucket, analytics.Meta, error) {
	rows, err := s.pool.Query(ctx, `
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
		return nil, analytics.Meta{}, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (TrendBucket, error) {
		var t TrendBucket
		err := row.Scan(&t.Bucket, &t.Opened, &t.Closed)
		return t, err
	})
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	return items, analytics.NewMeta(p, []string{"engineering.issue_volume"}), nil
}

type PRRow struct {
	ExternalID string     `json:"external_id"`
	State      string     `json:"state"`
	Repository string     `json:"repository"`
	CreatedAt  *time.Time `json:"created_at"`
	MergedAt   *time.Time `json:"merged_at"`
	ClosedAt   *time.Time `json:"closed_at"`
}

// PullRequests returns the paginated, filterable PR list.
func (s *Service) PullRequests(ctx context.Context, org string, p analytics.Params, f PRFilters) ([]PRRow, analytics.Meta, error) {
	where := repoScope + ` AND p.created_at >= $2 AND p.created_at < $3`
	args := []any{org, p.Range.From, p.ToExclusive()}
	if f.State != "" {
		args = append(args, f.State)
		where += ` AND p.state = $` + itoa(len(args))
	}
	if f.Repo != "" {
		args = append(args, f.Repo)
		where += ` AND p.repository_id IN (SELECT id FROM repositories WHERE organisation_id = $1 AND full_name = $` + itoa(len(args)) + `)`
	}

	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM pull_requests p WHERE `+where, args...).Scan(&total); err != nil {
		return nil, analytics.Meta{}, err
	}
	listArgs := append(args, p.PageSize, p.Offset())
	rows, err := s.pool.Query(ctx, `
		SELECT p.external_id, p.state, r.full_name, p.created_at, p.merged_at, p.closed_at
		FROM pull_requests p JOIN repositories r ON r.id = p.repository_id
		WHERE `+where+` ORDER BY p.created_at DESC
		LIMIT $`+itoa(len(args)+1)+` OFFSET $`+itoa(len(args)+2), listArgs...)
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (PRRow, error) {
		var it PRRow
		err := row.Scan(&it.ExternalID, &it.State, &it.Repository, &it.CreatedAt, &it.MergedAt, &it.ClosedAt)
		return it, err
	})
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	meta := analytics.NewMeta(p, []string{"engineering.pr_volume", "engineering.pr_merge_duration"})
	meta.Page = &analytics.PageMeta{Page: p.Page, PageSize: p.PageSize, Total: total}
	return items, meta, nil
}

// RepoStat is merge-duration + merge-rate statistics for one repository.
type RepoStat struct {
	Repository        string   `json:"repository"`
	PRsMerged         int      `json:"prs_merged"`
	PRsClosedUnmerged int      `json:"prs_closed_unmerged"`
	AvgMergeDays      *float64 `json:"avg_merge_days"`
	MedMergeDays      *float64 `json:"median_merge_days"`
}

// ReviewMetrics returns merge stats per repository — no per-person reviewer
// metrics exist (§12.7). True time-to-first-review requires a reviews fetch
// stage (recorded gap; reviews are not yet pulled).
func (s *Service) ReviewMetrics(ctx context.Context, org string, p analytics.Params) ([]RepoStat, analytics.Meta, error) {
	rows, err := s.pool.Query(ctx, `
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
		org, p.Range.From, p.ToExclusive())
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	stats, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (RepoStat, error) {
		var st RepoStat
		err := row.Scan(&st.Repository, &st.PRsMerged, &st.PRsClosedUnmerged, &st.AvgMergeDays, &st.MedMergeDays)
		return st, err
	})
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	meta := analytics.NewMeta(p, []string{"engineering.pr_merge_duration", "engineering.pr_merge_rate"})
	meta.Freshness = analytics.SourceFreshness(ctx, s.pool, org, "github")
	return stats, meta, nil
}

func itoa(n int) string { return strconv.Itoa(n) }

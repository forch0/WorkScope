// Package operations is the shared internal-operations analytics service
// (spec §6.3) over the synthetic/support request records imported via the
// CSV connector. Used by the api HTTP handlers and the AI tool layer.
package operations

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

const orgScope = `organisation_id = $1`

// Totals are the headline request counts for a window.
type Totals struct {
	CreatedInRange     int      `json:"created_in_range"`
	ResolvedInRange    int      `json:"resolved_in_range"`
	OpenNow            int      `json:"open_now"`
	Reopened           int      `json:"reopened"`
	ReopenedRate       *float64 `json:"reopened_rate"`
	AvgResolutionHours *float64 `json:"avg_resolution_hours"`
	MedResolutionHours *float64 `json:"median_resolution_hours"`
}

// Overview returns totals, open backlog, resolution stats, category +
// department breakdowns, reopened rate.
func (s *Service) Overview(ctx context.Context, org string, p analytics.Params) (map[string]any, analytics.Meta, error) {
	var t Totals
	err := s.pool.QueryRow(ctx, `
		SELECT
		 count(*) FILTER (WHERE created_at >= $2 AND created_at < $3),
		 count(*) FILTER (WHERE resolved_at >= $2 AND resolved_at < $3),
		 count(*) FILTER (WHERE status NOT IN ('resolved','closed')),
		 count(*) FILTER (WHERE status = 'reopened' AND created_at >= $2 AND created_at < $3),
		 avg(EXTRACT(EPOCH FROM resolved_at - created_at)/3600)
			FILTER (WHERE resolved_at >= $2 AND resolved_at < $3),
		 percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM resolved_at - created_at)/3600)
			FILTER (WHERE resolved_at >= $2 AND resolved_at < $3)
		FROM operational_requests WHERE `+orgScope,
		org, p.Range.From, p.ToExclusive()).Scan(
		&t.CreatedInRange, &t.ResolvedInRange, &t.OpenNow, &t.Reopened,
		&t.AvgResolutionHours, &t.MedResolutionHours)
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	if t.CreatedInRange > 0 {
		rate := float64(t.Reopened) / float64(t.CreatedInRange)
		t.ReopenedRate = &rate
	}

	data := map[string]any{
		"totals":        t,
		"by_category":   s.groupCounts(ctx, org, "category", p),
		"by_department": s.deptCounts(ctx, org, p),
	}
	meta := analytics.NewMeta(p, []string{
		"operations.request_volume", "operations.open_requests",
		"operations.resolution_time", "operations.requests_by_category",
		"operations.requests_by_department", "operations.reopened_rate",
	})
	meta.Freshness = analytics.SourceFreshness(ctx, s.pool, org, "csv")
	return data, meta, nil
}

func (s *Service) groupCounts(ctx context.Context, org, col string, p analytics.Params) map[string]int {
	rows, err := s.pool.Query(ctx, `
		SELECT `+col+`, count(*) FROM operational_requests
		WHERE `+orgScope+` AND created_at >= $2 AND created_at < $3
		GROUP BY `+col+` ORDER BY count(*) DESC`,
		org, p.Range.From, p.ToExclusive())
	out := map[string]int{}
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var k *string
		var n int
		if rows.Scan(&k, &n) == nil && k != nil {
			out[*k] = n
		}
	}
	return out
}

// DeptCounts returns request volume per department — the get_department_summary
// tool's backing query.
func (s *Service) DeptCounts(ctx context.Context, org string, p analytics.Params) map[string]int {
	return s.deptCounts(ctx, org, p)
}

func (s *Service) deptCounts(ctx context.Context, org string, p analytics.Params) map[string]int {
	rows, err := s.pool.Query(ctx, `
		SELECT COALESCE(d.name, '(unassigned)') AS dept, count(*)
		FROM operational_requests r
		LEFT JOIN departments d ON d.id = r.department_id
		WHERE r.organisation_id = $1 AND r.created_at >= $2 AND r.created_at < $3
		GROUP BY dept ORDER BY count(*) DESC`,
		org, p.Range.From, p.ToExclusive())
	out := map[string]int{}
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var n int
		if rows.Scan(&k, &n) == nil {
			out[k] = n
		}
	}
	return out
}

type RequestRow struct {
	ExternalID string     `json:"external_id"`
	Category   string     `json:"category"`
	Status     string     `json:"status"`
	Priority   *string    `json:"priority"`
	Department *string    `json:"department"`
	CreatedAt  *time.Time `json:"created_at"`
	ResolvedAt *time.Time `json:"resolved_at"`
}

type RequestFilters struct {
	Status     string
	Category   string
	Department string
}

// Requests returns the paginated, filterable request list.
func (s *Service) Requests(ctx context.Context, org string, p analytics.Params, f RequestFilters) ([]RequestRow, analytics.Meta, error) {
	where := `r.organisation_id = $1 AND r.created_at >= $2 AND r.created_at < $3`
	args := []any{org, p.Range.From, p.ToExclusive()}
	for _, fl := range []struct{ val, col string }{
		{f.Status, "r.status"}, {f.Category, "r.category"},
	} {
		if fl.val != "" {
			args = append(args, fl.val)
			where += ` AND ` + fl.col + ` = $` + itoa(len(args))
		}
	}
	if f.Department != "" {
		args = append(args, f.Department)
		where += ` AND r.department_id IN (SELECT id FROM departments WHERE organisation_id = $1 AND name = $` + itoa(len(args)) + `)`
	}

	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM operational_requests r WHERE `+where, args...).Scan(&total); err != nil {
		return nil, analytics.Meta{}, err
	}
	listArgs := append(args, p.PageSize, p.Offset())
	rows, err := s.pool.Query(ctx, `
		SELECT r.external_id, r.category, r.status, r.priority, d.name, r.created_at, r.resolved_at
		FROM operational_requests r LEFT JOIN departments d ON d.id = r.department_id
		WHERE `+where+` ORDER BY r.created_at DESC
		LIMIT $`+itoa(len(args)+1)+` OFFSET $`+itoa(len(args)+2), listArgs...)
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (RequestRow, error) {
		var it RequestRow
		err := row.Scan(&it.ExternalID, &it.Category, &it.Status, &it.Priority, &it.Department, &it.CreatedAt, &it.ResolvedAt)
		return it, err
	})
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	meta := analytics.NewMeta(p, []string{"operations.request_volume"})
	meta.Page = &analytics.PageMeta{Page: p.Page, PageSize: p.PageSize, Total: total}
	return items, meta, nil
}

// ResolutionRow is one group's resolution-time stats.
type ResolutionRow struct {
	Group    string   `json:"group"`
	Resolved int      `json:"resolved"`
	AvgHours *float64 `json:"avg_hours"`
	MedHours *float64 `json:"median_hours"`
	P90Hours *float64 `json:"p90_hours"`
}

// ResolutionTimes returns avg/median/p90 hours by category and by department.
func (s *Service) ResolutionTimes(ctx context.Context, org string, p analytics.Params) (map[string]any, analytics.Meta, error) {
	run := func(groupExpr string) ([]ResolutionRow, error) {
		rows, err := s.pool.Query(ctx, `
			SELECT COALESCE(`+groupExpr+`, '(unassigned)'),
				count(*),
				avg(EXTRACT(EPOCH FROM r.resolved_at - r.created_at)/3600),
				percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM r.resolved_at - r.created_at)/3600),
				percentile_cont(0.9) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM r.resolved_at - r.created_at)/3600)
			FROM operational_requests r
			LEFT JOIN departments d ON d.id = r.department_id
			WHERE r.organisation_id = $1 AND r.resolved_at >= $2 AND r.resolved_at < $3
			GROUP BY `+groupExpr+` ORDER BY 3 DESC NULLS LAST`,
			org, p.Range.From, p.ToExclusive())
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, func(r2 pgx.CollectableRow) (ResolutionRow, error) {
			var it ResolutionRow
			err := r2.Scan(&it.Group, &it.Resolved, &it.AvgHours, &it.MedHours, &it.P90Hours)
			return it, err
		})
	}
	byCat, err1 := run("r.category")
	byDept, err2 := run("d.name")
	if err1 != nil {
		return nil, analytics.Meta{}, err1
	}
	if err2 != nil {
		return nil, analytics.Meta{}, err2
	}
	return map[string]any{"by_category": byCat, "by_department": byDept},
		analytics.NewMeta(p, []string{"operations.resolution_time"}), nil
}

// OpsTrendBucket is created/resolved per bucket plus cumulative backlog at
// each bucket end.
type OpsTrendBucket struct {
	Bucket   time.Time `json:"bucket"`
	Created  int       `json:"created"`
	Resolved int       `json:"resolved"`
	Backlog  int       `json:"backlog"`
}

// Trends returns created/resolved per granularity bucket plus backlog.
func (s *Service) Trends(ctx context.Context, org string, p analytics.Params) ([]OpsTrendBucket, analytics.Meta, error) {
	rows, err := s.pool.Query(ctx, `
		WITH buckets AS (
			SELECT generate_series(date_trunc($4, $2::timestamptz),
			                       date_trunc($4, $3::timestamptz),
			                       ('1 '||$4)::interval) AS b)
		SELECT b.b,
			(SELECT count(*) FROM operational_requests WHERE `+orgScope+`
			 AND created_at >= b.b AND created_at < b.b + ('1 '||$4)::interval),
			(SELECT count(*) FROM operational_requests WHERE `+orgScope+`
			 AND resolved_at >= b.b AND resolved_at < b.b + ('1 '||$4)::interval),
			(SELECT count(*) FROM operational_requests WHERE `+orgScope+`
			 AND created_at < b.b + ('1 '||$4)::interval
			 AND (resolved_at IS NULL OR resolved_at >= b.b + ('1 '||$4)::interval))
		FROM buckets b ORDER BY b.b`,
		org, p.Range.From, p.ToExclusive(), p.Granularity.TruncExpr())
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (OpsTrendBucket, error) {
		var t OpsTrendBucket
		err := row.Scan(&t.Bucket, &t.Created, &t.Resolved, &t.Backlog)
		return t, err
	})
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	return items, analytics.NewMeta(p, []string{"operations.request_volume", "operations.backlog"}), nil
}

func itoa(n int) string { return strconv.Itoa(n) }

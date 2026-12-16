// Package operations serves the internal-operations analytics routes
// (spec §6.3, §10.5) over the synthetic/support request records imported
// via the CSV connector.
package operations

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

func parseOr400(w http.ResponseWriter, r *http.Request) (analytics.Params, bool) {
	p, err := analytics.ParseParams(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "validation_failed",
			"invalid from/to/granularity/page/page_size parameters")
		return p, false
	}
	return p, true
}

const orgScope = `organisation_id = $1`

// Overview serves GET /api/v1/operations/overview — totals, open backlog,
// resolution stats, category + department breakdowns, reopened rate.
func (h *Handler) Overview(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	ctx := r.Context()

	type totals struct {
		CreatedInRange     int      `json:"created_in_range"`
		ResolvedInRange    int      `json:"resolved_in_range"`
		OpenNow            int      `json:"open_now"`
		Reopened           int      `json:"reopened"`
		ReopenedRate       *float64 `json:"reopened_rate"`
		AvgResolutionHours *float64 `json:"avg_resolution_hours"`
		MedResolutionHours *float64 `json:"median_resolution_hours"`
	}
	var t totals
	err := h.pool.QueryRow(ctx, `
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
		u.OrganisationID, p.Range.From, p.ToExclusive()).Scan(
		&t.CreatedInRange, &t.ResolvedInRange, &t.OpenNow, &t.Reopened,
		&t.AvgResolutionHours, &t.MedResolutionHours)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "overview query failed")
		return
	}
	if t.CreatedInRange > 0 {
		rate := float64(t.Reopened) / float64(t.CreatedInRange)
		t.ReopenedRate = &rate
	}

	data := map[string]any{
		"totals":        t,
		"by_category":   h.groupCounts(ctx, u.OrganisationID, "category", p),
		"by_department": h.deptCounts(ctx, u.OrganisationID, p),
	}
	meta := analytics.NewMeta(p, []string{
		"operations.request_volume", "operations.open_requests",
		"operations.resolution_time", "operations.requests_by_category",
		"operations.requests_by_department", "operations.reopened_rate",
	})
	meta.Freshness = analytics.SourceFreshness(ctx, h.pool, u.OrganisationID, "csv")
	httpx.JSON(w, http.StatusOK, map[string]any{"data": data, "meta": meta})
}

func (h *Handler) groupCounts(ctx context.Context, org, col string, p analytics.Params) map[string]int {
	rows, err := h.pool.Query(ctx, `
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

func (h *Handler) deptCounts(ctx context.Context, org string, p analytics.Params) map[string]int {
	rows, err := h.pool.Query(ctx, `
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

// Requests serves GET /api/v1/operations/requests — paginated, filterable.
func (h *Handler) Requests(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())
	ctx := r.Context()
	q := r.URL.Query()

	where := `r.organisation_id = $1 AND r.created_at >= $2 AND r.created_at < $3`
	args := []any{u.OrganisationID, p.Range.From, p.ToExclusive()}
	for _, f := range []struct{ param, col string }{
		{"status", "r.status"}, {"category", "r.category"},
	} {
		if v := q.Get(f.param); v != "" {
			args = append(args, v)
			where += ` AND ` + f.col + ` = $` + itoa(len(args))
		}
	}
	if v := q.Get("department"); v != "" {
		args = append(args, v)
		where += ` AND r.department_id IN (SELECT id FROM departments WHERE organisation_id = $1 AND name = $` + itoa(len(args)) + `)`
	}

	var total int64
	if err := h.pool.QueryRow(ctx, `SELECT count(*) FROM operational_requests r WHERE `+where, args...).Scan(&total); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	type reqRow struct {
		ExternalID string     `json:"external_id"`
		Category   string     `json:"category"`
		Status     string     `json:"status"`
		Priority   *string    `json:"priority"`
		Department *string    `json:"department"`
		CreatedAt  *time.Time `json:"created_at"`
		ResolvedAt *time.Time `json:"resolved_at"`
	}
	listArgs := append(args, p.PageSize, p.Offset())
	rows, err := h.pool.Query(ctx, `
		SELECT r.external_id, r.category, r.status, r.priority, d.name, r.created_at, r.resolved_at
		FROM operational_requests r LEFT JOIN departments d ON d.id = r.department_id
		WHERE `+where+` ORDER BY r.created_at DESC
		LIMIT $`+itoa(len(args)+1)+` OFFSET $`+itoa(len(args)+2), listArgs...)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (reqRow, error) {
		var it reqRow
		err := row.Scan(&it.ExternalID, &it.Category, &it.Status, &it.Priority, &it.Department, &it.CreatedAt, &it.ResolvedAt)
		return it, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	meta := analytics.NewMeta(p, []string{"operations.request_volume"})
	meta.Page = &analytics.PageMeta{Page: p.Page, PageSize: p.PageSize, Total: total}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
}

// ResolutionTimes serves GET /api/v1/operations/resolution-times —
// avg/median/p90 hours by category and by department.
func (h *Handler) ResolutionTimes(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())

	type row struct {
		Group    string   `json:"group"`
		Resolved int      `json:"resolved"`
		AvgHours *float64 `json:"avg_hours"`
		MedHours *float64 `json:"median_hours"`
		P90Hours *float64 `json:"p90_hours"`
	}
	run := func(groupExpr string) ([]row, error) {
		rows, err := h.pool.Query(r.Context(), `
			SELECT COALESCE(`+groupExpr+`, '(unassigned)'),
				count(*),
				avg(EXTRACT(EPOCH FROM r.resolved_at - r.created_at)/3600),
				percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM r.resolved_at - r.created_at)/3600),
				percentile_cont(0.9) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM r.resolved_at - r.created_at)/3600)
			FROM operational_requests r
			LEFT JOIN departments d ON d.id = r.department_id
			WHERE r.organisation_id = $1 AND r.resolved_at >= $2 AND r.resolved_at < $3
			GROUP BY `+groupExpr+` ORDER BY 3 DESC NULLS LAST`,
			u.OrganisationID, p.Range.From, p.ToExclusive())
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, func(r2 pgx.CollectableRow) (row, error) {
			var it row
			err := r2.Scan(&it.Group, &it.Resolved, &it.AvgHours, &it.MedHours, &it.P90Hours)
			return it, err
		})
	}
	byCat, err1 := run("r.category")
	byDept, err2 := run("d.name")
	if err1 != nil || err2 != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "query failed")
		return
	}
	meta := analytics.NewMeta(p, []string{"operations.resolution_time"})
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data": map[string]any{"by_category": byCat, "by_department": byDept},
		"meta": meta,
	})
}

// Trends serves GET /api/v1/operations/trends — created/resolved per bucket
// plus cumulative backlog at each bucket end.
func (h *Handler) Trends(w http.ResponseWriter, r *http.Request) {
	p, ok := parseOr400(w, r)
	if !ok {
		return
	}
	u, _ := users.FromContext(r.Context())

	type bucket struct {
		Bucket   time.Time `json:"bucket"`
		Created  int       `json:"created"`
		Resolved int       `json:"resolved"`
		Backlog  int       `json:"backlog"`
	}
	rows, err := h.pool.Query(r.Context(), `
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
		u.OrganisationID, p.Range.From, p.ToExclusive(), p.Granularity.TruncExpr())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "trend query failed")
		return
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (bucket, error) {
		var t bucket
		err := row.Scan(&t.Bucket, &t.Created, &t.Resolved, &t.Backlog)
		return t, err
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "trend query failed")
		return
	}
	meta := analytics.NewMeta(p, []string{"operations.request_volume", "operations.backlog"})
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "meta": meta})
}

func itoa(n int) string { return strconv.Itoa(n) }

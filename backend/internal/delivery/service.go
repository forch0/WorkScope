// Package delivery implements delivery analytics (spec §6.2) over the
// projects/work_items/work_item_transitions tables populated by the Jira
// connector. Status buckets come from delivery_status_map — the org's
// configured workflow definition — with name-based defaults as fallback.
package delivery

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"workscope/internal/analytics"
)

type Service struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// classExpr classifies a work item's current status via the org's
// delivery_status_map, falling back to the same name defaults the
// normaliser seeds (mirror of deliveryStatusDefaults) then 'open'.
const classExpr = `COALESCE(
	(SELECT sm.classification FROM delivery_status_map sm
	  WHERE sm.organisation_id = p.organisation_id AND sm.status = lower(w.status)),
	CASE WHEN lower(w.status) IN ('done','closed','resolved','complete','deployed','released')
	     THEN 'done'
	     WHEN lower(w.status) IN ('in progress','in_progress','in review','review','doing','in development','code review')
	     THEN 'in_progress'
	     WHEN lower(w.status) IN ('blocked','on hold','impeded')
	     THEN 'blocked'
	     ELSE 'open' END)`

// Overview serves GET /api/v1/delivery/overview.
func (s *Service) Overview(ctx context.Context, org string, p analytics.Params) (map[string]any, analytics.Meta, error) {
	to := p.ToExclusive()
	var open, wip, blocked, doneInPeriod, total int
	var avgCycle, avgLead *float64
	err := s.pool.QueryRow(ctx, fmt.Sprintf(`
		SELECT
		  count(*) FILTER (WHERE %s <> 'done')                          AS open,
		  count(*) FILTER (WHERE %s = 'in_progress')                    AS wip,
		  count(*) FILTER (WHERE %s = 'blocked' OR w.blocked)           AS blocked,
		  count(*)                                                      AS total,
		  count(*) FILTER (WHERE w.completed_at >= $2 AND w.completed_at < $3) AS done_in_period
		FROM work_items w JOIN projects p ON p.id = w.project_id
		WHERE p.organisation_id = $1`,
		classExpr, classExpr, classExpr),
		org, p.Range.From, to).Scan(&open, &wip, &blocked, &total, &doneInPeriod)
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	// cycle = started→completed; lead = created→completed (items completed in period)
	err = s.pool.QueryRow(ctx, `
		SELECT
		  avg(EXTRACT(EPOCH FROM (w.completed_at - w.started_at))/86400.0)
		    FILTER (WHERE w.started_at IS NOT NULL),
		  avg(EXTRACT(EPOCH FROM (w.completed_at - w.created_at))/86400.0)
		FROM work_items w JOIN projects p ON p.id = w.project_id
		WHERE p.organisation_id = $1 AND w.completed_at >= $2 AND w.completed_at < $3`,
		org, p.Range.From, to).Scan(&avgCycle, &avgLead)
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	data := map[string]any{
		"open_work_items":     open,
		"work_in_progress":    wip,
		"blocked_items":       blocked,
		"total_items":         total,
		"completed_in_period": doneInPeriod,
		"avg_cycle_time_days": avgCycle,
		"avg_lead_time_days":  avgLead,
	}
	meta := analytics.NewMeta(p, []string{
		"delivery.open_work_items", "delivery.work_in_progress",
		"delivery.blocked_items", "delivery.cycle_time", "delivery.lead_time"})
	meta.Freshness = analytics.SourceFreshness(ctx, s.pool, org, "jira")
	return data, meta, nil
}

type WorkItemFilters struct {
	Status, Project, ItemType string
	BlockedOnly               bool
}

type WorkItemRow struct {
	ID          string     `json:"id"`
	Project     string     `json:"project"`
	ExternalID  string     `json:"external_id"`
	Title       string     `json:"title"`
	Status      string     `json:"status"`
	Bucket      string     `json:"bucket"` // open|in_progress|blocked|done
	Priority    *string    `json:"priority,omitempty"`
	ItemType    *string    `json:"item_type,omitempty"`
	Blocked     bool       `json:"blocked"`
	CreatedAt   *time.Time `json:"created_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// WorkItems serves GET /api/v1/delivery/work-items — paginated + filterable.
func (s *Service) WorkItems(ctx context.Context, org string, p analytics.Params, f WorkItemFilters) ([]WorkItemRow, analytics.Meta, error) {
	where := fmt.Sprintf(`p.organisation_id = $1
	  AND ($2::text = '' OR lower(w.status) = lower($2))
	  AND ($3::text = '' OR p.name = $3)
	  AND ($4::text = '' OR w.item_type = $4)
	  AND (NOT $5 OR w.blocked OR %s = 'blocked')`, classExpr)
	args := []any{org, f.Status, f.Project, f.ItemType, f.BlockedOnly}

	var total int64
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM work_items w JOIN projects p ON p.id = w.project_id
		WHERE `+where, args...).Scan(&total); err != nil {
		return nil, analytics.Meta{}, err
	}
	args = append(args, p.PageSize, p.Offset())
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT w.id, p.name, w.external_id, w.title, w.status, %s AS bucket,
		       w.priority, w.item_type, w.blocked, w.created_at, w.started_at, w.completed_at
		FROM work_items w JOIN projects p ON p.id = w.project_id
		WHERE %s
		ORDER BY w.updated_at DESC
		LIMIT $6 OFFSET $7`, classExpr, where), args...)
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (WorkItemRow, error) {
		var it WorkItemRow
		err := r.Scan(&it.ID, &it.Project, &it.ExternalID, &it.Title, &it.Status,
			&it.Bucket, &it.Priority, &it.ItemType, &it.Blocked,
			&it.CreatedAt, &it.StartedAt, &it.CompletedAt)
		return it, err
	})
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	meta := analytics.NewMeta(p, []string{"delivery.open_work_items"})
	meta.Page = &analytics.PageMeta{Page: p.Page, PageSize: p.PageSize, Total: total}
	meta.Freshness = analytics.SourceFreshness(ctx, s.pool, org, "jira")
	return items, meta, nil
}

type ProjectDuration struct {
	Project string   `json:"project"`
	Count   int      `json:"count"`
	AvgDays *float64 `json:"avg_days"`
	P50Days *float64 `json:"p50_days"`
	P95Days *float64 `json:"p95_days"`
}

// CycleTime serves GET /api/v1/delivery/cycle-time — started_at→completed_at
// per project for items completed in the period.
func (s *Service) CycleTime(ctx context.Context, org string, p analytics.Params) ([]ProjectDuration, analytics.Meta, error) {
	return s.durations(ctx, org, p, "w.started_at", "delivery.cycle_time")
}

// LeadTime serves GET /api/v1/delivery/lead-time — created_at→completed_at.
func (s *Service) LeadTime(ctx context.Context, org string, p analytics.Params) ([]ProjectDuration, analytics.Meta, error) {
	return s.durations(ctx, org, p, "w.created_at", "delivery.lead_time")
}

func (s *Service) durations(ctx context.Context, org string, p analytics.Params, startCol, metricKey string) ([]ProjectDuration, analytics.Meta, error) {
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT p.name, count(*),
		       avg(EXTRACT(EPOCH FROM (w.completed_at - %s))/86400.0),
		       percentile_cont(0.5) WITHIN GROUP
		         (ORDER BY EXTRACT(EPOCH FROM (w.completed_at - %s))/86400.0),
		       percentile_cont(0.95) WITHIN GROUP
		         (ORDER BY EXTRACT(EPOCH FROM (w.completed_at - %s))/86400.0)
		FROM work_items w JOIN projects p ON p.id = w.project_id
		WHERE p.organisation_id = $1
		  AND w.completed_at >= $2 AND w.completed_at < $3
		  AND %s IS NOT NULL
		GROUP BY p.name ORDER BY p.name`,
		startCol, startCol, startCol, startCol),
		org, p.Range.From, p.ToExclusive())
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ProjectDuration, error) {
		var d ProjectDuration
		err := r.Scan(&d.Project, &d.Count, &d.AvgDays, &d.P50Days, &d.P95Days)
		return d, err
	})
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	meta := analytics.NewMeta(p, []string{metricKey})
	meta.Freshness = analytics.SourceFreshness(ctx, s.pool, org, "jira")
	return out, meta, nil
}

type ProjectWIP struct {
	Project    string `json:"project"`
	WIP        int    `json:"wip"`
	Blocked    int    `json:"blocked"`
	OldestDays *int   `json:"oldest_days"`
}

// WorkInProgress serves GET /api/v1/delivery/work-in-progress — live WIP by
// project with blocked count and the age of the oldest in-flight item.
func (s *Service) WorkInProgress(ctx context.Context, org string, p analytics.Params) ([]ProjectWIP, analytics.Meta, error) {
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT p.name, count(*),
		       count(*) FILTER (WHERE %s = 'blocked' OR w.blocked),
		       max(EXTRACT(EPOCH FROM (now() - w.started_at))/86400.0)::int
		FROM work_items w JOIN projects p ON p.id = w.project_id
		WHERE p.organisation_id = $1 AND %s = 'in_progress'
		GROUP BY p.name ORDER BY p.name`, classExpr, classExpr), org)
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ProjectWIP, error) {
		var w ProjectWIP
		err := r.Scan(&w.Project, &w.WIP, &w.Blocked, &w.OldestDays)
		return w, err
	})
	if err != nil {
		return nil, analytics.Meta{}, err
	}
	meta := analytics.NewMeta(p, []string{"delivery.work_in_progress", "delivery.blocked_items"})
	meta.Freshness = analytics.SourceFreshness(ctx, s.pool, org, "jira")
	return out, meta, nil
}

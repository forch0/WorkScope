package tools

import (
	"context"

	"workscope/internal/analytics"
	"workscope/internal/operations"
)

// registerBuiltins wires the spec §7.4 tool set. Each implementation calls a
// Phase-3 service — the tool layer contains no SQL of its own.
func (r *Registry) registerBuiltins() {
	r.add(Tool{
		Name:   "get_issue_trends",
		Domain: "engineering",
		Description: "Opened/closed issue counts per time bucket plus the current " +
			"open-issue age distribution. Use for questions about issue volume, " +
			"resolution activity, or backlog growth.",
		Schema: rangeArgsSchema(nil),
		call:   r.getIssueTrends,
	})
	r.add(Tool{
		Name:   "get_pull_request_metrics",
		Domain: "engineering",
		Description: "Pull-request merge statistics per repository: merged counts, " +
			"unmerged closures, average and median days-to-merge. Use for questions " +
			"about PR throughput or review pipeline health.",
		Schema: rangeArgsSchema(nil),
		call:   r.getPullRequestMetrics,
	})
	r.add(Tool{
		Name:   "get_delivery_metrics",
		Domain: "delivery",
		Description: "Delivery-domain metrics over Jira work items: open/WIP/blocked " +
			"counts, completed-in-period, average cycle and lead time, and per-project " +
			"work-in-progress. Use for questions about delivery flow, cycle time, " +
			"blocked work, or project throughput.",
		Schema: rangeArgsSchema(nil),
		call:   r.getDeliveryMetrics,
	})
	r.add(Tool{
		Name:   "get_operational_request_metrics",
		Domain: "operations",
		Description: "Operational request volumes, resolution times (avg/median/p90), " +
			"reopened rate, and category breakdown. Use for questions about support " +
			"requests, bottlenecks, or service performance.",
		Schema: rangeArgsSchema(nil),
		call:   r.getOperationalRequestMetrics,
	})
	r.add(Tool{
		Name:   "compare_periods",
		Domain: "meta",
		Description: "Compares a metric between the current reporting period and " +
			"the equal-length period immediately before it. Use for 'how has X " +
			"changed' questions.",
		Schema: rangeArgsSchema(map[string]any{
			"metric": map[string]any{
				"type":        "string",
				"enum":        []any{"issue_volume", "issue_resolution", "pr_volume", "pr_merge_duration", "request_volume", "request_resolution"},
				"description": "Which metric to compare across periods",
			},
		}),
		call: r.comparePeriods,
	})
	r.add(Tool{
		Name:   "get_department_summary",
		Domain: "operations",
		Description: "Request volume and resolution-time stats grouped by " +
			"department. Use for cross-department comparisons.",
		Schema: rangeArgsSchema(nil),
		call:   r.getDepartmentSummary,
	})
	r.add(Tool{
		Name:   "get_metric_definition",
		Domain: "meta",
		Description: "Returns the versioned definition, unit, and filters of a " +
			"metric key from the analytics catalogue. Use to explain what a metric means.",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"metric_key": map[string]any{"type": "string", "description": "e.g. operations.resolution_time; omit to list all"},
			},
			"additionalProperties": false,
		},
		call: r.getMetricDefinition,
	})
}

func (r *Registry) getIssueTrends(ctx context.Context, tc Context, args map[string]any) (Result, error) {
	p, err := paramsFromArgs(args)
	if err != nil {
		return Result{}, err
	}
	buckets, meta, err := r.eng.IssueTrend(ctx, tc.OrganisationID, p)
	if err != nil {
		return Result{}, err
	}
	opened, closed := 0, 0
	for _, b := range buckets {
		opened += b.Opened
		closed += b.Closed
	}
	ages := r.eng.AgeBuckets(ctx, tc.OrganisationID)
	return Result{
		Data: map[string]any{"buckets": buckets, "open_issue_age": ages},
		Figures: []Figure{
			{Label: "issues_opened", Value: opened, Unit: "issues"},
			{Label: "issues_closed", Value: closed, Unit: "issues"},
			{Label: "open_over_30d", Value: ages["30d+"], Unit: "issues"},
		},
		MetricKeys:      meta.Metrics,
		ReportingPeriod: meta.Range,
		DashboardLink:   "/engineering",
	}, nil
}

func (r *Registry) getPullRequestMetrics(ctx context.Context, tc Context, args map[string]any) (Result, error) {
	p, err := paramsFromArgs(args)
	if err != nil {
		return Result{}, err
	}
	stats, meta, err := r.eng.ReviewMetrics(ctx, tc.OrganisationID, p)
	if err != nil {
		return Result{}, err
	}
	merged := 0
	for _, s := range stats {
		merged += s.PRsMerged
	}
	return Result{
		Data: stats,
		Figures: []Figure{
			{Label: "prs_merged", Value: merged, Unit: "pull requests"},
			{Label: "repositories", Value: len(stats), Unit: "repositories"},
		},
		MetricKeys:      meta.Metrics,
		ReportingPeriod: meta.Range,
		DashboardLink:   "/engineering/pull-requests",
	}, nil
}

func (r *Registry) getDeliveryMetrics(ctx context.Context, tc Context, args map[string]any) (Result, error) {
	if r.pool == nil {
		return Result{}, ErrUnavailable // service not wired (unit contexts)
	}
	p, err := paramsFromArgs(args)
	if err != nil {
		return Result{}, err
	}
	overview, meta, err := r.del.Overview(ctx, tc.OrganisationID, p)
	if err != nil {
		return Result{}, err
	}
	wip, _, err := r.del.WorkInProgress(ctx, tc.OrganisationID, p)
	if err != nil {
		return Result{}, err
	}
	figures := []Figure{
		{Label: "open_work_items", Value: overview["open_work_items"], Unit: "items"},
		{Label: "work_in_progress", Value: overview["work_in_progress"], Unit: "items"},
		{Label: "blocked_items", Value: overview["blocked_items"], Unit: "items"},
		{Label: "completed_in_period", Value: overview["completed_in_period"], Unit: "items"},
	}
	if v, ok := overview["avg_cycle_time_days"].(*float64); ok && v != nil {
		figures = append(figures, Figure{Label: "avg_cycle_time", Value: round2(*v), Unit: "days"})
	}
	if v, ok := overview["avg_lead_time_days"].(*float64); ok && v != nil {
		figures = append(figures, Figure{Label: "avg_lead_time", Value: round2(*v), Unit: "days"})
	}
	return Result{
		Data:            map[string]any{"overview": overview, "wip_by_project": wip},
		Figures:         figures,
		MetricKeys:      meta.Metrics,
		ReportingPeriod: meta.Range,
		DashboardLink:   "/delivery",
	}, nil
}

func (r *Registry) getOperationalRequestMetrics(ctx context.Context, tc Context, args map[string]any) (Result, error) {
	p, err := paramsFromArgs(args)
	if err != nil {
		return Result{}, err
	}
	overview, meta, err := r.ops.Overview(ctx, tc.OrganisationID, p)
	if err != nil {
		return Result{}, err
	}
	res, _, err := r.ops.ResolutionTimes(ctx, tc.OrganisationID, p)
	if err != nil {
		return Result{}, err
	}
	data := map[string]any{"overview": overview, "resolution_times": res}
	figures := []Figure{}
	if t, ok := overview["totals"].(operations.Totals); ok {
		figures = append(figures,
			Figure{Label: "requests_created", Value: t.CreatedInRange, Unit: "requests"},
			Figure{Label: "requests_resolved", Value: t.ResolvedInRange, Unit: "requests"},
			Figure{Label: "open_now", Value: t.OpenNow, Unit: "requests"})
		if t.AvgResolutionHours != nil {
			figures = append(figures, Figure{Label: "avg_resolution", Value: round2(*t.AvgResolutionHours), Unit: "hours"})
		}
	}
	return Result{
		Data:            data,
		Figures:         figures,
		MetricKeys:      meta.Metrics,
		ReportingPeriod: meta.Range,
		DashboardLink:   "/operations",
	}, nil
}

// comparePeriods runs the chosen metric's service query for the current and
// previous equal-length windows — same SQL path as ?compare=true (§6).
func (r *Registry) comparePeriods(ctx context.Context, tc Context, args map[string]any) (Result, error) {
	p, err := paramsFromArgs(args)
	if err != nil {
		return Result{}, err
	}
	metric, _ := args["metric"].(string)
	if metric == "" {
		return Result{}, ErrBadArgs
	}
	p.Compare = true

	prev := p
	prev.Range = p.PreviousRange()

	// Eng metrics need the engineering domain; ops metrics need operations.
	engMetric := map[string]bool{"issue_volume": true, "issue_resolution": true, "pr_volume": true, "pr_merge_duration": true}[metric]
	if engMetric && !PermittedDomains(tc.Roles)["engineering"] {
		return Result{}, ErrDomainDenied
	}
	if !engMetric && !PermittedDomains(tc.Roles)["operations"] {
		return Result{}, ErrDomainDenied
	}

	cur, err := r.metricStats(ctx, tc, metric, p)
	if err != nil {
		return Result{}, err
	}
	before, err := r.metricStats(ctx, tc, metric, prev)
	if err != nil {
		return Result{}, err
	}
	figures := []Figure{
		{Label: metric + "_current", Value: cur},
		{Label: metric + "_previous", Value: before},
	}
	if c, ok := cur.(float64); ok {
		if b, ok := before.(float64); ok && b != 0 {
			figures = append(figures, Figure{Label: metric + "_delta_pct", Value: round2(100 * (c - b) / b), Unit: "%"})
		}
	}
	return Result{
		Data:            map[string]any{"metric": metric, "current": cur, "previous": before},
		Figures:         figures,
		MetricKeys:      []string{metric},
		ReportingPeriod: p.Range,
		DashboardLink:   "/overview",
	}, nil
}

// metricStats returns a single headline number per metric key, using the same
// service methods the HTTP endpoints use.
func (r *Registry) metricStats(ctx context.Context, tc Context, metric string, p analytics.Params) (any, error) {
	switch metric {
	case "issue_volume":
		st, err := r.eng.PeriodStats(ctx, tc.OrganisationID, p.Range.From, p.ToExclusive())
		return st.IssuesOpened, err
	case "issue_resolution":
		st, err := r.eng.PeriodStats(ctx, tc.OrganisationID, p.Range.From, p.ToExclusive())
		return fptr(st.AvgResolutionDays), err
	case "pr_volume":
		st, err := r.eng.PeriodStats(ctx, tc.OrganisationID, p.Range.From, p.ToExclusive())
		return st.PRsMerged, err
	case "pr_merge_duration":
		st, err := r.eng.PeriodStats(ctx, tc.OrganisationID, p.Range.From, p.ToExclusive())
		return fptr(st.AvgMergeDays), err
	case "request_volume":
		data, _, err := r.ops.Overview(ctx, tc.OrganisationID, p)
		if err != nil {
			return nil, err
		}
		return data["totals"].(operations.Totals).CreatedInRange, nil
	case "request_resolution":
		data, _, err := r.ops.Overview(ctx, tc.OrganisationID, p)
		if err != nil {
			return nil, err
		}
		return fptr(data["totals"].(operations.Totals).AvgResolutionHours), err
	}
	return nil, ErrBadArgs
}

func (r *Registry) getDepartmentSummary(ctx context.Context, tc Context, args map[string]any) (Result, error) {
	p, err := paramsFromArgs(args)
	if err != nil {
		return Result{}, err
	}
	counts := r.ops.DeptCounts(ctx, tc.OrganisationID, p)
	res, meta, err := r.ops.ResolutionTimes(ctx, tc.OrganisationID, p)
	if err != nil {
		return Result{}, err
	}
	figures := []Figure{{Label: "departments", Value: len(counts), Unit: "departments"}}
	return Result{
		Data:            map[string]any{"request_volume": counts, "resolution_times": res["by_department"]},
		Figures:         figures,
		MetricKeys:      []string{"operations.requests_by_department", "operations.resolution_time"},
		ReportingPeriod: meta.Range,
		DashboardLink:   "/operations",
	}, nil
}

func (r *Registry) getMetricDefinition(ctx context.Context, _ Context, args map[string]any) (Result, error) {
	key, _ := args["metric_key"].(string)
	defs, err := analytics.ListDefinitions(ctx, r.pool, "")
	if err != nil {
		return Result{}, err
	}
	if key != "" {
		filtered := defs[:0]
		for _, d := range defs {
			if d.Key == key {
				filtered = append(filtered, d)
			}
		}
		defs = filtered
	}
	return Result{
		Data:            defs,
		Figures:         []Figure{{Label: "definitions", Value: len(defs)}},
		MetricKeys:      []string{key},
		ReportingPeriod: analytics.Range{},
	}, nil
}

func fptr(f *float64) any {
	if f == nil {
		return nil
	}
	return round2(*f)
}

func round2(f float64) float64 {
	if f >= 0 {
		return float64(int(f*100+0.5)) / 100
	}
	return float64(int(f*100-0.5)) / 100
}

# Phase 3 — Data Model & Analytics

**Spec milestone:** M3 | **Spec sections:** §5.2, §6, §10.5, §11.9–11.10, §12.7

## Goal

Ingested records are projected into the canonical WorkScope model, identities are
mapped across sources, and authorised users get repeatable, verifiable analytical
results through versioned metrics APIs.

## Workstreams

### 3.1 Canonical projection (parallel)

- [ ] `external_records` → canonical entities pipeline (worker-side or API-side —
      pick owner, record decision):
  - `repositories`, `issues`, `pull_requests` (GitHub).
  - `departments`, `teams`, `members` (CSV workforce profile).
  - `operational_requests` (CSV ops profile, §11.10).
- [ ] Migrations for `projects`/`work_items` now (delivery schema exists before
      Jira lands) but **delivery analytics stay stubbed until Phase 7** — Jira
      is P1 per spec §5.1.
- [ ] Data-quality issues table + admin visibility endpoint
      (`GET /api/v1/admin/data-quality` or per-source view — record route choice).
- [ ] Lineage fields: every canonical row carries `data_source_id`,
      `external_id`, `sync_run_id` so analytics can cite provenance (§5.2
      Data lineage).

### 3.2 Entity resolution (§5.2)

- [ ] `member_identities` table: member ↔ (provider, external identifier) with
      `confidence` + `status` (`verified | suggested | rejected`).
- [ ] Deterministic match on verified identifiers (email, employee ID) —
      auto-link only when verified.
- [ ] Suggestion engine for fuzzy candidates → review queue API for admins;
      **no automatic merges of uncertain matches** (spec requirement).
- [ ] Unmapped-identity report joins the data-quality surface.

### 3.3 Metric definitions (§6)

- [ ] `metric_definitions` table: key, domain, name, unit, definition text,
      filters, version. Seeded at migration time; `GET
      /api/v1/analytics/metrics` exposes it — dashboards and the AI tools both
      cite definitions.
- [ ] Parameterised SQL builders per domain, all org-scoped, all accepting
      `from`, `to`, `granularity (day|week|month)`, and domain filters.

### 3.4 Engineering analytics API (`internal/engineering`, §6.1)

- [ ] Routes per §10.5:
  ```
  GET /api/v1/engineering/overview
  GET /api/v1/engineering/issues
  GET /api/v1/engineering/issue-trends
  GET /api/v1/engineering/pull-requests
  GET /api/v1/engineering/review-metrics
  ```
- [ ] Metrics: open issue volume, resolution time (avg/median), PR volume,
      review duration, merge duration, repo activity, outstanding work, age
      distribution buckets (0–1d, 1–7d, 7–30d, 30d+).
- [ ] Period comparison (`compare_periods` semantics: current vs previous
      equal-length window).
- [ ] **Privacy guardrail (§12.7):** no per-person productivity metrics in
      responses; aggregates at repo/org level only. Enforce structurally —
      individual-count queries don't exist, rather than relying on discipline.

### 3.5 Operations analytics API (`internal/operations`, §6.3)

- [ ] Routes per §10.5:
  ```
  GET /api/v1/operations/overview
  GET /api/v1/operations/requests
  GET /api/v1/operations/resolution-times
  GET /api/v1/operations/trends
  ```
- [ ] Metrics: totals, by category, by department, open count, avg/median
      resolution, backlog, resolution trend, reopened rate.

### 3.6 Analytics plumbing (`internal/analytics`)

- [ ] Shared query layer: date-range parsing, granularity bucketing
      (`date_trunc`), comparison windows, pagination for tabular endpoints.
- [ ] Indexes for analytical access paths (§11.13): repo+state+created,
      requests+status+created, etc. Verify with `EXPLAIN` on seeded 250-person
      demo data.
- [ ] Optional rollup tables if p95 targets (§13) aren't met on raw tables —
      decide after benchmarking, don't pre-build.

## Deliverables checklist

- [ ] Canonical rows populated from both connectors with full lineage.
- [ ] Identity map resolves a person across GitHub handle + CSV ID (verified path)
      and queues an ambiguous case for review.
- [ ] Engineering + operations analytics endpoints return consistent,
      definition-tagged results.
- [ ] Same query twice → identical results; results independently verifiable
      against `external_records`.
- [ ] Data-quality endpoint lists missing fields, bad timestamps, unmapped IDs.
- [ ] OpenAPI updated for all new routes.

## Testing

- Unit: each metric calculator against fixture datasets with hand-computed
  expected values (this is the correctness backbone for Phase 5's AI evidence).
- Integration: golden datasets → API responses match expected aggregates;
  filter/pagination correctness; org isolation on every analytical route.
- Performance smoke: seeded demo scale, analytics p95 observed and recorded
  (feeds Phase 5 benchmark suite).

## Frontend contract (what the frontend gains after Phase 3)

- Engineering + operations dashboard datasets with metric definitions, reporting
  period, and freshness (`last_synced_at`) per spec §8.2.
- Filterable/paginated tables and drill-down parameters.
- Data-quality + identity-review surfaces for admins.

## Acceptance criteria (spec §17 M3)

> Imported records can produce repeatable, verifiable analytical results.

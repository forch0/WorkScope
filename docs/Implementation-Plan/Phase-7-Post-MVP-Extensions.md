# Phase 7 — Post-MVP Extensions

**Spec sections:** §5.1 (P1/P2 sources), §6.2 | **Status:** Backlog — starts only after Phase 6 gate passes.

## Goal

Extend the connector catalogue and activate the delivery-analytics domain that
Phases 1–5 deliberately stubbed.

## Workstreams

### 6.1 Jira connector (P1) → enables Delivery Analytics

- [ ] `backend/services/ingestion/internal/connectors/jira/`: OAuth2/PAT auth, JQL-based
      retrieval, projects + work items + **status-transition history**
      (needed for cycle/lead time), incremental sync via `updated`.
- [ ] Populate Phase-3 `projects`/`work_items` tables; transition history into a
      `work_item_transitions` table.
- [ ] Workflow configuration per org: which statuses count as "in progress",
      "blocked", "done" — spec §6.2 requires configurable metric definitions.
- [ ] Delivery API routes (§10.5, stubbed since Phase 1):
  ```
  GET /api/v1/delivery/overview
  GET /api/v1/delivery/work-items
  GET /api/v1/delivery/cycle-time
  GET /api/v1/delivery/lead-time
  GET /api/v1/delivery/work-in-progress
  ```
- [ ] Metrics: open/completed items, age, cycle time, lead time, WIP, blocked
      items, transitions, completion trends (§6.2).
- [ ] `get_delivery_metrics()` AI tool moves from "domain unavailable" to live.

### 6.2 Google Calendar connector (P2)

- [ ] Aggregated scheduling only — spec §5.1; no per-person meeting surveillance
      (§12.7 spirit). Aggregate team/department meeting-load metrics.
- [ ] OAuth2 flow + token storage under existing credential controls.

### 6.3 GitLab connector (P2)

- [ ] Mirrors GitHub connector shape: projects, issues, merge requests;
      reuses pipeline/dedup/normalisation machinery — this is the payoff test
      for the connector interface (adding a provider should touch only
      `connectors/gitlab/` + registration).
- [ ] Delivery nav/pages in `frontend/` move from "requires Jira" placeholder
      to live data.

### 6.4 Optional extensions (spec §16.2-adjacent, evaluate individually)

- [ ] Kubernetes manifests (only when a real deployment target exists — spec
      marks K8s optional, not an MVP dependency).
- [ ] SSO/OIDC for platform login (§12.1 "optional SSO extension").
- [ ] Python analytical service — **only** if a workload demonstrably needs it
      (§9.1: "Python only where it provides a clear advantage").
- [ ] Scheduled sync enhancement (distributed locking if >1 worker replicas),
      Redis cache — justify per §9.3 before adding.

## Standing rules for every extension

- New provider = `Connector` implementation + registry entry; core untouched.
- New metric = `metric_definitions` migration + versioned calculator + tests
  with hand-computed fixtures.
- New AI surface = registered tool only; never SQL escape hatches.
- Update OpenAPI, METRICS.md, DECISIONS.md per Definition of Done (§20).

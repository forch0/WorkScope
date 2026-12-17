# Changelog

All notable changes to WorkScope. Format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/);
phases map to spec milestones (docs/Implementation-Plan/).

## [Unreleased]

### Added — Phase 7: delivery domain + connectors

- **Jira connector** — JQL search with changelog expansion; projects, work
  items, and full status-transition history land in canonical tables.
  Incremental sync via `updated` cursor; PAT/OAuth auth.
- **GitLab connector** — projects, issues, MRs mirroring the GitHub shape
  (the connector-interface payoff test, D-024).
- **Delivery analytics** (`/api/v1/delivery/*`): overview, work-items list
  (filters + pagination), cycle time, lead time, work-in-progress — all
  per-project, classified through per-org `delivery_status_map` (D-023).
- **Delivery page** replaces the placeholder: metric cards, cycle/lead-time
  tables, WIP-by-project, filterable item list with CSV export.
- `get_delivery_metrics` AI tool is live (was a graceful `unavailable` stub).
- Migration `000008`: `work_item_transitions`, `delivery_status_map`,
  `work_items.item_type`/`blocked`/`sync_run_id`.

### Added — Phase 6: production readiness

- **Prometheus** `/metrics` on API + worker (`WORKER_METRICS_ADDR=:8090`):
  request rate/latency by route template, DB pool utilisation, ingestion
  records/retries/rate-limits/jobs-in-flight, AI query + tool metrics (§15).
- **OTel traces** in both services — OTLP/HTTP export behind
  `OTEL_EXPORTER_OTLP_ENDPOINT`; no-op when unset (D-022).
- **Monitoring stack** in compose: Prometheus + Grafana (provisioned
  datasource + WorkScope Overview dashboard) — `deployments/monitoring/`.
- **Security pack** (`security_test.go`, §14.4): unauth + cross-org + priv-
  escalation probes, credential-leak scan incl. `credentials_enc`, SQLi,
  malformed input, AI misuse, credential rotation via PATCH.
- **Perf pack** (`perf_test.go`, `//go:build perf`): p95 latency vs §13
  targets (API reads <500ms, analytics <3s, dashboard <2s).
- **Shared test harness** extracted (`harness_test.go`) for both tags.
- **CI**: govulncheck + Trivy image scan, coverage floor (60% core pkgs,
  D-025), perf job, `VERSION` build-arg stamping via `-ldflags`.
- **`api rekey`** — credential-encryption-key rotation (RUNBOOK).
- **`scripts/e2e.py`** — §14.3 end-to-end sequence against a live stack.
- **`scripts/gen_demo_dataset.py`** — §19 authored dataset: 250 members,
  8 depts, 20 teams, ~1,150 ops requests, GitHub fixture SQL with real
  stories (growing Tier-1 backlog, slow-review legacy-billing repo).
- **Docs**: ARCHITECTURE, DATA_MODEL, RUNBOOK, METRICS, API, DEMO,
  CASE_STUDY; DECISIONS D-022…D-025.
- `docker-compose.prod.yml` — prod profile (no published DB, enforced env,
  JSON logs, restart policies).

## [0.5.0] — Phase 5 (2026-06-15, `8f2c10a`)

### Added

- **AI analyst**: deny-by-default tool registry (7 tools, JSON-schema args,
  role→domain permissions D-021), `ai.Provider` interface + deterministic
  `Scripted` provider (D-020), orchestrator (resolve→plan→invoke→answer).
- **Conversations**: `POST /intelligence/query`, `GET /conversations`,
  `GET /conversations/{id}`; retention enforced on write
  (`INTELLIGENCE_RETENTION_DAYS=90`).
- **Intelligence page**: chat UI with figures/evidence/refusals/dashboard
  links, persistent threads.
- **Eval harness** (`//go:build evaluation`): 17 golden cases + numerical
  accuracy vs services; self-provisioning fixture; `make eval-ai`; CI job.
- Refactor: analytics SQL moved from HTTP handlers to
  `internal/{analytics,engineering,operations}` — AI tools and endpoints
  share one query implementation.
- Migration `000007`: `ai_conversations`, `ai_messages`.
- Audit trail logs tool invocations + refusal flag, never prompt text.

## [0.4.0] — Phase 4 (2026-06-15, `61a50d3` + `d64060c`)

### Added

- **React SPA** (Vite, React 19, TS strict): HeroUI v3 + Tailwind v4,
  TanStack Query/Table, Recharts, RHF+Zod; route-level code splitting.
- Pages: Overview, Engineering (overview/issues/PRs), Operations
  (overview/requests/resolution), Integrations (list/detail/CSV upload/
  GitHub connect), Admin (users, data-quality, identities, audit-logs,
  organisation), Intelligence, Delivery.
- `GET /admin/audit-logs` (+`actor`/`action` filters) and
  `GET /admin/organisation` endpoints.
- Client-side CSV export; repo filter; role-filtered nav.
- Vitest + RTL test suite (11 tests); dockerized nginx on :3100 proxying
  `/api`.

## [0.3.0] — Phase 3 (2026-06-14, `32cab7b`)

### Added

- Canonical projection inside the sync run (D-013); every row carries
  `sync_run_id` lineage.
- Identity resolution: `member_identities` verified/suggested/unmapped
  states, review queue, unmapped → `data_quality_issues` (§5.2).
- Analytics APIs: `/overview`, engineering (issues/PRs/trends/review
  metrics), operations (requests/resolution/trends), `/analytics/metrics`
  catalogue — `{data, meta}` envelope with freshness + definitions.
- Admin endpoints: data-quality resolve, identity approve/reject
  (auto-resolves linked DQ findings), user role management.
- Integration test suite (compose Postgres) covering sync lifecycle +
  analytics surface.

## [0.2.0] — Phase 2 (2026-06-14, `40a817d`)

### Added

- Connector contract (`Fetch(cursor)` → staged records) + **GitHub** and
  **CSV** connectors.
- Ingestion worker: `sync_jobs` queue (SKIP LOCKED), scheduler with retries
  + rate-limit backoff (D-015).
- Integrations API: source CRUD, AES-256-GCM credential storage (D-016),
  health checks, sync trigger, CSV upload.
- Migration `000004`: `data_sources`, `external_records`, `sync_runs`,
  `sync_jobs`; `000005`: member identities.

## [0.1.0] — Phase 1 (2026-06-13, `f984ada` et al.)

### Added

- Repo scaffolding (D-001 monorepo), embedded migrations (D-004), pgx pool.
- Auth: bcrypt, opaque DB-checked session tokens (D-009), RBAC roles,
  middleware chain, audit events.
- Organisation structure: departments/teams/members.
- Compose dev stack + `scripts/dev.ps1` + Makefile.

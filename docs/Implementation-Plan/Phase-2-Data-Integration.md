# Phase 2 — Data Integration

**Spec milestone:** M2 | **Spec sections:** §5.1, §9.2, §10.2–10.4, §11.6–11.8, §11.11, §12.4

## Goal

The independently deployable ingestion worker runs connector-driven syncs. A
connected CSV or GitHub source can synchronise repeatedly — full and incremental —
without creating duplicate records, with failures retried and history recorded.

## Workstreams

### 2.1 Connector contract (blocks 2.3–2.4)

`backend/services/ingestion/internal/connectors/`:

- [ ] `Connector` interface per spec §10.3:
  ```go
  type Connector interface {
      Validate(ctx context.Context) error
      Fetch(ctx context.Context, cursor string) (FetchResult, error)
      HealthCheck(ctx context.Context) error
  }
  ```
- [ ] `FetchResult`: records, `NextCursor`, `HasMore`, rate-limit metadata.
- [ ] `Record` envelope: `EntityType`, `ExternalID`, raw payload, observed-at.
- [ ] Connector registry — provider name → factory(config, credentials).
      Core app depends only on the interface (spec §5.1 requirement).

### 2.2 Sync lifecycle & pipeline

`backend/services/ingestion/internal/`:

- [ ] `sync_runs` state machine exactly per spec §10.4:
      `SCHEDULED → RUNNING → FETCHING → VALIDATING → NORMALISING → PERSISTING → COMPLETED`
      + failure states `FAILED / RETRYING / CANCELLED / PARTIALLY_COMPLETED`.
- [ ] `pipeline` — stage interfaces, per-run context, record streaming.
- [ ] `validation` — required fields, timestamp sanity, recognised statuses;
      rejected records counted + surfaced (§5.2 data quality).
- [ ] `normalisation` — provider payloads → canonical ingestion records.
- [ ] `deduplication` — `external_records` table (spec §11.7) with
      `(organisation_id, data_source_id, external_id)` uniqueness +
      `content_hash` change detection; upsert semantics = idempotent ingestion.
- [ ] `retry` — exponential backoff with jitter, per-call + per-run budgets,
      honours `Retry-After` / GitHub rate-limit headers.
- [ ] `scheduler` — interval-based scheduling per source + `POST
      /integrations/{id}/sync` manual trigger via job queue (start with a DB
      `sync_jobs` claim table — no extra infra; Redis only if justified, §9.3).
- [ ] `monitoring` — counters/logs per run feeding `sync_runs` row
      (`records_processed`, `records_failed`, `cursor_before/after`, `error_summary`).

### 2.3 CSV connector (P0)

- [ ] File upload path: `POST /api/v1/integrations/{id}/upload` (multipart) or
      mounted-file mode for demo — record decision. Store uploads outside repo
      (volume or object-store dir).
- [ ] Schema profiles: workforce/departments/teams/members AND synthetic
      operational requests (needed for §6.3 MVP).
- [ ] Streaming parse (encoding/csv; excelize only if .xlsx required),
      row-level validation errors reported with line numbers.
- [ ] Maps into `external_records` + staging rows for Phase 3 normalisation.

### 2.4 GitHub connector (P0)

- [ ] Auth: PAT for MVP; GitHub App auth as a documented extension.
- [ ] Fetches (REST v3 or GraphQL — record decision): repositories, issues,
      pull requests (+ reviews if REST cost acceptable).
- [ ] Pagination (Link headers / cursors), incremental sync via `since` /
      updated-desc + cursor in `data_sources` row.
- [ ] Rate-limit handling: respect `X-RateLimit-*`, back off on 403/429,
      secondary-rate-limit detection.
- [ ] Credentials: encrypted at rest (AES-GCM with env key for MVP; secret
      manager noted for production, §12.4), never logged, deleted on disconnect.

### 2.5 Integrations API (`backend/services/api/internal/integrations`)

- [ ] Endpoints per spec §10.5:
  ```
  GET/POST        /api/v1/integrations
  GET/PATCH/DELETE /api/v1/integrations/{id}
  POST /api/v1/integrations/{id}/sync
  GET  /api/v1/integrations/{id}/sync-runs
  GET  /api/v1/integrations/{id}/health
  ```
- [ ] `data_sources` table (§11.6) + separate credential storage path;
      `status`, `last_synced_at` maintained by worker.
- [ ] Multiple instances per provider supported (spec §5.1).
- [ ] Admin/operator role required to create/configure; sync history readable by
      permitted roles.
- [ ] Audit-log writes on create/update/delete/sync-trigger (§11.12).

### 2.6 Engineering record staging

- [ ] Migrations: `repositories`, `issues`, `pull_requests`, `external_records`,
      `sync_runs`, `sync_jobs` (§11.7–11.8, §11.11).
- [ ] Worker persists raw → `external_records`; canonical projection can start
      here or land in Phase 3 — decide at implementation and record it.

## Deliverables checklist

- [ ] `backend/services/ingestion` builds and runs as its own binary/container.
- [ ] CSV import creates org/member/ops-request records idempotently.
- [ ] GitHub source syncs repos/issues/PRs; re-run updates in place, zero dupes.
- [ ] Incremental cursor persisted and honoured (`last_synced_at`, cursor fields).
- [ ] A forced API failure produces `RETRYING` → backoff → `COMPLETED` or
      `FAILED` with `error_summary`.
- [ ] Sync history + health visible via API; audit rows written for admin actions.

## Testing

- Unit: normalisers, dedup/hash logic, backoff schedule, CSV parser, cursor math.
- Integration: recorded GitHub HTTP fixtures (no live calls in CI) covering
  pagination + rate-limit paths; full sync lifecycle; re-run idempotency;
  partial failure → `PARTIALLY_COMPLETED`.
- E2E slice: create source → trigger sync → rows persisted → history correct.

## Frontend contract (what the frontend gains after Phase 2)

- Integrations CRUD list/detail, connect/disconnect flows.
- Manual sync trigger + `sync-runs` history + `health` per source.
- CSV upload endpoint.

## Acceptance criteria (spec §17 M2)

> A connected source can synchronise records repeatedly without creating
> duplicates.

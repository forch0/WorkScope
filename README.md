# WorkScope

**Organisational Operations Intelligence Platform** — connects fragmented
business systems (GitHub, HR/CSV records, later Jira), normalises their data
into a consistent organisational model, and serves verifiable analytics on top.
An evidence-backed AI analyst and a React dashboard follow in later phases.

Data flows one way — **connectors → staging → canonical model → analytics** —
with every row carrying lineage (`data_source_id`, `external_id`,
`sync_run_id`) so any metric can be traced back to the record that produced it.

## Repository layout

```text
├── backend/                    Go module (go 1.26)
│   ├── services/
│   │   ├── api/                REST API — auth, integrations, analytics, admin
│   │   └── ingestion/          sync worker — scheduler, pipeline, retry
│   ├── internal/               shared by both services
│   │   ├── connectors/         provider contract + csvsync & github impls
│   │   ├── credentials/        AES-256-GCM for connector secrets
│   │   ├── datasources/        sources, sync_runs/jobs, external_records
│   │   └── db/                 pool + embedded migrations
│   └── ai/                     AI tool layer (Phase 5)
├── frontend/                   React + TypeScript (Phase 4)
├── docs/                       spec, implementation plan, OpenAPI, decisions
├── deployments/                Dockerfiles
├── scripts/                    dev.ps1 (Windows dev without make)
└── docker-compose.yml          postgres + api + ingestion
```

## Quickstart

Requires Docker. Local Go is **not** needed — builds and tests run in
`golang:1.26-alpine` containers (module + build caches are persisted in the
`workscope-gomodcache` / `workscope-gobuildcache` volumes).

```bash
docker compose up --build        # postgres + api + ingestion
curl http://localhost:8080/readyz  # {"status":"ready"}
```

The API auto-applies migrations at boot (currently 6). Seed the demo org
(idempotent — safe to re-run):

```bash
docker compose exec api /bin/api seed
```

Demo credentials (dev only — override via env):
organisation `acme`, `admin@acme.test` / `viewer@acme.test`, password
`workscope-dev`.

```bash
# log in (returns {"token": "..."} — send it as a Bearer token)
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"organisation":"acme","email":"admin@acme.test","password":"workscope-dev"}' \
  | python -c 'import json,sys; print(json.load(sys.stdin)["token"])')

curl http://localhost:8080/api/v1/auth/me -H "Authorization: Bearer $TOKEN"
```

Windows without make: `./scripts/dev.ps1 <dev|down|psql|seed|test|itest|build>`.

## Ingest data in ~30 seconds (CSV)

```bash
# 1. upload a CSV -> returns {"path": "/data/uploads/<id>.csv"}
PATH=$(curl -s -X POST http://localhost:8080/api/v1/integrations/uploads \
  -H "Authorization: Bearer $TOKEN" -F file=@requests.csv \
  | python -c 'import json,sys; print(json.load(sys.stdin)["data"]["path"])')

# 2. create a source (sync auto-queues; profiles: workforce_members |
#    operational_requests)
curl -X POST http://localhost:8080/api/v1/integrations \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d "{\"provider\":\"csv\",\"name\":\"ops\",\"configuration\":{\"path\":\"$PATH\",\"profile\":\"operational_requests\"}}"

# 3. the worker picks it up -> check run history
curl "http://localhost:8080/api/v1/integrations/<source-id>/sync-runs" \
  -H "Authorization: Bearer $TOKEN"

# 4. analytics
curl "http://localhost:8080/api/v1/operations/overview?from=2025-11-01&to=2025-11-30" \
  -H "Authorization: Bearer $TOKEN"
```

GitHub sources work the same way — `{"provider":"github", "configuration":
{"owner":"acme","repos":["api","web"]}, "credentials":{"token":"ghp_..."}}`
(`GITHUB_BASE_URL` can point the connector at a fixture/proxy). Credentials
are AES-256-GCM encrypted at rest and never returned by the API.

## API surface

| Area | Routes |
|---|---|
| Auth | `POST /auth/login`, `POST /auth/logout`, `GET /auth/me` |
| Integrations | CRUD `+/integrations{,/{id}}`, uploads, `/{id}/sync`, `/{id}/sync-runs`, `/{id}/health` |
| Engineering | `/engineering/{overview,issues,issue-trends,pull-requests,review-metrics}` |
| Operations | `/operations/{overview,requests,resolution-times,trends}` |
| Delivery | `/delivery/{overview,work-items,cycle-time,lead-time,work-in-progress}` — Jira-backed §6.2 metrics |
| Analytics | `GET /analytics/metrics` — versioned metric definitions catalogue |
| Admin | `/admin/users`, `/admin/data-quality{,/{id}/resolve}`, `/admin/identity-candidates{,/{id}}`, `/admin/audit-logs`, `/admin/organisation` |
| Intelligence | `POST /intelligence/query`, `GET /intelligence/conversations{,/{id}}` — AI analyst (§7): evidence-backed answers via a deny-by-default tool registry |

Conventions: `{data, meta}` envelopes, error envelope `{error:{code,message}}`,
`from`/`to`/`granularity`/`page`/`page_size` query params, `meta.metric_keys`
links every response to the definitions catalogue. Full contract:
[`docs/api/openapi.yaml`](docs/api/openapi.yaml).

**RBAC** — roles: `administrator`, `executive`, `department_manager`,
`operations_analyst`, `engineering_analyst`, `viewer`. Reads are role-scoped;
integration writes and `/admin/*` are admin-only. Session tokens are opaque
256-bit values; only their SHA-256 is stored.

## Testing

```bash
make test               # unit tests (in-container)
make test-integration   # api e2e + security pack vs real postgres
make test-perf          # §14.5 perf pack (p95 vs §13 targets)
make eval-ai            # AI golden-dataset eval vs real postgres
make e2e                # §14.3 sequence against the running stack
make vuln               # govulncheck dependency scan
./scripts/dev.ps1 itest # same on Windows
```

Integration tests need the compose postgres running and use the
`INTEGRATION_DATABASE_URL` env var + `//go:build integration` tag. The AI
eval uses `DATABASE_URL` + `//go:build evaluation` and self-provisions its
schema + fixtures. Perf uses `INTEGRATION_DATABASE_URL` + `//go:build perf`.
CI (`.github/workflows/ci.yml`) runs vet + unit + coverage floor +
govulncheck, the integration + eval + perf jobs against a postgres service,
and a compose smoke with Trivy image scan on every push.

## Design tenets

- **Idempotent ingestion** — re-syncs upsert on `(source, external_id)`;
  verified live (run 2 → `records_processed: 0`).
- **No auto-merges of uncertain identities** — fuzzy matches queue for admin
  review (`member_identities` + data-quality findings).
- **Privacy by construction** — analytics expose only repo/org aggregates;
  no per-person productivity queries exist.
- **Postgres-only infra** — sync scheduling uses `FOR UPDATE SKIP LOCKED`;
  no Redis/queue dependency.

## Status

| Phase | Scope | State |
|---|---|---|
| 1 | Foundation: auth, RBAC, audit, migrations | ✅ done |
| 2 | Connector framework, CSV + GitHub ingestion, sync lifecycle | ✅ done |
| 3 | Canonical model, identity resolution, analytics APIs | ✅ done |
| 4 | React frontend | ✅ done |
| 5 | AI analyst (tool calling, evidence, eval suite) | ✅ done |
| 6 | Production readiness (observability, security, perf, CI/CD, docs) | ✅ done |
| 7 | Jira → delivery analytics + GitLab connector | ✅ done (Calendar deferred, D-024) |

**Observability:** `GET /metrics` on api (:8080) + worker (:8090); Grafana
dashboards at :3300, Prometheus at :9090. OTel traces opt in via
`OTEL_EXPORTER_OTLP_ENDPOINT`. Catalogue: [`docs/METRICS.md`](docs/METRICS.md).

## Docs

- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) — system map + design rationale
- [`docs/DATA_MODEL.md`](docs/DATA_MODEL.md) — canonical schema guide
- [`docs/RUNBOOK.md`](docs/RUNBOOK.md) — operate it: backup, rotate, outages
- [`docs/METRICS.md`](docs/METRICS.md) — Prometheus series catalogue
- [`docs/API.md`](docs/API.md) + [`docs/api/openapi.yaml`](docs/api/openapi.yaml) — REST contract
- [`docs/DEMO.md`](docs/DEMO.md) — §19 demo walkthrough + dataset stories
- [`docs/CASE_STUDY.md`](docs/CASE_STUDY.md) — hardest decisions, honestly
- [`SECURITY.md`](SECURITY.md) — auth model, RBAC matrix, credential lifecycle, AI governance
- `docs/Implementation-Plan/` — phased plan, QA strategy, "10/10 bar", retrospectives
- [`docs/DECISIONS.md`](docs/DECISIONS.md) — engineering decision log (D-001…D-025)
- [`CHANGELOG.md`](CHANGELOG.md) — per-phase release notes

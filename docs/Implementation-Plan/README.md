# WorkScope — Implementation Plan

Phased implementation plan for WorkScope, derived from
[`writing-block (1).md`](../writing-block%20(1).md) (Product Specification &
Engineering Blueprint v2.0).

## Repository layout

Monorepo split at the root into `docs/`, `backend/`, and `frontend/`. The
backend follows standard Go project conventions (`cmd/`, `internal/`,
`migrations/` — no `src/`); the frontend follows React conventions.

```text
WorkScope-Golang/
├── docs/                        # specs, architecture, this plan
│
├── backend/                     # Go module(s) — api + ingestion + ai layer
│   ├── services/
│   │   ├── api/
│   │   │   ├── cmd/             # api server entrypoint
│   │   │   ├── internal/
│   │   │   │   ├── auth/
│   │   │   │   ├── organisation/
│   │   │   │   ├── users/
│   │   │   │   ├── integrations/
│   │   │   │   ├── engineering/
│   │   │   │   ├── delivery/
│   │   │   │   ├── operations/
│   │   │   │   ├── analytics/
│   │   │   │   ├── intelligence/
│   │   │   │   ├── audit/
│   │   │   │   └── platform/    # config, logging, db, httpx, telemetry
│   │   │   ├── migrations/
│   │   │   └── tests/
│   │   │
│   │   └── ingestion/
│   │       ├── cmd/             # worker entrypoint
│   │       └── internal/
│   │           ├── connectors/
│   │           │   ├── github/
│   │           │   ├── jira/    # Phase 7+, P1 per spec
│   │           │   └── csv/
│   │           ├── scheduler/
│   │           ├── pipeline/
│   │           ├── validation/
│   │           ├── normalisation/
│   │           ├── deduplication/
│   │           ├── retry/
│   │           └── monitoring/
│   │
│   ├── ai/
│   │   ├── prompts/
│   │   ├── tools/
│   │   ├── evaluation/
│   │   └── tests/
│   │
│   └── go.mod
│
├── frontend/                    # React + TS + Vite; HeroUI v3 + Tailwind v4;
│   │                            # TanStack Query/Table, Recharts, RHF+Zod,
│   │                            # React Router, Lucide, Sonner (see Phase 4)
│   ├── src/
│   │   ├── components/
│   │   ├── features/
│   │   ├── layouts/
│   │   ├── hooks/
│   │   ├── services/            # API client generated/hand-written from OpenAPI
│   │   └── types/
│   └── package.json
│
├── deployments/
│   ├── docker/
│   └── monitoring/
│
├── scripts/
├── .github/workflows/
├── docker-compose.yml
├── Makefile
├── .env.example
└── README.md
```

## Guiding principle

**Depth over breadth.** Three excellent integrations (CSV, GitHub, Jira) with
reliable analytics, meaningful QA automation and a polished interface beat a
half-built platform with 20 integrations and 15 technologies. WorkScope is the
flagship project — make it reliable, testable, demonstrable, complete.

## Phase index

| Phase | Title | Spec milestone | Focus |
|---|---|---|---|
| [Phase 1](Phase-1-Engineering-Foundation.md) | Engineering Foundation | M1 | Repo, Go bootstrap, Postgres, migrations, auth, RBAC, org model, Docker |
| [Phase 2](Phase-2-Data-Integration.md) | Data Integration | M2 | Connector interface, CSV + GitHub connectors, sync lifecycle, idempotency |
| [Phase 3](Phase-3-Data-Model-Analytics.md) | Data Model & Analytics | M3 | Canonical model, identity mapping, metric definitions, analytics APIs |
| [Phase 4](Phase-4-Frontend-Application.md) | Frontend Application | M4 | App shell, dashboards, engineering/ops analytics UI, integration management |
| [Phase 5](Phase-5-AI-Intelligence.md) | AI Intelligence | M5 | Tool-calling backend + Intelligence UI, evidence-backed responses, evals |
| [Phase 6](Phase-6-Production-Readiness.md) | Production Readiness | M6 | Test coverage, CI/CD, observability, security review, benchmarks, docs |
| [Phase 7](Phase-7-Post-MVP-Extensions.md) | Post-MVP Extensions | — | Jira (→ delivery analytics), Google Calendar, GitLab, optional infra |

Supporting documents:

- [QA Strategy](QA-Strategy.md) — cross-phase test matrix (functional, API,
  integration, data-quality, DB, performance, security, AI, regression,
  accessibility), test layers, tooling, and CI quality gates.
- [What I Learnt](What-I-Learnt/README.md) — per-phase retrospective files,
  filled in while building each phase.
- [The 10/10 Bar](The-10-10-Bar.md) — what separates "done" from exceptional:
  checkable criteria across five pillars (integrations, analytics, QA,
  security, presentation).

## Ordering and dependencies

```text
Phase 1 ──> Phase 2 ──> Phase 3 ──> Phase 4 ──> Phase 5 ──> Phase 6 ──> Phase 7
   │            │            │          ▲            ▲
   └────────────┴────────────┴──────────┴────────────┴─── OpenAPI contract kept
                                                          updated every phase
```

- Phases are sequential per spec §17; each depends on the previous phase's output.
- Phase 4 may overlap the tail of Phase 3 once the analytics API contract is
  frozen — the frontend builds against OpenAPI, not against implementation
  internals.
- Within a phase, workstreams marked **(parallel)** can be built concurrently.

## Milestone acceptance gates (spec §17)

| Gate | Acceptance criteria |
|---|---|
| P1 done | A developer can clone the repo, start the environment, and authenticate. |
| P2 done | A connected source can synchronise repeatedly without creating duplicates. |
| P3 done | Imported records produce repeatable, verifiable analytical results. |
| P4 done | An authorised user can explore actual persisted data through the UI. |
| P5 done | A user's AI answer contains only figures matching underlying query results. |
| P6 done | The app deploys reproducibly and can be monitored, tested, and operated by another engineer. |

## Backend↔frontend contract

Each backend phase lists a **"Frontend contract"** section — the stable API
surface (routes, envelope shapes, pagination, freshness fields, metric
definitions) the frontend relies on. The contract is maintained via a versioned
OpenAPI 3 document in `docs/api/openapi.yaml`; contract changes after Phase 6
require version bump notes.

## Cross-cutting standards (apply to every phase)

- Definition of Done per spec §20: requirements documented, acceptance criteria
  defined, tests passing, error handling, security addressed, API docs updated,
  observability considered, code reviewed.
- Multi-tenancy: every organisation-owned query is scoped by `organisation_id`
  at the data-access layer (spec §12.3).
- No endpoint ships without auth + RBAC checks, validation, pagination, and a
  consistent error envelope (spec §10.5).
- Secrets never in config values or logs; provider credentials encrypted at rest
  (spec §12.4).
- UTC timestamps, versioned migrations, stable internal IDs (spec §11.13).
- Structured logging from day one; OpenTelemetry instrumentation lands in
  Phase 6 but the seam exists from Phase 1.

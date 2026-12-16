# Phase 1 — Engineering Foundation

**Spec milestone:** M1 | **Spec sections:** §9, §10.1, §10.5, §11.1–11.5, §12.1–12.3

## Goal

A developer can clone the repository, run `docker compose up`, apply migrations,
and authenticate against a running Go API backed by PostgreSQL.

## Workstreams

### 1.1 Repository & tooling (parallel)

- [x] Initialise the Go module at `backend/` (single module covering
      `services/api` + `services/ingestion` + `ai/`; split later only if needed —
      record decision); pin toolchain version. → `module workscope`, go 1.26 (D-002, D-010)
- [x] `frontend/` scaffolded as an empty workspace member (app code lands in
      Phase 4).
- [x] `Makefile`: `setup`, `dev`, `test`, `lint`, `migrate-up`, `migrate-down`,
      `openapi`, `seed`. (+ `scripts/dev.ps1` for Windows hosts)
- [x] `golangci-lint` config + `gofmt`/`goimports` enforcement. → `backend/.golangci.yml`
- [x] `.env.example` documenting every env var (spec §21: example config required).
- [x] `.github/workflows/ci.yml`: lint, `go vet`, unit tests, build. (+ compose smoke job)
- [x] Apache-2.0 licence, README skeleton, `.gitignore`.

### 1.2 Platform internals (parallel)

`backend/services/api/internal/platform/`:

- [x] `config` — env-based configuration, fail-fast validation, no secrets logged.
- [x] `logging` — structured logging (slog or zerolog), request-scoped loggers. → slog
- [x] `db` — pgxpool connection pool, health ping, migration runner.
- [x] `httpx` — router wiring, middleware chain (request ID, logging, recovery,
      auth, timeout), consistent JSON error envelope `{error: {code, message, details}}`,
      pagination helpers (cursor or offset — pick one, document the decision).
      *(all but pagination helpers — lands with the first list endpoint in Phase 3)*
- [x] `telemetry` — stub now; OTel wiring arrives in Phase 6 but keep the seam.
      → `platform/telemetry` no-op Init

### 1.3 Database & migrations

- [x] PostgreSQL 16 in docker-compose with healthcheck + named volume.
- [x] Migration tool: `golang-migrate` or `goose` (record choice in
      `docs/DECISIONS.md`). → golang-migrate, embedded, auto-run at boot (D-004)
- [x] Initial migrations (spec §11):
  - `organisations`, `departments`, `teams`, `members`, `users`
  - `roles` / `user_roles` (or enum column — record decision) → tables (D-001 migration 000001)
  - `audit_logs` (schema now, writers in later phases) → + `auth.login` writer live
- [x] Constraints per spec §11.13: FK integrity, uniqueness
      (`organisations.slug`, `users.email` per org), `created_at`/`updated_at`
      UTC, UUID primary keys. (+ 000003 unique indexes for idempotent seeding)

### 1.4 Auth & RBAC

- [x] `internal/auth`: registration-disabled login flow —
  - `POST /api/v1/auth/login` → issue token (JWT with refresh, or opaque session
    token in `sessions` table — record decision; spec allows either). → opaque,
    SHA-256-hashed sessions (D-009)
  - `POST /api/v1/auth/logout`, `GET /api/v1/auth/me`. *(verified live)*
- [x] Password hashing: bcrypt or argon2id (spec §12.1). → bcrypt
- [x] `internal/users`: user CRUD minimal for admin seeding. → create/list/roles
- [x] RBAC middleware enforcing the six spec roles (§12.2): Administrator,
      Executive, Department Manager, Operations Analyst, Engineering Analyst,
      Viewer. → `RequireRole`, verified: viewer → 403 on `/admin/users`
- [x] `internal/organisation`: org + department + team + member models, scoped
      queries; tenant-isolation helper every repo method must use.
- [x] Seed script: demo org, 8 departments, 20 teams, admin user (spec §19).
      → `api seed`, idempotent, + viewer user for RBAC demo

### 1.5 API skeleton & docs

- [x] `GET /healthz`, `GET /readyz` (DB check).
- [x] Route registration for `/api/v1` with placeholder 501 handlers for
      future phases — keeps OpenAPI honest early.
- [x] OpenAPI 3 spec: `docs/api/openapi.yaml`, generated or hand-maintained —
      record decision; publish via `GET /openapi.yaml` or `/docs`.
      → hand-maintained; served endpoint deferred (low value vs effort now)
- [x] Admin endpoints stubbed for Phase 3+: `GET /admin/users`, `GET /admin/audit-logs`.
      → `/admin/users` live (admin role), `/admin/audit-logs` 501

### 1.6 Docker dev environment

- [x] `docker-compose.yml`: `postgres`, `api` (air/reflex hot reload optional),
      `ingestion` (idle until Phase 2). *(verified: all 3 services up)*
- [x] Non-root container user, `.env` wiring, documented `make dev` flow.

## Deliverables checklist

- [x] Cloned → `make dev` → API up, migrations applied, seed loaded.
- [x] `POST /auth/login` returns a token; `GET /auth/me` resolves it.
- [x] RBAC rejects cross-role access (test: Viewer hitting `/admin/users` → 403).
      *(verified live against seeded viewer)*
- [ ] Cross-organisation isolation test: org A's user cannot read org B's records.
      *(queries are org-scoped, but the automated test lands with the
      integration suite)*
- [x] OpenAPI spec exists with auth + health routes.
- [ ] CI green on lint + tests + build. *(workflow authored; first remote run
      pending once pushed)*

## Testing

- Unit: password hashing, token issue/verify/expiry, RBAC decision table,
  tenant-scoping helper.
- Integration (testcontainers or compose): migrations apply clean from zero;
  login flow end-to-end; isolation test.
- Security tests to start now (spec §14.4): bad token → 401; wrong-org access → 403/404.

## Frontend contract (what the frontend can rely on after Phase 1)

- `POST /api/v1/auth/login`, `POST /api/v1/auth/logout`, `GET /api/v1/auth/me`.
- Error envelope shape, pagination shape, `Authorization` header convention.
- OpenAPI document published and versioned.

## Acceptance criteria (spec §17 M1)

> Another developer can clone the repository, start the environment, and
> successfully authenticate.

# Phase 1 — Engineering Foundation

**Spec milestone:** M1 | **Spec sections:** §9, §10.1, §10.5, §11.1–11.5, §12.1–12.3

## Goal

A developer can clone the repository, run `docker compose up`, apply migrations,
and authenticate against a running Go API backed by PostgreSQL.

## Workstreams

### 1.1 Repository & tooling (parallel)

- [ ] Initialise the Go module at `backend/` (single module covering
      `services/api` + `services/ingestion` + `ai/`; split later only if needed —
      record decision); pin toolchain version.
- [ ] `frontend/` scaffolded as an empty workspace member (app code lands in
      Phase 4).
- [ ] `Makefile`: `setup`, `dev`, `test`, `lint`, `migrate-up`, `migrate-down`,
      `openapi`, `seed`.
- [ ] `golangci-lint` config + `gofmt`/`goimports` enforcement.
- [ ] `.env.example` documenting every env var (spec §21: example config required).
- [ ] `.github/workflows/ci.yml`: lint, `go vet`, unit tests, build.
- [ ] Apache-2.0 licence, README skeleton, `.gitignore`.

### 1.2 Platform internals (parallel)

`backend/services/api/internal/platform/`:

- [ ] `config` — env-based configuration, fail-fast validation, no secrets logged.
- [ ] `logging` — structured logging (slog or zerolog), request-scoped loggers.
- [ ] `db` — pgxpool connection pool, health ping, migration runner.
- [ ] `httpx` — router wiring, middleware chain (request ID, logging, recovery,
      auth, timeout), consistent JSON error envelope `{error: {code, message, details}}`,
      pagination helpers (cursor or offset — pick one, document the decision).
- [ ] `telemetry` — stub now; OTel wiring arrives in Phase 6 but keep the seam.

### 1.3 Database & migrations

- [ ] PostgreSQL 16 in docker-compose with healthcheck + named volume.
- [ ] Migration tool: `golang-migrate` or `goose` (record choice in
      `docs/DECISIONS.md`).
- [ ] Initial migrations (spec §11):
  - `organisations`, `departments`, `teams`, `members`, `users`
  - `roles` / `user_roles` (or enum column — record decision)
  - `audit_logs` (schema now, writers in later phases)
- [ ] Constraints per spec §11.13: FK integrity, uniqueness
      (`organisations.slug`, `users.email` per org), `created_at`/`updated_at`
      UTC, UUID primary keys.

### 1.4 Auth & RBAC

- [ ] `internal/auth`: registration-disabled login flow —
  - `POST /api/v1/auth/login` → issue token (JWT with refresh, or opaque session
    token in `sessions` table — record decision; spec allows either).
  - `POST /api/v1/auth/logout`, `GET /api/v1/auth/me`.
- [ ] Password hashing: bcrypt or argon2id (spec §12.1).
- [ ] `internal/users`: user CRUD minimal for admin seeding.
- [ ] RBAC middleware enforcing the six spec roles (§12.2): Administrator,
      Executive, Department Manager, Operations Analyst, Engineering Analyst,
      Viewer.
- [ ] `internal/organisation`: org + department + team + member models, scoped
      queries; tenant-isolation helper every repo method must use.
- [ ] Seed script: demo org, 8 departments, 20 teams, admin user (spec §19).

### 1.5 API skeleton & docs

- [ ] `GET /healthz`, `GET /readyz` (DB check).
- [ ] Route registration for `/api/v1` with placeholder 501 handlers for
      future phases — keeps OpenAPI honest early.
- [ ] OpenAPI 3 spec: `docs/api/openapi.yaml`, generated or hand-maintained —
      record decision; publish via `GET /openapi.yaml` or `/docs`.
- [ ] Admin endpoints stubbed for Phase 3+: `GET /admin/users`, `GET /admin/audit-logs`.

### 1.6 Docker dev environment

- [ ] `docker-compose.yml`: `postgres`, `api` (air/reflex hot reload optional),
      `ingestion` (idle until Phase 2).
- [ ] Non-root container user, `.env` wiring, documented `make dev` flow.

## Deliverables checklist

- [ ] Cloned → `make dev` → API up, migrations applied, seed loaded.
- [ ] `POST /auth/login` returns a token; `GET /auth/me` resolves it.
- [ ] RBAC rejects cross-role access (test: Viewer hitting `/admin/users` → 403).
- [ ] Cross-organisation isolation test: org A's user cannot read org B's records.
- [ ] OpenAPI spec exists with auth + health routes.
- [ ] CI green on lint + tests + build.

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

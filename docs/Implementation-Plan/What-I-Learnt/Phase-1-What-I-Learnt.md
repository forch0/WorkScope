# Phase 1 — Engineering Foundation: What I Learnt

Plan: [Phase-1-Engineering-Foundation.md](../Phase-1-Engineering-Foundation.md)

## Status
In progress

## What I built
Repo scaffold (monorepo layout), Go API service with config/logging/db/httpx
platform internals, migrations 000001 (org model + roles + audit) and 000002
(sessions), opaque session-token auth (login/logout/me), RBAC middleware,
admin user list, `api seed` subcommand, docker-compose stack, CI skeleton,
OpenAPI skeleton. Verified live: login → token → /me → admin list → 403 for
viewer → logout → 401. Audit rows written on login.

## What went well
- Docker-first loop works on a Windows host with no local Go — `docker run
  golang:1.26-alpine` handles tidy/vet/build/test; compose builds verify the
  real artifact.
- Interface seams (UserStore/SessionStore/Auditor) made auth unit tests pure
  and fast — no DB needed for service-level tests.
- Error envelope from day one kept every failure path consistent.

## What was harder than expected
- Fresh dependency resolution drifted the toolchain floor twice in one day
  (migrate → ≥1.25, x/crypto → ≥1.26). With no committed go.sum, "latest" is
  a moving target — pinning go.sum early is the fix.
- proxy.golang.org TLS timeouts were flaky inside docker run but fine inside
  BuildKit — network conditions differ between the two.

## Technical lessons
- Import cycles bite early: auth↔users needed the context helpers moved into
  the leaf package (users owns WithUser/FromContext).
- Git Bash converts container paths like /bin/api → C:/Program Files/Git/...
  — MSYS_NO_PATHCONV=1 or //bin/api for `docker compose exec`.
- Store only SHA-256 of session tokens; raw tokens never touch the DB.
- bcrypt against a dummy hash on unknown-email logins keeps timing uniform.

## Decisions revisited
- go.mod 1.24 → 1.25 → 1.26 in one session (D-010).
- Chose opaque sessions over JWT (D-009).

## What I'd do differently
- Commit go.sum on day one; it's part of reproducible builds.
- Write the Dockerfile with the dep-caching layer (go.mod/go.sum first) from
  the start instead of retrofitting.

## Carry-overs to next phase
- Go still not installed on the host — install locally or keep the
  container workflow; document whichever lands.
- golangci-lint not yet run locally — CI only; add to dev.ps1/container flow.
- Seed currently covers org + 2 users; workforce/departments arrive with the
  CSV connector in Phase 2.
- audit writer exists via auth.PGAuditor — reuse for admin/integration actions.

## Useful references
- Spec §10.5 route surface, §11 schema, §12.1–12.3 auth/RBAC/tenancy.
- D-009/D-010/D-011 in docs/DECISIONS.md.

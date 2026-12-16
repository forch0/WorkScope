# Engineering Decisions

Running log of significant choices. One entry per decision: context, choice,
alternatives, consequences. Newest first.

## D-001 — Monorepo layout: docs / backend / frontend (2026-12-16)

**Choice:** Root-level split — `docs/`, `backend/`, `frontend/`. Backend uses
standard Go conventions (`cmd/`, `internal/`, `migrations/` — no `src/`);
frontend uses standard React conventions (`src/`) in Phase 4.

## D-002 — Single Go module at `backend/` (2026-12-16)

**Choice:** `module workscope` covering `services/api`, `services/ingestion`,
and `ai/`. One go.mod, one dependency graph.
**Consequence:** Update the module path to the real VCS path
(`github.com/<owner>/workscope`) when the repo goes public.

## D-003 — stdlib `net/http` + Go 1.22 ServeMux routing (2026-12-16)

**Choice:** No router dependency. Method-aware patterns (`GET /api/v1/...`)
and `{id}` wildcards are sufficient for the spec's REST surface.
**Alternative:** chi. Revisit only if routing needs outgrow the stdlib.

## D-004 — golang-migrate, embedded migrations, auto-run at startup (2026-12-16)

**Choice:** Versioned `NNNNNN_name.up/down.sql` files in
`backend/services/api/migrations/`, embedded via `embed.FS`, applied by the API
on boot. `make migrate-*` targets use the same files for manual control.

## D-005 — pgx/v5 + pgxpool for Postgres (2026-12-16)

**Choice:** Driver-native pool, no ORM. Analytical queries stay hand-written
SQL (spec §9.3: "SQL for analytical queries and aggregations").

## D-006 — slog for structured logging (2026-12-16)

**Choice:** stdlib `log/slog`; JSON handler in production, text in development.
OTel instrumentation arrives in Phase 6 on top of this.

## D-007 — Frontend stack locked (2026-12-16)

**Choice (per Phase 4):** React + TypeScript + Vite; HeroUI v3 as the only
component system (no Mantine/shadcn); Tailwind v4; TanStack Query + Table;
Recharts; React Hook Form + Zod; Sonner; Lucide; date-fns; nuqs optional.
Client state: React state + TanStack Query; Zustand only with a written
justification here.

## D-008 — Jira stays in Phase 7 (2026-12-16)

**Choice:** MVP ships CSV + GitHub (P0). Jira + delivery analytics complete
the "three excellent integrations" bar in Phase 7 rather than inflating MVP.

## D-009 — Opaque DB-checked session tokens, not JWT (2026-12-16)

**Choice:** Login issues a 256-bit random bearer token; only its SHA-256 hash
is stored in `sessions` (never the raw token). Every authenticated request
checks the row — expiry, revocation, org scope.
**Why:** `POST /auth/logout` must actually kill the session; revocation is
trivial with DB-checked tokens and needs no JWT library or key management.
Trade-off is one DB read per request — acceptable at this scale; revisit only
if profiling shows it matters.
**Also:** unknown-email logins verify against a dummy bcrypt hash so response
timing doesn't reveal whether the account exists.

## D-010 — Go toolchain floor 1.26 (2026-12-16)

**Choice:** `go 1.26` in go.mod; `golang:1.26-alpine` build images.
**Context:** golang-migrate v4.20.1 needs ≥1.25; x/crypto v0.62 needs ≥1.26.
Pinned at latest stable rather than downgrading deps.

## D-011 — Docker-first dev loop on Windows (2026-12-16)

**Choice:** Builds/tests run inside `golang:1.26-alpine` containers or via
`docker compose`; `scripts/dev.ps1` mirrors the Makefile for Windows hosts
without make or a local Go install.

# Phase 4 — Frontend Application

**Spec milestone:** M4 | **Spec sections:** §8, §9.3 (Frontend), §13 (Accessibility), §16.1

## Goal

An authorised user can explore actual persisted data through a React interface:
dashboards, engineering/operations analytics, integration management, and sync
history — all permission-aware and accessible.

## Dependencies

- Backend Phases 1–3 complete (auth, integrations, engineering + operations
  analytics APIs, metric definitions).
- OpenAPI contract frozen for those routes — `frontend/src/services/` is built
  against it (generated client or hand-written typed fetchers; record decision).

## Workstreams

### 4.1 Application shell (blocks 4.2–4.5)

**Locked UI stack** (don't introduce competing libraries — record only genuine
deviations in `docs/DECISIONS.md`):

| Purpose | Library |
|---|---|
| Framework / language / build | React + TypeScript + Vite |
| Component system | HeroUI v3 — **core components come from HeroUI; no Mantine, no shadcn** |
| CSS | Tailwind CSS v4 (layout, styling, design tokens) |
| Icons | Lucide React |
| Routing | React Router |
| Server state | TanStack Query (fetching, caching, mutations) |
| Tables | TanStack Table (filtering, sorting, pagination) |
| Charts | Recharts |
| Forms | React Hook Form + Zod |
| Notifications | Sonner |
| Dates | date-fns |
| URL state | nuqs (optional — shareable filters/query params) |

**Client state rule:** React state + TanStack Query only. Introduce Zustand
only if genuinely shared client-side state becomes hard to manage — justify in
DECISIONS.md.

- [ ] `frontend/`: Vite + React + TS strict config, Tailwind v4 + HeroUI v3
      theme wired to design tokens, Lucide icons, Sonner toast host.
- [ ] Router + `layouts/`: permission-aware navigation per spec §8.1 tree
      (Overview, Intelligence, Engineering, Delivery, Operations, Integrations,
      Administration) — nav items hidden/scoped by role, not just routes
      guarded. Filter/page state in URL via nuqs where sharing matters.
- [ ] Auth flow: login form (RHF + Zod) → store token → `/auth/me` bootstrap →
      logout; token storage decision (memory + refresh cookie vs localStorage)
      recorded with XSS/CSRF rationale in `docs/DECISIONS.md`.
- [ ] `services/` API layer: typed client from OpenAPI; every call wrapped in
      TanStack Query hooks (`useQuery`/`useMutation`) with shared error-envelope
      handling; loading/empty/error states as reusable components.
- [ ] Shared primitives in `components/` (built on HeroUI): metric cards, data
      tables (TanStack Table), filter bars, date-range picker (date-fns),
      Recharts wrappers.
- [ ] Every chart gets a text/table alternative (§8.3, §13).

### 4.2 Overview dashboard (§8.2)

- [ ] "How is the organisation operating?" page: engineering activity trends,
      outstanding work items, internal request volumes, resolution times,
      data-source health, recent org changes.
- [ ] Every visualisation displays: defined metric, reporting period, units,
      data freshness (`last_synced_at`), calculation explanation (metric
      definitions API) — spec §8.2 requires all five.

### 4.3 Engineering & Operations analytics (§8.1)

- [ ] Engineering: Overview, Repositories, Issues, Pull Requests pages wired to
      `/engineering/*` endpoints.
- [ ] Operations: Overview, Requests, Resolution Analytics pages wired to
      `/operations/*`.
- [ ] Delivery nav present but marked "requires Jira integration" until
      Phase 7 enables it.
- [ ] Filters + drill-down: repository, category, department, date range,
      granularity; filterable tables; exportable reports (CSV download via API
      or client-side — record decision).
- [ ] Chart set per §8.3: line, bar, distribution, time-series comparisons.

### 4.4 Integrations management (§8.1)

- [ ] Connected Sources list + detail (status, last sync, records processed).
- [ ] Available Connectors catalogue → configure flow (credentials, validation
      feedback from API).
- [ ] Synchronisation History table (statuses incl. failure states, durations,
      error summaries) + manual "Sync now" trigger.
- [ ] CSV upload flow for workforce/ops profiles.

### 4.5 Administration (§8.1)

- [ ] Users and Roles management (admin role only).
- [ ] Organisation page (departments/teams structure).
- [ ] Audit Logs table (paginated, filterable).
- [ ] Settings + data-quality / identity-review surfaces for admins.

### 4.6 Intelligence placeholder

- [ ] AI Analyst + Saved Reports nav scaffolding; AI Analyst page lands in
      Phase 5 once `/intelligence/*` exists. (Saved Reports can ship earlier if
      a reports API is added — optional.)

## Deliverables checklist

- [ ] `frontend/` runs via `make dev` / docker-compose alongside backend.
- [ ] Login → role-aware nav → every §8.2 dashboard panel shows real data.
- [ ] Engineering + Operations pages render live API data with working filters,
      date ranges, and drill-down.
- [ ] Integration connect → sync → history visible end-to-end in UI.
- [ ] Accessibility pass: keyboard nav, semantic HTML, contrast, chart text
      alternatives (§13).
- [ ] CI job: lint + typecheck + unit tests (Vitest/RTL) + build.

## Testing

- Unit: components, hooks, filter/state logic (Vitest + React Testing Library).
- Integration: API layer against mocked envelope responses incl. error shapes.
- E2E (Playwright or Cypress — record decision): login → dashboard → drill-down;
  admin → create source → trigger sync → see history row.
- Visual/accessibility: axe checks on key pages.

## Acceptance criteria (spec §17 M4)

> An authorised user can explore actual persisted data through the interface.

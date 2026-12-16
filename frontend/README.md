# WorkScope Frontend

React + TypeScript SPA for the WorkScope platform.

## Stack (locked — see Phase-4 plan)

Vite · React 19 · TS strict · HeroUI v3 + Tailwind v4 · React Router ·
TanStack Query + Table · Recharts · React Hook Form + Zod · Sonner ·
Lucide · date-fns · nuqs (mounted, opt-in per page) · Vitest

Client state rule: React state + TanStack Query only — no Zustand.

## Dev

```bash
npm install
npm run dev        # http://localhost:5173, proxies /api -> :8080 (compose api)
```

Requires the backend running (`docker compose up` from repo root). Demo
login: org `acme`, `admin@acme.test` / `workscope-dev`.

```bash
npm run build      # tsc -b && vite build (typecheck + prod bundle)
npm test           # vitest run
```

## Structure

```
src/
  lib/        api client (envelope + token + ApiError), types, auth context
  hooks/      TanStack Query hooks per endpoint
  components/ MetricCard, DataTable, RangePicker, TrendChart, states
  layouts/    AppLayout — permission-aware nav
  pages/      Overview, engineering/*, operations/*, integrations/*, admin/*
```

## Prod

`deployments/Dockerfile.frontend` builds `dist/` and serves it via nginx on
compose port **3100**; nginx proxies `/api/*` to the `api` service.

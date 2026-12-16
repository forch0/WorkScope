# WorkScope

**Organisational Operations Intelligence Platform** — connects fragmented
business systems (GitHub, Jira, HR/CSV records), normalises their data into a
consistent organisational model, and provides analytics plus an evidence-backed
AI analyst on top.

## Repository layout

```text
├── backend/     Go services (api + ingestion worker) and AI tool layer
├── frontend/    React + TypeScript app (Phase 4)
├── docs/        Product spec, implementation plan, API spec, decisions
├── deployments/ Dockerfiles and monitoring stack
├── scripts/     Dev/seed/benchmark scripts
└── docker-compose.yml
```

## Quickstart

Requires Docker. Local Go (1.24+) is optional — the API builds in-container.

```bash
docker compose up --build
```

Then:

```bash
curl http://localhost:8080/healthz   # {"status":"ok"}
curl http://localhost:8080/readyz    # {"status":"ready"}
```

The API applies database migrations automatically at startup. Seed the demo
organisation and users:

```bash
docker compose exec api /bin/api seed
```

Demo credentials (dev only): organisation slug `acme`,
`admin@acme.test` / `viewer@acme.test`, password `workscope-dev`
(override via `SEED_ADMIN_PASSWORD`).

```bash
# log in
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"organisation":"acme","email":"admin@acme.test","password":"workscope-dev"}'

# call with the returned token
curl http://localhost:8080/api/v1/auth/me -H "Authorization: Bearer <token>"
```

Windows without make/Go: `./scripts/dev.ps1 <dev|down|psql|test|build>`.

## Docs

- `docs/writing-block (1).md` — product spec & engineering blueprint
- `docs/Implementation-Plan/` — phased plan, QA strategy, 10/10 bar, retrospectives
- `docs/api/openapi.yaml` — REST contract
- `docs/DECISIONS.md` — engineering decision log

## Status

Phase 1 — Engineering Foundation (in progress). See the implementation plan.

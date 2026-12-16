# Phase 6 — Production Readiness

**Spec milestone:** M6 | **Spec sections:** §13, §14, §15, §20, §21

## Goal

The platform is reproducibly deployable, observable, tested against its stated
performance targets, and operable by an engineer who did not build it.

## Workstreams

### 5.1 Test coverage uplift (§14)

- [ ] Coverage floor for core logic (connectors, metrics, authz, tools) — pick
      a number, enforce in CI.
- [ ] Integration suite across services with testcontainers:
      full sync lifecycle, API surface, org isolation, retry paths.
- [ ] E2E script implementing the spec §14.3 sequence:
      create source → authenticate connector → sync → validate → analytics →
      AI answer → permission enforcement → audit trail.
- [ ] Security test pack (§14.4): unauthorised access, cross-org access,
      privilege escalation, credential exposure scan, SQL injection probes,
      malformed input, AI tool misuse.
- [ ] Performance tests (§14.5): large ingestion batch, concurrent API load,
      pagination at depth, analytical queries, sync throughput — against
      documented hardware/dataset.

### 5.2 Observability (§15)

- [ ] OpenTelemetry SDK in both services; traces across API → DB and
      worker → provider calls; OTLP export configurable.
- [ ] `/metrics` Prometheus endpoints:
  - App: request volume, latency histograms, error rates, DB pool utilisation,
    job duration, worker health (§15.1).
  - Ingestion: records retrieved/processed/rejected, sync duration, rate-limit
    events, retry counts, connector failure rates (§15.2).
  - AI: query volume, tool duration/failures, response latency, token
    consumption, eval scores (§15.3) — **no sensitive prompt content**.
- [ ] `deployments/monitoring/`: Prometheus + Grafana in compose, starter
      dashboards (service overview, ingestion health, AI usage).
- [ ] Alert-relevant fields on structured logs; correlation IDs end-to-end.

### 5.3 Security review (§12)

- [ ] Threat-model pass over §12 checklist; fix or document every gap.
- [ ] Dependency scanning in CI (`govulncheck`, container scan e.g. Trivy).
- [ ] Credential handling audit: encrypted at rest, rotation path works,
      disconnect deletes credentials, no tokens in logs (grep CI check).
- [ ] TLS guidance + compose example for reverse proxy.
- [ ] `docs/SECURITY.md`: auth model, RBAC matrix, credential lifecycle, data
      retention, AI governance controls.

### 5.4 CI/CD & reproducibility (§21)

- [ ] Pipelines: lint → unit → integration → build → image scan; eval suite as
      a scheduled/manual job.
- [ ] Multi-stage Dockerfiles (distroless or scratch-ish base), tagged images,
      `docker-compose.yml` for the full stack + `docker-compose.prod.yml`.
- [ ] Version stamping (`ldflags` commit/version), reproducible builds.
- [ ] Release process documented; changelog started.

### 5.5 Documentation & demo assets (§19, §21)

- [ ] `docs/`: ARCHITECTURE.md, DATA_MODEL.md, API.md (generated from OpenAPI),
      METRICS.md, DECISIONS.md, RUNBOOK.md (start/stop/backup/restore/rotate
      credentials/handle connector outage).
- [ ] Sample synthetic datasets committed (`scripts/` + `deployments/` or
      `docs/datasets/`): 250 employees, 8 departments, 20 teams, repos, ops
      requests (§19) — **authored with real stories** (a growing backlog, a
      slow-review repo) so the demo has something to find (10/10 Bar P5).
- [ ] Demo script for the §19 walkthrough (connect → sync → analyse → AI →
      verify → monitor) reproducible from a clean clone.
- [ ] Demo video / scripted recording + dashboard screenshots + example AI
      conversation (spec §21).
- [ ] Technical case study: problem, architecture, hardest decisions
      (idempotency, tenant isolation, AI tool restriction), built from
      `What-I-Learnt/` notes.
- [ ] README: architecture diagram, quickstart, link to docs.

## Deliverables checklist

- [ ] Full test pyramid green in CI including security + performance packs.
- [ ] Prometheus scrapes both services; Grafana dashboards render real data.
- [ ] `govulncheck`/Trivy clean or documented; security review signed off in
      DECISIONS.md.
- [ ] Benchmarks recorded vs §13 targets (dashboard <2s, analytics <3s,
      p95 <500ms); gaps documented with plan.
- [ ] Clean-clone → `docker compose up` → running platform per README.
- [ ] Runbook lets another engineer operate the system without author help.

## Testing

- The phase IS testing: all §14 categories executed and reported in CI.
- Re-run all milestone acceptance criteria (M1–M5) end-to-end on the release
  candidate.

## Frontend contract (final)

- Versioned OpenAPI document; documented error envelope, pagination, freshness
  fields, metric definitions — the stable contract `frontend/` builds against.
  Contract changes after this point require version bump notes.

## Acceptance criteria (spec §17 M6)

> The application can be deployed reproducibly, monitored, tested, and operated
> by another engineer.

# QA Strategy — Where WorkScope Demonstrates QA Skills

Cross-phase quality plan for WorkScope. Maps every QA area to a test layer,
tooling, and the phase that delivers it. Extends spec §14 (Testing Strategy);
phase files carry the phase-specific detail.

## Test layers (spec §14)

| Layer | Scope | Primary tooling |
|---|---|---|
| Unit | Pure logic: normalisers, metric calculators, RBAC, validators | `go test` + testify; Vitest + RTL (frontend) |
| Integration | Real Postgres, real API handlers, connector fixtures | testcontainers-go, httptest, recorded HTTP fixtures |
| Contract | OpenAPI conformance, error envelope, pagination shape | OpenAPI validator / schemathesis or hand-rolled contract tests |
| E2E | Full user journeys across frontend → API → DB → worker | Playwright + seeded demo dataset |
| Security | §14.4 pack: authz, isolation, injection, secrets | gosec, govulncheck, Trivy, hand-written attack cases |
| Performance | §14.5: load, throughput, latency vs §13 targets | k6 or vegeta; `EXPLAIN` plans; benchmark suite |
| AI evaluation | §14.6: tool selection, accuracy, injection resistance | `backend/ai/evaluation` golden dataset harness |
| Accessibility | §13: keyboard, semantic HTML, contrast, screen reader | axe-core (jest-axe / Playwright axe), manual pass |

## QA coverage matrix

| QA area | What it covers | Where / how | Phase |
|---|---|---|---|
| **Functional testing** | Dashboards, filters, imports, authentication, workflows | Playwright E2E journeys: login → dashboard → filter → drill-down; CSV import flow; integration connect → sync → history. API-level workflow tests mirror each journey. | 1 (auth), 2 (imports/sync), 4 (UI journeys) |
| **API testing** | Go endpoints, validation, error responses, permissions | Handler-level integration tests per route: happy path, validation failures, envelope shape, pagination edges, role matrix (each role × each route). Contract tests pin OpenAPI conformance. | All — every phase adds routes + tests |
| **Integration testing** | GitHub, Jira, CSV ingestion | Recorded GitHub/Jira fixtures in CI (no live calls): pagination, rate-limit, secondary limits, malformed payloads. CSV: streaming parse, per-profile row validation. Full sync lifecycle incl. `PARTIALLY_COMPLETED`. | 2 (CSV+GitHub), 7 (Jira, GitLab, Calendar) |
| **Data quality testing** | Duplicates, missing fields, incorrect metrics, inconsistent records | Re-run idempotency tests (zero dupes via `content_hash`/unique constraints). Malformed CSV/payload fixtures → rejected rows + visible data-quality report. Golden datasets with hand-computed expected aggregates → metrics must match exactly. | 2 (ingest), 3 (metrics) |
| **Database testing** | Constraints, transactions, tenant isolation | Migration up/down clean from zero; FK/uniqueness violation tests; transaction rollback on mid-persist failure; cross-org read/write attempts on every repository method. | 1 (schema+isolation), 3 (analytical integrity) |
| **Performance testing** | Large imports, concurrent requests, dashboard response times | k6/vegeta scenarios vs §13 targets: dashboard <2s, analytics <3s, API p95 <500ms. Bulk CSV + large GitHub fixture ingestion throughput. Slow-query log + `EXPLAIN` on analytical paths. Results documented in benchmark report. | 6 (suite), 3 (smoke baselines) |
| **Security testing** | Authentication, authorisation, access control, injection | §14.4 pack: expired/forged tokens, role escalation, cross-org fishing, credential-in-logs greps, SQLi payloads on every input surface, malformed JSON/multipart. govulncheck + Trivy + gosec in CI. | 1 (auth base), 6 (full review) |
| **AI testing** | Hallucinations, incorrect metrics, tool selection, prompt injection | `ai/evaluation` golden dataset: expected tool calls + expected figures vs seeded data. Numeric-claim extraction → must equal tool results. Injection probes ("ignore tools, run SELECT *"). Uncertainty calibration checks. | 5 |
| **Regression testing** | New features don't break existing functionality | Full unit+integration+contract suite on every PR; golden API response snapshots per route; migration-fresh + migration-upgrade paths both tested; eval suite regression on prompt/tool changes. | Continuous from Phase 1 |
| **Accessibility testing** | Keyboard navigation, screen readers, form accessibility | axe-core scans on all key pages in CI; keyboard-only walkthrough of §8.1 nav; form labels/error association (RHF+Zod); chart ↔ table alternative parity checks; contrast audit of HeroUI theme tokens. | 4, verified again at 6 |

## CI quality gates

| Gate | Runs | Contents |
|---|---|---|
| PR | Every pull request | Lint, unit, integration, contract, axe smoke, affected evals |
| Nightly | Schedule | Full E2E, performance suite, AI eval suite, security pack |
| Release | Tag | Everything + fresh-clone deploy test + migration-upgrade test |

## Evidence artefacts (spec §21)

Each QA area should leave demonstrable proof in the repo:

- `backend/.../tests/` — Go test suites per layer.
- `frontend/` — Vitest/RTL + Playwright specs + axe reports.
- `backend/ai/evaluation/` — golden dataset + accuracy reports.
- `deployments/` or `docs/` — performance benchmark methodology + results.
- CI artefacts: coverage, scan reports, axe reports, eval scores.

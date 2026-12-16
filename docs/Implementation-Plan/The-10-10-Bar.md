# The 10/10 Bar

The phase acceptance gates (spec §17) define "done". This document defines
**exceptional** — the difference between a working MVP and a portfolio-grade
platform. Review against every phase; do not declare 10/10 until all five
pillars check out.

## Pillar 1 — Genuinely working integration system

Not "endpoints exist" — demonstrated reliability.

- [ ] GitHub **and Jira** connectors both running end-to-end (see tension below).
- [ ] Retries with exponential backoff proven by failure-injection tests, not
      just code paths (kill the provider mid-sync; show `RETRYING` → recovery).
- [ ] Checkpoints/cursors: a sync interrupted at page 3 resumes, not restarts.
- [ ] `PARTIALLY_COMPLETED` and `FAILED` runs are diagnosable from the sync-run
      record alone (error summary, counts, cursors).
- [ ] Repeatability demo: 3 consecutive syncs → identical record counts, zero
      duplicates.
- [ ] Rate-limit handling demonstrated against fixture responses.

**Covers:** Phase 2 workstreams 2.1–2.4; QA-Strategy integration + data-quality rows.

## Pillar 2 — Trustworthy analytics

- [ ] Every metric has a `metric_definitions` row: name, unit, formula,
      filters, version — visible in `docs/METRICS.md`.
- [ ] Golden dataset with **hand-computed expected values**; API output must
      match to the decimal.
- [ ] Same query twice → identical output (reproducibility test, not a claim).
- [ ] Every analytical result traceable: source → external record → sync run →
      calculation definition → reporting period (spec §5.2 lineage).
- [ ] AI answers contain *only* figures present in tool results — verified by
      numeric-claim extraction tests.

**Covers:** Phase 3 workstreams 3.3–3.6; Phase 5 §4.5; QA-Strategy data-quality row.

## Pillar 3 — Serious automated QA

- [ ] Playwright suite covers the §19 demo journey end-to-end and runs in CI,
      not just locally.
- [ ] API tests: every route has happy-path + validation + permission-matrix
      cases; contract tests pin the OpenAPI surface.
- [ ] Integration tests against real Postgres (testcontainers), including
      migration-upgrade path.
- [ ] CI gates enforced: PR = lint/unit/integration/contract/axe; nightly =
      E2E/perf/AI evals/security pack.
- [ ] Coverage floor met and reported as a CI artefact.

**Covers:** QA-Strategy.md in full; Phase 6 workstream 5.1.

## Pillar 4 — Production-grade security

- [ ] Tenant isolation proven by tests on **every** repository method — org A
      cannot read/write org B, full stop.
- [ ] RBAC matrix implemented per spec §12.2 and exercised by tests per role.
- [ ] Audit log rows exist for every admin + sync-trigger + AI-query action;
      verifiable via `/admin/audit-logs`.
- [ ] Credentials: encrypted at rest, rotation path exercised, deleted on
      disconnect, grep CI check proves no token ever reaches logs.
- [ ] §14.4 security pack green: forgery, escalation, SQLi, injection, malformed
      input, AI tool misuse.
- [ ] `docs/SECURITY.md` documents the model honestly, including known limits.

**Covers:** Phase 1 §1.4; Phase 2 credential handling; Phase 5 governance;
Phase 6 workstream 5.3.

## Pillar 5 — Exceptional presentation

- [ ] Short product demo video (or scripted recording) walking the §19 scenario.
- [ ] Realistic synthetic datasets committed and loadable: 250 employees, 8
      departments, 20 teams, multi-repo GitHub fixture, Jira projects, ops
      requests — with *stories in the data* (a real backlog trend the demo can
      "discover").
- [ ] Architecture diagrams (C4-lite or equivalent) in `docs/ARCHITECTURE.md`.
- [ ] **Technical case study** in the repo: the problem, the architecture, the
      hardest decisions (idempotency, tenant isolation, AI tool restriction),
      what broke and how it was fixed — grounded in `What-I-Learnt/` notes.
- [ ] README that gets a stranger running in <10 minutes.
- [ ] Dashboard screenshots + example AI conversation included (spec §21).

**Covers:** Phase 6 workstream 5.5; `What-I-Learnt/` files are raw material for
the case study.

## Tensions to resolve now

1. **Jira timing — decided.** Option (a): phases stay as written. MVP (Phases
   1–6) ships with CSV + GitHub; Jira + delivery analytics land in Phase 7 and
   *that* completes the bar — "three excellent integrations" (CSV, GitHub,
   Jira), not twenty half-built ones. Depth over breadth.

2. **Demo data must be authored, not generated blindly.** Pillar 5's "stories
   in the data" means hand-tuning distributions (growing backlog, a slow repo)
   so the demo has something to find — plan this when writing the seed script
   in Phase 1.

## The summary test

> A reviewer should be able to: clone → `docker compose up` → watch syncs
> recover from a killed GitHub fixture → open dashboards backed by verifiable
> numbers → ask the AI a question → check its cited evidence → read the case
> study and understand every major decision.

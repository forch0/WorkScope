# Security notes

WorkScope is designed around structural guardrails rather than advisory rules.

## Multi-tenancy

Every analytical table carries `organisation_id` and every query is scoped to
the caller's org — engineering rows scope through `repositories.organisation_id`
subqueries. Cross-org access is verified by attack tests, not convention:
`security_test.go` (`//go:build integration`) runs IDOR probes against every
resource type from a second org's credentials.

## Authentication & sessions

- Opaque session tokens: 256-bit random bearer; only SHA-256 hashes are stored
  (`sessions`). Logout revokes; sessions expire per `SESSION_TTL` (24h
  default).
- bcrypt password hashes; unknown-email logins verify against a dummy hash so
  timing doesn't reveal account existence (D-009).
- Frontend keeps the token in `sessionStorage` (tab-scoped, D-017); Bearer
  headers mean no CSRF surface.

## RBAC matrix

| Role | Analytics read | AI domains | Integrations write | `/admin/*` |
|---|---|---|---|---|
| administrator | all | all | ✓ | ✓ |
| executive | all | all | – | – |
| engineering_analyst | all | engineering + meta | – | – |
| operations_analyst | all | operations + meta | – | – |
| department_manager | all | operations + meta | – | – |
| viewer | all | operations + meta only (D-021) | – | – |

The AI layer is deliberately stricter than HTTP (D-021): viewers read all
analytics dashboards but get scoped refusals on non-operations AI domains —
an NL interface is a less predictable surface than a fixed dashboard.

## Connector credentials

- Provider secrets are encrypted at rest with AES-256-GCM using
  `CREDENTIAL_ENCRYPTION_KEY` (env, any base64 input → sha-256 derived,
  D-016). `credentials_enc` is bytea, never serialised or logged — the
  security pack scans every response surface for it.
- **Rotation (connector secret)**: `PATCH /integrations/{id}` with new
  `credentials` re-encrypts and replaces.
- **Rotation (master key)**: `CREDENTIAL_ENCRYPTION_KEY_OLD` + new
  `CREDENTIAL_ENCRYPTION_KEY` + `api rekey` re-encrypts every blob in one
  transaction (RUNBOOK).
- **Disconnect**: `DELETE /integrations/{id}` removes the source row and its
  `credentials_enc` with it.
- Dependency scanning: `govulncheck` + Trivy image scan run in CI on every
  push.

## AI analyst (§7.6, §12.6–12.7)

- **Deny-by-default tools**: the LLM can only call registered tools; each tool
  validates args against an allowlisted schema and enforces the caller's
  role→domain permissions itself. The model is never trusted.
- **No raw SQL**: tools call the analytics services only — the AI layer has no
  pool access for queries; injection attempts are refused and logged.
- **Aggregate-only**: per-person productivity queries do not exist — the tool
  set is read-only by construction and refusals cover individual-performance
  and employment-decision asks.
- **Audit**: every query writes `intelligence.query` audit rows (tool names,
  status, refused flag — never prompt content).
- **Telemetry rule**: no raw prompt text in logs/metrics (§15.3).

## Data retention

`ai_conversations`/`ai_messages` store question + answer content as product
data. Retention window: **`INTELLIGENCE_RETENTION_DAYS`** env (default **90
days**), enforced on each `/intelligence/query` call — expired conversations
are deleted (messages cascade) even without a background sweeper.

## Transport

Dev compose serves plain HTTP. Production terminates TLS at a reverse proxy
in front of `frontend`/`api` — see the notes in `docker-compose.prod.yml`.

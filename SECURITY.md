# Security notes

WorkScope is designed around structural guardrails rather than advisory rules.

## Multi-tenancy

Every analytical table carries `organisation_id` and every query is scoped to
the caller's org — engineering rows scope through `repositories.organisation_id`
subqueries. Cross-org access has been verified by integration tests
(`integration_test.go` — beta admin cannot see acme data).

## Authentication & sessions

- Opaque session tokens: 256-bit random bearer; only SHA-256 hashes are stored
  (`auth_sessions`). Logout revokes; sessions expire per `SESSION_TTL` (24h
  default).
- Frontend keeps the token in `sessionStorage` (tab-scoped, D-017).

## Connector credentials

- Provider secrets (e.g. GitHub PAT) are encrypted at rest with AES-256-GCM
  using `CREDENTIAL_ENCRYPTION_KEY` (env, base64 32 bytes). Decrypted values
  are never serialised by the API or written to logs/audit.

## AI analyst (§7.6, §12.6–12.7)

- **Deny-by-default tools**: the LLM can only call registered tools; each tool
  validates args against an allowlisted schema and enforces the caller's
  role→domain permissions itself. The model is never trusted.
- **No raw SQL**: tools call the analytics services only. Injection attempts
  are refused and logged.
- **Aggregate-only**: per-person productivity queries do not exist — the tool
  set is read-only by construction and refusals cover individual-performance
  and employment-decision asks.
- **Audit**: every query writes `intelligence.query` audit rows (tool names,
  status, refused flag — never prompt content).
- **Telemetry rule**: no raw prompt text in logs/metrics (§15.3).

## Conversation retention

`intelligence_conversations`/`intelligence_messages` store question + answer
content as product data. Retention window: **`INTELLIGENCE_RETENTION_DAYS`**
env (default **90 days**), enforced on each `/intelligence/query` call —
expired conversations are deleted (messages cascade) even without a
background sweeper.

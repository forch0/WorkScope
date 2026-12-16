-- 000004_integrations: data sources, sync infrastructure, engineering and
-- operational records (spec §11.6–11.11).
--
-- Delete semantics (D-014): artefacts owned by a source (external_records,
-- sync_runs, sync_jobs) cascade; canonical entities keep their data with
-- data_source_id set NULL so dashboards survive a disconnect.

CREATE TABLE data_sources (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id     uuid NOT NULL REFERENCES organisations (id),
    provider            text NOT NULL
        CHECK (provider IN ('github', 'jira', 'csv', 'gitlab', 'google_calendar')),
    name                text NOT NULL,
    status              text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'disabled', 'error')),
    configuration       jsonb NOT NULL DEFAULT '{}',
    credentials_enc     bytea,           -- AES-GCM blob, never plaintext
    sync_interval_minutes int NOT NULL DEFAULT 15,
    last_synced_at      timestamptz,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organisation_id, provider, name)
);
CREATE INDEX idx_data_sources_org ON data_sources (organisation_id);

-- Staging: one row per external record, content-hash change detection.
-- Idempotency lives here (spec §5.1: prevent duplicate records).
CREATE TABLE external_records (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organisation_id uuid NOT NULL REFERENCES organisations (id),
    data_source_id  uuid NOT NULL REFERENCES data_sources (id) ON DELETE CASCADE,
    entity_type     text NOT NULL,
    external_id     text NOT NULL,
    payload         jsonb NOT NULL,
    content_hash    text NOT NULL,
    first_seen_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at    timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (data_source_id, entity_type, external_id)
);
CREATE INDEX idx_external_records_org ON external_records (organisation_id);
CREATE INDEX idx_external_records_type ON external_records (data_source_id, entity_type);

CREATE TABLE repositories (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid NOT NULL REFERENCES organisations (id),
    data_source_id  uuid REFERENCES data_sources (id) ON DELETE SET NULL,
    external_id     text NOT NULL,
    name            text NOT NULL,
    full_name       text NOT NULL,
    default_branch  text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (data_source_id, external_id)
);
CREATE INDEX idx_repositories_org ON repositories (organisation_id);

CREATE TABLE issues (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    repository_id uuid NOT NULL REFERENCES repositories (id) ON DELETE CASCADE,
    external_id   text NOT NULL,
    title         text NOT NULL DEFAULT '',
    state         text NOT NULL,
    category      text,
    created_at    timestamptz,
    closed_at     timestamptz,
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (repository_id, external_id)
);
CREATE INDEX idx_issues_repo_state ON issues (repository_id, state);
CREATE INDEX idx_issues_created ON issues (repository_id, created_at);

CREATE TABLE pull_requests (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    repository_id uuid NOT NULL REFERENCES repositories (id) ON DELETE CASCADE,
    external_id   text NOT NULL,
    state         text NOT NULL,
    created_at    timestamptz,
    merged_at     timestamptz,
    closed_at     timestamptz,
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (repository_id, external_id)
);
CREATE INDEX idx_pull_requests_repo_state ON pull_requests (repository_id, state);

-- Synthetic support-request records (spec §6.3 MVP path, §11.10).
CREATE TABLE operational_requests (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid NOT NULL REFERENCES organisations (id),
    department_id   uuid REFERENCES departments (id) ON DELETE SET NULL,
    source_id       uuid REFERENCES data_sources (id) ON DELETE SET NULL,
    external_id     text NOT NULL,
    category        text NOT NULL,
    status          text NOT NULL,
    priority        text,
    created_at      timestamptz,
    resolved_at     timestamptz,
    UNIQUE (source_id, external_id)
);
CREATE INDEX idx_ops_requests_org ON operational_requests (organisation_id);
CREATE INDEX idx_ops_requests_status ON operational_requests (organisation_id, status);

-- One row per synchronisation run (spec §10.4 lifecycle, §11.11).
CREATE TABLE sync_runs (
    id                bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    data_source_id    uuid NOT NULL REFERENCES data_sources (id) ON DELETE CASCADE,
    status            text NOT NULL DEFAULT 'RUNNING'
        CHECK (status IN ('SCHEDULED','RUNNING','FETCHING','VALIDATING',
                          'NORMALISING','PERSISTING','COMPLETED','FAILED',
                          'RETRYING','CANCELLED','PARTIALLY_COMPLETED')),
    started_at        timestamptz NOT NULL DEFAULT now(),
    completed_at      timestamptz,
    records_processed int NOT NULL DEFAULT 0,
    records_failed    int NOT NULL DEFAULT 0,
    cursor_before     text,
    cursor_after      text,
    error_summary     text
);
CREATE INDEX idx_sync_runs_source ON sync_runs (data_source_id, started_at DESC);

-- Work queue: API enqueues, worker claims (FOR UPDATE SKIP LOCKED).
CREATE TABLE sync_jobs (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    data_source_id uuid NOT NULL REFERENCES data_sources (id) ON DELETE CASCADE,
    status         text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'claimed', 'done', 'failed')),
    run_after      timestamptz NOT NULL DEFAULT now(),
    claimed_by     text,
    claimed_at     timestamptz,
    attempt        int NOT NULL DEFAULT 0,
    created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_sync_jobs_pending ON sync_jobs (status, run_after)
    WHERE status = 'pending';

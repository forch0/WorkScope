-- 000006_analytics: delivery schema (stub for Phase 7 Jira), identity
-- resolution, data quality, metric definitions, sync-run lineage.

-- §11.9 delivery schema exists now; delivery analytics stay stubbed until
-- the Jira connector lands (Phase 7, D-008).
CREATE TABLE projects (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid NOT NULL REFERENCES organisations (id),
    data_source_id  uuid REFERENCES data_sources (id) ON DELETE SET NULL,
    external_id     text NOT NULL,
    name            text NOT NULL,
    status          text NOT NULL DEFAULT 'active',
    UNIQUE (data_source_id, external_id)
);
CREATE INDEX idx_projects_org ON projects (organisation_id);

CREATE TABLE work_items (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    external_id  text NOT NULL,
    title        text NOT NULL DEFAULT '',
    status       text NOT NULL,
    priority     text,
    created_at   timestamptz,
    started_at   timestamptz,
    completed_at timestamptz,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (project_id, external_id)
);
CREATE INDEX idx_work_items_project_status ON work_items (project_id, status);

-- §5.2 entity resolution: external identity ↔ member, with review status.
CREATE TABLE member_identities (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid NOT NULL REFERENCES organisations (id),
    member_id       uuid REFERENCES members (id) ON DELETE CASCADE,
    provider        text NOT NULL,
    external_id     text NOT NULL,
    confidence      numeric(3,2) NOT NULL DEFAULT 0,
    status          text NOT NULL DEFAULT 'unmapped'
        CHECK (status IN ('unmapped', 'suggested', 'verified', 'rejected')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organisation_id, provider, external_id)
);
CREATE INDEX idx_member_identities_status ON member_identities (organisation_id, status);
CREATE INDEX idx_member_identities_member ON member_identities (member_id)
    WHERE member_id IS NOT NULL;

-- §5.2 data quality: every detected problem lands here, admin-visible.
CREATE TABLE data_quality_issues (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organisation_id uuid NOT NULL REFERENCES organisations (id),
    data_source_id uuid REFERENCES data_sources (id) ON DELETE CASCADE,
    entity_type    text,
    external_id    text,
    issue_type     text NOT NULL
        CHECK (issue_type IN ('missing_field','invalid_timestamp',
                              'unrecognised_status','duplicate',
                              'broken_relationship','unmapped_identity',
                              'normalise_error')),
    detail         text NOT NULL DEFAULT '',
    detected_at    timestamptz NOT NULL DEFAULT now(),
    resolved_at    timestamptz
);
CREATE INDEX idx_dq_issues_org ON data_quality_issues (organisation_id, detected_at DESC);
CREATE INDEX idx_dq_issues_unresolved ON data_quality_issues (organisation_id)
    WHERE resolved_at IS NULL;

-- §5.2 lineage: which sync run produced each canonical row.
-- ON DELETE SET NULL keeps canonical rows when run history cascades (D-014).
ALTER TABLE repositories         ADD COLUMN sync_run_id bigint REFERENCES sync_runs (id) ON DELETE SET NULL;
ALTER TABLE issues               ADD COLUMN sync_run_id bigint REFERENCES sync_runs (id) ON DELETE SET NULL;
ALTER TABLE pull_requests        ADD COLUMN sync_run_id bigint REFERENCES sync_runs (id) ON DELETE SET NULL;
ALTER TABLE operational_requests ADD COLUMN sync_run_id bigint REFERENCES sync_runs (id) ON DELETE SET NULL;
ALTER TABLE members              ADD COLUMN sync_run_id bigint REFERENCES sync_runs (id) ON DELETE SET NULL;

-- §6 metric definitions: the single source of truth dashboards and AI cite.
CREATE TABLE metric_definitions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    key         text NOT NULL UNIQUE,
    domain      text NOT NULL CHECK (domain IN ('engineering','operations','delivery')),
    name        text NOT NULL,
    unit        text NOT NULL,
    definition  text NOT NULL,
    filters     jsonb NOT NULL DEFAULT '{}',
    version     int NOT NULL DEFAULT 1,
    created_at  timestamptz NOT NULL DEFAULT now()
);

INSERT INTO metric_definitions (key, domain, name, unit, definition) VALUES
('engineering.issue_volume',        'engineering', 'Open issue volume',            'count',
 'Number of issues in open state at the end of the reporting period.'),
('engineering.issue_resolution',    'engineering', 'Issue resolution time',        'days',
 'Time between issue creation and closure; reported as average and median over issues closed in the period.'),
('engineering.issue_age_buckets',   'engineering', 'Unresolved issue age',         'count',
 'Open issues bucketed by age since creation: 0–1d, 1–7d, 7–30d, 30d+.'),
('engineering.pr_volume',           'engineering', 'Pull request volume',          'count',
 'Pull requests opened in the reporting period.'),
('engineering.pr_merge_duration',   'engineering', 'PR merge duration',            'days',
 'Time between PR creation and merge; average and median over PRs merged in the period.'),
('engineering.pr_merge_rate',       'engineering', 'PR merge rate',                'ratio',
 'Merged PRs ÷ all closed PRs in the period.'),
('engineering.repo_activity',       'engineering', 'Repository activity',          'count',
 'Issues opened + PRs opened per repository in the period.'),
('operations.request_volume',       'operations',  'Total requests',               'count',
 'Operational requests created in the reporting period.'),
('operations.open_requests',        'operations',  'Open requests',                'count',
 'Requests whose status is not resolved/closed at period end.'),
('operations.resolution_time',      'operations',  'Resolution time',              'hours',
 'Time between request creation and resolution; average and median over requests resolved in the period.'),
('operations.requests_by_category', 'operations',  'Requests by category',         'count',
 'Requests created in the period grouped by category.'),
('operations.requests_by_department','operations', 'Requests by department',       'count',
 'Requests created in the period grouped by department.'),
('operations.backlog',              'operations',  'Request backlog',              'count',
 'Requests created on or before the bucket end and not yet resolved at that time.'),
('operations.reopened_rate',        'operations',  'Reopened rate',                'ratio',
 'Requests with status=reopened ÷ all requests in the period.'),
('delivery.open_work_items',        'delivery',    'Open work items',              'count',
 'Work items not in a completed status. (Stub — Jira lands in Phase 7.)'),
('delivery.cycle_time',             'delivery',    'Cycle time',                   'days',
 'Time between work starting (started_at) and completion (completed_at).'),
('delivery.lead_time',              'delivery',    'Lead time',                    'days',
 'Time between work creation (created_at) and completion (completed_at).'),
('delivery.work_in_progress',       'delivery',    'Work in progress',             'count',
 'Items currently being worked on per the configured workflow definition.');

-- Analytical access-path indexes (§11.13).
CREATE INDEX idx_issues_state_created ON issues (repository_id, state, created_at);
CREATE INDEX idx_prs_state_created ON pull_requests (repository_id, state, created_at);
CREATE INDEX idx_ops_requests_created ON operational_requests (organisation_id, created_at);
CREATE INDEX idx_ops_requests_resolved ON operational_requests (organisation_id, resolved_at)
    WHERE resolved_at IS NOT NULL;
CREATE INDEX idx_work_items_status ON work_items (project_id, status, created_at);

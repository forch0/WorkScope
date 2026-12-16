-- 000001_init: organisations, departments, teams, members, users, roles,
-- audit_logs (spec §11.1–11.5, §11.12). UTC timestamptz, uuid PKs, FK integrity.

CREATE TABLE organisations (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL,
    slug       text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE departments (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id      uuid NOT NULL REFERENCES organisations (id),
    name                 text NOT NULL,
    parent_department_id uuid REFERENCES departments (id),
    created_at           timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_departments_org ON departments (organisation_id);

CREATE TABLE teams (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid NOT NULL REFERENCES organisations (id),
    department_id   uuid REFERENCES departments (id),
    name            text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_teams_org ON teams (organisation_id);

-- Member identities are organisational records, separate from login
-- credentials (spec §11.5).
CREATE TABLE members (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id   uuid NOT NULL REFERENCES organisations (id),
    team_id           uuid REFERENCES teams (id),
    display_name      text NOT NULL,
    external_identity jsonb,
    created_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_members_org ON members (organisation_id);
CREATE INDEX idx_members_team ON members (team_id);

CREATE TABLE users (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid NOT NULL REFERENCES organisations (id),
    email           text NOT NULL,
    password_hash   text NOT NULL,
    display_name    text NOT NULL,
    status          text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'invited', 'disabled')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organisation_id, email)
);
CREATE INDEX idx_users_org ON users (organisation_id);

-- Six fixed roles per spec §12.2; reference table keeps them enumerable.
CREATE TABLE roles (
    name        text PRIMARY KEY,
    description text NOT NULL
);
INSERT INTO roles (name, description) VALUES
    ('administrator',        'Platform administration'),
    ('executive',            'Organisation-wide permitted analytics'),
    ('department_manager',   'Authorised departmental information'),
    ('operations_analyst',   'Operational analytics'),
    ('engineering_analyst',  'Engineering analytics'),
    ('viewer',               'Read-only permitted dashboards');

CREATE TABLE user_roles (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role    text NOT NULL REFERENCES roles (name),
    PRIMARY KEY (user_id, role)
);

CREATE TABLE audit_logs (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organisation_id uuid NOT NULL REFERENCES organisations (id),
    actor_id        uuid REFERENCES users (id),
    action          text NOT NULL,
    resource_type   text,
    resource_id     text,
    metadata        jsonb,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_audit_logs_org_created ON audit_logs (organisation_id, created_at);

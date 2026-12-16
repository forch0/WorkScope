-- 000003_org_constraints: uniqueness needed for idempotent seeding/upserts
-- (spec §11.13: appropriate uniqueness constraints).
CREATE UNIQUE INDEX ux_departments_org_name ON departments (organisation_id, name);
CREATE UNIQUE INDEX ux_teams_org_dept_name ON teams (organisation_id, department_id, name);

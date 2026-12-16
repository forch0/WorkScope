-- 000005_member_identity: CSV-imported members key on external_identity.email.
-- Partial index leaves seeded members (no email) untouched.
CREATE UNIQUE INDEX ux_members_org_email
    ON members (organisation_id, (external_identity ->> 'email'))
    WHERE external_identity ? 'email';

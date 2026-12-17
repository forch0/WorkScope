-- Phase 7: delivery analytics — status-transition history (cycle/lead time
-- needs in/out timestamps per status), workflow configuration per org
-- (§6.2: which statuses count as in-progress/blocked/done), and the extra
-- work_items attributes Jira emits (type, blocked flag).

ALTER TABLE work_items
    ADD COLUMN IF NOT EXISTS item_type text,
    ADD COLUMN IF NOT EXISTS blocked   boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS sync_run_id bigint REFERENCES sync_runs (id) ON DELETE SET NULL;

-- lineage parity with the other canonical tables (000006 added it there)
ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS sync_run_id bigint REFERENCES sync_runs (id) ON DELETE SET NULL;

CREATE TABLE work_item_transitions (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    work_item_id     uuid NOT NULL REFERENCES work_items (id) ON DELETE CASCADE,
    from_status      text,                 -- NULL = item creation
    to_status        text NOT NULL,
    transitioned_at  timestamptz NOT NULL,
    UNIQUE (work_item_id, to_status, transitioned_at)  -- idempotent re-syncs
);
CREATE INDEX idx_wit_item ON work_item_transitions (work_item_id, transitioned_at);

-- §6.2 workflow configuration: raw provider statuses classified into the
-- canonical buckets metrics use. Seeded with Jira defaults; admins adjust
-- via configuration, not code.
CREATE TABLE delivery_status_map (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id  uuid NOT NULL REFERENCES organisations (id) ON DELETE CASCADE,
    status           text NOT NULL,        -- provider status, lowercased
    classification   text NOT NULL CHECK (classification IN ('open','in_progress','blocked','done')),
    UNIQUE (organisation_id, status)
);
CREATE INDEX idx_dsm_org ON delivery_status_map (organisation_id);

-- Statuses never classified fall back to these defaults at query time
-- (config rows override per org).
INSERT INTO metric_definitions (key, domain, name, unit, definition) VALUES
('delivery.blocked_items',  'delivery', 'Blocked items',            'count',
 'Work items whose current status classifies as blocked.'),
('delivery.completion_trend','delivery', 'Completion trend',        'count',
 'Work items reaching a done-classified status, bucketed per period.')
ON CONFLICT (key) DO NOTHING;

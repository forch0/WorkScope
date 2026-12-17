DROP TABLE IF EXISTS delivery_status_map;
ALTER TABLE projects DROP COLUMN IF EXISTS sync_run_id;
ALTER TABLE work_items DROP COLUMN IF EXISTS sync_run_id;
DROP TABLE IF EXISTS work_item_transitions;
ALTER TABLE work_items
    DROP COLUMN IF EXISTS item_type,
    DROP COLUMN IF EXISTS blocked;
DELETE FROM metric_definitions
WHERE key IN ('delivery.blocked_items', 'delivery.completion_trend');

-- Fix NULL values in workflow_templates and workflows tables
-- This script prepares existing data for v2 API compatibility

BEGIN;

-- Fix workflow_templates table
UPDATE workflow_templates
SET
    display_name = COALESCE(display_name, name),
    icon = COALESCE(icon, 'workflow'),
    color = COALESCE(color, '#3B82F6'),
    long_description = COALESCE(long_description, description, ''),
    description = COALESCE(description, ''),
    author = COALESCE(author, 'system'),
    version = COALESCE(version, 'v1.0');

-- Fix workflows table
UPDATE workflows
SET
    display_name = COALESCE(display_name, name),
    source_type = COALESCE(source_type, 'unknown'),
    source_id = COALESCE(source_id, ''),
    namespace = COALESCE(namespace, 'default'),
    workflow_type = COALESCE(workflow_type, 'custom');

-- Add NOT NULL constraints for future inserts
ALTER TABLE workflow_templates
    ALTER COLUMN display_name SET DEFAULT '',
    ALTER COLUMN icon SET DEFAULT 'workflow',
    ALTER COLUMN color SET DEFAULT '#3B82F6',
    ALTER COLUMN long_description SET DEFAULT '',
    ALTER COLUMN description SET DEFAULT '',
    ALTER COLUMN author SET DEFAULT 'system',
    ALTER COLUMN version SET DEFAULT 'v1.0';

ALTER TABLE workflows
    ALTER COLUMN display_name SET DEFAULT '',
    ALTER COLUMN source_type SET DEFAULT 'unknown',
    ALTER COLUMN source_id SET DEFAULT '',
    ALTER COLUMN namespace SET DEFAULT 'default',
    ALTER COLUMN workflow_type SET DEFAULT 'custom';

COMMIT;

SELECT 'Data fixed successfully' AS status;

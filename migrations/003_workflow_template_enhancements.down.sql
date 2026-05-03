-- Rollback workflow template enhancements

-- Drop indexes
DROP INDEX IF EXISTS idx_workflow_templates_tags;
DROP INDEX IF EXISTS idx_workflow_templates_is_builtin;
DROP INDEX IF EXISTS idx_workflow_templates_category;

-- Drop new columns
ALTER TABLE workflow_templates
DROP COLUMN IF EXISTS display_order,
DROP COLUMN IF EXISTS is_builtin,
DROP COLUMN IF EXISTS estimated_duration_minutes,
DROP COLUMN IF EXISTS privileged_required,
DROP COLUMN IF EXISTS gpu_required,
DROP COLUMN IF EXISTS color,
DROP COLUMN IF EXISTS icon,
DROP COLUMN IF EXISTS tags,
DROP COLUMN IF EXISTS author,
DROP COLUMN IF EXISTS version,
DROP COLUMN IF EXISTS type,
DROP COLUMN IF EXISTS category,
DROP COLUMN IF EXISTS parameters,
DROP COLUMN IF EXISTS ui_config,
DROP COLUMN IF EXISTS wizard_config;

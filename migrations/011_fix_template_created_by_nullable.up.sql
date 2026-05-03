-- Migration 011: Make workflow_templates.created_by nullable
-- Global templates from code registry don't have a specific user creator

ALTER TABLE workflow_templates
    ALTER COLUMN created_by DROP NOT NULL;

COMMENT ON COLUMN workflow_templates.created_by IS 'User who created this template (NULL for system/global templates)';

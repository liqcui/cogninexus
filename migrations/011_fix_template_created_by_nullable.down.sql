-- Migration 011 Rollback: Make workflow_templates.created_by NOT NULL again

-- Note: This will fail if there are templates with NULL created_by
ALTER TABLE workflow_templates
    ALTER COLUMN created_by SET NOT NULL;

COMMENT ON COLUMN workflow_templates.created_by IS 'User who created this template';

-- Migration 010 Rollback: Revert workflow_templates ID type back to UUID

-- Step 1: Drop foreign key constraints
ALTER TABLE template_step_relations DROP CONSTRAINT IF EXISTS template_step_relations_template_id_fkey;

-- Step 2: Change workflow_templates.id back to UUID
-- Note: This will fail if there are non-UUID string IDs in the table
ALTER TABLE workflow_templates
    ALTER COLUMN id TYPE UUID USING id::UUID;

-- Step 3: Recreate the foreign key constraint with UUID
ALTER TABLE template_step_relations
    ADD CONSTRAINT template_step_relations_template_id_fkey
    FOREIGN KEY (template_id) REFERENCES workflow_templates(id) ON DELETE CASCADE;

COMMENT ON COLUMN workflow_templates.id IS 'Template ID (UUID)';

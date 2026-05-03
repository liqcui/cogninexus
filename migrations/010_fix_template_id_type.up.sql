-- Migration 010: Fix workflow_templates ID type from UUID to VARCHAR
-- This allows string-based IDs like "gpu-benchmark" from the code registry

-- Step 1: Drop foreign key constraints that reference workflow_templates(id)
ALTER TABLE template_step_relations DROP CONSTRAINT IF EXISTS template_step_relations_template_id_fkey;

-- Step 2: Change workflow_templates.id from UUID to VARCHAR(255)
ALTER TABLE workflow_templates
    ALTER COLUMN id TYPE VARCHAR(255) USING id::VARCHAR;

-- Step 3: Recreate the foreign key constraint with VARCHAR
ALTER TABLE template_step_relations
    ADD CONSTRAINT template_step_relations_template_id_fkey
    FOREIGN KEY (template_id) REFERENCES workflow_templates(id) ON DELETE CASCADE;

-- Step 4: Also fix the workflows.source_id reference (it should support both UUID and string IDs)
-- No change needed - workflows.source_id is already VARCHAR(255)

COMMENT ON COLUMN workflow_templates.id IS 'Template ID - supports both UUID and string identifiers (e.g., gpu-benchmark)';

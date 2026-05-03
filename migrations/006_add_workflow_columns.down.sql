-- Rollback migration 006: Remove workflow columns

-- Remove foreign key constraint if exists (from old version)
ALTER TABLE workflows DROP CONSTRAINT IF EXISTS workflows_template_id_fkey;

-- Remove index
DROP INDEX IF EXISTS idx_workflows_template_id;

-- Remove added columns
ALTER TABLE workflows DROP COLUMN IF EXISTS template_id;
ALTER TABLE workflows DROP COLUMN IF EXISTS parameters;
ALTER TABLE workflows DROP COLUMN IF EXISTS message;
ALTER TABLE workflows DROP COLUMN IF EXISTS progress;
ALTER TABLE workflows DROP COLUMN IF EXISTS dag;

-- Rename finished_at back to completed_at
ALTER TABLE workflows
RENAME COLUMN finished_at TO completed_at;

-- Remove template_id and parameters columns from workflows table
DROP INDEX IF EXISTS idx_workflows_parameters;
DROP INDEX IF EXISTS idx_workflows_template_id;
ALTER TABLE workflows DROP COLUMN IF EXISTS parameters;
ALTER TABLE workflows DROP COLUMN IF EXISTS template_id;

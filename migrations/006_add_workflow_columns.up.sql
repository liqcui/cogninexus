-- Add missing columns to workflows table for DAG and template support
-- Migration 006: Add workflow columns

-- Add template_id column to link workflows to templates
-- Note: template_id can be a template name (string) or UUID, so we use VARCHAR instead of UUID
ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS template_id VARCHAR(255);

-- Add parameters column to store workflow runtime parameters
ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS parameters JSONB DEFAULT '{}'::jsonb;

-- Add message column for workflow status messages
ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS message TEXT;

-- Add progress column for workflow execution progress
ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS progress VARCHAR(32);

-- Rename completed_at to finished_at for consistency with Argo Workflows
ALTER TABLE workflows
RENAME COLUMN completed_at TO finished_at;

-- Add dag column to store workflow DAG structure
ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS dag JSONB;

-- Create index on template_id for faster template-based queries
CREATE INDEX IF NOT EXISTS idx_workflows_template_id ON workflows(template_id);

-- Add comment for documentation
COMMENT ON COLUMN workflows.template_id IS 'Reference to the workflow template used to create this workflow';
COMMENT ON COLUMN workflows.parameters IS 'Runtime parameters for workflow execution';
COMMENT ON COLUMN workflows.dag IS 'DAG structure with nodes and edges for visualization';
COMMENT ON COLUMN workflows.message IS 'Status message or error description';
COMMENT ON COLUMN workflows.progress IS 'Execution progress indicator';

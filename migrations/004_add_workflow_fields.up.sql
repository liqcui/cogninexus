-- Add template_id and parameters columns to workflows table
-- This migration adds support for workflow wizard and loop configuration

-- Add template_id column
ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS template_id VARCHAR(255);

-- Add parameters column for storing workflow parameters
ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS parameters JSONB DEFAULT '{}'::jsonb;

-- Add indexes for faster lookups
CREATE INDEX IF NOT EXISTS idx_workflows_template_id ON workflows(template_id);
CREATE INDEX IF NOT EXISTS idx_workflows_parameters ON workflows USING GIN(parameters);

-- Add comments
COMMENT ON COLUMN workflows.template_id IS 'Reference to the workflow template used to create this workflow';
COMMENT ON COLUMN workflows.parameters IS 'Workflow parameters as JSON object';

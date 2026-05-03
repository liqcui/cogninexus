-- Enhance workflow_templates table for wizard and catalog support

-- Add new columns for template metadata
ALTER TABLE workflow_templates
ADD COLUMN IF NOT EXISTS category VARCHAR(64) DEFAULT 'custom',
ADD COLUMN IF NOT EXISTS type VARCHAR(64) DEFAULT 'general',
ADD COLUMN IF NOT EXISTS version VARCHAR(32) DEFAULT 'v1.0',
ADD COLUMN IF NOT EXISTS author VARCHAR(255),
ADD COLUMN IF NOT EXISTS tags TEXT[],
ADD COLUMN IF NOT EXISTS icon VARCHAR(64),
ADD COLUMN IF NOT EXISTS color VARCHAR(16),
ADD COLUMN IF NOT EXISTS gpu_required BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS privileged_required BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS estimated_duration_minutes INTEGER DEFAULT 30,
ADD COLUMN IF NOT EXISTS is_builtin BOOLEAN DEFAULT false,
ADD COLUMN IF NOT EXISTS display_order INTEGER DEFAULT 0;

-- Add wizard configuration and UI metadata
ALTER TABLE workflow_templates
ADD COLUMN IF NOT EXISTS wizard_config JSONB,
ADD COLUMN IF NOT EXISTS ui_config JSONB,
ADD COLUMN IF NOT EXISTS parameters JSONB;

-- Create index for efficient queries
CREATE INDEX IF NOT EXISTS idx_workflow_templates_category ON workflow_templates(category);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_is_builtin ON workflow_templates(is_builtin);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_tags ON workflow_templates USING GIN(tags);

-- Add comment to columns
COMMENT ON COLUMN workflow_templates.category IS 'Template category: benchmark, ml-training, business-test, etc.';
COMMENT ON COLUMN workflow_templates.type IS 'Template type: performance, training, inference, etc.';
COMMENT ON COLUMN workflow_templates.wizard_config IS 'Wizard step configuration for UI';
COMMENT ON COLUMN workflow_templates.ui_config IS 'UI form fields and display configuration';
COMMENT ON COLUMN workflow_templates.parameters IS 'Parameter definitions with validation rules';
COMMENT ON COLUMN workflow_templates.is_builtin IS 'Whether this is a system built-in template';
COMMENT ON COLUMN workflow_templates.is_public IS 'Whether this template is visible to all tenants';

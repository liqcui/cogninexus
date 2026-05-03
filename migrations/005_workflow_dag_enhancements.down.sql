-- Drop tables in reverse order (respect foreign keys)
DROP INDEX IF EXISTS idx_optimization_suggestions_workflow_id;
DROP INDEX IF EXISTS idx_standards_comparisons_workflow_id;
DROP INDEX IF EXISTS idx_analysis_results_workflow_id;
DROP INDEX IF EXISTS idx_step_definitions_is_custom;
DROP INDEX IF EXISTS idx_step_definitions_category;
DROP INDEX IF EXISTS idx_step_definitions_tenant_id;

DROP TABLE IF EXISTS workflow_optimization_suggestions;
DROP TABLE IF EXISTS workflow_standards_comparisons;
DROP TABLE IF EXISTS workflow_analysis_results;
DROP TABLE IF EXISTS workflow_step_definitions;

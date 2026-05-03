-- Migration 008 Rollback: Workflow Service Refactoring

-- ============================================================================
-- 1. 删除触发器和函数
-- ============================================================================

DROP TRIGGER IF EXISTS trigger_increment_atomic_step_usage ON workflow_steps;
DROP TRIGGER IF EXISTS trigger_increment_template_usage ON workflows;
DROP FUNCTION IF EXISTS increment_atomic_step_usage();
DROP FUNCTION IF EXISTS increment_template_usage();

-- ============================================================================
-- 2. 删除视图
-- ============================================================================

DROP VIEW IF EXISTS workflow_hierarchy;

-- ============================================================================
-- 3. 删除关系表
-- ============================================================================

DROP TABLE IF EXISTS template_step_relations;

-- ============================================================================
-- 4. 删除原子步骤表
-- ============================================================================

DROP TABLE IF EXISTS atomic_steps;

-- ============================================================================
-- 5. 删除工作流步骤表
-- ============================================================================

DROP TABLE IF EXISTS workflow_steps;

-- ============================================================================
-- 6. 移除 workflow_templates 表的新增列
-- ============================================================================

ALTER TABLE workflow_templates DROP COLUMN IF EXISTS tags;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS metadata;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS usage_count;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS is_deprecated;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS is_verified;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS visual_config;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS color;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS icon;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS atomic_steps;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS parameter_schema;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS default_parameters;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS type;
ALTER TABLE workflow_templates DROP COLUMN IF EXISTS long_description;

-- ============================================================================
-- 7. 移除 workflows 表的新增列
-- ============================================================================

ALTER TABLE workflows DROP COLUMN IF EXISTS tags;
ALTER TABLE workflows DROP COLUMN IF EXISTS metadata;
ALTER TABLE workflows DROP COLUMN IF EXISTS loop_config;
ALTER TABLE workflows DROP COLUMN IF EXISTS parameters;
ALTER TABLE workflows DROP COLUMN IF EXISTS phase;
ALTER TABLE workflows DROP COLUMN IF EXISTS argo_uid;
ALTER TABLE workflows DROP COLUMN IF EXISTS source_id;
ALTER TABLE workflows DROP COLUMN IF EXISTS source_type;
ALTER TABLE workflows DROP COLUMN IF EXISTS workflow_type;
ALTER TABLE workflows DROP COLUMN IF EXISTS display_name;

-- ============================================================================
-- 8. 移除索引
-- ============================================================================

-- workflows 表索引
DROP INDEX IF EXISTS idx_workflows_tags;
DROP INDEX IF EXISTS idx_workflows_phase;
DROP INDEX IF EXISTS idx_workflows_source;

-- workflow_templates 表索引
DROP INDEX IF EXISTS idx_workflow_templates_tags;
DROP INDEX IF EXISTS idx_workflow_templates_verified;
DROP INDEX IF EXISTS idx_workflow_templates_type;

-- ============================================================================
-- 完成
-- ============================================================================

DO $$
BEGIN
    RAISE NOTICE '';
    RAISE NOTICE '============================================';
    RAISE NOTICE 'Migration 008 Rolled Back Successfully!';
    RAISE NOTICE '============================================';
    RAISE NOTICE '';
    RAISE NOTICE 'Removed:';
    RAISE NOTICE '  - workflow_steps table';
    RAISE NOTICE '  - atomic_steps table';
    RAISE NOTICE '  - template_step_relations table';
    RAISE NOTICE '  - workflow_hierarchy view';
    RAISE NOTICE '  - All triggers and functions';
    RAISE NOTICE '';
    RAISE NOTICE 'Reverted:';
    RAISE NOTICE '  - workflows table (removed 10 columns)';
    RAISE NOTICE '  - workflow_templates table (removed 13 columns)';
    RAISE NOTICE '';
END $$;

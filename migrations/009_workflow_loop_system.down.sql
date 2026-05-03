-- Migration 009 Rollback: Workflow Loop System

-- ============================================================================
-- 1. 删除触发器和函数
-- ============================================================================

DROP TRIGGER IF EXISTS trigger_update_best_iteration ON loop_iterations;
DROP TRIGGER IF EXISTS trigger_calculate_improvement_rate ON loop_iterations;
DROP FUNCTION IF EXISTS update_best_iteration();
DROP FUNCTION IF EXISTS calculate_improvement_rate();

-- ============================================================================
-- 2. 删除视图
-- ============================================================================

DROP VIEW IF EXISTS loop_iteration_comparison;
DROP VIEW IF EXISTS loop_execution_hierarchy;

-- ============================================================================
-- 3. 删除表（按依赖顺序）
-- ============================================================================

DROP TABLE IF EXISTS loop_stage_executions;
DROP TABLE IF EXISTS loop_iterations;
DROP TABLE IF EXISTS loop_baselines;
DROP TABLE IF EXISTS loop_executions;
DROP TABLE IF EXISTS workflow_loops;

-- ============================================================================
-- 4. 删除枚举类型
-- ============================================================================

DROP TYPE IF EXISTS loop_stage_type;

-- ============================================================================
-- 完成
-- ============================================================================

DO $$
BEGIN
    RAISE NOTICE '';
    RAISE NOTICE '============================================';
    RAISE NOTICE 'Migration 009 Rolled Back Successfully!';
    RAISE NOTICE '============================================';
    RAISE NOTICE '';
    RAISE NOTICE 'Removed:';
    RAISE NOTICE '  - workflow_loops table';
    RAISE NOTICE '  - loop_executions table';
    RAISE NOTICE '  - loop_iterations table';
    RAISE NOTICE '  - loop_stage_executions table';
    RAISE NOTICE '  - loop_baselines table';
    RAISE NOTICE '  - loop_execution_hierarchy view';
    RAISE NOTICE '  - loop_iteration_comparison view';
    RAISE NOTICE '  - All triggers and functions';
    RAISE NOTICE '  - loop_stage_type enum';
    RAISE NOTICE '';
END $$;

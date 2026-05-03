-- Migration 009: Workflow Loop System
-- 实现数据库驱动的工作流闭环系统，支持DAG组合和AI优化

-- ============================================================================
-- 1. 创建枚举类型
-- ============================================================================

-- 闭环阶段类型
CREATE TYPE loop_stage_type AS ENUM (
    'test_execution',       -- 测试执行
    'result_collection',    -- 结果收集
    'result_analysis',      -- 结果分析
    'baseline_comparison',  -- 基线对比
    'ai_optimization',      -- AI优化建议
    'parameter_adjustment', -- 参数调整
    'validation',           -- 验证
    'report_generation'     -- 报告生成
);

-- ============================================================================
-- 2. workflow_loops表（工作流闭环定义）
-- ============================================================================

CREATE TABLE IF NOT EXISTS workflow_loops (
    -- 基础字段
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    tenant_id UUID REFERENCES tenants(id),
    created_by UUID REFERENCES users(id),

    -- 闭环配置
    loop_type VARCHAR(50) NOT NULL,  -- 'benchmark_optimization', 'training_tuning', 'stability_test'
    stage_sequence TEXT[] NOT NULL,   -- 阶段顺序: ['test_execution', 'result_analysis', ...]

    -- 终止条件
    max_iterations INT DEFAULT 10,
    convergence_threshold FLOAT,      -- 收敛阈值（如性能提升<1%则停止）
    timeout_minutes INT,               -- 超时时间
    termination_conditions JSONB,      -- 自定义终止条件

    -- 参数配置
    initial_parameters JSONB,          -- 初始参数
    parameter_constraints JSONB,       -- 参数约束（min/max/step）
    optimization_objective JSONB,      -- 优化目标: {'metric': 'throughput', 'direction': 'maximize'}

    -- 模板关联
    test_template_id VARCHAR(255),     -- 测试工作流模板
    analysis_template_id VARCHAR(255), -- 分析工作流模板

    -- 状态
    is_active BOOLEAN DEFAULT true,

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    -- 元数据
    metadata JSONB,
    tags TEXT[]
);

-- 索引
CREATE INDEX idx_workflow_loops_tenant ON workflow_loops(tenant_id);
CREATE INDEX idx_workflow_loops_type ON workflow_loops(loop_type);
CREATE INDEX idx_workflow_loops_tags ON workflow_loops USING GIN(tags);
CREATE INDEX idx_workflow_loops_active ON workflow_loops(is_active, tenant_id);

-- 注释
COMMENT ON TABLE workflow_loops IS 'Workflow loop definitions for automated optimization cycles';
COMMENT ON COLUMN workflow_loops.stage_sequence IS 'Ordered array of stages to execute in each iteration';
COMMENT ON COLUMN workflow_loops.convergence_threshold IS 'Stop when improvement < threshold (e.g., 0.01 = 1%)';
COMMENT ON COLUMN workflow_loops.parameter_constraints IS 'Min/max/step constraints for each parameter';
COMMENT ON COLUMN workflow_loops.optimization_objective IS 'Metric to optimize and direction (maximize/minimize)';

-- ============================================================================
-- 3. loop_executions表（闭环执行实例）
-- ============================================================================

CREATE TABLE IF NOT EXISTS loop_executions (
    -- 基础字段
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    loop_id UUID NOT NULL REFERENCES workflow_loops(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(id),

    -- 执行信息
    execution_name VARCHAR(255),
    triggered_by UUID REFERENCES users(id),
    trigger_type VARCHAR(50),  -- 'manual', 'scheduled', 'webhook'

    -- 状态
    status VARCHAR(50) NOT NULL DEFAULT 'pending',  -- 'pending', 'running', 'completed', 'failed', 'cancelled'
    current_iteration INT DEFAULT 0,
    total_iterations INT,

    -- 进度
    current_stage VARCHAR(50),     -- 当前阶段
    progress_percentage FLOAT DEFAULT 0,

    -- 结果
    best_iteration INT,            -- 最佳迭代序号
    best_parameters JSONB,         -- 最佳参数
    best_metrics JSONB,            -- 最佳指标

    -- 终止原因
    termination_reason VARCHAR(100), -- 'max_iterations', 'converged', 'timeout', 'manual_stop', 'error'

    -- 时间统计
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    total_duration_seconds INT,

    -- 元数据
    metadata JSONB,

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 索引
CREATE INDEX idx_loop_executions_loop ON loop_executions(loop_id);
CREATE INDEX idx_loop_executions_tenant ON loop_executions(tenant_id);
CREATE INDEX idx_loop_executions_status ON loop_executions(status);
CREATE INDEX idx_loop_executions_started ON loop_executions(started_at DESC);
CREATE INDEX idx_loop_executions_triggered_by ON loop_executions(triggered_by);

-- 注释
COMMENT ON TABLE loop_executions IS 'Runtime instances of workflow loop executions';
COMMENT ON COLUMN loop_executions.best_iteration IS 'Iteration number that achieved best results';
COMMENT ON COLUMN loop_executions.termination_reason IS 'Why the loop stopped (max_iterations, converged, timeout, etc.)';

-- ============================================================================
-- 4. loop_iterations表（闭环迭代记录）
-- ============================================================================

CREATE TABLE IF NOT EXISTS loop_iterations (
    -- 基础字段
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    loop_execution_id UUID NOT NULL REFERENCES loop_executions(id) ON DELETE CASCADE,
    iteration_number INT NOT NULL,

    -- 输入参数
    input_parameters JSONB NOT NULL,   -- 本次迭代使用的参数

    -- 执行阶段
    stages_completed TEXT[],           -- 已完成的阶段
    current_stage VARCHAR(50),         -- 当前阶段

    -- 工作流关联
    test_workflow_id UUID REFERENCES workflows(id),       -- 测试工作流
    analysis_workflow_id UUID REFERENCES workflows(id),   -- 分析工作流

    -- 结果数据
    test_results JSONB,                -- 测试原始结果
    analysis_results JSONB,            -- 分析结果（指标、图表等）
    baseline_comparison JSONB,         -- 与基线对比
    ai_suggestions JSONB,              -- AI优化建议

    -- 性能指标
    metrics JSONB,                     -- {'throughput': 1234, 'latency': 56, 'error_rate': 0.01}
    improvement_rate FLOAT,            -- 相比上次迭代的提升率

    -- 下次迭代参数
    next_parameters JSONB,             -- 优化后的参数（用于下次迭代）

    -- 状态
    status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'running', 'completed', 'failed', 'skipped'

    -- 时间统计
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    duration_seconds INT,

    -- 元数据
    metadata JSONB,

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    -- 约束
    CONSTRAINT loop_iterations_unique UNIQUE(loop_execution_id, iteration_number)
);

-- 索引
CREATE INDEX idx_loop_iterations_execution ON loop_iterations(loop_execution_id);
CREATE INDEX idx_loop_iterations_number ON loop_iterations(loop_execution_id, iteration_number);
CREATE INDEX idx_loop_iterations_status ON loop_iterations(status);
CREATE INDEX idx_loop_iterations_test_workflow ON loop_iterations(test_workflow_id);
CREATE INDEX idx_loop_iterations_analysis_workflow ON loop_iterations(analysis_workflow_id);

-- 注释
COMMENT ON TABLE loop_iterations IS 'Individual iterations within a loop execution';
COMMENT ON COLUMN loop_iterations.improvement_rate IS 'Performance improvement vs previous iteration (0.15 = 15% better)';
COMMENT ON COLUMN loop_iterations.ai_suggestions IS 'AI-generated parameter optimization suggestions';
COMMENT ON COLUMN loop_iterations.next_parameters IS 'Parameters to use in next iteration based on optimization';

-- ============================================================================
-- 5. loop_stage_executions表（阶段执行记录）
-- ============================================================================

CREATE TABLE IF NOT EXISTS loop_stage_executions (
    -- 基础字段
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    loop_iteration_id UUID NOT NULL REFERENCES loop_iterations(id) ON DELETE CASCADE,

    -- 阶段信息
    stage_type VARCHAR(50) NOT NULL,   -- 'test_execution', 'result_analysis'等
    stage_name VARCHAR(255),
    stage_order INT NOT NULL,

    -- 执行工作流
    workflow_id UUID REFERENCES workflows(id),

    -- 输入输出
    inputs JSONB,
    outputs JSONB,

    -- 状态
    status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'running', 'completed', 'failed', 'skipped'
    error_message TEXT,

    -- 时间统计
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    duration_seconds INT,

    -- 元数据
    metadata JSONB,

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW()
);

-- 索引
CREATE INDEX idx_loop_stage_executions_iteration ON loop_stage_executions(loop_iteration_id);
CREATE INDEX idx_loop_stage_executions_stage ON loop_stage_executions(stage_type);
CREATE INDEX idx_loop_stage_executions_workflow ON loop_stage_executions(workflow_id);
CREATE INDEX idx_loop_stage_executions_status ON loop_stage_executions(status);

-- 注释
COMMENT ON TABLE loop_stage_executions IS 'Execution records for each stage within an iteration';
COMMENT ON COLUMN loop_stage_executions.stage_order IS 'Order of this stage in the loop stage_sequence';

-- ============================================================================
-- 6. loop_baselines表（基线数据）
-- ============================================================================

CREATE TABLE IF NOT EXISTS loop_baselines (
    -- 基础字段
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    loop_id UUID NOT NULL REFERENCES workflow_loops(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(id),

    -- 基线信息
    baseline_name VARCHAR(255) NOT NULL,
    baseline_type VARCHAR(50),         -- 'system_default', 'user_defined', 'best_known', 'iteration_result'

    -- 基线参数和指标
    parameters JSONB NOT NULL,
    metrics JSONB NOT NULL,

    -- 来源
    source_iteration_id UUID REFERENCES loop_iterations(id), -- 来自哪次迭代
    source_description TEXT,

    -- 状态
    is_active BOOLEAN DEFAULT true,    -- 是否为当前基线

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    -- 元数据
    metadata JSONB
);

-- 索引
CREATE INDEX idx_loop_baselines_loop ON loop_baselines(loop_id);
CREATE INDEX idx_loop_baselines_active ON loop_baselines(loop_id, is_active);
CREATE INDEX idx_loop_baselines_tenant ON loop_baselines(tenant_id);
CREATE INDEX idx_loop_baselines_type ON loop_baselines(baseline_type);

-- 注释
COMMENT ON TABLE loop_baselines IS 'Baseline configurations for comparison in loop iterations';
COMMENT ON COLUMN loop_baselines.is_active IS 'Only one active baseline per loop at a time';
COMMENT ON COLUMN loop_baselines.source_iteration_id IS 'If baseline came from a loop iteration, reference it';

-- ============================================================================
-- 7. 创建视图：loop_execution_hierarchy
-- ============================================================================

CREATE OR REPLACE VIEW loop_execution_hierarchy AS
SELECT
    -- Loop execution level
    le.id AS execution_id,
    le.execution_name,
    le.status AS execution_status,
    le.current_iteration,
    le.total_iterations,
    le.best_iteration,
    le.termination_reason,
    le.progress_percentage,
    le.started_at AS execution_started_at,
    le.completed_at AS execution_completed_at,

    -- Iteration level
    li.id AS iteration_id,
    li.iteration_number,
    li.status AS iteration_status,
    li.improvement_rate,
    li.metrics AS iteration_metrics,
    li.started_at AS iteration_started_at,
    li.completed_at AS iteration_completed_at,

    -- Stage level
    lse.id AS stage_execution_id,
    lse.stage_type,
    lse.stage_name,
    lse.stage_order,
    lse.status AS stage_status,
    lse.duration_seconds AS stage_duration,

    -- Workflow level
    w.id AS workflow_id,
    w.name AS workflow_name,
    w.workflow_type,
    w.status AS workflow_status,

    -- Loop definition
    wl.name AS loop_name,
    wl.loop_type

FROM loop_executions le
LEFT JOIN loop_iterations li ON le.id = li.loop_execution_id
LEFT JOIN loop_stage_executions lse ON li.id = lse.loop_iteration_id
LEFT JOIN workflows w ON lse.workflow_id = w.id
LEFT JOIN workflow_loops wl ON le.loop_id = wl.id

ORDER BY le.started_at DESC, li.iteration_number ASC, lse.stage_order ASC;

COMMENT ON VIEW loop_execution_hierarchy IS 'Denormalized view of loop execution hierarchy: execution → iteration → stage → workflow';

-- ============================================================================
-- 8. 创建视图：loop_iteration_comparison
-- ============================================================================

CREATE OR REPLACE VIEW loop_iteration_comparison AS
SELECT
    li.loop_execution_id,
    li.iteration_number,
    li.input_parameters,
    li.metrics,
    li.improvement_rate,

    -- Previous iteration metrics for comparison
    LAG(li.metrics) OVER (PARTITION BY li.loop_execution_id ORDER BY li.iteration_number) AS previous_metrics,
    LAG(li.input_parameters) OVER (PARTITION BY li.loop_execution_id ORDER BY li.iteration_number) AS previous_parameters,

    -- Best iteration so far
    le.best_iteration,
    le.best_metrics,

    -- Baseline comparison
    lb.metrics AS baseline_metrics,
    lb.parameters AS baseline_parameters,

    li.status,
    li.started_at,
    li.completed_at

FROM loop_iterations li
JOIN loop_executions le ON li.loop_execution_id = le.id
LEFT JOIN loop_baselines lb ON le.loop_id = lb.loop_id AND lb.is_active = true

ORDER BY li.loop_execution_id, li.iteration_number;

COMMENT ON VIEW loop_iteration_comparison IS 'Compare iterations with previous iteration and baseline';

-- ============================================================================
-- 9. 创建触发器：自动更新best_iteration
-- ============================================================================

CREATE OR REPLACE FUNCTION update_best_iteration()
RETURNS TRIGGER AS $$
DECLARE
    current_best_metric FLOAT;
    new_metric FLOAT;
    optimization_direction VARCHAR(50);
    optimization_metric VARCHAR(255);
BEGIN
    -- Get optimization objective from loop definition
    SELECT
        (wl.optimization_objective->>'metric')::VARCHAR,
        (wl.optimization_objective->>'direction')::VARCHAR
    INTO optimization_metric, optimization_direction
    FROM loop_executions le
    JOIN workflow_loops wl ON le.loop_id = wl.id
    WHERE le.id = NEW.loop_execution_id;

    -- Extract metric value from NEW iteration
    IF NEW.metrics IS NOT NULL AND NEW.metrics ? optimization_metric THEN
        new_metric := (NEW.metrics->>optimization_metric)::FLOAT;

        -- Get current best metric
        SELECT (best_metrics->>optimization_metric)::FLOAT
        INTO current_best_metric
        FROM loop_executions
        WHERE id = NEW.loop_execution_id;

        -- Update best iteration if this one is better
        IF current_best_metric IS NULL OR
           (optimization_direction = 'maximize' AND new_metric > current_best_metric) OR
           (optimization_direction = 'minimize' AND new_metric < current_best_metric) THEN

            UPDATE loop_executions
            SET best_iteration = NEW.iteration_number,
                best_metrics = NEW.metrics,
                best_parameters = NEW.input_parameters,
                updated_at = NOW()
            WHERE id = NEW.loop_execution_id;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_best_iteration
AFTER INSERT OR UPDATE OF metrics ON loop_iterations
FOR EACH ROW
WHEN (NEW.status = 'completed' AND NEW.metrics IS NOT NULL)
EXECUTE FUNCTION update_best_iteration();

-- ============================================================================
-- 10. 创建触发器：自动计算improvement_rate
-- ============================================================================

CREATE OR REPLACE FUNCTION calculate_improvement_rate()
RETURNS TRIGGER AS $$
DECLARE
    previous_metric FLOAT;
    current_metric FLOAT;
    optimization_metric VARCHAR(255);
BEGIN
    -- Get optimization metric from loop definition
    SELECT (wl.optimization_objective->>'metric')::VARCHAR
    INTO optimization_metric
    FROM loop_executions le
    JOIN workflow_loops wl ON le.loop_id = wl.id
    WHERE le.id = NEW.loop_execution_id;

    -- Get current metric
    IF NEW.metrics IS NOT NULL AND NEW.metrics ? optimization_metric THEN
        current_metric := (NEW.metrics->>optimization_metric)::FLOAT;

        -- Get previous iteration's metric
        SELECT (metrics->>optimization_metric)::FLOAT
        INTO previous_metric
        FROM loop_iterations
        WHERE loop_execution_id = NEW.loop_execution_id
          AND iteration_number = NEW.iteration_number - 1
          AND status = 'completed'
          AND metrics IS NOT NULL;

        -- Calculate improvement rate
        IF previous_metric IS NOT NULL AND previous_metric > 0 THEN
            NEW.improvement_rate := (current_metric - previous_metric) / previous_metric;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_calculate_improvement_rate
BEFORE INSERT OR UPDATE OF metrics ON loop_iterations
FOR EACH ROW
WHEN (NEW.metrics IS NOT NULL)
EXECUTE FUNCTION calculate_improvement_rate();

-- ============================================================================
-- 11. 授权
-- ============================================================================

GRANT SELECT, INSERT, UPDATE, DELETE ON workflow_loops TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON loop_executions TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON loop_iterations TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON loop_stage_executions TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON loop_baselines TO cogninexus;
GRANT SELECT ON loop_execution_hierarchy TO cogninexus;
GRANT SELECT ON loop_iteration_comparison TO cogninexus;

-- 序列权限
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO cogninexus;

-- ============================================================================
-- 12. 插入示例闭环配置
-- ============================================================================

-- GPU基准测试优化闭环
INSERT INTO workflow_loops (
    name,
    description,
    loop_type,
    stage_sequence,
    max_iterations,
    convergence_threshold,
    timeout_minutes,
    termination_conditions,
    initial_parameters,
    parameter_constraints,
    optimization_objective,
    test_template_id,
    analysis_template_id,
    is_active
) VALUES (
    'GPU Benchmark Optimization',
    '自动优化GPU基准测试参数以最大化吞吐量',
    'benchmark_optimization',
    ARRAY['test_execution', 'result_analysis', 'baseline_comparison', 'ai_optimization'],
    20,
    0.01,  -- 提升<1%则停止
    480,   -- 8小时超时
    '{"min_improvement": 0.01, "max_no_improvement_iterations": 3}'::jsonb,
    '{"batch_size": 32, "num_workers": 4, "precision": "fp16"}'::jsonb,
    '{
        "batch_size": {"min": 8, "max": 128, "step": 8},
        "num_workers": {"min": 1, "max": 16, "step": 1},
        "precision": {"choices": ["fp32", "fp16", "bf16"]}
    }'::jsonb,
    '{"metric": "throughput", "direction": "maximize", "constraints": [{"metric": "memory_utilization", "max": 0.95}]}'::jsonb,
    'gpu-benchmark',
    'benchmark-analysis',
    true
);

-- ============================================================================
-- 完成
-- ============================================================================

DO $$
BEGIN
    RAISE NOTICE '';
    RAISE NOTICE '============================================';
    RAISE NOTICE 'Migration 009 Completed Successfully!';
    RAISE NOTICE '============================================';
    RAISE NOTICE '';
    RAISE NOTICE 'New tables created:';
    RAISE NOTICE '  - workflow_loops (loop definitions)';
    RAISE NOTICE '  - loop_executions (runtime instances)';
    RAISE NOTICE '  - loop_iterations (individual iterations)';
    RAISE NOTICE '  - loop_stage_executions (stage tracking)';
    RAISE NOTICE '  - loop_baselines (baseline data)';
    RAISE NOTICE '';
    RAISE NOTICE 'New views:';
    RAISE NOTICE '  - loop_execution_hierarchy';
    RAISE NOTICE '  - loop_iteration_comparison';
    RAISE NOTICE '';
    RAISE NOTICE 'New triggers:';
    RAISE NOTICE '  - update_best_iteration (auto-track best result)';
    RAISE NOTICE '  - calculate_improvement_rate (auto-calc progress)';
    RAISE NOTICE '';
    RAISE NOTICE 'Sample loop configuration inserted';
    RAISE NOTICE '';
END $$;

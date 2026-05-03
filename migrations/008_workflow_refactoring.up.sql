-- Migration 008: Workflow Service Refactoring
-- 优化工作流服务数据库结构，支持模板和步骤关系管理

-- ============================================================================
-- 1. 扩展 workflows 表（保留现有数据）
-- ============================================================================

-- 添加新字段到现有workflows表
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS display_name VARCHAR(255);
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS workflow_type VARCHAR(50) DEFAULT 'custom';
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS source_type VARCHAR(50);
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS source_id VARCHAR(255);
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS argo_uid VARCHAR(255);
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS phase VARCHAR(50);
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS parameters JSONB;
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS loop_config JSONB;
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS metadata JSONB;
ALTER TABLE workflows ADD COLUMN IF NOT EXISTS tags TEXT[];

-- 添加新索引
CREATE INDEX IF NOT EXISTS idx_workflows_source ON workflows(source_type, source_id);
CREATE INDEX IF NOT EXISTS idx_workflows_phase ON workflows(phase);
CREATE INDEX IF NOT EXISTS idx_workflows_tags ON workflows USING GIN(tags);

-- 添加注释
COMMENT ON COLUMN workflows.workflow_type IS 'Workflow creation method: template, atomic, dag, custom';
COMMENT ON COLUMN workflows.source_type IS 'Source of workflow: workflow_template, atomic_step, manual';
COMMENT ON COLUMN workflows.source_id IS 'ID of the template or atomic step';
COMMENT ON COLUMN workflows.parameters IS 'User-provided parameters (JSON)';
COMMENT ON COLUMN workflows.loop_config IS 'Loop configuration for test automation';

-- ============================================================================
-- 2. 创建 workflow_steps 表（工作流步骤表）
-- ============================================================================

CREATE TABLE IF NOT EXISTS workflow_steps (
    -- 基础字段
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    workflow_id UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,

    -- 步骤标识
    step_name VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    step_order INT NOT NULL,

    -- 步骤类型和来源
    step_type VARCHAR(50) NOT NULL DEFAULT 'container',
    atomic_step_id VARCHAR(255),

    -- Argo节点关联
    argo_node_id VARCHAR(255),
    argo_template_name VARCHAR(255),

    -- 步骤定义
    container_spec JSONB,
    inputs JSONB,
    outputs JSONB,
    resources JSONB,

    -- 依赖关系
    dependencies TEXT[],

    -- 状态
    status VARCHAR(50) DEFAULT 'pending',
    phase VARCHAR(50),

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    started_at TIMESTAMP,
    completed_at TIMESTAMP,

    -- 结果
    result JSONB,
    error_message TEXT,

    -- 元数据
    metadata JSONB,

    -- 约束
    CONSTRAINT workflow_steps_unique_name UNIQUE(workflow_id, step_name)
);

-- 索引
CREATE INDEX idx_workflow_steps_workflow ON workflow_steps(workflow_id);
CREATE INDEX idx_workflow_steps_atomic ON workflow_steps(atomic_step_id);
CREATE INDEX idx_workflow_steps_order ON workflow_steps(workflow_id, step_order);
CREATE INDEX idx_workflow_steps_status ON workflow_steps(workflow_id, status);

-- 注释
COMMENT ON TABLE workflow_steps IS 'Workflow execution steps with dependencies and status';
COMMENT ON COLUMN workflow_steps.step_type IS 'Type of step: atomic, template, container, dag, script';
COMMENT ON COLUMN workflow_steps.atomic_step_id IS 'Reference to atomic_steps table if step is from atomic library';
COMMENT ON COLUMN workflow_steps.dependencies IS 'Array of step names that must complete before this step';

-- ============================================================================
-- 3. 优化 workflow_templates 表
-- ============================================================================

-- 添加新字段
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS long_description TEXT;
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS type VARCHAR(50);
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS default_parameters JSONB;
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS parameter_schema JSONB;
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS atomic_steps TEXT[];
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS icon VARCHAR(50);
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS color VARCHAR(50);
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS visual_config JSONB;
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS is_verified BOOLEAN DEFAULT false;
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS is_deprecated BOOLEAN DEFAULT false;
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS usage_count INT DEFAULT 0;
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS metadata JSONB;
ALTER TABLE workflow_templates ADD COLUMN IF NOT EXISTS tags TEXT[];

-- 添加索引
CREATE INDEX IF NOT EXISTS idx_workflow_templates_type ON workflow_templates(category, type);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_verified ON workflow_templates(is_public, is_verified);
CREATE INDEX IF NOT EXISTS idx_workflow_templates_tags ON workflow_templates USING GIN(tags);

-- 注释
COMMENT ON COLUMN workflow_templates.atomic_steps IS 'Array of atomic step IDs used in this template';
COMMENT ON COLUMN workflow_templates.parameter_schema IS 'JSON Schema for parameter validation';
COMMENT ON COLUMN workflow_templates.usage_count IS 'Number of times this template has been used';

-- ============================================================================
-- 4. 创建 atomic_steps 表（原子步骤定义表）
-- ============================================================================

CREATE TABLE IF NOT EXISTS atomic_steps (
    -- 基础字段
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    description TEXT,

    -- 分类
    category VARCHAR(50) NOT NULL,
    version VARCHAR(50) NOT NULL DEFAULT 'v1.0.0',

    -- 租户（NULL表示全局步骤）
    tenant_id UUID REFERENCES tenants(id),
    created_by UUID REFERENCES users(id),

    -- 容器定义
    container_image VARCHAR(500) NOT NULL,
    container_command JSONB,
    container_args JSONB,
    container_env JSONB,

    -- 输入输出
    inputs JSONB,
    outputs JSONB,

    -- 资源需求
    resources JSONB,

    -- 可视化
    icon VARCHAR(50),
    color VARCHAR(50),

    -- 状态
    is_public BOOLEAN DEFAULT false,
    is_verified BOOLEAN DEFAULT false,

    -- 需求标记
    gpu_required BOOLEAN DEFAULT false,
    privileged_required BOOLEAN DEFAULT false,

    -- 统计
    usage_count INT DEFAULT 0,

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    -- 元数据
    metadata JSONB,
    tags TEXT[]
);

-- 索引
CREATE INDEX idx_atomic_steps_category ON atomic_steps(category);
CREATE INDEX idx_atomic_steps_public ON atomic_steps(is_public, is_verified);
CREATE INDEX idx_atomic_steps_tenant ON atomic_steps(tenant_id);
CREATE INDEX idx_atomic_steps_gpu ON atomic_steps(gpu_required);
CREATE INDEX idx_atomic_steps_tags ON atomic_steps USING GIN(tags);

-- 注释
COMMENT ON TABLE atomic_steps IS 'Atomic step definitions - reusable workflow building blocks';
COMMENT ON COLUMN atomic_steps.category IS 'Category: benchmark, training, evaluation, analysis, data, stability';
COMMENT ON COLUMN atomic_steps.tenant_id IS 'NULL for global steps, UUID for tenant-specific steps';

-- ============================================================================
-- 5. 创建 template_step_relations 表（模板-步骤关系表）
-- ============================================================================

CREATE TABLE IF NOT EXISTS template_step_relations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    template_id VARCHAR(255) NOT NULL REFERENCES workflow_templates(id) ON DELETE CASCADE,
    atomic_step_id VARCHAR(255) NOT NULL REFERENCES atomic_steps(id) ON DELETE RESTRICT,

    -- 在模板中的使用方式
    step_name VARCHAR(255) NOT NULL,
    step_order INT NOT NULL,

    -- 参数映射
    parameter_mapping JSONB,

    -- 依赖关系
    dependencies TEXT[],

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),

    -- 约束
    CONSTRAINT template_step_unique UNIQUE(template_id, step_name)
);

-- 索引
CREATE INDEX idx_template_step_template ON template_step_relations(template_id);
CREATE INDEX idx_template_step_atomic ON template_step_relations(atomic_step_id);
CREATE INDEX idx_template_step_order ON template_step_relations(template_id, step_order);

-- 注释
COMMENT ON TABLE template_step_relations IS 'Many-to-many relationship between templates and atomic steps';
COMMENT ON COLUMN template_step_relations.parameter_mapping IS 'Maps template parameters to step parameters: {"step_param": "{{template_param}}"}';
COMMENT ON COLUMN template_step_relations.dependencies IS 'Array of step names this step depends on';

-- ============================================================================
-- 6. 创建视图：workflow_hierarchy (工作流层级关系视图)
-- ============================================================================

CREATE OR REPLACE VIEW workflow_hierarchy AS
SELECT
    w.id AS workflow_id,
    w.name AS workflow_name,
    w.source_type,
    w.source_id,
    w.status AS workflow_status,
    ws.id AS step_id,
    ws.step_name,
    ws.display_name AS step_display_name,
    ws.step_order,
    ws.step_type,
    ws.atomic_step_id,
    ws.status AS step_status,
    ws.dependencies,
    a.name AS atomic_step_name,
    a.category AS atomic_step_category
FROM workflows w
LEFT JOIN workflow_steps ws ON w.id = ws.workflow_id
LEFT JOIN atomic_steps a ON ws.atomic_step_id = a.id
ORDER BY w.created_at DESC, ws.step_order ASC;

COMMENT ON VIEW workflow_hierarchy IS 'Denormalized view of workflows with their steps and atomic step details';

-- ============================================================================
-- 7. 创建函数：更新使用计数
-- ============================================================================

-- 更新模板使用计数
CREATE OR REPLACE FUNCTION increment_template_usage()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.source_type = 'workflow_template' AND NEW.source_id IS NOT NULL THEN
        UPDATE workflow_templates
        SET usage_count = usage_count + 1
        WHERE id = NEW.source_id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_increment_template_usage
AFTER INSERT ON workflows
FOR EACH ROW
EXECUTE FUNCTION increment_template_usage();

-- 更新原子步骤使用计数
CREATE OR REPLACE FUNCTION increment_atomic_step_usage()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.atomic_step_id IS NOT NULL THEN
        UPDATE atomic_steps
        SET usage_count = usage_count + 1
        WHERE id = NEW.atomic_step_id;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_increment_atomic_step_usage
AFTER INSERT ON workflow_steps
FOR EACH ROW
EXECUTE FUNCTION increment_atomic_step_usage();

-- ============================================================================
-- 8. 数据迁移：更新现有workflows的类型
-- ============================================================================

-- 将现有工作流标记为custom类型
UPDATE workflows
SET workflow_type = 'custom'
WHERE workflow_type IS NULL;

-- 尝试从spec中识别来源（如果spec包含模板信息）
-- 这部分可能需要根据实际数据格式调整

-- ============================================================================
-- 9. 授权
-- ============================================================================

-- 确保cogninexus角色有权限访问新表
GRANT SELECT, INSERT, UPDATE, DELETE ON workflow_steps TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON atomic_steps TO cogninexus;
GRANT SELECT, INSERT, UPDATE, DELETE ON template_step_relations TO cogninexus;
GRANT SELECT ON workflow_hierarchy TO cogninexus;

-- 序列权限
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO cogninexus;

-- ============================================================================
-- 完成
-- ============================================================================

-- 打印完成消息
DO $$
BEGIN
    RAISE NOTICE '';
    RAISE NOTICE '============================================';
    RAISE NOTICE 'Migration 008 Completed Successfully!';
    RAISE NOTICE '============================================';
    RAISE NOTICE '';
    RAISE NOTICE 'New tables created:';
    RAISE NOTICE '  - workflow_steps';
    RAISE NOTICE '  - atomic_steps';
    RAISE NOTICE '  - template_step_relations';
    RAISE NOTICE '';
    RAISE NOTICE 'Enhanced tables:';
    RAISE NOTICE '  - workflows (added 10 columns)';
    RAISE NOTICE '  - workflow_templates (added 13 columns)';
    RAISE NOTICE '';
    RAISE NOTICE 'New views:';
    RAISE NOTICE '  - workflow_hierarchy';
    RAISE NOTICE '';
    RAISE NOTICE 'Next steps:';
    RAISE NOTICE '  1. Migrate existing workflow data to new structure';
    RAISE NOTICE '  2. Populate atomic_steps table from code registry';
    RAISE NOTICE '  3. Create template_step_relations for existing templates';
    RAISE NOTICE '';
END $$;

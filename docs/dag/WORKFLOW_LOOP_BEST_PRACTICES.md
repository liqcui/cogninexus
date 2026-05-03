# 工作流闭环系统设计 - 业界最佳实践分析

## 更新时间
2026-05-07

---

## 业界参考标准

### 1. MLOps闭环（参考Kubeflow、MLflow）

```
数据准备 → 模型训练 → 模型评估 → 性能对比 → 超参数优化 → 重新训练
    ↑                                                              ↓
    └──────────────────────────────────────────────────────────────┘
```

**关键特点**:
- **数据版本化**: 每次实验记录数据版本
- **指标跟踪**: 自动记录metrics（accuracy, loss等）
- **模型对比**: 对比当前模型与baseline
- **自动调优**: 基于历史数据的超参数优化
- **实验管理**: 每次迭代作为独立实验记录

### 2. CI/CD闭环（参考GitHub Actions、GitLab CI）

```
代码提交 → 构建 → 测试 → 质量检查 → 部署 → 监控 → 反馈 → 代码优化
    ↑                                                              ↓
    └──────────────────────────────────────────────────────────────┘
```

**关键特点**:
- **状态机驱动**: 每个阶段有明确的成功/失败状态
- **条件执行**: 基于上一阶段结果决定下一步
- **结果缓存**: 避免重复执行相同步骤
- **失败重试**: 自动或手动重试失败阶段
- **审批流程**: 关键阶段需人工审批

### 3. Apache Airflow DAG闭环

```
任务A → 任务B → 条件分支 → 任务C1/C2 → 合并 → 任务D → 回调
    ↑                                                    ↓
    └────────────────────────────────────────────────────┘
```

**关键特点**:
- **DAG定义**: 使用代码定义依赖关系
- **动态参数**: 上游任务结果传递给下游
- **条件分支**: 基于结果选择不同路径
- **回调机制**: 成功/失败触发不同回调
- **SLA监控**: 每个任务有执行时间限制

### 4. Argo Workflows闭环

```
Steps:
  - name: test
    template: run-benchmark
  - name: analyze
    template: analyze-results
    arguments:
      parameters:
        - name: test-result
          value: "{{steps.test.outputs.result}}"
  - name: optimize
    template: ai-optimization
    when: "{{steps.analyze.outputs.score}} < 0.9"
```

**关键特点**:
- **参数传递**: `{{steps.xxx.outputs.xxx}}`语法
- **条件执行**: `when`表达式
- **循环支持**: `withItems`批处理
- **重试策略**: `retryStrategy`配置
- **资源管理**: 每个步骤独立资源配置

---

## CogniNexus工作流闭环设计

### 设计原则

1. **数据库驱动** - 所有闭环状态和关系存储在数据库
2. **松耦合** - 闭环模块独立于工作流执行
3. **可扩展** - 支持自定义闭环阶段和条件
4. **可观测** - 完整记录每次迭代的数据
5. **智能化** - AI驱动的参数优化建议

---

## 核心概念

### 1. 工作流闭环（Workflow Loop）

```
┌─────────────────────────────────────────────────────────────┐
│                     Workflow Loop                           │
├─────────────────────────────────────────────────────────────┤
│  Iteration 1: Test → Result → Analysis → Compare → Optimize│
│  Iteration 2: Test → Result → Analysis → Compare → Optimize│
│  Iteration 3: Test → Result → Analysis → Compare → Optimize│
│  ...                                                        │
│  Iteration N: Test → Result → Analysis → Compare → Stop    │
└─────────────────────────────────────────────────────────────┘
```

**定义**:
- 一个闭环包含多次**迭代（Iteration）**
- 每次迭代执行相同的**阶段序列（Stage Sequence）**
- 基于**终止条件（Termination Condition）**决定是否继续

### 2. 闭环阶段（Loop Stage）

```sql
-- 预定义阶段类型
CREATE TYPE loop_stage_type AS ENUM (
    'test_execution',      -- 测试执行
    'result_collection',   -- 结果收集
    'result_analysis',     -- 结果分析
    'baseline_comparison', -- 基线对比
    'ai_optimization',     -- AI优化建议
    'parameter_adjustment',-- 参数调整
    'validation',          -- 验证
    'report_generation'    -- 报告生成
);
```

### 3. 闭环迭代（Loop Iteration）

每次迭代记录：
- 迭代序号
- 输入参数
- 执行结果
- 性能指标
- 优化建议
- 下次迭代参数

---

## 数据库Schema设计

### 1. workflow_loops表（工作流闭环定义）

```sql
CREATE TABLE workflow_loops (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    -- 基础信息
    name VARCHAR(255) NOT NULL,
    description TEXT,
    tenant_id UUID REFERENCES tenants(id),
    created_by UUID REFERENCES users(id),

    -- 闭环配置
    loop_type VARCHAR(50) NOT NULL,  -- 'benchmark_optimization', 'training_tuning', 'stability_test'
    stage_sequence TEXT[] NOT NULL,  -- 阶段顺序: ['test_execution', 'result_analysis', ...]

    -- 终止条件
    max_iterations INT DEFAULT 10,
    convergence_threshold FLOAT,     -- 收敛阈值（如性能提升<1%则停止）
    timeout_minutes INT,              -- 超时时间
    termination_conditions JSONB,     -- 自定义终止条件

    -- 参数配置
    initial_parameters JSONB,         -- 初始参数
    parameter_constraints JSONB,      -- 参数约束（min/max/step）
    optimization_objective JSONB,     -- 优化目标: {'metric': 'throughput', 'direction': 'maximize'}

    -- 模板关联
    test_template_id VARCHAR(255),    -- 测试工作流模板
    analysis_template_id VARCHAR(255),-- 分析工作流模板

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
```

### 2. loop_executions表（闭环执行实例）

```sql
CREATE TABLE loop_executions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    -- 关联
    loop_id UUID NOT NULL REFERENCES workflow_loops(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(id),

    -- 执行信息
    execution_name VARCHAR(255),
    triggered_by UUID REFERENCES users(id),
    trigger_type VARCHAR(50),  -- 'manual', 'scheduled', 'webhook'

    -- 状态
    status VARCHAR(50) NOT NULL,  -- 'running', 'completed', 'failed', 'cancelled'
    current_iteration INT DEFAULT 0,
    total_iterations INT,

    -- 进度
    current_stage VARCHAR(50),    -- 当前阶段
    progress_percentage FLOAT,

    -- 结果
    best_iteration INT,           -- 最佳迭代序号
    best_parameters JSONB,        -- 最佳参数
    best_metrics JSONB,           -- 最佳指标

    -- 终止原因
    termination_reason VARCHAR(100), -- 'max_iterations', 'converged', 'timeout', 'manual_stop'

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
```

### 3. loop_iterations表（闭环迭代记录）

```sql
CREATE TABLE loop_iterations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    -- 关联
    loop_execution_id UUID NOT NULL REFERENCES loop_executions(id) ON DELETE CASCADE,
    iteration_number INT NOT NULL,

    -- 输入参数
    input_parameters JSONB NOT NULL,  -- 本次迭代使用的参数

    -- 执行阶段
    stages_completed TEXT[],          -- 已完成的阶段
    current_stage VARCHAR(50),        -- 当前阶段

    -- 工作流关联
    test_workflow_id UUID REFERENCES workflows(id),      -- 测试工作流
    analysis_workflow_id UUID REFERENCES workflows(id),  -- 分析工作流

    -- 结果数据
    test_results JSONB,               -- 测试原始结果
    analysis_results JSONB,           -- 分析结果（指标、图表等）
    baseline_comparison JSONB,        -- 与基线对比
    ai_suggestions JSONB,             -- AI优化建议

    -- 性能指标
    metrics JSONB,                    -- {'throughput': 1234, 'latency': 56, 'error_rate': 0.01}
    improvement_rate FLOAT,           -- 相比上次迭代的提升率

    -- 下次迭代参数
    next_parameters JSONB,            -- 优化后的参数（用于下次迭代）

    -- 状态
    status VARCHAR(50),               -- 'pending', 'running', 'completed', 'failed'

    -- 时间统计
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    duration_seconds INT,

    -- 元数据
    metadata JSONB,

    -- 约束
    UNIQUE(loop_execution_id, iteration_number)
);

-- 索引
CREATE INDEX idx_loop_iterations_execution ON loop_iterations(loop_execution_id);
CREATE INDEX idx_loop_iterations_number ON loop_iterations(loop_execution_id, iteration_number);
CREATE INDEX idx_loop_iterations_status ON loop_iterations(status);
```

### 4. loop_stage_executions表（阶段执行记录）

```sql
CREATE TABLE loop_stage_executions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    -- 关联
    loop_iteration_id UUID NOT NULL REFERENCES loop_iterations(id) ON DELETE CASCADE,

    -- 阶段信息
    stage_type VARCHAR(50) NOT NULL,  -- 'test_execution', 'result_analysis'等
    stage_name VARCHAR(255),
    stage_order INT NOT NULL,

    -- 执行工作流
    workflow_id UUID REFERENCES workflows(id),

    -- 输入输出
    inputs JSONB,
    outputs JSONB,

    -- 状态
    status VARCHAR(50),               -- 'pending', 'running', 'completed', 'failed', 'skipped'
    error_message TEXT,

    -- 时间统计
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    duration_seconds INT,

    -- 元数据
    metadata JSONB
);

-- 索引
CREATE INDEX idx_loop_stage_executions_iteration ON loop_stage_executions(loop_iteration_id);
CREATE INDEX idx_loop_stage_executions_stage ON loop_stage_executions(stage_type);
CREATE INDEX idx_loop_stage_executions_workflow ON loop_stage_executions(workflow_id);
```

### 5. loop_baselines表（基线数据）

```sql
CREATE TABLE loop_baselines (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    -- 关联
    loop_id UUID NOT NULL REFERENCES workflow_loops(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(id),

    -- 基线信息
    baseline_name VARCHAR(255) NOT NULL,
    baseline_type VARCHAR(50),        -- 'system_default', 'user_defined', 'best_known'

    -- 基线参数和指标
    parameters JSONB NOT NULL,
    metrics JSONB NOT NULL,

    -- 来源
    source_iteration_id UUID REFERENCES loop_iterations(id),  -- 来自哪次迭代

    -- 状态
    is_active BOOLEAN DEFAULT true,   -- 是否为当前基线

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),

    -- 元数据
    metadata JSONB
);

-- 索引
CREATE INDEX idx_loop_baselines_loop ON loop_baselines(loop_id);
CREATE INDEX idx_loop_baselines_active ON loop_baselines(loop_id, is_active);
```

---

## 视图：闭环层级关系

```sql
CREATE OR REPLACE VIEW loop_execution_hierarchy AS
SELECT
    le.id AS execution_id,
    le.execution_name,
    le.status AS execution_status,
    le.current_iteration,
    le.best_iteration,

    li.id AS iteration_id,
    li.iteration_number,
    li.status AS iteration_status,
    li.improvement_rate,

    lse.id AS stage_execution_id,
    lse.stage_type,
    lse.stage_name,
    lse.stage_order,
    lse.status AS stage_status,

    w.id AS workflow_id,
    w.name AS workflow_name,
    w.status AS workflow_status

FROM loop_executions le
LEFT JOIN loop_iterations li ON le.id = li.loop_execution_id
LEFT JOIN loop_stage_executions lse ON li.id = lse.loop_iteration_id
LEFT JOIN workflows w ON lse.workflow_id = w.id

ORDER BY le.started_at DESC, li.iteration_number ASC, lse.stage_order ASC;
```

---

## 闭环配置示例

### GPU性能优化闭环

```json
{
  "name": "GPU Benchmark Optimization Loop",
  "loop_type": "benchmark_optimization",
  "stage_sequence": [
    "test_execution",
    "result_collection",
    "result_analysis",
    "baseline_comparison",
    "ai_optimization",
    "parameter_adjustment"
  ],
  "max_iterations": 20,
  "convergence_threshold": 0.01,
  "timeout_minutes": 480,
  "termination_conditions": {
    "min_improvement": 0.01,
    "max_no_improvement_iterations": 3
  },
  "initial_parameters": {
    "batch_size": 32,
    "num_workers": 4,
    "precision": "fp16",
    "gradient_accumulation_steps": 1
  },
  "parameter_constraints": {
    "batch_size": {"min": 8, "max": 128, "step": 8},
    "num_workers": {"min": 1, "max": 16, "step": 1},
    "precision": {"choices": ["fp32", "fp16", "bf16"]},
    "gradient_accumulation_steps": {"min": 1, "max": 16, "step": 1}
  },
  "optimization_objective": {
    "metric": "throughput",
    "direction": "maximize",
    "constraints": [
      {"metric": "memory_utilization", "max": 0.95},
      {"metric": "error_rate", "max": 0.001}
    ]
  },
  "test_template_id": "gpu-benchmark",
  "analysis_template_id": "benchmark-analysis"
}
```

### 模型训练调优闭环

```json
{
  "name": "Model Training Hyperparameter Tuning",
  "loop_type": "training_tuning",
  "stage_sequence": [
    "test_execution",
    "result_analysis",
    "validation",
    "baseline_comparison",
    "ai_optimization"
  ],
  "max_iterations": 50,
  "convergence_threshold": 0.005,
  "initial_parameters": {
    "learning_rate": 0.001,
    "weight_decay": 0.0001,
    "dropout": 0.1,
    "hidden_size": 768
  },
  "parameter_constraints": {
    "learning_rate": {"min": 0.00001, "max": 0.01, "scale": "log"},
    "weight_decay": {"min": 0, "max": 0.001},
    "dropout": {"min": 0, "max": 0.5, "step": 0.05},
    "hidden_size": {"choices": [256, 512, 768, 1024]}
  },
  "optimization_objective": {
    "metric": "val_accuracy",
    "direction": "maximize",
    "constraints": [
      {"metric": "training_time", "max": 3600},
      {"metric": "model_size_mb", "max": 500}
    ]
  }
}
```

---

## 数据流图

```
┌──────────────────────────────────────────────────────────────────┐
│                         Loop Execution                           │
│  ID: exec-123                                                    │
│  Status: Running                                                 │
│  Current Iteration: 3/10                                         │
└────────────┬─────────────────────────────────────────────────────┘
             │
    ┌────────┴───────┬──────────┬──────────┐
    │                │          │          │
┌───▼────────┐  ┌───▼────┐  ┌──▼─────┐  ┌▼────────┐
│Iteration 1 │  │Iter 2  │  │Iter 3  │  │Iter 4   │
│Completed   │  │Completed│ │Running │  │Pending  │
└────┬───────┘  └────┬────┘  └───┬────┘  └─────────┘
     │               │           │
     │               │           ├─ Stage: test_execution (completed)
     │               │           ├─ Stage: result_analysis (running)
     │               │           └─ Stage: ai_optimization (pending)
     │               │
     │               └─ Metrics: {throughput: 1500}
     │                  Improvement: +12%
     │
     └─ Metrics: {throughput: 1340}
        Baseline established
```

---

## 业界对比总结

| 特性 | Kubeflow | Airflow | Argo | CogniNexus设计 |
|------|----------|---------|------|----------------|
| 数据驱动 | ✅ Metadata Store | ✅ Postgres | ⚠️ K8s State | ✅ PostgreSQL |
| DAG支持 | ✅ Pipeline | ✅ Native | ✅ Native | ✅ workflow_steps.dependencies |
| 条件分支 | ✅ Condition | ✅ BranchOperator | ✅ when | ✅ termination_conditions |
| 参数传递 | ✅ Pipeline params | ✅ XCom | ✅ {{steps.x.outputs}} | ✅ JSONB outputs |
| 实验跟踪 | ✅ MLflow集成 | ❌ 需自建 | ❌ 需自建 | ✅ loop_iterations表 |
| 基线对比 | ✅ Model Registry | ❌ | ❌ | ✅ loop_baselines表 |
| AI优化 | ⚠️ Katib | ❌ | ❌ | ✅ ai_suggestions字段 |

---

## 下一步实现

1. **创建Migration 009**: 添加闭环相关表
2. **实现Loop Service**: 闭环编排和调度
3. **AI优化模块**: 基于历史数据的参数优化
4. **可视化**: 闭环进度和结果对比图表

---

**文档版本**: v1.0.0
**最后更新**: 2026-05-07
**参考标准**: Kubeflow Pipelines, Apache Airflow, Argo Workflows, MLflow

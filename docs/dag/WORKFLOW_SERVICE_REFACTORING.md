# 工作流服务重构设计方案

## 设计目标

1. **单一服务部署**: 所有功能集成在一个 workflow-service 中
2. **模块解耦**: 各功能模块独立，互不影响
3. **复用优先**: 通用逻辑抽取到 utils
4. **自动解析**: 模板库、原子步骤、工作流、Argo 之间的映射关系自动化
5. **数据库驱动**: 通过数据库表维护工作流和步骤的关系

---

## 架构设计

### 1. 服务结构

```
workflow-service (单一服务)
├── modules/                      # 功能模块（独立、可插拔）
│   ├── workflow/                 # 工作流管理模块
│   │   ├── create.go            # 创建工作流
│   │   ├── query.go             # 查询工作流
│   │   ├── update.go            # 更新工作流
│   │   └── delete.go            # 删除工作流
│   ├── template/                 # 模板库模块
│   │   ├── catalog.go           # 模板目录
│   │   ├── create.go            # 创建模板
│   │   ├── query.go             # 查询模板
│   │   └── validator.go         # 模板验证
│   ├── atomic_step/              # 原子步骤模块
│   │   ├── registry.go          # 步骤注册表
│   │   ├── create.go            # 创建步骤
│   │   ├── query.go             # 查询步骤
│   │   └── executor.go          # 步骤执行器
│   ├── builder/                  # 工作流构建器模块
│   │   ├── from_template.go     # 从模板库创建
│   │   ├── from_atomic.go       # 从原子步骤创建
│   │   ├── from_dag.go          # 从DAG定义创建
│   │   └── argo_mapper.go       # Argo映射器
│   └── loop/                     # 闭环测试模块
│       ├── orchestrator.go      # 闭环编排
│       ├── analysis.go          # 结果分析
│       └── report.go            # 报告生成
├── utils/                        # 通用工具库
│   ├── argo/                    # Argo工具
│   │   ├── spec_builder.go      # Spec构建器
│   │   ├── mapper.go            # 映射工具
│   │   └── validator.go         # 验证器
│   ├── template/                # 模板工具
│   │   ├── parser.go            # 模板解析器
│   │   ├── resolver.go          # 依赖解析器
│   │   └── merger.go            # 参数合并器
│   └── db/                      # 数据库工具
│       ├── transaction.go       # 事务管理
│       ├── mapper.go            # ORM映射
│       └── query_builder.go     # 查询构建器
└── repositories/                 # 数据访问层
    ├── workflow_repo.go         # 工作流仓库
    ├── step_repo.go             # 步骤仓库
    ├── template_repo.go         # 模板仓库
    └── relation_repo.go         # 关系仓库
```

---

## 数据库设计

### 核心表结构

#### 1. workflows 表（工作流主表）
```sql
CREATE TABLE workflows (
    -- 基础字段
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    description TEXT,

    -- 租户和用户
    tenant_id UUID NOT NULL REFERENCES tenants(id),
    user_id UUID NOT NULL REFERENCES users(id),

    -- 工作流类型和来源
    workflow_type VARCHAR(50) NOT NULL,  -- 'template', 'atomic', 'dag', 'custom'
    source_type VARCHAR(50),             -- 'workflow_template', 'atomic_step', 'manual'
    source_id VARCHAR(255),              -- 模板ID或原子步骤ID

    -- Argo关联
    argo_workflow_name VARCHAR(255),
    argo_namespace VARCHAR(255) DEFAULT 'argo',
    argo_uid VARCHAR(255),

    -- 状态
    status VARCHAR(50) DEFAULT 'pending',
    phase VARCHAR(50),                   -- Argo phase: Pending, Running, Succeeded, Failed

    -- 配置
    spec JSONB NOT NULL,                 -- 完整的Argo Workflow spec
    parameters JSONB,                    -- 用户提供的参数
    loop_config JSONB,                   -- 闭环配置

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    started_at TIMESTAMP,
    completed_at TIMESTAMP,

    -- 元数据
    metadata JSONB,                      -- 自定义元数据
    tags TEXT[]                          -- 标签数组
);

-- 索引
CREATE INDEX idx_workflows_tenant_user ON workflows(tenant_id, user_id);
CREATE INDEX idx_workflows_status ON workflows(status);
CREATE INDEX idx_workflows_source ON workflows(source_type, source_id);
CREATE INDEX idx_workflows_argo ON workflows(argo_workflow_name);
CREATE INDEX idx_workflows_tags ON workflows USING GIN(tags);
```

#### 2. workflow_steps 表（工作流步骤表）
```sql
CREATE TABLE workflow_steps (
    -- 基础字段
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    workflow_id UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,

    -- 步骤标识
    step_name VARCHAR(255) NOT NULL,     -- Argo中的步骤名称
    display_name VARCHAR(255),
    step_order INT NOT NULL,             -- 执行顺序

    -- 步骤类型和来源
    step_type VARCHAR(50) NOT NULL,      -- 'atomic', 'template', 'container', 'dag'
    atomic_step_id VARCHAR(255),         -- 原子步骤ID（如果来自原子步骤库）

    -- Argo节点关联
    argo_node_id VARCHAR(255),           -- Argo中的节点ID
    argo_template_name VARCHAR(255),     -- Argo中使用的模板名称

    -- 步骤定义
    container_spec JSONB,                -- 容器定义
    inputs JSONB,                        -- 输入定义
    outputs JSONB,                       -- 输出定义

    -- 依赖关系
    dependencies TEXT[],                 -- 依赖的步骤名称数组

    -- 状态
    status VARCHAR(50) DEFAULT 'pending',
    phase VARCHAR(50),

    -- 时间戳
    created_at TIMESTAMP DEFAULT NOW(),
    started_at TIMESTAMP,
    completed_at TIMESTAMP,

    -- 结果
    result JSONB,                        -- 步骤执行结果
    error_message TEXT,

    -- 元数据
    metadata JSONB
);

-- 索引
CREATE INDEX idx_workflow_steps_workflow ON workflow_steps(workflow_id);
CREATE INDEX idx_workflow_steps_atomic ON workflow_steps(atomic_step_id);
CREATE INDEX idx_workflow_steps_order ON workflow_steps(workflow_id, step_order);
CREATE UNIQUE INDEX idx_workflow_steps_unique ON workflow_steps(workflow_id, step_name);
```

#### 3. workflow_templates 表（工作流模板表）
```sql
CREATE TABLE workflow_templates (
    -- 基础字段
    id VARCHAR(255) PRIMARY KEY,         -- 模板ID (如 'gpu-benchmark')
    name VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    description TEXT,
    long_description TEXT,

    -- 分类
    category VARCHAR(50) NOT NULL,       -- 'benchmark', 'business-test', etc.
    type VARCHAR(50),                    -- 子分类
    version VARCHAR(50) NOT NULL,

    -- 租户（NULL表示全局模板）
    tenant_id UUID REFERENCES tenants(id),
    created_by UUID REFERENCES users(id),

    -- 模板定义
    spec JSONB NOT NULL,                 -- 模板规范
    default_parameters JSONB,            -- 默认参数
    parameter_schema JSONB,              -- 参数Schema（用于验证）

    -- 依赖的原子步骤
    atomic_steps TEXT[],                 -- 引用的原子步骤ID数组

    -- 可视化
    icon VARCHAR(50),
    color VARCHAR(50),
    visual_config JSONB,                 -- DAG可视化配置

    -- 状态
    is_public BOOLEAN DEFAULT false,
    is_verified BOOLEAN DEFAULT false,
    is_deprecated BOOLEAN DEFAULT false,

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
CREATE INDEX idx_workflow_templates_category ON workflow_templates(category);
CREATE INDEX idx_workflow_templates_public ON workflow_templates(is_public, is_verified);
CREATE INDEX idx_workflow_templates_tenant ON workflow_templates(tenant_id);
CREATE INDEX idx_workflow_templates_tags ON workflow_templates USING GIN(tags);
```

#### 4. atomic_steps 表（原子步骤定义表）
```sql
CREATE TABLE atomic_steps (
    -- 基础字段
    id VARCHAR(255) PRIMARY KEY,         -- 步骤ID (如 'gpu-memory-benchmark')
    name VARCHAR(255) NOT NULL,
    display_name VARCHAR(255),
    description TEXT,

    -- 分类
    category VARCHAR(50) NOT NULL,       -- 'benchmark', 'training', 'analysis', etc.
    version VARCHAR(50) NOT NULL,

    -- 租户（NULL表示全局步骤）
    tenant_id UUID REFERENCES tenants(id),
    created_by UUID REFERENCES users(id),

    -- 容器定义
    container_image VARCHAR(500) NOT NULL,
    container_command JSONB,
    container_args JSONB,
    container_env JSONB,

    -- 输入输出
    inputs JSONB,                        -- 参数和制品输入
    outputs JSONB,                       -- 参数和制品输出

    -- 资源需求
    resources JSONB,                     -- CPU, Memory, GPU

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
```

#### 5. template_step_relations 表（模板-步骤关系表）
```sql
CREATE TABLE template_step_relations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    template_id VARCHAR(255) NOT NULL REFERENCES workflow_templates(id) ON DELETE CASCADE,
    atomic_step_id VARCHAR(255) NOT NULL REFERENCES atomic_steps(id) ON DELETE CASCADE,

    -- 在模板中的使用方式
    step_name VARCHAR(255) NOT NULL,     -- 在模板DAG中的步骤名称
    step_order INT NOT NULL,             -- 执行顺序

    -- 参数映射
    parameter_mapping JSONB,             -- 模板参数到步骤参数的映射

    -- 依赖关系
    dependencies TEXT[],                 -- 依赖的其他步骤

    created_at TIMESTAMP DEFAULT NOW()
);

-- 索引
CREATE INDEX idx_template_step_template ON template_step_relations(template_id);
CREATE INDEX idx_template_step_atomic ON template_step_relations(atomic_step_id);
CREATE UNIQUE INDEX idx_template_step_unique ON template_step_relations(template_id, step_name);
```

---

## 核心工具函数设计

### 1. Argo 映射器 (utils/argo/mapper.go)

```go
package argo

import (
    "encoding/json"
    "fmt"
)

// WorkflowToArgo 将数据库工作流转换为Argo Workflow
func WorkflowToArgo(workflow *models.Workflow, steps []*models.WorkflowStep) (map[string]interface{}, error) {
    spec := make(map[string]interface{})

    // 从workflow.spec解析基础结构
    if err := json.Unmarshal([]byte(workflow.Spec), &spec); err != nil {
        return nil, fmt.Errorf("failed to parse workflow spec: %w", err)
    }

    // 如果spec中没有templates，从steps构建
    if _, exists := spec["templates"]; !exists {
        templates, err := BuildTemplatesFromSteps(steps)
        if err != nil {
            return nil, err
        }
        spec["templates"] = templates
    }

    // 构建完整的Argo Workflow对象
    argoWorkflow := map[string]interface{}{
        "apiVersion": "argoproj.io/v1alpha1",
        "kind":       "Workflow",
        "metadata": map[string]interface{}{
            "name":      workflow.ArgoWorkflowName,
            "namespace": workflow.ArgoNamespace,
            "labels": map[string]string{
                "cogninexus.io/workflow-id": workflow.ID,
                "cogninexus.io/tenant-id":   workflow.TenantID,
                "cogninexus.io/source-type": workflow.SourceType,
            },
        },
        "spec": spec,
    }

    return argoWorkflow, nil
}

// ArgoToWorkflow 将Argo Workflow状态同步回数据库
func ArgoToWorkflow(argoWorkflow map[string]interface{}, workflow *models.Workflow) error {
    // 提取status
    status, ok := argoWorkflow["status"].(map[string]interface{})
    if !ok {
        return fmt.Errorf("invalid argo workflow status")
    }

    // 更新工作流状态
    if phase, ok := status["phase"].(string); ok {
        workflow.Phase = phase
        workflow.Status = MapArgoPhaseToStatus(phase)
    }

    // 更新时间戳
    if startedAt, ok := status["startedAt"].(string); ok {
        workflow.StartedAt = ParseTime(startedAt)
    }

    if finishedAt, ok := status["finishedAt"].(string); ok {
        workflow.CompletedAt = ParseTime(finishedAt)
    }

    return nil
}

// BuildTemplatesFromSteps 从步骤构建Argo模板列表
func BuildTemplatesFromSteps(steps []*models.WorkflowStep) ([]map[string]interface{}, error) {
    templates := make([]map[string]interface{}, 0)
    dagTasks := make([]map[string]interface{}, 0)

    // 为每个步骤创建模板
    for _, step := range steps {
        template, err := StepToArgoTemplate(step)
        if err != nil {
            return nil, err
        }
        templates = append(templates, template)

        // 创建DAG任务引用
        dagTask := map[string]interface{}{
            "name":     step.StepName,
            "template": step.ArgoTemplateName,
        }

        if len(step.Dependencies) > 0 {
            dagTask["dependencies"] = step.Dependencies
        }

        dagTasks = append(dagTasks, dagTask)
    }

    // 创建主DAG模板
    mainTemplate := map[string]interface{}{
        "name": "main",
        "dag": map[string]interface{}{
            "tasks": dagTasks,
        },
    }

    // 主模板放在最前面
    allTemplates := []map[string]interface{}{mainTemplate}
    allTemplates = append(allTemplates, templates...)

    return allTemplates, nil
}

// StepToArgoTemplate 将工作流步骤转换为Argo模板
func StepToArgoTemplate(step *models.WorkflowStep) (map[string]interface{}, error) {
    template := map[string]interface{}{
        "name": step.ArgoTemplateName,
    }

    // 添加inputs
    if step.Inputs != nil {
        template["inputs"] = step.Inputs
    }

    // 添加outputs
    if step.Outputs != nil {
        template["outputs"] = step.Outputs
    }

    // 添加容器定义
    if step.ContainerSpec != nil {
        template["container"] = step.ContainerSpec
    }

    return template, nil
}

// MapArgoPhaseToStatus 映射Argo phase到工作流status
func MapArgoPhaseToStatus(phase string) string {
    switch phase {
    case "Pending":
        return "pending"
    case "Running":
        return "running"
    case "Succeeded":
        return "succeeded"
    case "Failed":
        return "failed"
    case "Error":
        return "error"
    default:
        return "unknown"
    }
}
```

### 2. 模板解析器 (utils/template/parser.go)

```go
package template

import (
    "fmt"
)

// TemplateResolver 模板解析器
type TemplateResolver struct {
    templateRepo  repositories.TemplateRepository
    atomicRepo    repositories.AtomicStepRepository
    relationRepo  repositories.RelationRepository
}

// ResolveTemplate 解析模板，返回完整的步骤列表
func (r *TemplateResolver) ResolveTemplate(templateID string, params map[string]interface{}) ([]*models.WorkflowStep, error) {
    // 1. 获取模板
    template, err := r.templateRepo.GetByID(templateID)
    if err != nil {
        return nil, fmt.Errorf("template not found: %w", err)
    }

    // 2. 获取模板引用的所有原子步骤关系
    relations, err := r.relationRepo.GetByTemplateID(templateID)
    if err != nil {
        return nil, fmt.Errorf("failed to get template relations: %w", err)
    }

    // 3. 按顺序构建步骤
    steps := make([]*models.WorkflowStep, 0, len(relations))

    for _, rel := range relations {
        // 获取原子步骤定义
        atomicStep, err := r.atomicRepo.GetByID(rel.AtomicStepID)
        if err != nil {
            return nil, fmt.Errorf("atomic step not found: %s", rel.AtomicStepID)
        }

        // 应用参数映射
        stepParams := r.ApplyParameterMapping(params, rel.ParameterMapping)

        // 构建工作流步骤
        step := &models.WorkflowStep{
            StepName:         rel.StepName,
            DisplayName:      atomicStep.DisplayName,
            StepOrder:        rel.StepOrder,
            StepType:         "atomic",
            AtomicStepID:     atomicStep.ID,
            ArgoTemplateName: fmt.Sprintf("%s-template", rel.StepName),
            ContainerSpec:    r.BuildContainerSpec(atomicStep, stepParams),
            Inputs:           atomicStep.Inputs,
            Outputs:          atomicStep.Outputs,
            Dependencies:     rel.Dependencies,
        }

        steps = append(steps, step)
    }

    return steps, nil
}

// ApplyParameterMapping 应用参数映射
func (r *TemplateResolver) ApplyParameterMapping(
    templateParams map[string]interface{},
    mapping map[string]interface{},
) map[string]interface{} {
    stepParams := make(map[string]interface{})

    if mapping == nil {
        return templateParams
    }

    // 映射格式: {"step_param": "{{template_param}}"}
    for stepParam, templateParamExpr := range mapping {
        if expr, ok := templateParamExpr.(string); ok {
            // 解析 {{param_name}} 表达式
            if paramName := parseExpression(expr); paramName != "" {
                if value, exists := templateParams[paramName]; exists {
                    stepParams[stepParam] = value
                }
            }
        }
    }

    return stepParams
}

// BuildContainerSpec 构建容器规范
func (r *TemplateResolver) BuildContainerSpec(
    atomicStep *models.AtomicStep,
    params map[string]interface{},
) map[string]interface{} {
    spec := map[string]interface{}{
        "image":   atomicStep.ContainerImage,
        "command": atomicStep.ContainerCommand,
        "args":    atomicStep.ContainerArgs,
    }

    // 环境变量参数化
    if atomicStep.ContainerEnv != nil {
        env := r.ParameterizeEnv(atomicStep.ContainerEnv, params)
        spec["env"] = env
    }

    return spec
}

// parseExpression 解析 {{param_name}} 表达式
func parseExpression(expr string) string {
    if len(expr) > 4 && expr[:2] == "{{" && expr[len(expr)-2:] == "}}" {
        return expr[2 : len(expr)-2]
    }
    return ""
}
```

### 3. 工作流构建器 (modules/builder/from_template.go)

```go
package builder

import (
    "fmt"
    "github.com/google/uuid"
)

// TemplateWorkflowBuilder 从模板构建工作流
type TemplateWorkflowBuilder struct {
    resolver      *template.TemplateResolver
    argoMapper    *argo.Mapper
    workflowRepo  repositories.WorkflowRepository
    stepRepo      repositories.StepRepository
}

// Build 构建工作流
func (b *TemplateWorkflowBuilder) Build(
    ctx context.Context,
    req *BuildRequest,
) (*models.Workflow, error) {
    // 1. 解析模板，获取步骤列表
    steps, err := b.resolver.ResolveTemplate(req.TemplateID, req.Parameters)
    if err != nil {
        return nil, fmt.Errorf("failed to resolve template: %w", err)
    }

    // 2. 创建工作流记录
    workflow := &models.Workflow{
        ID:               uuid.New().String(),
        Name:             req.WorkflowName,
        DisplayName:      req.DisplayName,
        TenantID:         req.TenantID,
        UserID:           req.UserID,
        WorkflowType:     "template",
        SourceType:       "workflow_template",
        SourceID:         req.TemplateID,
        ArgoWorkflowName: generateArgoName(req.WorkflowName),
        ArgoNamespace:    "argo",
        Status:           "pending",
        Parameters:       req.Parameters,
        LoopConfig:       req.LoopConfig,
    }

    // 3. 为每个步骤设置workflow_id
    for _, step := range steps {
        step.WorkflowID = workflow.ID
        step.ID = uuid.New().String()
    }

    // 4. 构建Argo Workflow Spec
    argoSpec, err := b.argoMapper.BuildSpec(workflow, steps)
    if err != nil {
        return nil, fmt.Errorf("failed to build argo spec: %w", err)
    }
    workflow.Spec = argoSpec

    // 5. 保存到数据库（事务）
    tx, err := b.workflowRepo.BeginTx(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback()

    if err := b.workflowRepo.CreateWithTx(tx, workflow); err != nil {
        return nil, err
    }

    if err := b.stepRepo.BatchCreateWithTx(tx, steps); err != nil {
        return nil, err
    }

    if err := tx.Commit(); err != nil {
        return nil, err
    }

    return workflow, nil
}

// BuildRequest 构建请求
type BuildRequest struct {
    TemplateID  string
    WorkflowName string
    DisplayName string
    TenantID    string
    UserID      string
    Parameters  map[string]interface{}
    LoopConfig  map[string]interface{}
}
```

---

## 自动解析逻辑

### 1. 模板注册时自动解析依赖

```go
// RegisterTemplate 注册模板时自动解析原子步骤依赖
func (s *TemplateService) RegisterTemplate(template *models.WorkflowTemplate) error {
    // 1. 解析spec，提取引用的原子步骤
    atomicSteps, err := s.extractAtomicStepsFromSpec(template.Spec)
    if err != nil {
        return err
    }

    // 2. 验证所有原子步骤都存在
    for _, stepID := range atomicSteps {
        if _, err := s.atomicRepo.GetByID(stepID); err != nil {
            return fmt.Errorf("atomic step not found: %s", stepID)
        }
    }

    // 3. 保存模板
    template.AtomicSteps = atomicSteps
    if err := s.templateRepo.Create(template); err != nil {
        return err
    }

    // 4. 创建关系记录
    for order, stepInfo := range s.parseDAGTasks(template.Spec) {
        relation := &models.TemplateStepRelation{
            TemplateID:       template.ID,
            AtomicStepID:     stepInfo.StepDefID,
            StepName:         stepInfo.Name,
            StepOrder:        order,
            ParameterMapping: stepInfo.ParamMapping,
            Dependencies:     stepInfo.Dependencies,
        }
        if err := s.relationRepo.Create(relation); err != nil {
            return err
        }
    }

    return nil
}
```

### 2. 工作流执行时自动同步

```go
// SyncFromArgo 从Argo同步工作流状态
func (s *WorkflowService) SyncFromArgo(ctx context.Context, workflowID string) error {
    // 1. 获取数据库记录
    workflow, err := s.workflowRepo.GetByID(workflowID)
    if err != nil {
        return err
    }

    // 2. 获取Argo状态
    argoWorkflow, err := s.argoClient.Get(workflow.ArgoWorkflowName, workflow.ArgoNamespace)
    if err != nil {
        return err
    }

    // 3. 更新工作流状态
    if err := argo.ArgoToWorkflow(argoWorkflow, workflow); err != nil {
        return err
    }

    // 4. 更新步骤状态
    steps, err := s.stepRepo.GetByWorkflowID(workflowID)
    if err != nil {
        return err
    }

    argoNodes := argoWorkflow["status"].(map[string]interface{})["nodes"]
    for _, step := range steps {
        if nodeData, exists := argoNodes[step.ArgoNodeID]; exists {
            s.updateStepFromArgoNode(step, nodeData)
        }
    }

    // 5. 批量更新数据库
    tx, _ := s.workflowRepo.BeginTx(ctx)
    defer tx.Rollback()

    s.workflowRepo.UpdateWithTx(tx, workflow)
    s.stepRepo.BatchUpdateWithTx(tx, steps)

    return tx.Commit()
}
```

---

## API路由设计

```go
// 工作流管理
v1.POST("/workflows", workflowModule.Create)              // 创建工作流（通用）
v1.POST("/workflows/from-template", templateBuilder.Build) // 从模板创建
v1.POST("/workflows/from-atomic", atomicBuilder.Build)     // 从原子步骤创建
v1.POST("/workflows/from-dag", dagBuilder.Build)           // 从DAG创建
v1.GET("/workflows", workflowModule.List)
v1.GET("/workflows/:id", workflowModule.Get)
v1.PUT("/workflows/:id", workflowModule.Update)
v1.DELETE("/workflows/:id", workflowModule.Delete)
v1.GET("/workflows/:id/steps", workflowModule.GetSteps)   // 获取工作流步骤
v1.GET("/workflows/:id/dag", workflowModule.GetDAG)       // 获取DAG结构

// 模板库管理
v1.GET("/templates", templateModule.List)
v1.GET("/templates/:id", templateModule.Get)
v1.POST("/templates", templateModule.Create)              // 创建自定义模板
v1.PUT("/templates/:id", templateModule.Update)
v1.DELETE("/templates/:id", templateModule.Delete)
v1.GET("/templates/:id/steps", templateModule.GetSteps)   // 获取模板步骤

// 原子步骤库管理
v1.GET("/atomic-steps", atomicModule.List)
v1.GET("/atomic-steps/:id", atomicModule.Get)
v1.POST("/atomic-steps", atomicModule.Create)             // 创建自定义原子步骤
v1.PUT("/atomic-steps/:id", atomicModule.Update)
v1.DELETE("/atomic-steps/:id", atomicModule.Delete)

// 闭环测试
v1.POST("/workflows/:id/loop", loopModule.Start)          // 启动闭环测试
v1.GET("/workflows/:id/loop-status", loopModule.GetStatus)
```

---

## 迁移计划

### 阶段1: 数据库表创建
```sql
-- 运行新的迁移文件
migrations/008_workflow_refactoring.up.sql
```

### 阶段2: 数据迁移
```sql
-- 迁移现有工作流数据到新表结构
-- 解析现有workflow.spec，创建workflow_steps记录
```

### 阶段3: 代码重构
1. 创建utils包
2. 实现新的repositories
3. 实现各功能模块
4. 更新API路由
5. 测试验证

### 阶段4: 渐进式替换
1. 保留旧API，添加新API
2. 逐步迁移前端调用
3. 废弃旧API

---

**下一步**: 是否开始实施此重构方案？

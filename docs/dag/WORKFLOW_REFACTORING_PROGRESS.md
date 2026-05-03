# 工作流服务重构进度报告

## 更新时间
2026-05-07

## 总体进度
- ✅ 数据库设计和迁移（100%）
- ✅ 阶段1：基础设施层（90%）
- ⏳ 阶段2：核心模块（60%）
- ⏳ 阶段3：API层（0%）
- ⏳ 阶段4：数据迁移（0%）
- ⏳ 阶段5：测试（0%）

**总进度**: 约30%完成

---

## 已完成工作

### 1. 数据库设计 ✅

#### Migration 008 已成功应用
```sql
-- 新增表
✅ workflow_steps         - 工作流步骤表（22列）
✅ atomic_steps           - 原子步骤定义表（26列）
✅ template_step_relations - 模板步骤关系表
✅ workflow_hierarchy      - 工作流层级视图

-- 增强现有表
✅ workflows              - 新增10个字段（workflow_type, source_type, phase等）
✅ workflow_templates     - 新增13个字段（atomic_steps, parameter_schema等）

-- 触发器
✅ trigger_increment_template_usage    - 自动更新模板使用计数
✅ trigger_increment_atomic_step_usage - 自动更新原子步骤使用计数
```

### 2. 基础设施层（Utils & Repositories）✅

#### 已创建文件

**Utils包**:
```
pkg/utils/
├── argo/
│   └── mapper.go              ✅ Argo工作流映射工具
├── template/
│   └── resolver.go            ✅ 模板解析和参数替换
└── db/
    └── transaction.go         ✅ 事务管理器
```

**核心功能**:
- `argo.WorkflowToArgo()` - 数据库工作流转Argo Workflow
- `argo.ArgoToWorkflow()` - Argo状态同步到数据库
- `argo.BuildTemplatesFromSteps()` - 步骤转Argo模板
- `template.ResolveTemplate()` - 智能模板解析（支持工作流模板和原子步骤）
- `template.ApplyParameterMapping()` - 参数映射
- `db.WithTransaction()` - 事务自动管理

**Repositories包**:
```
internal/workflow/repositories/
├── workflow_repo.go           ✅ 工作流数据访问
├── step_repo.go               ✅ 步骤数据访问
└── atomic_step_repo.go        ✅ 原子步骤数据访问
```

**接口实现**:
- WorkflowRepository - 支持CRUD + 事务 + 高级过滤
- StepRepository - 批量操作 + 事务支持
- AtomicStepRepository - Upsert支持（用于同步）

### 3. 核心模块 ⏳

#### Builder模块 ✅
```
internal/workflow/modules/builder/
├── base_builder.go            ✅ 基础构建器（公共功能）
├── from_template.go           ✅ 从工作流模板创建
└── from_atomic.go             ✅ 从原子步骤创建
```

**功能**:
- 从工作流模板库创建完整工作流
- 从原子步骤库创建单步工作流
- 自动生成Argo Workflow规范
- 事务性保存（工作流+步骤）
- 参数和闭环配置存储

#### Atomic Step模块 ✅
```
internal/workflow/modules/atomic_step/
└── sync_service.go            ✅ 原子步骤同步服务
```

**功能**:
- 从代码注册表同步原子步骤到数据库
- 支持多类别（benchmark, training, analysis等）
- Upsert机制（自动更新版本）
- 详细日志记录

---

## 进行中工作

### 阶段2：核心模块（剩余40%）

#### 待完成
1. ⏳ **模板同步模块**
   ```
   internal/workflow/modules/template/
   ├── sync_service.go          - 模板同步服务
   └── relation_builder.go      - 构建模板-步骤关系
   ```

   **需要实现**:
   - 从GlobalRegistry同步工作流模板
   - 解析模板Spec，提取引用的原子步骤
   - 创建template_step_relations记录
   - 自动更新模板的atomic_steps数组

2. ⏳ **DAG构建器**
   ```
   internal/workflow/modules/builder/
   └── from_dag.go              - 从DAG定义创建工作流
   ```

---

## 下一步计划

### 立即任务（今天完成）
1. **完成模板同步模块**
   - 创建`template/sync_service.go`
   - 实现从GlobalRegistry的同步逻辑
   - 解析YAML提取原子步骤引用

2. **创建template_repo.go**
   - WorkflowTemplateRepository接口
   - CRUD操作
   - Upsert支持

3. **创建relation_repo.go**
   - TemplateStepRelationRepository接口
   - 批量创建关系记录

### 短期任务（2-3天）
1. **阶段3：API层**
   - 创建v2 API路由
   - 实现workflow_handler.go
   - 实现template_handler.go
   - 实现atomic_step_handler.go
   - 实现builder_handler.go

2. **v1兼容层**
   - 修改现有loop_service调用新builder
   - 保持API向后兼容

### 中期任务（1周）
1. **阶段4：数据迁移**
   - 服务启动时自动同步原子步骤
   - 服务启动时自动同步模板
   - 迁移现有工作流数据

2. **阶段5：测试**
   - 单元测试（70%覆盖率目标）
   - 集成测试
   - 性能测试

---

## 技术亮点

### 1. 智能模板识别
```go
// pkg/utils/template/resolver.go
func (r *TemplateResolver) ResolveTemplate(templateID string, params map[string]interface{}) ([]*models.WorkflowStep, error) {
    // 优先尝试工作流模板库
    workflowTemplate, err := template.GlobalRegistry.Get(templateID)
    if err == nil {
        return r.resolveFromWorkflowTemplate(workflowTemplate, params)
    }

    // 回退到原子步骤库
    atomicStep, err := template.GetAtomicStep(templateID)
    if err != nil {
        return nil, fmt.Errorf("template not found in either library: %s", templateID)
    }

    return r.resolveFromAtomicStep(atomicStep, params)
}
```

### 2. 事务管理
```go
// internal/workflow/modules/builder/base_builder.go
func (b *BaseBuilder) CreateWorkflowWithSteps(ctx context.Context, workflow *models.Workflow, steps []*models.WorkflowStep) error {
    tx, err := b.db.BeginTx(ctx, nil)
    defer tx.Rollback()

    // 创建工作流
    b.workflowRepo.CreateWithTx(tx, workflow)

    // 批量创建步骤
    b.stepRepo.BatchCreateWithTx(tx, steps)

    return tx.Commit()
}
```

### 3. Argo映射
```go
// pkg/utils/argo/mapper.go
func WorkflowToArgo(workflow *models.Workflow, steps []*models.WorkflowStep) (map[string]interface{}, error) {
    // 构建Argo Workflow规范
    spec := map[string]interface{}{
        "apiVersion": "argoproj.io/v1alpha1",
        "kind": "Workflow",
        "metadata": {...},
        "spec": {
            "entrypoint": "main",
            "templates": BuildTemplatesFromSteps(steps),
        },
    }
    return spec, nil
}
```

---

## 架构优势

### 模块化设计
- ✅ **独立模块**: builder, atomic_step, template各自独立
- ✅ **无相互影响**: 模块间通过接口通信
- ✅ **可复用工具**: utils包提供共享功能

### 数据驱动
- ✅ **数据库为中心**: 所有关系通过数据库维护
- ✅ **代码-数据同步**: 自动同步注册表到数据库
- ✅ **实时关系**: 通过视图查询层级关系

### 向后兼容
- ✅ **保留v1 API**: 现有API继续工作
- ✅ **智能识别**: 自动判断模板来源
- ✅ **渐进迁移**: 逐步迁移到新架构

---

## 风险和缓解

### 当前风险
1. **性能**: 多表JOIN可能影响查询性能
   - **缓解**: 使用视图预聚合，添加索引

2. **数据一致性**: 代码和数据库同步可能失败
   - **缓解**: 服务启动时自动同步，记录失败日志

3. **迁移复杂度**: 现有数据迁移可能出错
   - **缓解**: 先备份，分批迁移，验证每批

---

## 统计数据

### 代码量
- 新增Go文件: 11个
- 新增代码行数: ~1500行
- 数据库表: 3个新表 + 2个增强表

### 测试覆盖
- 当前覆盖率: 0%（尚未编写测试）
- 目标覆盖率: 70%

---

## 下一次更新
预计明天（2026-05-08）完成模板同步模块和API层设计

---

**文档版本**: v1.0.0
**最后更新**: 2026-05-07
**负责人**: Claude Sonnet 4.5

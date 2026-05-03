# Workflow DAG Implementation Guide

## 概述

本文档介绍CogniNexus工作流DAG（有向无环图）功能的实现和使用方法。该功能允许用户通过可视化拖拽方式创建、编辑和监控工作流，实现复杂的并行和串行任务编排。

## 功能特性

### 1. 可视化DAG编辑器 ✅

**功能描述**：基于React Flow的可视化工作流编辑器

**核心组件**：
- `WorkflowDAGEditor` - 主编辑器组件 (`web/src/components/WorkflowDAGEditor/index.tsx`)
- `StepLibrary` - 步骤库侧边栏 (`web/src/components/WorkflowDAGEditor/StepLibrary.tsx`)
- `StepNode` - 节点可视化组件 (`web/src/components/WorkflowDAGEditor/StepNode.tsx`)
- `NodeConfigPanel` - 节点参数配置面板 (`web/src/components/WorkflowDAGEditor/NodeConfigPanel.tsx`)

**使用方法**：
1. 从左侧步骤库拖拽步骤到画布
2. 通过拖拽连接节点建立依赖关系
3. 点击节点配置参数
4. 点击"Auto Layout"自动整理布局
5. 点击"Save & Submit"保存并提交工作流

**支持的功能**：
- 拖拽式节点添加
- 可视化连接编辑
- 自动布局优化
- 节点参数配置
- 实时验证（检测循环依赖）

### 2. 自定义步骤管理 ✅

**功能描述**：创建和管理可复用的工作流步骤定义

**后端实现**：
- `StepManager` - 步骤定义管理器 (`internal/workflow/step_manager.go`)
- `StepHandler` - 步骤HTTP处理器 (`internal/workflow/step_handler.go`)

**数据库表**：`workflow_step_definitions`

**步骤定义包含**：
- 基本信息（名称、类型、分类、图标）
- 容器配置（镜像、命令、参数）
- 参数定义（类型、默认值、是否必需）
- 输出定义（类型、路径）
- 资源需求（CPU、内存、GPU）

**预置步骤类型**：
- **Training**: PyTorch训练、TensorFlow训练
- **Testing**: GPU基准测试、模型性能测试
- **Preprocessing**: 数据预处理
- **Analysis**: 模型评估、结果收集

**API接口**：
```
POST   /api/v1/workflow/steps          # 创建步骤定义
GET    /api/v1/workflow/steps          # 列出步骤定义
GET    /api/v1/workflow/steps/:id      # 获取步骤详情
PUT    /api/v1/workflow/steps/:id      # 更新步骤定义
DELETE /api/v1/workflow/steps/:id      # 删除步骤定义
```

### 3. 工作流执行与监控 ✅

**功能描述**：实时监控工作流执行状态和DAG可视化

**核心组件**：
- `WorkflowDAGViewer` - DAG查看器 (`web/src/components/WorkflowDAGViewer/index.tsx`)
- `LogViewer` - 日志查看器 (`web/src/components/WorkflowDAGViewer/LogViewer.tsx`)
- `WorkflowMonitorPage` - 监控页面 (`web/src/app/dashboard/workflows/monitor/page.tsx`)

**监控功能**：
- 实时状态更新（每5秒自动刷新）
- 节点状态可视化（Pending/Running/Succeeded/Failed）
- 点击节点查看详细信息
- 实时日志流（WebSocket）
- 历史日志查看
- 执行统计（总数、运行中、成功、失败、成功率）

**节点状态说明**：
- `Pending` - 等待执行（灰色）
- `Running` - 执行中（蓝色，旋转图标）
- `Succeeded` - 成功完成（绿色）
- `Failed` - 执行失败（红色）

**日志查看功能**：
- 实时日志流式传输
- 历史日志查询
- 日志搜索过滤
- 日志下载导出
- 自动滚动控制

### 4. 工作流分析与优化 ✅

**功能描述**：AI驱动的工作流结果分析和优化建议

**后端服务**：
- `AnalysisService` - 分析服务 (`internal/workflow/analysis_service.go`)
- `AnalysisHandler` - 分析HTTP处理器 (`internal/workflow/analysis_handler.go`)

**数据库表**：
- `workflow_analysis_results` - 分析结果
- `workflow_standards_comparisons` - 标准对比
- `workflow_optimization_suggestions` - 优化建议

**分析功能**：

#### 4.1 性能分析
```json
{
  "performance_score": 85,
  "performance_level": "good",
  "issues": [
    {
      "severity": "warning",
      "category": "performance",
      "description": "Training step took longer than expected",
      "impact": "Increased execution time by 15%"
    }
  ],
  "recommendations": [
    "Consider increasing batch size to improve GPU utilization",
    "Enable mixed precision training to speed up training"
  ]
}
```

#### 4.2 标准对比
与行业标准（如MLPerf）对比：
```json
{
  "standard_name": "MLPerf Training v3.0",
  "comparisons": [
    {
      "metric": "Training Time (ResNet-50)",
      "your_value": 120.0,
      "standard_value": 100.0,
      "percentage": 83.3,
      "status": "below"
    }
  ],
  "overall_grade": "B"
}
```

#### 4.3 AI优化建议
```json
{
  "suggestions": [
    {
      "priority": "high",
      "category": "performance",
      "title": "Enable Mixed Precision Training",
      "description": "Use FP16 for faster training with minimal accuracy loss",
      "rationale": "Mixed precision can provide 2-3x speedup..."
    }
  ],
  "implementation_plan": [
    {
      "step": 1,
      "action": "Enable Mixed Precision",
      "description": "Add --fp16 flag to training command",
      "effort": "low"
    }
  ],
  "estimated_improvement": {
    "performance_gain": "2.5x faster",
    "cost_reduction": "65%"
  }
}
```

**API接口**：
```
POST /api/v1/workflows/:id/analyze            # 执行工作流分析
GET  /api/v1/workflows/:id/analysis           # 获取分析结果
POST /api/v1/workflows/:id/compare-standards  # 与标准对比
POST /api/v1/workflows/:id/optimize           # 获取优化建议
```

## 架构设计

### 前端架构

```
web/src/
├── components/
│   ├── WorkflowDAGEditor/
│   │   ├── index.tsx              # 主编辑器
│   │   ├── StepNode.tsx           # 节点组件
│   │   ├── StepLibrary.tsx        # 步骤库
│   │   └── NodeConfigPanel.tsx    # 配置面板
│   └── WorkflowDAGViewer/
│       ├── index.tsx              # DAG查看器
│       └── LogViewer.tsx          # 日志查看器
├── app/dashboard/workflows/
│   ├── page.tsx                   # 工作流创建页
│   └── monitor/page.tsx           # 监控页面
└── services/
    ├── stepService.ts             # 步骤API服务
    └── workflowService.ts         # 工作流API服务
```

### 后端架构

```
internal/workflow/
├── step_manager.go          # 步骤定义管理
├── step_handler.go          # 步骤HTTP处理
├── service.go               # 工作流业务逻辑
├── handler.go               # 工作流HTTP处理
├── logs_handler.go          # 日志处理
├── analysis_service.go      # 分析服务
├── analysis_handler.go      # 分析HTTP处理
└── argo_client.go           # Argo Workflows集成
```

### 数据流

```
用户操作 → React Flow编辑器 → DAG结构 → 后端验证 → Argo Workflow Spec → Kubernetes执行
                                                    ↓
状态同步 ← Argo Workflows ← 节点执行 ← Pod调度 ← Kubernetes
    ↓
前端实时更新 ← WebSocket日志流 ← 节点日志
```

## 使用示例

### 示例1：创建PyTorch训练工作流

1. **打开DAG编辑器**
   - 访问 `/dashboard/workflows`
   - 点击"DAG编辑器"标签

2. **添加步骤**
   - 从左侧拖拽"Data Preprocessing"到画布
   - 拖拽"PyTorch Training"到画布
   - 拖拽"Model Evaluation"到画布

3. **建立依赖**
   - 连接 Data Preprocessing → PyTorch Training
   - 连接 PyTorch Training → Model Evaluation

4. **配置参数**
   - 点击"PyTorch Training"节点
   - 配置参数：
     ```json
     {
       "epochs": 10,
       "batch_size": 32,
       "learning_rate": 0.001
     }
     ```

5. **提交工作流**
   - 输入工作流名称："ResNet-50 Training"
   - 点击"Save & Submit"

6. **监控执行**
   - 切换到"工作流状态"标签
   - 点击"View DAG"查看实时状态

### 示例2：创建并行训练工作流

创建一个包含并行步骤的工作流：

```
       开始
        |
    数据准备
     /    \
  训练-1  训练-2  (并行执行)
     \    /
      验证
        |
      部署
```

1. 添加节点并建立如下连接：
   - 数据准备 → 训练-1
   - 数据准备 → 训练-2
   - 训练-1 → 验证
   - 训练-2 → 验证
   - 验证 → 部署

2. 系统会自动检测并行关系，训练-1和训练-2将并行执行

### 示例3：分析工作流性能

1. **等待工作流完成**
   - 在监控页面等待工作流状态变为"Succeeded"

2. **触发分析**
   ```bash
   curl -X POST http://localhost:8081/api/v1/workflows/{workflow_id}/analyze \
     -H "Content-Type: application/json" \
     -d '{"llm_provider": "ollama-granite"}'
   ```

3. **查看分析结果**
   ```bash
   curl http://localhost:8081/api/v1/workflows/{workflow_id}/analysis
   ```

4. **获取优化建议**
   ```bash
   curl -X POST http://localhost:8081/api/v1/workflows/{workflow_id}/optimize \
     -H "Content-Type: application/json" \
     -d '{"llm_provider": "ollama-granite"}'
   ```

## 技术栈

### 前端
- **React Flow** - DAG可视化库
- **Ant Design** - UI组件库
- **TypeScript** - 类型安全
- **Dagre** - 自动布局算法

### 后端
- **Go** - 主编程语言
- **Gin** - HTTP框架
- **PostgreSQL** - 数据库
- **Argo Workflows** - 工作流引擎
- **Kubernetes** - 容器编排

## 最佳实践

### 1. 工作流设计
- **模块化**：将复杂工作流分解为可复用的步骤
- **并行化**：识别可并行执行的步骤以提高效率
- **容错性**：为关键步骤添加重试机制
- **监控**：添加适当的输出和日志记录

### 2. 资源配置
- **GPU分配**：根据模型大小合理配置GPU数量
- **内存设置**：预留足够内存避免OOM
- **超时设置**：为长时间运行的任务设置合理超时

### 3. 参数调优
- **批量大小**：根据GPU内存调整
- **学习率**：使用学习率调度器
- **检查点**：定期保存模型检查点

## 故障排查

### 常见问题

**Q1: 节点一直处于Pending状态**
- 检查GPU资源是否可用
- 验证镜像是否可访问
- 查看Pod事件日志

**Q2: 工作流创建失败**
- 检查DAG是否有循环依赖
- 验证步骤定义是否存在
- 查看后端日志错误信息

**Q3: 日志无法加载**
- 确认Argo Workflows服务正常
- 检查WebSocket连接状态
- 验证节点ID正确性

## 未来增强

- [ ] 拖拽式条件分支支持
- [ ] 工作流模板导入/导出
- [ ] 参数化工作流（模板变量）
- [ ] 实时性能指标图表
- [ ] 工作流版本管理
- [ ] 多工作流对比分析
- [ ] 自动化参数调优
- [ ] 工作流推荐引擎

## 参考资料

- [Argo Workflows文档](https://argoproj.github.io/argo-workflows/)
- [React Flow文档](https://reactflow.dev/)
- [Kubernetes文档](https://kubernetes.io/docs/)
- [MLPerf基准测试](https://mlcommons.org/en/training-normal-21/)

---

**最后更新**: 2026-05-05
**版本**: v1.0.0

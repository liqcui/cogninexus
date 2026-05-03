# 模板DAG加载支持说明

**版本**: 1.0
**日期**: 2026-05-05

---

## 问题

当在DAG编辑器中点击"加载 → 从模板加载"并选择模板时，提示：

```
⚠️ 此模板暂不支持直接加载，请使用向导创建工作流
```

---

## 原因

当前后端返回的模板是**参数化模板**，只包含：
- 参数定义 (`parameters`)
- 元数据 (`name`, `description`, `category`等)
- 向导配置 (`wizard_config`)

**但不包含**：
- DAG结构 (`dag`)
- 节点定义 (`nodes`)
- 边定义 (`edges`)

DAG编辑器需要完整的DAG结构才能直接加载到画布上。

---

## 什么样的模板可以加载？

模板需要包含以下结构才能被DAG编辑器直接加载：

```typescript
interface LoadableWorkflowTemplate {
  id: string;
  name: string;
  description?: string;
  category?: string;

  // ✅ 必须包含dag字段
  dag: {
    nodes: Array<{
      id: string;                    // 节点唯一ID
      step_def_id: string;           // 步骤定义ID（必须是已存在的步骤）
      name: string;                  // 节点名称
      display_name: string;          // 显示名称
      parameters?: Record<string, any>; // 节点参数
      dependencies?: string[];       // 依赖的节点ID列表
    }>;

    edges: Array<{
      source: string;                // 源节点ID
      target: string;                // 目标节点ID
    }>;
  };
}
```

---

## 示例：可加载的模板

### 示例1: 简单的训练流水线

```json
{
  "id": "simple-training-pipeline",
  "name": "简单训练流水线",
  "description": "数据准备 → 模型训练 → 模型评估",
  "category": "training",
  "dag": {
    "nodes": [
      {
        "id": "node-1",
        "step_def_id": "data-preparation",
        "name": "数据准备",
        "display_name": "准备训练数据",
        "parameters": {
          "dataset": "mnist",
          "split_ratio": 0.8
        },
        "dependencies": []
      },
      {
        "id": "node-2",
        "step_def_id": "pytorch-training",
        "name": "模型训练",
        "display_name": "PyTorch训练",
        "parameters": {
          "epochs": 10,
          "batch_size": 32,
          "learning_rate": 0.001
        },
        "dependencies": ["node-1"]
      },
      {
        "id": "node-3",
        "step_def_id": "model-evaluation",
        "name": "模型评估",
        "display_name": "评估模型性能",
        "parameters": {
          "metrics": ["accuracy", "f1_score"]
        },
        "dependencies": ["node-2"]
      }
    ],
    "edges": [
      {
        "source": "node-1",
        "target": "node-2"
      },
      {
        "source": "node-2",
        "target": "node-3"
      }
    ]
  }
}
```

### 示例2: 并行测试流水线

```json
{
  "id": "parallel-testing-pipeline",
  "name": "并行测试流水线",
  "description": "数据准备后并行运行单元测试和集成测试",
  "category": "testing",
  "dag": {
    "nodes": [
      {
        "id": "node-1",
        "step_def_id": "data-preparation",
        "name": "数据准备",
        "display_name": "准备测试数据",
        "parameters": {},
        "dependencies": []
      },
      {
        "id": "node-2",
        "step_def_id": "unit-testing",
        "name": "单元测试",
        "display_name": "运行单元测试",
        "parameters": {
          "test_suite": "unit"
        },
        "dependencies": ["node-1"]
      },
      {
        "id": "node-3",
        "step_def_id": "integration-testing",
        "name": "集成测试",
        "display_name": "运行集成测试",
        "parameters": {
          "test_suite": "integration"
        },
        "dependencies": ["node-1"]
      },
      {
        "id": "node-4",
        "step_def_id": "test-report",
        "name": "测试报告",
        "display_name": "生成测试报告",
        "parameters": {},
        "dependencies": ["node-2", "node-3"]
      }
    ],
    "edges": [
      {
        "source": "node-1",
        "target": "node-2"
      },
      {
        "source": "node-1",
        "target": "node-3"
      },
      {
        "source": "node-2",
        "target": "node-4"
      },
      {
        "source": "node-3",
        "target": "node-4"
      }
    ]
  }
}
```

---

## 如何添加可加载模板？

### 方法1: 在数据库中创建模板（推荐）

1. **创建模板记录**

```sql
-- 插入到workflow_templates表（如果存在）
INSERT INTO workflow_templates (
  id,
  name,
  description,
  category,
  dag,
  created_at,
  updated_at
) VALUES (
  'simple-training-pipeline',
  '简单训练流水线',
  '数据准备 → 模型训练 → 模型评估',
  'training',
  '{
    "nodes": [
      {
        "id": "node-1",
        "step_def_id": "data-preparation",
        "name": "数据准备",
        "display_name": "准备训练数据",
        "parameters": {},
        "dependencies": []
      }
    ],
    "edges": []
  }'::jsonb,
  NOW(),
  NOW()
);
```

2. **确保引用的步骤定义存在**

模板中的`step_def_id`必须指向已存在的步骤定义：

```sql
-- 检查步骤是否存在
SELECT id, name FROM workflow_step_definitions
WHERE id IN ('data-preparation', 'pytorch-training', 'model-evaluation');
```

### 方法2: 扩展后端模板Registry

修改 `pkg/workflow/template/registry.go`，在模板中添加DAG字段：

```go
type WorkflowTemplate struct {
    Metadata TemplateMetadata
    // ... 其他字段

    // 添加DAG字段
    DAG *TemplateDAG `json:"dag,omitempty"`
}

type TemplateDAG struct {
    Nodes []TemplateDAGNode `json:"nodes"`
    Edges []TemplateDAGEdge `json:"edges"`
}

type TemplateDAGNode struct {
    ID          string                 `json:"id"`
    StepDefID   string                 `json:"step_def_id"`
    Name        string                 `json:"name"`
    DisplayName string                 `json:"display_name"`
    Parameters  map[string]interface{} `json:"parameters,omitempty"`
    Dependencies []string              `json:"dependencies,omitempty"`
}

type TemplateDAGEdge struct {
    Source string `json:"source"`
    Target string `json:"target"`
}
```

然后在预定义模板中添加DAG数据：

```go
// 示例：GPU Benchmark模板添加DAG
gpuBenchmark := &WorkflowTemplate{
    Metadata: TemplateMetadata{
        Name: "gpu-benchmark",
        // ... 其他元数据
    },
    DAG: &TemplateDAG{
        Nodes: []TemplateDAGNode{
            {
                ID:          "benchmark-1",
                StepDefID:   "gpu-benchmark-step",
                Name:        "GPU基准测试",
                DisplayName: "运行GPU性能测试",
                Parameters: map[string]interface{}{
                    "test_type": "all",
                    "duration":  "5m",
                },
            },
        },
        Edges: []TemplateDAGEdge{},
    },
}
```

### 方法3: 从已有工作流导出为模板

1. **创建一个工作流**
   - 使用DAG编辑器创建工作流
   - 保存并提交

2. **导出为模板**

```bash
# 通过API获取工作流DAG
curl http://localhost:8081/api/v1/workflows/{workflow_id} | jq '.dag' > template_dag.json

# 将DAG添加到模板定义中
```

3. **注册为模板**

将导出的DAG添加到模板Registry或数据库。

---

## 前端加载逻辑

当前DAG编辑器的加载逻辑位于：`web/src/components/WorkflowDAGEditor/index.tsx`

```typescript
const loadDAGFromTemplate = async (template: WorkflowTemplate) => {
  // 检查模板是否包含DAG数据
  if (!template.dag || !template.dag.nodes || template.dag.nodes.length === 0) {
    message.warning('此模板暂不支持直接加载，请使用向导创建工作流');
    return;
  }

  // 加载步骤定义
  for (const node of template.dag.nodes) {
    const stepDef = await stepService.getStep(node.step_def_id);
    // ... 创建React Flow节点
  }

  // 创建边
  template.dag.edges.forEach(edge => {
    // ... 创建React Flow边
  });

  // 自动布局
  // ... 应用Dagre布局算法
};
```

**关键要求**：
1. ✅ `template.dag` 必须存在
2. ✅ `template.dag.nodes` 必须是非空数组
3. ✅ 每个node的`step_def_id`必须对应已存在的步骤定义

---

## 快速测试方案

如果想快速测试模板加载功能，可以：

### 选项A: 修改现有模板（临时测试）

修改 `internal/workflow/api/catalog_handler.go`，在返回模板时临时添加DAG数据：

```go
func (h *CatalogHandler) ListAllTemplates(c *gin.Context) {
    // ... 获取模板列表

    // 为第一个模板临时添加DAG（仅测试用）
    if len(allTemplates) > 0 {
        allTemplates[0].DAG = &template.TemplateDAG{
            Nodes: []template.TemplateDAGNode{
                {
                    ID:          "test-node-1",
                    StepDefID:   "data-preparation", // 确保这个步骤存在
                    Name:        "测试节点",
                    DisplayName: "测试数据准备",
                    Parameters:  map[string]interface{}{},
                },
            },
            Edges: []template.TemplateDAGEdge{},
        }
    }

    c.JSON(http.StatusOK, gin.H{
        "templates": allTemplates,
        "total":     len(allTemplates),
    })
}
```

### 选项B: 创建一个可加载的测试模板

在数据库中手动插入一个简单的测试模板：

```sql
-- 首先检查可用的步骤定义
SELECT id, name, category FROM workflow_step_definitions LIMIT 5;

-- 创建测试模板（使用上面查到的步骤ID）
INSERT INTO workflow_templates (
  id, name, description, category, dag
) VALUES (
  'test-loadable-template',
  '可加载测试模板',
  '用于测试DAG加载功能',
  'custom',
  '{
    "nodes": [
      {
        "id": "node-1",
        "step_def_id": "data-preparation",
        "name": "步骤1",
        "display_name": "测试步骤",
        "parameters": {},
        "dependencies": []
      }
    ],
    "edges": []
  }'::jsonb
);
```

---

## 总结

**当前状态**：
- ❌ 现有7个预定义模板都是参数化模板，**没有DAG结构**
- ❌ 这些模板设计用于**向导式创建**，不支持直接加载
- ✅ 前端已正确处理这种情况，显示友好提示

**如何使模板可加载**：
1. **最简单**: 为模板添加`dag`字段，包含`nodes`和`edges`
2. **关键要求**: 节点的`step_def_id`必须指向已存在的步骤定义
3. **推荐方式**:
   - 方法1: 使用DAG编辑器创建工作流，导出为模板
   - 方法2: 在数据库中直接定义带DAG的模板
   - 方法3: 扩展后端模板Registry添加DAG字段

**下一步建议**：
1. 决定是否需要支持模板直接加载功能
2. 如果需要，选择实现方式（数据库 vs Registry）
3. 创建1-2个示例可加载模板供用户选择

---

**文档版本**: 1.0
**最后更新**: 2026-05-05
**维护者**: CogniNexus Team

# Phase 16.4: DAG可视化编辑器 - 快速开始

## 🚀 5分钟快速开始

### 1. 安装依赖

```bash
cd web
npm install
```

新增依赖会自动安装：
- `reactflow@^11.11.0` - 工作流图形编辑器
- `dagre@^0.8.5` - 自动布局算法
- `js-yaml@^4.1.0` - YAML解析
- `lodash@^4.17.21` - 工具库

### 2. 启动开发服务器

```bash
npm run dev
```

访问：http://localhost:3000

### 3. 导航到功能页面

#### 方式1：通过工作流列表
```
http://localhost:3000/dashboard/workflows
→ 点击任意工作流的"DAG"按钮 → 查看只读DAG
→ 点击"Edit"按钮 → 进入编辑器
```

#### 方式2：通过模板市场
```
http://localhost:3000/dashboard/templates
→ 浏览4个内置模板
→ 点击"Import"导入模板 → 自动跳转到编辑器
```

#### 方式3：直接访问编辑器
```
http://localhost:3000/dashboard/workflows/editor
```

---

## 📂 核心文件位置

### 组件（4个）
```
web/src/components/
├── WorkflowDAG/index.tsx          # 只读DAG可视化
├── WorkflowEditor/index.tsx       # 可视化编辑器
├── YAMLEditor/index.tsx           # YAML编辑器
└── VersionControl/index.tsx       # 版本控制
```

### 页面（2个）
```
web/src/app/dashboard/
├── templates/page.tsx             # 模板市场
└── workflows/editor/page.tsx      # 编辑器页面
```

### 工具（2个）
```
web/src/utils/
├── dagParser.ts                   # DAG数据解析
└── yamlValidator.ts               # YAML验证
```

---

## 🎯 核心功能使用

### 1. 查看工作流DAG（只读）

```typescript
import WorkflowDAG from '@/components/WorkflowDAG';

<WorkflowDAG
  workflowId="workflow-123"
  dagData={dagData}
  loading={false}
/>
```

**DAG数据格式**:
```typescript
const dagData = {
  nodes: [
    {
      id: 'node-1',
      name: 'GPU Benchmark',
      type: 'benchmark',
      status: 'Succeeded',
      startedAt: '2024-05-01T10:00:00Z',
      finishedAt: '2024-05-01T10:15:00Z',
      duration: '15m'
    }
  ],
  edges: [
    { id: 'edge-1', source: 'node-1', target: 'node-2' }
  ]
};
```

### 2. 编辑工作流（可视化编辑）

```typescript
import WorkflowEditor from '@/components/WorkflowEditor';

<WorkflowEditor
  onSave={(workflow) => {
    console.log('Generated YAML:', workflow.yaml);
  }}
  onRun={(workflow) => {
    console.log('Running workflow:', workflow);
  }}
/>
```

**操作步骤**:
1. 从左侧节点库拖拽节点到画布
2. 点击节点端点连接节点
3. 双击节点配置参数
4. 点击"View YAML"查看生成的YAML
5. 点击"Save"保存，点击"Run"运行

### 3. 编辑YAML

```typescript
import YAMLEditor from '@/components/YAMLEditor';

<YAMLEditor
  value={yamlContent}
  onChange={(newYaml) => setYamlContent(newYaml)}
  height={600}
  showValidation={true}
  autoValidate={true}
/>
```

**实时验证**:
- 输入YAML后500ms自动验证
- 显示错误/警告/建议
- 边框颜色变化（有效=绿色，无效=红色）

### 4. 版本控制

```typescript
import VersionControl from '@/components/VersionControl';

<VersionControl
  workflowId="workflow-123"
  onVersionChange={(version) => {
    console.log('Switched to version:', version.version);
  }}
  onSaveVersion={async (description) => {
    await saveVersionAPI(description);
  }}
/>
```

**操作**:
- 查看历史版本（时间轴）
- 对比两个版本（Diff）
- 恢复到历史版本（Restore）
- 收藏版本（Star）
- 保存新版本（Save Version）

---

## 🔧 工具函数使用

### DAG解析器

```typescript
import { parseArgoWorkflowToDAG, validateDAGData } from '@/utils/dagParser';

// 解析Argo Workflows格式
const dagData = parseArgoWorkflowToDAG(argoWorkflowStatus);

// 验证DAG数据
if (validateDAGData(dagData)) {
  console.log('Valid DAG data');
}
```

### YAML验证器

```typescript
import { validateWorkflowYAML, getSuggestions } from '@/utils/yamlValidator';

// 完整验证
const result = validateWorkflowYAML(yamlContent);

if (result.valid) {
  console.log('Valid workflow!');

  // 获取最佳实践建议
  const suggestions = getSuggestions(result.parsed);
  console.log('Suggestions:', suggestions);
} else {
  console.error('Errors:', result.errors);
  console.warn('Warnings:', result.warnings);
}
```

**验证结果**:
```typescript
interface ValidationResult {
  valid: boolean;
  errors: ValidationError[];
  warnings: ValidationError[];
  parsed?: any;
}

interface ValidationError {
  line?: number;
  column?: number;
  message: string;
  severity: 'error' | 'warning' | 'info';
  code?: string;
}
```

---

## 🎨 主题定制

### 节点类型和图标

在 `WorkflowDAG/index.tsx` 中修改：

```typescript
const nodeTypeIcons = {
  benchmark: <ThunderboltOutlined />,
  collect: <DatabaseOutlined />,
  analyze: <LineChartOutlined />,
  report: <FileTextOutlined />,
  custom: <YourCustomIcon />,  // 添加自定义类型
};
```

### 状态颜色方案

```typescript
const statusColors = {
  Pending: { bg: '#f0f0f0', border: '#d9d9d9', tag: 'default' },
  Running: { bg: '#e6f7ff', border: '#1890ff', tag: 'processing' },
  Succeeded: { bg: '#f6ffed', border: '#52c41a', tag: 'success' },
  Failed: { bg: '#fff2e8', border: '#fa8c16', tag: 'error' },
  CustomStatus: { bg: '#...', border: '#...', tag: '...' },  // 添加自定义状态
};
```

### 节点模板库

在 `WorkflowEditor/index.tsx` 中添加新模板：

```typescript
const nodeTemplates = [
  // 现有模板...
  {
    type: 'custom-task',
    label: 'Custom Task',
    icon: <CustomIcon />,
    color: '#9254de',
    defaultParams: {
      param1: 'value1',
      param2: 'value2'
    }
  }
];
```

---

## 📝 示例工作流YAML

### 最小工作流

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: gpu-workflow-
  namespace: default
spec:
  entrypoint: main
  templates:
    - name: main
      container:
        image: nvidia/cuda:11.8.0-base-ubuntu22.04
        command: [python]
        args: ["-c", "print('Hello GPU!')"]
        resources:
          limits:
            nvidia.com/gpu: 1
```

### DAG工作流

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: gpu-benchmark-
spec:
  entrypoint: benchmark-pipeline
  templates:
    - name: benchmark-pipeline
      dag:
        tasks:
          - name: setup
            template: setup-env

          - name: benchmark
            dependencies: [setup]
            template: run-benchmark

          - name: collect
            dependencies: [benchmark]
            template: collect-results

          - name: analyze
            dependencies: [collect]
            template: analyze-data

          - name: report
            dependencies: [analyze]
            template: generate-report

    - name: setup-env
      container:
        image: setup:latest
        command: [bash, setup.sh]

    - name: run-benchmark
      container:
        image: gpu-benchmark:latest
        command: [python, benchmark.py]
        args: ["--duration", "300"]
        resources:
          limits:
            nvidia.com/gpu: 1

    - name: collect-results
      container:
        image: result-collector:latest
        command: [python, collect.py]

    - name: analyze-data
      container:
        image: analyzer:latest
        command: [python, analyze.py]

    - name: generate-report
      container:
        image: reporter:latest
        command: [python, report.py]
```

---

## 🐛 常见问题

### Q1: 拖拽节点无效？
**A**: 检查 `onDrop` 和 `onDragOver` 事件是否正确绑定：
```typescript
<div
  onDrop={onDrop}
  onDragOver={onDragOver}
  className="react-flow-wrapper"
>
  <ReactFlow ... />
</div>
```

### Q2: YAML验证不生效？
**A**: 确保 `autoValidate={true}` 且 `showValidation={true}`：
```typescript
<YAMLEditor
  value={yamlContent}
  onChange={setYamlContent}
  showValidation={true}
  autoValidate={true}
/>
```

### Q3: 节点布局混乱？
**A**: 确保Dagre正确导入并调用 `getLayoutedElements`：
```typescript
import dagre from 'dagre';

const { nodes: layoutedNodes, edges: layoutedEdges } = getLayoutedElements(
  nodes,
  edges,
  'TB'
);
```

### Q4: 版本保存失败？
**A**: 检查 `onSaveVersion` 回调是否正确实现：
```typescript
<VersionControl
  workflowId="workflow-123"
  onSaveVersion={async (description) => {
    try {
      await fetch('/api/workflows/versions', {
        method: 'POST',
        body: JSON.stringify({ description })
      });
    } catch (error) {
      console.error('Save failed:', error);
    }
  }}
/>
```

### Q5: 模板导入后编辑器空白？
**A**: 检查localStorage是否正确设置：
```typescript
localStorage.setItem('importedTemplate', JSON.stringify({
  name: template.name,
  dagData: template.dagData,
  yaml: template.yaml
}));

// 在编辑器页面读取
const imported = JSON.parse(localStorage.getItem('importedTemplate') || '{}');
```

---

## 🔗 快速链接

### 文档
- [完整功能文档](./PHASE16.4_COMPLETE.md)
- [实施总结](./PHASE16.4_IMPLEMENTATION_SUMMARY.md)
- [组件README](./web/src/components/WorkflowDAG/README.md)

### 外部资源
- [ReactFlow文档](https://reactflow.dev/)
- [Argo Workflows文档](https://argoproj.github.io/argo-workflows/)
- [Ant Design文档](https://ant.design/)

### 源代码
- [WorkflowDAG组件](./web/src/components/WorkflowDAG/index.tsx)
- [WorkflowEditor组件](./web/src/components/WorkflowEditor/index.tsx)
- [YAML验证器](./web/src/utils/yamlValidator.ts)

---

## ✅ 检查清单

使用前确保：

- [ ] Node.js 18+ 已安装
- [ ] 依赖已安装 (`npm install`)
- [ ] 开发服务器已启动 (`npm run dev`)
- [ ] 浏览器支持（Chrome 90+/Firefox 88+/Safari 14+）
- [ ] 网络正常（加载CDN资源）

开始使用：

- [ ] 访问模板市场浏览模板
- [ ] 导入一个模板到编辑器
- [ ] 拖拽节点创建工作流
- [ ] 配置节点参数
- [ ] 查看生成的YAML
- [ ] 切换到YAML编辑器验证
- [ ] 保存版本并测试恢复

---

**享受使用 Phase 16.4 DAG可视化编辑器！** 🎉

如有问题，请查看[完整文档](./PHASE16.4_COMPLETE.md)或提交Issue。

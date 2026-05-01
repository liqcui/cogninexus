# WorkflowDAG Component

基于ReactFlow实现的Workflow DAG可视化组件。

## 功能特性

### ✅ 已实现（只读模式）

- **自动布局**: 使用Dagre算法自动排列节点
- **节点状态**: 显示Pending/Running/Succeeded/Failed状态
- **状态着色**: 根据状态自动着色节点和边
- **持续时间**: 显示每个步骤的执行时间
- **缩放控制**: 支持缩放、平移、适应视图
- **小地图**: 提供整体视图导航
- **图标映射**: 不同节点类型显示不同图标
- **多格式支持**: 支持标准DAG和Argo Workflows格式

### 🚧 待实现（编辑模式）

- **拖拽编辑**: 拖拽添加新节点
- **连线编辑**: 手动创建/删除连线
- **参数配置**: 编辑节点参数
- **模板库**: 从模板拖拽节点
- **YAML导出**: 导出为Argo Workflows YAML

## 使用方法

### 基础用法

```tsx
import WorkflowDAG from '@/components/WorkflowDAG';

<WorkflowDAG
  workflowId="my-workflow-123"
  dagData={dagData}
  loading={false}
  direction="TB"
/>
```

### 参数说明

| 参数 | 类型 | 必需 | 默认值 | 说明 |
|------|------|------|--------|------|
| workflowId | string | 是 | - | Workflow ID |
| dagData | DAGData \| ArgoWorkflowStatus | 否 | - | DAG数据 |
| loading | boolean | 否 | false | 加载状态 |
| direction | 'TB' \| 'LR' | 否 | 'TB' | 布局方向（TB=从上到下, LR=从左到右） |

### DAG数据格式

#### 标准格式

```typescript
{
  nodes: [
    {
      id: 'step1',
      name: 'Run Benchmark',
      type: 'benchmark',  // benchmark | collect | analyze | report | default
      status: 'Succeeded', // Pending | Running | Succeeded | Failed | Error | Skipped
      duration: '2m 30s',
      startedAt: '2024-01-01T10:00:00Z',
      finishedAt: '2024-01-01T10:02:30Z'
    }
  ],
  edges: [
    { from: 'step1', to: 'step2' }
  ]
}
```

#### Argo Workflows格式

组件会自动解析Argo Workflows的status对象：

```typescript
{
  phase: 'Running',
  nodes: {
    'workflow-abc-123': {
      id: 'workflow-abc-123',
      name: 'workflow-abc',
      type: 'DAG',
      phase: 'Running',
      children: ['workflow-abc-234', 'workflow-abc-345']
    },
    'workflow-abc-234': {
      id: 'workflow-abc-234',
      name: 'run-benchmark',
      templateName: 'benchmark-template',
      type: 'Pod',
      phase: 'Succeeded',
      startedAt: '2024-01-01T10:00:00Z',
      finishedAt: '2024-01-01T10:02:30Z'
    }
  }
}
```

## 节点类型

| 类型 | 图标 | 说明 |
|------|------|------|
| benchmark | 🚀 RocketOutlined | 基准测试节点 |
| collect | 📊 BarChartOutlined | 结果收集节点 |
| analyze | 🔬 ExperimentOutlined | AI分析节点 |
| report | 📄 FileTextOutlined | 报告生成节点 |
| default | ▶️ PlayCircleOutlined | 默认节点 |

## 状态映射

| 状态 | 颜色 | 图标 | 说明 |
|------|------|------|------|
| Pending | 灰色 | 🕐 ClockCircleOutlined | 等待执行 |
| Running | 蓝色 | 🔄 SyncOutlined (旋转) | 执行中 |
| Succeeded | 绿色 | ✅ CheckCircleOutlined | 成功 |
| Failed | 红色 | ❌ CloseCircleOutlined | 失败 |
| Error | 红色 | ❌ CloseCircleOutlined | 错误 |
| Skipped | 灰色 | 🕐 ClockCircleOutlined | 已跳过 |

## 布局算法

使用Dagre图布局算法，支持两种方向：

- **TB (Top-Bottom)**: 从上到下，适合顺序流程
- **LR (Left-Right)**: 从左到右，适合宽屏显示

布局参数：
- `rankdir`: 方向（TB/LR）
- `ranksep`: 层级间距（80px）
- `nodesep`: 节点间距（50px）

## 样式定制

### 节点样式

每个节点的颜色由状态决定：

```typescript
const statusColors = {
  Pending: { bg: '#f0f0f0', border: '#d9d9d9', text: '#595959' },
  Running: { bg: '#e6f7ff', border: '#1890ff', text: '#1890ff' },
  Succeeded: { bg: '#f6ffed', border: '#52c41a', text: '#52c41a' },
  Failed: { bg: '#fff1f0', border: '#ff4d4f', text: '#ff4d4f' },
};
```

### 边样式

- 类型: smoothstep（平滑转折）
- 动画: 流动动画
- 箭头: 实心箭头
- 颜色: 蓝色 (#1890ff)
- 宽度: 2px

## 性能优化

- 使用ReactFlow的内置优化
- 仅在数据变化时重新布局
- 支持大规模DAG（100+节点）
- 虚拟化渲染视口外节点

## 依赖项

```json
{
  "reactflow": "^11.11.0",
  "dagre": "^0.8.5",
  "@types/dagre": "^0.7.52"
}
```

## 示例

### 完整示例

```tsx
import { useState, useEffect } from 'react';
import { Drawer, Button } from 'antd';
import WorkflowDAG from '@/components/WorkflowDAG';
import { workflowService } from '@/services';

function WorkflowDetail({ workflowId }: { workflowId: string }) {
  const [visible, setVisible] = useState(false);
  const [dagData, setDagData] = useState(null);
  const [loading, setLoading] = useState(false);

  const loadDAG = async () => {
    setLoading(true);
    try {
      const data = await workflowService.getDAG(workflowId);
      setDagData(data);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (visible) {
      loadDAG();
    }
  }, [visible, workflowId]);

  return (
    <>
      <Button onClick={() => setVisible(true)}>
        View DAG
      </Button>

      <Drawer
        title="Workflow DAG"
        open={visible}
        onClose={() => setVisible(false)}
        width="90%"
      >
        <WorkflowDAG
          workflowId={workflowId}
          dagData={dagData}
          loading={loading}
          direction="TB"
        />
      </Drawer>
    </>
  );
}
```

## 开发路线图

### Phase 1: 只读可视化 ✅
- [x] 基础ReactFlow集成
- [x] Dagre自动布局
- [x] 状态着色
- [x] 节点类型图标
- [x] 控制面板
- [x] 小地图
- [x] Argo格式解析

### Phase 2: 交互式查看 🚧
- [ ] 节点点击详情
- [ ] 日志查看
- [ ] 实时状态更新
- [ ] 导出为图片

### Phase 3: 编辑模式 📋
- [ ] 拖拽添加节点
- [ ] 连线编辑
- [ ] 参数配置面板
- [ ] YAML预览
- [ ] 保存和验证

### Phase 4: 高级功能 🎯
- [ ] 模板市场集成
- [ ] 版本控制
- [ ] 协作编辑
- [ ] AI辅助设计

## 常见问题

### Q: 如何处理大规模DAG？

A: ReactFlow内置了虚拟化，支持数千个节点。可以通过以下方式优化：
- 使用`fitView`自动缩放
- 启用`nodesDraggable={false}`禁用拖拽
- 使用简化的节点组件

### Q: 支持实时更新吗？

A: 目前需要手动刷新。计划在Phase 2添加WebSocket支持实时更新。

### Q: 可以自定义节点样式吗？

A: 可以。修改`CustomNode`组件或在`nodeTypes`中添加新的节点类型。

## 贡献

欢迎提交PR改进组件！

## License

MIT

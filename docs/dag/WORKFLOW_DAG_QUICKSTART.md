# Workflow DAG Quick Start Guide

## 5分钟快速上手

本指南帮助你在5分钟内创建并运行第一个工作流DAG。

## 前置条件

确保以下服务已启动：
```bash
# 1. 数据库（PostgreSQL）
# 2. Workflow Service
./start-workflow-service.sh

# 3. 前端（Next.js）
cd web && npm run dev
```

## 步骤1: 访问DAG编辑器

打开浏览器访问：
```
http://localhost:3000/dashboard/workflows
```

点击 **"DAG编辑器"** 标签。

## 步骤2: 创建简单的训练工作流

### 2.1 拖拽步骤

从左侧步骤库中：
1. 拖拽 **"Data Preprocessing"** 到画布中心
2. 拖拽 **"PyTorch Training"** 到右侧
3. 拖拽 **"Model Evaluation"** 到最右侧

### 2.2 建立连接

连接步骤（从输出点拖到输入点）：
```
Data Preprocessing → PyTorch Training → Model Evaluation
```

### 2.3 配置参数

点击 **"PyTorch Training"** 节点：
- **epochs**: 5
- **batch_size**: 32
- **learning_rate**: 0.001

点击 **"Save"** 保存配置。

### 2.4 提交工作流

1. 在顶部输入工作流名称：`my-first-workflow`
2. 点击 **"Save & Submit"**

成功！工作流已提交到Argo执行。

## 步骤3: 监控工作流执行

### 3.1 查看工作流状态

切换到 **"工作流状态"** 标签（或访问 `/dashboard/workflows/monitor`）

### 3.2 实时可视化

1. 找到你的工作流
2. 点击 **"View DAG"** 按钮
3. 查看实时节点状态：
   - 🟡 Pending - 等待中
   - 🔵 Running - 执行中
   - 🟢 Succeeded - 成功
   - 🔴 Failed - 失败

### 3.3 查看日志

1. 点击任意节点
2. 点击 **"View Logs"** 按钮
3. 查看实时日志输出
4. 可选择 **"Stream Logs"** 进行实时流式更新

## 步骤4: 创建并行工作流

让我们创建一个更复杂的并行训练工作流：

```
       数据准备
        /    \
    训练-A  训练-B  (并行执行)
        \    /
        模型融合
           |
          部署
```

### 4.1 添加节点

1. 添加 **"Data Preprocessing"**
2. 添加两个 **"PyTorch Training"** 节点（分别命名为训练-A和训练-B）
3. 添加 **"Model Evaluation"** (作为融合步骤)
4. 添加 **"Result Collection"** (作为部署步骤)

### 4.2 建立并行连接

```
Data Preprocessing → Training-A ↘
                                  → Model Evaluation → Result Collection
Data Preprocessing → Training-B ↗
```

### 4.3 配置不同参数

**训练-A**：
- batch_size: 32
- learning_rate: 0.001

**训练-B**：
- batch_size: 64
- learning_rate: 0.0001

### 4.4 自动布局

点击 **"Auto Layout"** 按钮自动整理节点位置。

## 步骤5: 工作流分析（工作流完成后）

### 5.1 触发分析

```bash
curl -X POST http://localhost:8081/api/v1/workflows/{workflow_id}/analyze \
  -H "Content-Type: application/json" \
  -d '{"llm_provider": "ollama-granite"}'
```

### 5.2 查看分析结果

```bash
curl http://localhost:8081/api/v1/workflows/{workflow_id}/analysis
```

输出示例：
```json
{
  "performance_score": 85,
  "performance_level": "good",
  "issues": [
    {
      "severity": "warning",
      "category": "performance",
      "description": "GPU utilization was below 80%"
    }
  ],
  "recommendations": [
    "Consider increasing batch size",
    "Enable mixed precision training"
  ]
}
```

### 5.3 获取优化建议

```bash
curl -X POST http://localhost:8081/api/v1/workflows/{workflow_id}/optimize \
  -H "Content-Type: application/json" \
  -d '{"llm_provider": "ollama-granite"}'
```

## 常用操作

### 清空画布
点击 **"Clear"** 按钮并确认。

### 保存为模板（即将支持）
当前版本直接创建工作流，模板功能正在开发中。

### 导出DAG（手动）
1. 在浏览器开发者工具中查看Network
2. 找到`/from-dag` API调用
3. 复制Request Payload

### 删除工作流
在监控页面，点击工作流操作菜单中的 **"Delete"**。

## 快捷键（即将支持）

- `Ctrl/Cmd + Z` - 撤销
- `Ctrl/Cmd + S` - 保存
- `Delete` - 删除选中节点
- `Ctrl/Cmd + A` - 全选

## 故障排查

### 问题1: 步骤库为空
**解决方案**：检查后端服务是否启动，查看浏览器控制台错误。

### 问题2: 无法连接节点
**解决方案**：确保从节点底部（source handle）拖到目标节点顶部（target handle）。

### 问题3: 提交失败
**解决方案**：
1. 检查是否有循环依赖
2. 确保所有必需参数已配置
3. 查看浏览器控制台错误信息

### 问题4: 工作流一直Pending
**解决方案**：
1. 检查Kubernetes集群状态
2. 验证Argo Workflows是否正常运行
3. 检查GPU资源是否可用

## 下一步

- 📚 阅读 [完整文档](./WORKFLOW_DAG_GUIDE.md)
- 🎯 尝试创建更复杂的工作流
- 🔧 自定义步骤定义
- 📊 探索分析和优化功能
- 🤖 使用AI辅助创建工作流

## 示例工作流

### GPU基准测试
```
GPU Benchmark → Result Collection → AI Analysis
```

### 完整ML Pipeline
```
Data Preprocessing → Model Training → Model Evaluation → Model Deployment
                                            ↓
                                    Performance Analysis
```

### A/B测试
```
       Data Split
        /      \
    Model-A  Model-B
        \      /
      Comparison
          |
    Best Model Deploy
```

## 获取帮助

- 💬 查看 [常见问题](./FAQ.md)
- 🐛 报告问题: [GitHub Issues](https://github.com/liqcui/cogninexus/issues)
- 📖 完整API文档: [API Reference](./API.md)

---

**提示**: 保存此页面以便随时参考！

**最后更新**: 2026-05-05

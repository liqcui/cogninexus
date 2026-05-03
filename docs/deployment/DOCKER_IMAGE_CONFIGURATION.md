# Docker 镜像配置功能文档

## 概述

所有 30 个原子操作步骤现在都支持通过 `container_image` 参数覆盖默认的 Docker 镜像。

## 功能特性

✅ **全局支持**: 所有 30 个原子步骤都支持镜像配置
✅ **参数覆盖**: 通过 `container_image` 参数在创建工作流时覆盖
✅ **向后兼容**: 如果不提供参数，使用步骤定义的默认镜像
✅ **日志记录**: 镜像覆盖时会记录到服务日志

## 使用方法

### 1. 通过 API 创建工作流

```bash
curl -X POST http://localhost:8080/api/v1/workflows/with-loop \
  -H "Content-Type: application/json" \
  -d '{
    "template_id": "tensorboard-log",
    "workflow_name": "Custom Image Workflow",
    "parameters": {
      "experiment_name": "my-experiment",
      "container_image": "docker.io/library/postgres:18-alpine"
    },
    "loop_config": {
      "enable_report_generation": true
    }
  }'
```

### 2. 参数说明

| 参数名 | 类型 | 必需 | 说明 |
|--------|------|------|------|
| `container_image` | string | 否 | 覆盖原子步骤的默认 Docker 镜像 |

### 3. 推荐的轻量级镜像

用于测试和演示的轻量级镜像：

| 镜像 | 大小 | 用途 |
|------|------|------|
| `docker.io/library/postgres:18-alpine` | ~284MB | 已在集群中，有shell |
| `docker.io/library/alpine:latest` | ~7MB | 最小化，基础shell |
| `docker.io/library/busybox:latest` | ~5MB | 超轻量，基础命令 |

⚠️ **注意**: 确保选择的镜像包含原子步骤所需的依赖和命令。

## 实现原理

### 代码变更

**文件**: `internal/workflow/loop_service.go`

**修改位置**:
1. `buildArgoSpecFromAtomicStep()` 函数 (第 543-555 行)
2. `buildExecuteTemplate()` 函数 (第 717-729 行)

**核心逻辑**:
```go
// 确定使用的容器镜像（支持参数覆盖）
containerImage := atomicStep.Container.Image
if imgOverride, exists := parameters["container_image"]; exists {
    if imgStr, ok := imgOverride.(string); ok && imgStr != "" {
        containerImage = imgStr
        s.logger.Info("Container image overridden by parameter",
            zap.String("original", atomicStep.Container.Image),
            zap.String("override", containerImage),
        )
    }
}
```

### 工作流程

1. 用户创建工作流时，在 `parameters` 中包含 `container_image`
2. `CreateWorkflowWithLoop` 接收请求
3. 调用 `buildArgoSpecFromAtomicStep` 或 `buildMultiStepDAGSpec`
4. 检查 `parameters["container_image"]`
5. 如果存在且非空，覆盖 `atomicStep.Container.Image`
6. 生成 Argo Workflow spec 时使用覆盖后的镜像
7. 记录日志到服务日志文件

## 测试验证

### 测试案例 1: 覆盖 TensorBoard 步骤镜像

**请求**:
```json
{
  "template_id": "tensorboard-log",
  "workflow_name": "Custom Image Test",
  "parameters": {
    "experiment_name": "test",
    "container_image": "docker.io/library/postgres:18-alpine"
  }
}
```

**验证**:
```bash
# 检查数据库中的 spec
psql -c "SELECT spec->'templates'->1->'container'->'image' FROM workflows WHERE name = 'Custom Image Test';"

# 预期结果
"docker.io/library/postgres:18-alpine"
```

**日志输出**:
```json
{
  "level": "info",
  "msg": "Container image overridden by parameter",
  "original": "pytorch/pytorch:2.1.0-cuda11.8-cudnn8-runtime",
  "override": "docker.io/library/postgres:18-alpine"
}
```

### 测试案例 2: 不提供参数（使用默认镜像）

**请求**:
```json
{
  "template_id": "gpu-compute-benchmark",
  "workflow_name": "Default Image Test",
  "parameters": {
    "matrix_size": 4096
  }
}
```

**预期**: 使用步骤定义的默认镜像 `nvidia/cuda:11.8.0-devel-ubuntu22.04`

## 支持的原子步骤列表

### Benchmark Steps (7个)
1. `gpu-compute-benchmark` - GPU计算性能测试
2. `gpu-memory-benchmark` - GPU内存带宽测试
3. `gpu-comm-benchmark` - GPU通信性能测试
4. `cpu-benchmark` - CPU性能测试
5. `memory-benchmark` - 内存性能测试
6. `disk-io-benchmark` - 磁盘IO性能测试
7. `network-benchmark` - 网络性能测试

### Training Steps (7个)
8. `pytorch-single-gpu-training` - PyTorch单GPU训练
9. `pytorch-multi-gpu-training` - PyTorch多GPU训练
10. `pytorch-distributed-training` - PyTorch分布式训练
11. `tensorflow-training` - TensorFlow训练
12. `model-checkpoint-save` - 模型检查点保存
13. `tensorboard-log` - TensorBoard日志记录
14. `hyperparameter-tuning` - 超参数调优

### Data Steps (5个)
15. `data-download` - 数据集下载
16. `data-preprocessing` - 数据预处理
17. `data-augmentation` - 数据增强
18. `data-split` - 数据集分割
19. `feature-engineering` - 特征工程

### Evaluation Steps (5个)
20. `model-evaluation` - 模型评估
21. `accuracy-metrics` - 准确率指标计算
22. `performance-profiling` - 性能分析
23. `confusion-matrix` - 混淆矩阵生成
24. `roc-auc-analysis` - ROC-AUC分析

### Analysis Steps (3个)
25. `result-aggregation` - 结果聚合
26. `statistical-analysis` - 统计分析
27. `visualization` - 数据可视化

### Stability Steps (3个)
28. `stress-test` - 压力测试
29. `long-running-test` - 长时间运行测试
30. `resource-leak-detection` - 资源泄漏检测

## 最佳实践

### 1. 镜像选择指南

**开发/测试阶段**:
- 使用轻量级镜像（alpine, busybox）
- 快速迭代，减少镜像拉取时间
- 降低集群存储压力

**生产环境**:
- 使用原子步骤的默认镜像（已经过测试）
- 或使用自定义的生产级镜像
- 确保镜像包含所有必需依赖

### 2. 镜像预加载

在 Kind 集群中预加载常用镜像：

```bash
# 拉取镜像
podman pull docker.io/library/postgres:18-alpine

# 保存为 tar
podman save -o postgres-alpine.tar docker.io/library/postgres:18-alpine

# 加载到 Kind 集群
kind load image-archive postgres-alpine.tar --name cgnx-cluster
```

### 3. UI 集成建议

在工作流向导中添加镜像选择：

```typescript
// 工作流创建表单
interface WorkflowForm {
  templateId: string;
  workflowName: string;
  parameters: {
    [key: string]: any;
    container_image?: string;  // 可选的镜像覆盖
  };
  loopConfig?: LoopConfiguration;
}

// 镜像选择组件
<Form.Item label="容器镜像" name={['parameters', 'container_image']}>
  <Select
    placeholder="使用默认镜像或选择覆盖"
    allowClear
    options={[
      { label: '默认镜像（推荐）', value: '' },
      { label: 'PostgreSQL Alpine (轻量测试)', value: 'docker.io/library/postgres:18-alpine' },
      { label: 'Alpine Linux (最小化)', value: 'docker.io/library/alpine:latest' },
      { label: '自定义...', value: 'custom' }
    ]}
  />
</Form.Item>
```

## 故障排除

### 问题 1: 镜像拉取失败

**症状**: 工作流状态显示 `ImagePullBackOff`

**解决方案**:
1. 检查镜像名称是否正确
2. 确认集群可以访问镜像仓库
3. 使用已预加载到集群的镜像

### 问题 2: 容器启动失败

**症状**: 工作流状态显示 `Error` 或 `CrashLoopBackOff`

**解决方案**:
1. 检查镜像是否包含原子步骤所需的命令和依赖
2. 查看 Pod 日志: `kubectl logs <pod-name> -n argo -c main`
3. 使用与原子步骤兼容的镜像

### 问题 3: 参数未生效

**症状**: 镜像未被覆盖

**解决方案**:
1. 确认参数名为 `container_image`（不是 `image` 或其他）
2. 参数值不能为空字符串
3. 检查服务日志确认是否记录了覆盖操作

## 后续改进建议

1. **镜像验证**: 在创建工作流前验证镜像是否存在
2. **镜像缓存**: 维护常用镜像列表，加速工作流创建
3. **镜像推荐**: 根据原子步骤类型推荐合适的镜像
4. **镜像元数据**: 存储镜像大小、拉取时间等信息
5. **镜像版本控制**: 支持镜像版本管理和回滚

## 总结

✅ **实现完成**: 所有 30 个原子步骤支持镜像配置
✅ **简单易用**: 只需添加 `container_image` 参数
✅ **灵活可靠**: 支持覆盖，同时保持向后兼容
✅ **生产就绪**: 包含日志记录和错误处理

这个功能让用户可以灵活选择容器镜像，在测试环境使用轻量级镜像加速开发，在生产环境使用经过验证的镜像确保稳定性。

---

**文档版本**: v1.0.0
**最后更新**: 2026-05-06
**相关文件**: `internal/workflow/loop_service.go`

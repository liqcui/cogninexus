# Result Collector API Documentation

## Overview

Result Collector HTTP API提供了从Argo Workflows收集训练和基准测试结果的RESTful接口。

**Base URL**: `http://workflow-service:8080/api/v1/results`

**Authentication**: JWT Bearer Token (required)

## Endpoints

### 1. Collect Training Result

收集训练结果数据

**Endpoint**: `POST /results/training/{workflow_id}/collect`

**Path Parameters**:
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| workflow_id | string | Yes | Argo Workflow的ID |

**Response** (Success - 200 OK):
```json
{
  "workflow_id": "pytorch-training-abc123",
  "workflow_name": "resnet50-training",
  "job_type": "pytorch-training",
  "status": "success",
  "start_time": "2024-05-15T10:00:00Z",
  "end_time": "2024-05-15T14:30:00Z",
  "duration": 16200000000000,
  "parameters": {
    "model_name": "resnet50",
    "gpu_count": 4,
    "epochs": 100,
    "batch_size": 256,
    "learning_rate": 0.1,
    "optimizer": "sgd"
  },
  "metrics": {
    "final_loss": 0.0234,
    "final_accuracy": 0.9512,
    "best_accuracy": 0.9534,
    "best_epoch": 95,
    "average_epoch_time": 162.5,
    "samples_per_second": 3942.3,
    "loss_history": [2.3, 1.8, 1.2, 0.8, 0.5, 0.3, 0.2, 0.15, 0.1, 0.08, 0.06, 0.04, 0.03, 0.025, 0.0234],
    "accuracy_history": [0.35, 0.52, 0.68, 0.78, 0.84, 0.88, 0.91, 0.93, 0.94, 0.945, 0.948, 0.950, 0.951, 0.9512]
  },
  "resource_usage": {
    "average_gpu_utilization": 85.2,
    "peak_gpu_utilization": 98.5,
    "average_gpu_memory_used": 20.5,
    "peak_gpu_memory_used": 22.8,
    "gpu_memory_total": 24.0,
    "average_cpu_utilization": 45.0,
    "peak_cpu_utilization": 78.0,
    "average_memory_used": 32.0,
    "peak_memory_used": 48.0,
    "total_network_rx": 125.5,
    "total_network_tx": 28.3,
    "total_disk_read": 85.2,
    "total_disk_write": 42.6
  },
  "raw_data_path": "/data/workflow-results/pytorch-training-abc123/metrics.json",
  "collected_at": "2024-05-15T14:35:00Z"
}
```

**Response** (Error - 500 Internal Server Error):
```json
{
  "error": "收集训练结果失败",
  "details": "读取训练指标失败: open /data/workflow-results/xxx/metrics.json: no such file or directory"
}
```

**Example - curl**:
```bash
curl -X POST http://workflow-service:8080/api/v1/results/training/pytorch-training-abc123/collect \
  -H "Authorization: Bearer <your-jwt-token>"
```

**Example - Argo Workflow**:
```yaml
- name: collect-training-results
  container:
    image: curlimages/curl:latest
    command: [sh, -c]
    args:
    - |
      curl -X POST \
        http://workflow-service.cogninexus.svc.cluster.local:8080/api/v1/results/training/{{workflow.name}}/collect \
        -H "Authorization: Bearer ${JWT_TOKEN}" \
        -o /results/training_result.json
  volumeMounts:
  - name: results
    mountPath: /results
```

---

### 2. Collect Benchmark Result

收集基准测试结果数据

**Endpoint**: `POST /results/benchmark/{workflow_id}/collect`

**Path Parameters**:
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| workflow_id | string | Yes | Argo Workflow的ID |

**Response** (Success - 200 OK):
```json
{
  "workflow_id": "gpu-benchmark-xyz789",
  "workflow_name": "gpu-benchmark-xyz789",
  "test_type": "gpu-benchmark",
  "status": "success",
  "start_time": "2024-05-15T15:00:00Z",
  "end_time": "2024-05-15T15:10:00Z",
  "duration": 600000000000,
  "system_info": {
    "hostname": "gpu-node-01",
    "cpu_cores": 32,
    "memory_total_gb": 256,
    "gpu_model": "NVIDIA A100",
    "gpu_count": 4
  },
  "gpu_test": {
    "gpu_name": "NVIDIA A100-SXM4-40GB",
    "gpu_memory_mb": 40960,
    "driver_version": "535.104.05",
    "cuda_version": "12.2",
    "stress_test_pass": true,
    "memory_bandwidth_gbps": 1555.0,
    "status": "passed"
  },
  "cpu_test": {
    "cpu_cores": 32,
    "duration_seconds": 60,
    "total_ops": 1000000000,
    "ops_per_second": 16666666.67,
    "status": "passed"
  },
  "overall_score": 85.5,
  "raw_data_path": "/data/workflow-results/gpu-benchmark-xyz789/summary.json",
  "collected_at": "2024-05-15T15:11:00Z"
}
```

**Response** (Error - 500 Internal Server Error):
```json
{
  "error": "收集基准测试结果失败",
  "details": "读取测试结果失败: open /data/workflow-results/xxx/summary.json: no such file or directory"
}
```

**Example - curl**:
```bash
curl -X POST http://workflow-service:8080/api/v1/results/benchmark/gpu-benchmark-xyz789/collect \
  -H "Authorization: Bearer <your-jwt-token>"
```

---

### 3. Get Result

获取已收集的结果

**Endpoint**: `GET /results/{workflow_id}`

**Path Parameters**:
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| workflow_id | string | Yes | Argo Workflow的ID |

**Response** (Success - 200 OK):
```json
{
  "workflow_id": "pytorch-training-abc123",
  "workflow_name": "resnet50-training",
  "job_type": "pytorch-training",
  ...
}
```

**Response** (Error - 404 Not Found):
```json
{
  "error": "未找到工作流结果",
  "details": "未找到工作流结果: non-existent-workflow"
}
```

**Example - curl**:
```bash
curl -X GET http://workflow-service:8080/api/v1/results/pytorch-training-abc123 \
  -H "Authorization: Bearer <your-jwt-token>"
```

---

### 4. List Results

列出所有结果（待实现）

**Endpoint**: `GET /results`

**Response** (Success - 200 OK):
```json
{
  "message": "列表功能待实现",
  "results": []
}
```

---

## Data Models

### TrainingResult

| Field | Type | Description |
|-------|------|-------------|
| workflow_id | string | 工作流ID |
| workflow_name | string | 工作流名称 |
| job_type | string | 任务类型 (pytorch-training, llm-finetuning) |
| start_time | timestamp | 开始时间 |
| end_time | timestamp | 结束时间 |
| duration | duration | 持续时间（纳秒） |
| status | string | 状态 (success, failed, timeout) |
| parameters | TrainingParameters | 训练参数 |
| metrics | TrainingMetrics | 训练指标 |
| resource_usage | ResourceUsageMetrics | 资源使用情况 |
| error_message | string | 错误信息（如果失败） |
| raw_data_path | string | 原始数据文件路径 |
| collected_at | timestamp | 收集时间 |

### TrainingParameters

| Field | Type | Description |
|-------|------|-------------|
| model_name | string | 模型名称 |
| dataset_path | string | 数据集路径 |
| base_model | string | 基础模型（LLM微调） |
| dataset_name | string | 数据集名称 |
| gpu_count | int | GPU数量 |
| epochs | int | 训练轮数 |
| max_steps | int | 最大步数 |
| batch_size | int | 批次大小 |
| per_device_batch_size | int | 每设备批次大小 |
| learning_rate | float | 学习率 |
| optimizer | string | 优化器 |
| lora_r | int | LoRA rank |
| lora_alpha | int | LoRA alpha |
| gradient_accumulation_steps | int | 梯度累积步数 |

### TrainingMetrics

| Field | Type | Description |
|-------|------|-------------|
| final_loss | float | 最终损失 |
| final_accuracy | float | 最终准确率 |
| best_accuracy | float | 最佳准确率 |
| best_epoch | int | 最佳epoch |
| loss_history | []float | 损失历史 |
| accuracy_history | []float | 准确率历史 |
| average_epoch_time | float | 平均epoch时间（秒） |
| samples_per_second | float | 每秒样本数 |
| perplexity | float | 困惑度（LLM） |
| training_loss | float | 训练损失（LLM） |
| eval_loss | float | 评估损失（LLM） |

### ResourceUsageMetrics

| Field | Type | Description |
|-------|------|-------------|
| average_gpu_utilization | float | 平均GPU利用率 (0-100) |
| peak_gpu_utilization | float | 峰值GPU利用率 |
| average_gpu_memory_used | float | 平均GPU显存使用（GB） |
| peak_gpu_memory_used | float | 峰值GPU显存使用（GB） |
| gpu_memory_total | float | GPU总显存（GB） |
| average_cpu_utilization | float | 平均CPU利用率 |
| peak_cpu_utilization | float | 峰值CPU利用率 |
| average_memory_used | float | 平均内存使用（GB） |
| peak_memory_used | float | 峰值内存使用（GB） |
| total_network_rx | float | 总网络接收（GB） |
| total_network_tx | float | 总网络发送（GB） |
| total_disk_read | float | 总磁盘读取（GB） |
| total_disk_write | float | 总磁盘写入（GB） |

### BenchmarkResult

| Field | Type | Description |
|-------|------|-------------|
| workflow_id | string | 工作流ID |
| workflow_name | string | 工作流名称 |
| test_type | string | 测试类型 (gpu-benchmark, comprehensive-benchmark) |
| start_time | timestamp | 开始时间 |
| end_time | timestamp | 结束时间 |
| duration | duration | 持续时间 |
| status | string | 状态 |
| system_info | SystemInfo | 系统信息 |
| gpu_test | GPUTestResult | GPU测试结果 |
| cpu_test | CPUTestResult | CPU测试结果 |
| memory_test | MemoryTestResult | 内存测试结果 |
| network_test | NetworkTestResult | 网络测试结果 |
| storage_test | StorageTestResult | 存储测试结果 |
| overall_score | float | 综合评分 |
| raw_data_path | string | 原始数据路径 |
| collected_at | timestamp | 收集时间 |

---

## Error Handling

所有API错误响应遵循统一格式：

```json
{
  "error": "简短的错误描述",
  "details": "详细的错误信息"
}
```

**HTTP Status Codes**:
- `200 OK` - 成功
- `400 Bad Request` - 请求参数错误
- `401 Unauthorized` - 未授权
- `404 Not Found` - 资源未找到
- `500 Internal Server Error` - 服务器内部错误

---

## Integration with Argo Workflows

### Example: Complete Benchmark Loop

```yaml
apiVersion: argoproj.io/v1alpha1
kind: WorkflowTemplate
metadata:
  name: complete-benchmark-loop-fixed
spec:
  entrypoint: main
  templates:
  - name: main
    steps:
    # Step 1: 执行测试
    - - name: run-benchmark
        template: gpu-benchmark

    # Step 2: 收集结果（调用Go服务API）
    - - name: collect-results
        template: collect-benchmark-results
        arguments:
          parameters:
          - name: workflow-id
            value: "{{workflow.name}}"

    # Step 3: AI分析（调用Go服务API）
    - - name: analyze-results
        template: analyze-benchmark
        arguments:
          artifacts:
          - name: collected-result
            from: "{{steps.collect-results.outputs.artifacts.result}}"

  - name: collect-benchmark-results
    inputs:
      parameters:
      - name: workflow-id
    container:
      image: curlimages/curl:latest
      command: [sh, -c]
      args:
      - |
        set -e
        echo "📦 调用Result Collector API收集结果..."

        # 调用workflow-service的Result Collector API
        curl -X POST \
          http://workflow-service.cogninexus.svc.cluster.local:8080/api/v1/results/benchmark/{{inputs.parameters.workflow-id}}/collect \
          -H "Content-Type: application/json" \
          -H "Authorization: Bearer ${JWT_TOKEN}" \
          -o /results/benchmark_result.json

        echo "✅ 结果收集完成"
        cat /results/benchmark_result.json
      volumeMounts:
      - name: results
        mountPath: /results
    outputs:
      artifacts:
      - name: result
        path: /results/benchmark_result.json
```

---

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| COGNINEXUS_RESULT_STORAGE_PATH | 结果存储路径 | /data/workflow-results |

---

## Future Enhancements

- [ ] 添加分页支持到List Results API
- [ ] 添加过滤和搜索功能
- [ ] 支持批量收集
- [ ] 添加结果导出功能（CSV, Excel）
- [ ] 集成Prometheus进行实时资源监控
- [ ] 添加Webhook通知
- [ ] 支持自定义数据格式

---

## Changelog

### v1.0 (2024-05-15)
- 初始版本
- 支持训练结果收集
- 支持基准测试结果收集
- 支持结果查询
- 自动数据持久化

# Training Analyzer API Documentation

## Overview

Training Analyzer HTTP API提供了基于规则和AI的训练/测试结果分析能力，输出性能评分、问题诊断和优化建议。

**Base URL**: `http://ai-gateway-service:8081/api/v1/analysis`

**Authentication**: JWT Bearer Token (required)

## Endpoints

### 1. Analyze Training Result

分析训练结果数据

**Endpoint**: `POST /analysis/training`

**Request Body**:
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
    "peak_memory_used": 48.0
  },
  "collected_at": "2024-05-15T14:35:00Z"
}
```

**Response** (Success - 200 OK):
```json
{
  "workflow_id": "pytorch-training-abc123",
  "analyzed_at": "2024-05-15T14:40:00Z",
  "analysis_type": "training",
  "performance_score": 87.5,
  "performance_level": "excellent",
  "issues": [
    {
      "severity": "info",
      "category": "memory",
      "description": "显存利用率较低 (85.4%)",
      "evidence": "平均使用: 20.5GB / 24.0GB",
      "impact": "可以增加batch size以提升训练速度"
    }
  ],
  "issue_count": 1,
  "recommendations": [
    {
      "priority": "medium",
      "category": "performance",
      "title": "增加batch size",
      "description": "当前显存使用仅85.4%，可以增加batch size至512或更大",
      "expected": "训练速度提升20-40%",
      "code_example": ""
    }
  ],
  "detailed_analysis": "训练性能整体优秀。GPU利用率达到85.2%，显示出良好的计算效率...",
  "predictions": {
    "estimated_improvement_percent": 15.5,
    "optimal_gpu_count": 4,
    "optimal_batch_size": 512,
    "estimated_best_accuracy": 0.96
  }
}
```

**Response** (Error - 400 Bad Request):
```json
{
  "error": "无效的请求数据",
  "details": "json: cannot unmarshal..."
}
```

**Response** (Error - 500 Internal Server Error):
```json
{
  "error": "训练分析失败",
  "details": "..."
}
```

**Example - curl**:
```bash
curl -X POST http://ai-gateway-service:8081/api/v1/analysis/training \
  -H "Authorization: Bearer <your-jwt-token>" \
  -H "Content-Type: application/json" \
  -d @training_result.json
```

**Example - Argo Workflow**:
```yaml
- name: analyze-training-results
  inputs:
    artifacts:
    - name: training-result
      path: /data/training_result.json
  container:
    image: curlimages/curl:latest
    command: [sh, -c]
    args:
    - |
      curl -X POST \
        http://ai-gateway-service.cogninexus.svc.cluster.local:8081/api/v1/analysis/training \
        -H "Authorization: Bearer ${JWT_TOKEN}" \
        -H "Content-Type: application/json" \
        -d @/data/training_result.json \
        -o /results/analysis_result.json
  volumeMounts:
  - name: results
    mountPath: /results
  outputs:
    artifacts:
    - name: analysis-result
      path: /results/analysis_result.json
```

---

### 2. Analyze Benchmark Result

分析基准测试结果数据

**Endpoint**: `POST /analysis/benchmark`

**Request Body**:
```json
{
  "workflow_id": "gpu-benchmark-xyz789",
  "test_type": "gpu-benchmark",
  "status": "success",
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
  "overall_score": 85.5,
  "collected_at": "2024-05-15T15:11:00Z"
}
```

**Response** (Success - 200 OK):
```json
{
  "workflow_id": "gpu-benchmark-xyz789",
  "analyzed_at": "2024-05-15T15:12:00Z",
  "analysis_type": "benchmark",
  "performance_score": 85.5,
  "performance_level": "excellent",
  "issues": [],
  "issue_count": 0,
  "recommendations": [
    {
      "priority": "low",
      "category": "maintenance",
      "title": "定期更新驱动",
      "description": "保持NVIDIA驱动和CUDA版本最新",
      "expected": "获得最新性能优化和bug修复"
    }
  ],
  "detailed_analysis": "GPU性能测试结果优秀，显存带宽达到1555 GB/s，接近理论峰值..."
}
```

**Example - curl**:
```bash
curl -X POST http://ai-gateway-service:8081/api/v1/analysis/benchmark \
  -H "Authorization: Bearer <your-jwt-token>" \
  -H "Content-Type: application/json" \
  -d @benchmark_result.json
```

---

## Data Models

### AnalysisResult

| Field | Type | Description |
|-------|------|-------------|
| workflow_id | string | 工作流ID |
| analyzed_at | timestamp | 分析时间 |
| analysis_type | string | 分析类型 (training, benchmark) |
| performance_score | float | 性能评分 (0-100) |
| performance_level | string | 性能等级 (excellent, good, average, poor) |
| issues | []Issue | 发现的问题列表 |
| issue_count | int | 问题数量 |
| recommendations | []Recommendation | 优化建议列表 |
| detailed_analysis | string | 详细分析文本 |
| predictions | Predictions | 预测数据（可选） |

### Issue

| Field | Type | Description |
|-------|------|-------------|
| severity | string | 严重程度 (critical, warning, info) |
| category | string | 问题类别 (gpu_utilization, memory, speed, convergence) |
| description | string | 问题描述 |
| evidence | string | 证据数据 |
| impact | string | 影响说明 |

### Recommendation

| Field | Type | Description |
|-------|------|-------------|
| priority | string | 优先级 (high, medium, low) |
| category | string | 类别 (performance, stability, convergence, etc.) |
| title | string | 建议标题 |
| description | string | 详细描述 |
| expected | string | 预期效果 |
| code_example | string | 代码示例（可选） |

### Predictions

| Field | Type | Description |
|-------|------|-------------|
| estimated_improvement_percent | float | 预估性能提升百分比 |
| optimal_gpu_count | int | 最优GPU数量 |
| optimal_batch_size | int | 最优batch size |
| estimated_best_accuracy | float | 预估最佳准确率 |

---

## Analysis Rules

### 训练分析规则

#### 1. GPU利用率分析
- **低利用率** (< 60%): warning
  - 建议：增加batch size或优化数据加载
  - 优先级：high

#### 2. 显存利用率分析
- **利用率低** (< 50%): info
  - 建议：增加batch size
  - 优先级：medium

- **利用率过高** (> 95%): warning
  - 建议：减少batch size或使用梯度累积
  - 优先级：high

#### 3. 训练收敛性分析
- **震荡**: 检测loss历史的波动
  - 建议：降低学习率
  - 优先级：high

- **停滞**: 检测loss是否不再下降
  - 建议：调整学习率策略或增加正则化
  - 优先级：medium

#### 4. 训练速度分析
- **速度慢**: 与基准对比
  - 建议：优化数据加载、增加workers
  - 优先级：medium

#### 5. 多GPU扩展性分析
- **扩展性差**: 检测多GPU效率
  - 建议：优化通信、检查负载均衡
  - 优先级：high

### 基准测试分析规则

#### 1. GPU性能分析
- 与理论峰值对比
- 检测性能瓶颈

#### 2. 系统配置分析
- 驱动版本检查
- CUDA版本兼容性

---

## Performance Scoring

### 评分算法

```
performance_score =
  gpu_utilization_score (25%) +
  convergence_score (30%) +
  resource_efficiency_score (25%) +
  (100 - issue_severity_penalty) (20%)
```

### 性能等级

| Score | Level | Description |
|-------|-------|-------------|
| 90-100 | excellent | 性能卓越 |
| 75-90 | good | 性能良好 |
| 60-75 | average | 性能一般 |
| 0-60 | poor | 性能较差 |

---

## Integration with Result Collector

完整的分析流程：

```yaml
- name: complete-analysis-flow
  steps:
  # Step 1: 收集结果
  - - name: collect-results
      template: collect-training-results
      arguments:
        parameters:
        - name: workflow-id
          value: "{{workflow.name}}"

  # Step 2: AI分析（调用Training Analyzer API）
  - - name: analyze-results
      template: analyze-training
      arguments:
        artifacts:
        - name: training-result
          from: "{{steps.collect-results.outputs.artifacts.result}}"

- name: collect-training-results
  inputs:
    parameters:
    - name: workflow-id
  container:
    image: curlimages/curl:latest
    command: [sh, -c]
    args:
    - |
      # 调用Result Collector API
      curl -X POST \
        http://workflow-service.cogninexus.svc.cluster.local:8080/api/v1/results/training/{{inputs.parameters.workflow-id}}/collect \
        -H "Authorization: Bearer ${JWT_TOKEN}" \
        -o /results/training_result.json
  outputs:
    artifacts:
    - name: result
      path: /results/training_result.json

- name: analyze-training
  inputs:
    artifacts:
    - name: training-result
      path: /data/training_result.json
  container:
    image: curlimages/curl:latest
    command: [sh, -c]
    args:
    - |
      # 调用Training Analyzer API
      curl -X POST \
        http://ai-gateway-service.cogninexus.svc.cluster.local:8081/api/v1/analysis/training \
        -H "Authorization: Bearer ${JWT_TOKEN}" \
        -H "Content-Type: application/json" \
        -d @/data/training_result.json \
        -o /results/analysis_result.json
  outputs:
    artifacts:
    - name: analysis
      path: /results/analysis_result.json
```

---

## LLM Deep Analysis

当启用LLM深度分析时（配置了有效的Model），分析器会：

1. **构造详细的分析prompt**
   - 包含所有训练参数和指标
   - 包含资源使用情况
   - 包含已检测到的问题

2. **调用LLM API**
   - 使用配置的model (如Claude、GPT-4)
   - 获取专家级分析意见

3. **整合分析结果**
   - 合并规则分析和LLM分析
   - 提取额外的优化建议
   - 生成详细分析文本

**注意**: LLM分析是可选的，如果未配置或调用失败，仍然会返回基于规则的分析结果。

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
- `200 OK` - 分析成功
- `400 Bad Request` - 请求数据无效
- `401 Unauthorized` - 未授权
- `500 Internal Server Error` - 分析失败

---

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| COGNINEXUS_DEFAULT_LLM_MODEL | 默认LLM模型 | claude-3-5-sonnet-20241022 |
| COGNINEXUS_ENABLE_LLM_ANALYSIS | 是否启用LLM深度分析 | true |

---

## Future Enhancements

- [ ] 支持自定义分析规则
- [ ] 支持多模型对比分析
- [ ] 添加历史趋势分析
- [ ] 支持A/B测试分析
- [ ] 添加异常检测
- [ ] 支持实时分析
- [ ] 添加分析报告导出

---

## Changelog

### v1.0 (2024-05-15)
- 初始版本
- 支持训练结果分析
- 支持基准测试结果分析
- 基于规则的分析引擎
- LLM深度分析集成
- 性能评分和等级划分
- 问题诊断和优化建议

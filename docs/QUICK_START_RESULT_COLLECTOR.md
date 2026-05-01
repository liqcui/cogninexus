# Result Collector API - Quick Start Guide

## 🚀 快速开始

5分钟内开始使用Result Collector API！

## Step 1: 启动Workflow Service

```bash
# 设置环境变量
export GPUKUBEAI_RESULT_STORAGE_PATH=/tmp/workflow-results
export GPUKUBEAI_JWT_SECRET=your-secret-key-here

# 运行服务
go run cmd/workflow-service/main.go
```

服务将在 `http://localhost:8080` 启动

## Step 2: 准备测试数据

创建测试workflow结果文件：

```bash
# 创建存储目录
mkdir -p /tmp/workflow-results/test-workflow-001

# 创建训练指标文件
cat > /tmp/workflow-results/test-workflow-001/metrics.json <<'EOF'
{
  "workflow_name": "resnet50-training-test",
  "job_type": "pytorch-training",
  "status": "success",
  "start_time": "2024-05-15T10:00:00Z",
  "end_time": "2024-05-15T14:30:00Z",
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
  }
}
EOF
```

## Step 3: 获取JWT Token

```bash
# 方法1: 如果有用户登录API
TOKEN=$(curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"password"}' | jq -r '.token')

# 方法2: 使用测试token（开发环境）
# 临时禁用认证中间件用于测试
```

## Step 4: 调用Result Collector API

### 收集训练结果

```bash
curl -X POST http://localhost:8080/api/v1/results/training/test-workflow-001/collect \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" | jq .
```

**预期输出**:
```json
{
  "workflow_id": "test-workflow-001",
  "workflow_name": "resnet50-training-test",
  "job_type": "pytorch-training",
  "status": "success",
  "start_time": "2024-05-15T10:00:00Z",
  "end_time": "2024-05-15T14:30:00Z",
  "parameters": {
    "model_name": "resnet50",
    "gpu_count": 4,
    "epochs": 100,
    ...
  },
  "metrics": {
    "final_loss": 0.0234,
    "final_accuracy": 0.9512,
    ...
  }
}
```

### 查询已收集的结果

```bash
curl -X GET http://localhost:8080/api/v1/results/test-workflow-001 \
  -H "Authorization: Bearer ${TOKEN}" | jq .
```

## Step 5: 在Argo Workflow中使用

创建workflow模板：

```yaml
apiVersion: argoproj.io/v1alpha1
kind: WorkflowTemplate
metadata:
  name: training-with-result-collection
spec:
  entrypoint: main
  volumes:
  - name: results
    emptyDir: {}

  templates:
  - name: main
    steps:
    # Step 1: 训练
    - - name: train-model
        template: pytorch-training

    # Step 2: 收集结果（调用Go服务API）
    - - name: collect-results
        template: collect-training-results
        arguments:
          parameters:
          - name: workflow-id
            value: "{{workflow.name}}"

  - name: pytorch-training
    container:
      image: pytorch/pytorch:latest
      command: [python, train.py]
      # ... 训练配置

  - name: collect-training-results
    inputs:
      parameters:
      - name: workflow-id
    container:
      image: curlimages/curl:latest
      command: [sh, -c]
      args:
      - |
        set -e
        echo "📦 收集训练结果..."

        # 调用Result Collector API
        curl -X POST \
          http://workflow-service.cogninexus.svc.cluster.local:8080/api/v1/results/training/{{inputs.parameters.workflow-id}}/collect \
          -H "Content-Type: application/json" \
          -o /results/training_result.json

        echo "✅ 结果收集完成"
        cat /results/training_result.json
      volumeMounts:
      - name: results
        mountPath: /results
    outputs:
      artifacts:
      - name: training-result
        path: /results/training_result.json
```

提交workflow：

```bash
argo submit training-with-result-collection.yaml \
  --parameter model-name=resnet50 \
  --parameter gpu-count=4
```

## 🧪 测试验证

### 1. 健康检查

```bash
curl http://localhost:8080/health
```

预期输出：
```json
{
  "status": "healthy",
  "service": "workflow-service",
  "version": "v0.1.0"
}
```

### 2. 运行单元测试

```bash
go test -v ./internal/workflow -run TestResultHandler
```

预期输出：
```
=== RUN   TestResultHandler_CollectTrainingResult
--- PASS: TestResultHandler_CollectTrainingResult (0.00s)
=== RUN   TestResultHandler_CollectBenchmarkResult
--- PASS: TestResultHandler_CollectBenchmarkResult (0.00s)
...
PASS
ok  	github.com/liqcui/cogninexus/internal/workflow	0.274s
```

## 🐛 故障排查

### 问题1: "未找到工作流结果"

**错误信息**:
```json
{
  "error": "未找到工作流结果",
  "details": "未找到工作流结果: xxx"
}
```

**解决方法**:
```bash
# 检查文件是否存在
ls -la /tmp/workflow-results/test-workflow-001/

# 检查文件权限
chmod 644 /tmp/workflow-results/test-workflow-001/metrics.json
```

### 问题2: "读取训练指标失败"

**错误信息**:
```json
{
  "error": "收集训练结果失败",
  "details": "读取训练指标失败: open /data/workflow-results/xxx/metrics.json: no such file or directory"
}
```

**解决方法**:
```bash
# 1. 检查存储路径配置
echo $GPUKUBEAI_RESULT_STORAGE_PATH

# 2. 创建目录
mkdir -p $GPUKUBEAI_RESULT_STORAGE_PATH

# 3. 检查workflow artifact输出
argo logs <workflow-name>
```

### 问题3: JSON解析错误

**错误信息**:
```json
{
  "error": "收集训练结果失败",
  "details": "解析训练指标失败: invalid character ..."
}
```

**解决方法**:
```bash
# 验证JSON格式
cat /tmp/workflow-results/test-workflow-001/metrics.json | jq .

# 修复JSON格式错误
```

## 📊 监控和日志

### 查看服务日志

```bash
# 实时查看日志
tail -f /var/log/workflow-service.log

# 过滤Result Collector日志
grep "result_collector" /var/log/workflow-service.log

# Kubernetes环境
kubectl logs -f deployment/workflow-service -n cogninexus | grep "result"
```

### 关键日志示例

**成功收集**:
```json
{
  "level": "info",
  "ts": "2024-05-15T14:35:00Z",
  "caller": "workflow/result_handler.go:50",
  "msg": "收集训练结果请求",
  "workflow_id": "test-workflow-001",
  "client_ip": "10.244.0.5"
}
{
  "level": "info",
  "ts": "2024-05-15T14:35:01Z",
  "caller": "workflow/result_handler.go:83",
  "msg": "训练结果收集成功",
  "workflow_id": "test-workflow-001",
  "status": "success"
}
```

**收集失败**:
```json
{
  "level": "error",
  "ts": "2024-05-15T14:35:00Z",
  "caller": "workflow/result_handler.go:58",
  "msg": "收集训练结果失败",
  "workflow_id": "test-workflow-001",
  "error": "读取训练指标失败: ..."
}
```

## 🔧 高级用法

### 1. 自定义存储路径

```go
// 可以为不同的tenant使用不同的存储路径
storagePath := filepath.Join("/data/workflow-results", tenantID)
resultCollector := workflow.NewResultCollector(storagePath)
```

### 2. 批量收集

```bash
#!/bin/bash
# 批量收集多个workflow的结果

WORKFLOWS=("workflow-001" "workflow-002" "workflow-003")

for wf in "${WORKFLOWS[@]}"; do
  echo "收集 $wf 的结果..."
  curl -X POST http://localhost:8080/api/v1/results/training/$wf/collect \
    -H "Authorization: Bearer ${TOKEN}"
done
```

### 3. 导出到文件

```bash
# 收集并保存到文件
curl -X POST http://localhost:8080/api/v1/results/training/test-workflow-001/collect \
  -H "Authorization: Bearer ${TOKEN}" \
  -o training_result_$(date +%Y%m%d_%H%M%S).json

# 批量导出
for wf in workflow-{001..100}; do
  curl -X GET http://localhost:8080/api/v1/results/$wf \
    -H "Authorization: Bearer ${TOKEN}" \
    -o "exports/${wf}.json"
done
```

## 🎓 下一步

现在您已经成功运行了Result Collector API，可以：

1. **集成到生产workflow**
   - 修改现有的Argo Workflow模板
   - 添加result collection步骤

2. **实施Training Analyzer API**
   - 继续架构修复计划
   - 添加AI分析能力

3. **优化和扩展**
   - 集成Prometheus监控
   - 添加数据库持久化
   - 实现批量操作

## 📚 参考资源

- [完整API文档](./api/RESULT_COLLECTOR_API.md)
- [实施报告](./RESULT_COLLECTOR_API_IMPLEMENTATION.md)
- [架构修复计划](./ARCHITECTURE_FIX_PLAN.md)

---

**需要帮助?** 查看日志或提交Issue到项目仓库

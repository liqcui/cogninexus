# Workflow API Quick Reference

## 🚀 Quick Start

### 1. Call Result Collector API from Workflow

```yaml
- name: collect-training-results
  inputs:
    parameters:
    - name: workflow-id
  container:
    image: curlimages/curl:latest
    command: [sh, -c]
    args:
    - |
      curl -X POST \
        http://workflow-service.cogninexus.svc.cluster.local:8080/api/v1/results/training/{{inputs.parameters.workflow-id}}/collect \
        -H "Authorization: Bearer ${JWT_TOKEN}" \
        -o /results/training_result.json
  volumeMounts:
  - name: results
    mountPath: /results
  env:
  - name: JWT_TOKEN
    valueFrom:
      secretKeyRef:
        name: workflow-jwt-token
        key: token
  outputs:
    artifacts:
    - name: result
      path: /results/training_result.json
```

### 2. Call Training Analyzer API from Workflow

```yaml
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
      curl -X POST \
        http://ai-gateway-service.cogninexus.svc.cluster.local:8081/api/v1/analysis/training \
        -H "Authorization: Bearer ${JWT_TOKEN}" \
        -H "Content-Type: application/json" \
        -d @/data/training_result.json \
        -o /results/analysis_result.json
  volumeMounts:
  - name: results
    mountPath: /results
  env:
  - name: JWT_TOKEN
    valueFrom:
      secretKeyRef:
        name: workflow-jwt-token
        key: token
  outputs:
    artifacts:
    - name: analysis
      path: /results/analysis_result.json
```

### 3. Generate Reports from Workflow

```yaml
- name: generate-reports
  inputs:
    artifacts:
    - name: analysis-result
      path: /data/analysis_result.json
  container:
    image: cogninexus/report-generator:v1.0
    command: [python, -m, app.main]
    args:
    - "--input=/data/analysis_result.json"
    - "--output-dir=/output"
    - "--format=both"
  volumeMounts:
  - name: results
    mountPath: /output
  outputs:
    artifacts:
    - name: pdf-report
      path: /output/report.pdf
      optional: true
    - name: html-report
      path: /output/report.html
      optional: true
```

## 📡 API Endpoints

### Result Collector API (workflow-service:8080)

| Endpoint | Method | Description | Auth |
|----------|--------|-------------|------|
| `/api/v1/results/training/{id}/collect` | POST | Collect training results | JWT |
| `/api/v1/results/benchmark/{id}/collect` | POST | Collect benchmark results | JWT |
| `/api/v1/results/{id}` | GET | Get collected results | JWT |

### Training Analyzer API (ai-gateway-service:8081)

| Endpoint | Method | Description | Auth |
|----------|--------|-------------|------|
| `/api/v1/analysis/training` | POST | Analyze training results | JWT |
| `/api/v1/analysis/benchmark` | POST | Analyze benchmark results | JWT |

## 🔐 Authentication

### Create JWT Secret

```bash
# Option 1: From login
TOKEN=$(curl -X POST http://api-gateway/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your-password"}' \
  | jq -r '.access_token')

kubectl create secret generic workflow-jwt-token \
  -n cogninexus \
  --from-literal=token="$TOKEN"
```

```bash
# Option 2: Service account (recommended for workflows)
kubectl apply -f deployments/kubernetes/base/workflow-jwt-secret.yaml
```

### Use JWT in Workflow

```yaml
env:
- name: JWT_TOKEN
  valueFrom:
    secretKeyRef:
      name: workflow-jwt-token
      key: token
      optional: true
```

## 📊 Data Models

### TrainingResult (Result Collector Output)

```json
{
  "workflow_id": "pytorch-training-abc123",
  "workflow_name": "resnet50-training",
  "job_type": "pytorch-training",
  "status": "success",
  "parameters": {
    "model_name": "resnet50",
    "gpu_count": 4,
    "epochs": 100,
    "batch_size": 256
  },
  "metrics": {
    "final_loss": 0.0234,
    "final_accuracy": 0.9512,
    "best_accuracy": 0.9534,
    "loss_history": [2.3, 1.8, ..., 0.0234]
  },
  "resource_usage": {
    "average_gpu_utilization": 85.2,
    "average_gpu_memory_used": 20.5,
    "gpu_memory_total": 24.0
  }
}
```

### AnalysisResult (Training Analyzer Output)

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
      "impact": "可以增加batch size以提升训练速度"
    }
  ],
  "recommendations": [
    {
      "priority": "medium",
      "category": "performance",
      "title": "增加batch size",
      "description": "当前显存使用仅85.4%，可以增加batch size至512或更大",
      "expected": "训练速度提升20-40%"
    }
  ],
  "detailed_analysis": "训练性能整体优秀。GPU利用率达到85.2%...",
  "predictions": {
    "estimated_improvement_percent": 15.5,
    "optimal_batch_size": 512
  }
}
```

## 🔍 Error Handling

### Check HTTP Status Code

```bash
HTTP_CODE=$(curl -w "%{http_code}" -o /results/result.json \
  -X POST "http://workflow-service:8080/api/v1/results/training/{{workflow_id}}/collect" \
  -H "Authorization: Bearer ${JWT_TOKEN}")

echo "HTTP状态码: $HTTP_CODE"

if [ "$HTTP_CODE" != "200" ]; then
  echo "❌ API调用失败"
  cat /results/result.json
  exit 1
fi

echo "✅ API调用成功"
```

### Common Error Codes

| Code | Meaning | Solution |
|------|---------|----------|
| 200 | Success | Continue to next step |
| 400 | Bad Request | Check request JSON format |
| 401 | Unauthorized | Verify JWT token is valid |
| 404 | Not Found | Check workflow ID exists |
| 500 | Server Error | Check service logs |

## 🧪 Testing

### Test Result Collector

```bash
# Manual API test
curl -X POST \
  http://workflow-service:8080/api/v1/results/training/test-workflow-123/collect \
  -H "Authorization: Bearer <jwt-token>" \
  | jq .
```

### Test Training Analyzer

```bash
# Prepare test data
cat > test_result.json <<EOF
{
  "workflow_id": "test-001",
  "job_type": "pytorch-training",
  "status": "success",
  "parameters": {"model_name": "resnet50", "gpu_count": 4},
  "metrics": {"final_loss": 0.0234, "final_accuracy": 0.9512},
  "resource_usage": {"average_gpu_utilization": 85.2}
}
EOF

# Call API
curl -X POST \
  http://ai-gateway-service:8081/api/v1/analysis/training \
  -H "Authorization: Bearer <jwt-token>" \
  -H "Content-Type: application/json" \
  -d @test_result.json \
  | jq .
```

### Test Complete Workflow

```bash
# Submit test workflow
kubectl create -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: test-complete-loop-
  namespace: cogninexus
spec:
  workflowTemplateRef:
    name: complete-benchmark-loop-fixed
  arguments:
    parameters:
    - name: test-type
      value: "gpu"
    - name: gpu-count
      value: "1"
    - name: enable-ai-analysis
      value: "true"
    - name: generate-report
      value: "true"
EOF

# Monitor execution
kubectl get workflows -n cogninexus -w
```

## 🐛 Troubleshooting

### Check Service Status

```bash
# Check if services are running
kubectl get pods -n cogninexus | grep -E 'workflow-service|ai-gateway-service'

# Check service logs
kubectl logs -n cogninexus -l app=workflow-service --tail=50
kubectl logs -n cogninexus -l app=ai-gateway-service --tail=50
```

### Verify JWT Token

```bash
# Check secret exists
kubectl get secret workflow-jwt-token -n cogninexus

# Decode token (base64)
kubectl get secret workflow-jwt-token -n cogninexus -o jsonpath='{.data.token}' | base64 -d
```

### Test Service Connectivity

```bash
# DNS resolution test
kubectl run -it --rm debug --image=curlimages/curl --restart=Never -n cogninexus -- \
  nslookup workflow-service.cogninexus.svc.cluster.local

# API connectivity test
kubectl run -it --rm debug --image=curlimages/curl --restart=Never -n cogninexus -- \
  curl http://workflow-service.cogninexus.svc.cluster.local:8080/health
```

### View Workflow Logs

```bash
# Get workflow name
WORKFLOW_NAME=$(kubectl get workflows -n cogninexus --sort-by=.metadata.creationTimestamp -o jsonpath='{.items[-1].metadata.name}')

# View workflow details
kubectl get workflow $WORKFLOW_NAME -n cogninexus -o yaml

# View step logs
kubectl logs -n cogninexus -l workflows.argoproj.io/workflow=$WORKFLOW_NAME --all-containers=true
```

## 📚 Examples

### Example 1: Training Analysis Workflow

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: pytorch-training-analysis-
  namespace: cogninexus
spec:
  workflowTemplateRef:
    name: ai-analysis-loop-fixed
  arguments:
    parameters:
    - name: target-workflow-id
      value: "pytorch-training-abc123"
    - name: analysis-type
      value: "training"
    - name: enable-llm-analysis
      value: "true"
    - name: generate-report
      value: "true"
    - name: report-format
      value: "both"
```

### Example 2: GPU Benchmark Workflow

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: gpu-benchmark-
  namespace: cogninexus
spec:
  workflowTemplateRef:
    name: complete-benchmark-loop-fixed
  arguments:
    parameters:
    - name: test-type
      value: "gpu"
    - name: gpu-count
      value: "4"
    - name: test-duration
      value: "600"
    - name: enable-ai-analysis
      value: "true"
    - name: enable-llm-analysis
      value: "true"
    - name: generate-report
      value: "true"
    - name: report-format
      value: "both"
```

### Example 3: CPU Benchmark Workflow

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: cpu-benchmark-
  namespace: cogninexus
spec:
  workflowTemplateRef:
    name: complete-benchmark-loop-fixed
  arguments:
    parameters:
    - name: test-type
      value: "cpu"
    - name: gpu-count
      value: "0"
    - name: test-duration
      value: "300"
    - name: enable-ai-analysis
      value: "true"
    - name: generate-report
      value: "true"
    - name: report-format
      value: "html"
```

## 🔗 Related Documentation

- [Result Collector API Documentation](../api/RESULT_COLLECTOR_API.md)
- [Training Analyzer API Documentation](../api/TRAINING_ANALYZER_API.md)
- [Workflow Migration Guide](../WORKFLOW_MIGRATION_GUIDE.md)
- [Architecture Fix Summary](../ARCHITECTURE_FIX_SUMMARY.md)

## 💡 Best Practices

1. **Always check HTTP status codes** in workflow steps
2. **Use service account tokens** for long-running workflows
3. **Set appropriate timeouts** for API calls (30s+)
4. **Enable retry logic** for transient failures
5. **Log API responses** for debugging
6. **Use artifacts** for passing data between steps
7. **Set optional: true** for non-critical artifacts

## 📞 Support

For issues or questions:
- GitHub Issues: https://github.com/liqcui/cogninexus/issues
- Documentation: `/docs`
- Service Logs: `kubectl logs -n cogninexus <pod-name>`

---

**Last Updated**: 2024-05-15
**Version**: v2.0

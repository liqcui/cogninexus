# Argo Workflow Migration Guide

## Overview

This guide explains how to migrate from the old Argo Workflow templates (using inline Python scripts) to the new microservices-based architecture (using Go service APIs).

## Architecture Change

### Before (Old Architecture)
```
Argo Workflow
  ↓
Inline Python Script (collect results)
  ↓
JSON File
  ↓
Inline Python Script (analyze)
  ↓
JSON File
  ↓
Report Generation
```

**Problems:**
- Logic duplicated in Python scripts and Go services
- No reuse of existing microservices
- Harder to maintain and test
- Violates microservices architecture principles

### After (New Architecture)
```
Argo Workflow
  ↓
Result Collector API (Go) - workflow-service:8080
  ↓
Training Analyzer API (Go) - ai-gateway-service:8081
  ↓
Report Generator API (Python) - report-generator
  ↓
PDF/HTML Reports
```

**Benefits:**
- Unified logic in Go microservices
- Reusable across different workflows
- Easier to maintain and test
- Follows microservices best practices
- Centralized authentication and authorization

## Migration Steps

### Step 1: Deploy Required Services

Ensure the following services are deployed and running:

```bash
# Check if services are running
kubectl get pods -n cogninexus | grep -E 'workflow-service|ai-gateway-service|report-generator'

# Expected output:
# workflow-service-xxxxx        1/1     Running
# ai-gateway-service-xxxxx      1/1     Running
# report-generator-xxxxx        1/1     Running
```

### Step 2: Create JWT Authentication Secret

**Option A: Using existing user token (recommended for production)**

```bash
# 1. Login to get JWT token
TOKEN=$(curl -X POST http://api-gateway/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your-password"}' \
  | jq -r '.access_token')

# 2. Create secret with the token
kubectl create secret generic workflow-jwt-token \
  -n cogninexus \
  --from-literal=token="$TOKEN"
```

**Option B: Using the manifest (for development/testing)**

```bash
# Edit the secret file and replace the token
vi deployments/kubernetes/base/workflow-jwt-secret.yaml

# Apply the secret
kubectl apply -f deployments/kubernetes/base/workflow-jwt-secret.yaml
```

**Option C: Generate a service account token (recommended for workflows)**

```bash
# Create a dedicated service account for workflows
kubectl apply -f - <<EOF
apiVersion: v1
kind: ServiceAccount
metadata:
  name: workflow-api-user
  namespace: cogninexus
---
apiVersion: v1
kind: Secret
metadata:
  name: workflow-jwt-token
  namespace: cogninexus
  annotations:
    kubernetes.io/service-account.name: workflow-api-user
type: kubernetes.io/service-account-token
EOF
```

### Step 3: Deploy ConfigMap for Service URLs

```bash
kubectl apply -f deployments/kubernetes/base/workflow-jwt-secret.yaml
```

### Step 4: Install New Workflow Templates

```bash
# Install the fixed AI analysis loop template
kubectl apply -f deployments/workflow-templates/analysis/ai-analysis-loop-fixed.yaml

# Install the fixed complete benchmark loop template
kubectl apply -f deployments/workflow-templates/examples/complete-benchmark-loop-fixed.yaml
```

### Step 5: Test the New Workflows

#### Test AI Analysis Loop

```bash
# Create a workflow from the template
kubectl create -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: ai-analysis-test-
  namespace: cogninexus
spec:
  workflowTemplateRef:
    name: ai-analysis-loop-fixed
  arguments:
    parameters:
    - name: target-workflow-id
      value: "pytorch-training-abc123"  # Replace with actual workflow ID
    - name: analysis-type
      value: "training"
    - name: enable-llm-analysis
      value: "true"
    - name: generate-report
      value: "true"
    - name: report-format
      value: "both"
EOF
```

#### Test Complete Benchmark Loop

```bash
# GPU benchmark test
kubectl create -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: gpu-benchmark-test-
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
    - name: test-duration
      value: "300"
    - name: enable-ai-analysis
      value: "true"
    - name: generate-report
      value: "true"
    - name: report-format
      value: "both"
EOF
```

### Step 6: Monitor Workflow Execution

```bash
# List workflows
kubectl get workflows -n cogninexus

# Get workflow details
kubectl get workflow <workflow-name> -n cogninexus -o yaml

# View workflow logs
kubectl logs -n cogninexus -l workflows.argoproj.io/workflow=<workflow-name> --all-containers=true

# View in Argo UI (if installed)
kubectl port-forward -n cogninexus svc/argo-server 2746:2746
# Then visit: http://localhost:2746
```

## Workflow Template Comparison

### Old Template (ai-analysis-loop.yaml)

```yaml
- name: collect-results
  script:
    image: python:3.11-slim
    command: [python]
    source: |
      import json
      import requests
      # Inline Python code to collect results
      # ...
```

### New Template (ai-analysis-loop-fixed.yaml)

```yaml
- name: collect-workflow-results-api
  container:
    image: curlimages/curl:latest
    command: [sh, -c]
    args:
    - |
      # Call Result Collector API
      HTTP_CODE=$(curl -w "%{http_code}" -o /results/collected_result.json \
        -X POST \
        "http://workflow-service.cogninexus.svc.cluster.local:8080/api/v1/results/training/{{workflow.parameters.target-workflow-id}}/collect" \
        -H "Authorization: Bearer ${JWT_TOKEN}")
    env:
    - name: JWT_TOKEN
      valueFrom:
        secretKeyRef:
          name: workflow-jwt-token
          key: token
```

## API Endpoints Reference

### Result Collector API (workflow-service:8080)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/results/training/{workflow_id}/collect` | POST | Collect training results |
| `/api/v1/results/benchmark/{workflow_id}/collect` | POST | Collect benchmark results |
| `/api/v1/results/{workflow_id}` | GET | Get collected results |

### Training Analyzer API (ai-gateway-service:8081)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/analysis/training` | POST | Analyze training results |
| `/api/v1/analysis/benchmark` | POST | Analyze benchmark results |

### Report Generator

**Container Image**: `cogninexus/report-generator:v1.0`

**Command**: `python -m app.main --input /data/input.json --output-dir /output --format both`

## Troubleshooting

### Issue: "401 Unauthorized" errors

**Solution**: Check JWT token validity

```bash
# Verify token exists
kubectl get secret workflow-jwt-token -n cogninexus

# Check token expiration (if using user token)
# User tokens typically expire after 15 minutes
# Consider using service account tokens for workflows
```

### Issue: "Connection refused" errors

**Solution**: Verify services are running

```bash
# Check service endpoints
kubectl get endpoints -n cogninexus workflow-service
kubectl get endpoints -n cogninexus ai-gateway-service

# Check service DNS resolution
kubectl run -it --rm debug --image=curlimages/curl --restart=Never -n cogninexus -- \
  nslookup workflow-service.cogninexus.svc.cluster.local
```

### Issue: "HTTP 500" errors from APIs

**Solution**: Check service logs

```bash
# Result Collector logs
kubectl logs -n cogninexus -l app=workflow-service --tail=100

# Training Analyzer logs
kubectl logs -n cogninexus -l app=ai-gateway-service --tail=100
```

### Issue: Workflow fails at result collection step

**Solution**: Verify the workflow being analyzed actually exists

```bash
# Check if the target workflow exists
kubectl get workflow <target-workflow-id> -n cogninexus

# Verify the workflow has completed and has artifacts
kubectl get workflow <target-workflow-id> -n cogninexus -o jsonpath='{.status.phase}'
# Should be "Succeeded"
```

## Rollback Plan

If you need to rollback to the old templates:

```bash
# Delete new templates
kubectl delete workflowtemplate ai-analysis-loop-fixed -n cogninexus
kubectl delete workflowtemplate complete-benchmark-loop-fixed -n cogninexus

# Reinstall old templates
kubectl apply -f deployments/workflow-templates/analysis/ai-analysis-loop.yaml
kubectl apply -f deployments/workflow-templates/examples/complete-benchmark-loop.yaml
```

## Migration Checklist

- [ ] Deploy workflow-service with Result Collector API
- [ ] Deploy ai-gateway-service with Training Analyzer API
- [ ] Deploy report-generator service
- [ ] Create JWT authentication secret
- [ ] Apply service URLs ConfigMap
- [ ] Install new workflow templates
- [ ] Test AI analysis workflow
- [ ] Test complete benchmark workflow
- [ ] Monitor workflow execution
- [ ] Update documentation for users
- [ ] Archive old workflow templates
- [ ] Update CI/CD pipelines (if any)

## Best Practices

1. **Use Service Account Tokens for Workflows**
   - User JWT tokens expire quickly (15 minutes)
   - Service account tokens are long-lived and more suitable for workflows

2. **Enable Error Handling**
   - All new templates include HTTP status code checking
   - Failed API calls will cause workflow step to fail
   - Use Argo's retry and timeout features for transient failures

3. **Monitor API Performance**
   - Check API response times in Grafana dashboards
   - Set up alerts for API failures

4. **Version Control**
   - Keep old templates in version control for rollback
   - Tag new templates with version numbers

5. **Security**
   - Rotate JWT tokens regularly
   - Use RBAC to limit workflow service account permissions
   - Enable network policies to restrict API access

## Next Steps

After successful migration:

1. **Phase 16.4**: Implement DAG visualization editor in frontend
2. **Phase 16.5**: Comprehensive integration testing and optimization
3. **Documentation**: Update user guides with new workflow examples
4. **Training**: Train users on new workflow template usage

## Support

For issues or questions:
- Check service logs: `kubectl logs -n cogninexus <pod-name>`
- Review API documentation: `docs/api/`
- Contact: CogniNexus Team

---

**Migration Date**: 2024-05-15
**Author**: CogniNexus Team
**Version**: v2.0

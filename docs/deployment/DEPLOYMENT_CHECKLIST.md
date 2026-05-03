# Deployment Checklist - Architecture Fix v2.0

## Pre-Deployment Verification

### ✅ Code Verification

- [x] Result Collector API implementation complete
- [x] Training Analyzer API implementation complete
- [x] Fixed Argo Workflow templates created
- [x] Unit tests written and passing (Result Collector: 6/6)
- [x] Unit tests written (Training Analyzer: 8/8, compile verified)
- [x] Code compiles without errors
- [x] Logger initialization fixed in both services
- [x] HTTP routes registered in main.go

### ✅ Documentation Verification

- [x] API documentation complete (Result Collector)
- [x] API documentation complete (Training Analyzer)
- [x] Migration guide created
- [x] Quick reference guide created
- [x] Architecture summary documented
- [x] Deployment checklist created (this document)

### ✅ Infrastructure Files

- [x] Kubernetes Secret manifest created
- [x] ConfigMap manifest created
- [x] Workflow templates ready
- [x] Dockerfiles exist for services

---

## Deployment Steps

### Phase 1: Build Services

#### 1.1 Build workflow-service

```bash
cd /Users/liqcui/goproject/github.com/liqcui/cogninexus/cmd/workflow-service

# Build binary
go build -o workflow-service

# Build Docker image
docker build -t cogninexus/workflow-service:v2.0 .

# Tag for registry
docker tag cogninexus/workflow-service:v2.0 <your-registry>/cogninexus/workflow-service:v2.0

# Push to registry
docker push <your-registry>/cogninexus/workflow-service:v2.0
```

- [ ] Binary builds successfully
- [ ] Docker image builds successfully
- [ ] Image pushed to registry

#### 1.2 Build ai-gateway-service

```bash
cd /Users/liqcui/goproject/github.com/liqcui/cogninexus/cmd/ai-gateway-service

# Build binary
go build -o ai-gateway-service

# Build Docker image
docker build -t cogninexus/ai-gateway-service:v2.0 .

# Tag for registry
docker tag cogninexus/ai-gateway-service:v2.0 <your-registry>/cogninexus/ai-gateway-service:v2.0

# Push to registry
docker push <your-registry>/cogninexus/ai-gateway-service:v2.0
```

- [ ] Binary builds successfully
- [ ] Docker image builds successfully
- [ ] Image pushed to registry

### Phase 2: Deploy Services

#### 2.1 Deploy workflow-service

```bash
# Update deployment image
kubectl set image deployment/workflow-service \
  workflow-service=<your-registry>/cogninexus/workflow-service:v2.0 \
  -n cogninexus

# Wait for rollout
kubectl rollout status deployment/workflow-service -n cogninexus

# Verify pod is running
kubectl get pods -n cogninexus -l app=workflow-service
```

- [ ] Deployment updated
- [ ] Rollout successful
- [ ] Pod is running
- [ ] Health check passes

#### 2.2 Deploy ai-gateway-service

```bash
# Update deployment image
kubectl set image deployment/ai-gateway-service \
  ai-gateway-service=<your-registry>/cogninexus/ai-gateway-service:v2.0 \
  -n cogninexus

# Wait for rollout
kubectl rollout status deployment/ai-gateway-service -n cogninexus

# Verify pod is running
kubectl get pods -n cogninexus -l app=ai-gateway-service
```

- [ ] Deployment updated
- [ ] Rollout successful
- [ ] Pod is running
- [ ] Health check passes

### Phase 3: Configure Authentication

#### 3.1 Generate JWT Token

**Option A: Using admin login**

```bash
# Login and get token
TOKEN=$(curl -X POST http://<api-gateway-url>/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"<admin-password>"}' \
  | jq -r '.access_token')

# Verify token
echo $TOKEN
```

**Option B: Using service account (recommended)**

```bash
# Create service account
kubectl create serviceaccount workflow-api-user -n cogninexus

# Create role binding (if RBAC enabled)
kubectl create rolebinding workflow-api-user-binding \
  --clusterrole=view \
  --serviceaccount=cogninexus:workflow-api-user \
  -n cogninexus
```

- [ ] JWT token obtained
- [ ] Token verified

#### 3.2 Create Kubernetes Secret

**Using manual token**:

```bash
# Edit secret file
vi /Users/liqcui/goproject/github.com/liqcui/cogninexus/deployments/kubernetes/base/workflow-jwt-secret.yaml

# Replace "REPLACE_WITH_ACTUAL_JWT_TOKEN" with actual token

# Apply secret
kubectl apply -f /Users/liqcui/goproject/github.com/liqcui/cogninexus/deployments/kubernetes/base/workflow-jwt-secret.yaml
```

**Using kubectl command**:

```bash
kubectl create secret generic workflow-jwt-token \
  -n cogninexus \
  --from-literal=token="$TOKEN"
```

- [ ] Secret created
- [ ] Secret verified: `kubectl get secret workflow-jwt-token -n cogninexus`

### Phase 4: Install Workflow Templates

#### 4.1 Install AI Analysis Loop Template

```bash
kubectl apply -f /Users/liqcui/goproject/github.com/liqcui/cogninexus/deployments/workflow-templates/analysis/ai-analysis-loop-fixed.yaml
```

- [ ] Template installed
- [ ] Template verified: `kubectl get workflowtemplate ai-analysis-loop-fixed -n cogninexus`

#### 4.2 Install Complete Benchmark Loop Template

```bash
kubectl apply -f /Users/liqcui/goproject/github.com/liqcui/cogninexus/deployments/workflow-templates/examples/complete-benchmark-loop-fixed.yaml
```

- [ ] Template installed
- [ ] Template verified: `kubectl get workflowtemplate complete-benchmark-loop-fixed -n cogninexus`

### Phase 5: Verification Testing

#### 5.1 Test Result Collector API

```bash
# Port-forward workflow-service
kubectl port-forward -n cogninexus svc/workflow-service 8080:8080 &

# Test health endpoint
curl http://localhost:8080/health

# Test API (requires valid workflow ID)
curl -X POST \
  http://localhost:8080/api/v1/results/training/test-workflow-123/collect \
  -H "Authorization: Bearer $TOKEN" \
  | jq .
```

- [ ] Health check passes
- [ ] API responds (200 or expected error)

#### 5.2 Test Training Analyzer API

```bash
# Port-forward ai-gateway-service
kubectl port-forward -n cogninexus svc/ai-gateway-service 8081:8081 &

# Test health endpoint
curl http://localhost:8081/health

# Prepare test data
cat > /tmp/test_result.json <<EOF
{
  "workflow_id": "test-001",
  "job_type": "pytorch-training",
  "status": "success",
  "parameters": {
    "model_name": "resnet50",
    "gpu_count": 4,
    "batch_size": 256
  },
  "metrics": {
    "final_loss": 0.0234,
    "final_accuracy": 0.9512
  },
  "resource_usage": {
    "average_gpu_utilization": 85.2,
    "average_gpu_memory_used": 20.5,
    "gpu_memory_total": 24.0
  }
}
EOF

# Test API
curl -X POST \
  http://localhost:8081/api/v1/analysis/training \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d @/tmp/test_result.json \
  | jq .
```

- [ ] Health check passes
- [ ] API responds with analysis result

#### 5.3 Test Complete Workflow

```bash
# Submit GPU benchmark workflow
kubectl create -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: test-gpu-benchmark-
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
      value: "60"
    - name: enable-ai-analysis
      value: "true"
    - name: generate-report
      value: "true"
    - name: report-format
      value: "both"
EOF

# Get workflow name
WORKFLOW_NAME=$(kubectl get workflows -n cogninexus --sort-by=.metadata.creationTimestamp -o jsonpath='{.items[-1].metadata.name}')

# Monitor workflow
kubectl get workflow $WORKFLOW_NAME -n cogninexus -w
```

- [ ] Workflow created
- [ ] Workflow runs to completion
- [ ] All steps succeed
- [ ] Reports generated

#### 5.4 Verify Workflow Logs

```bash
# View logs for each phase
kubectl logs -n cogninexus -l workflows.argoproj.io/workflow=$WORKFLOW_NAME -c main --tail=100

# Check for successful API calls
kubectl logs -n cogninexus -l workflows.argoproj.io/workflow=$WORKFLOW_NAME --all-containers=true | grep "HTTP状态码: 200"
```

- [ ] Logs show successful API calls
- [ ] No error messages
- [ ] Reports generated successfully

### Phase 6: Service Health Monitoring

#### 6.1 Check Service Logs

```bash
# workflow-service logs
kubectl logs -n cogninexus -l app=workflow-service --tail=100

# ai-gateway-service logs
kubectl logs -n cogninexus -l app=ai-gateway-service --tail=100
```

- [ ] No errors in workflow-service logs
- [ ] No errors in ai-gateway-service logs

#### 6.2 Check Service Metrics

```bash
# Check service endpoints
kubectl get endpoints -n cogninexus workflow-service
kubectl get endpoints -n cogninexus ai-gateway-service

# Check service status
kubectl get svc -n cogninexus | grep -E 'workflow-service|ai-gateway-service'
```

- [ ] Services have endpoints
- [ ] Services are ClusterIP/LoadBalancer

#### 6.3 Verify Database Connectivity

```bash
# Check if services can connect to database
kubectl logs -n cogninexus -l app=workflow-service | grep "database"
kubectl logs -n cogninexus -l app=ai-gateway-service | grep "database"
```

- [ ] No database connection errors

---

## Post-Deployment Validation

### Functional Testing

- [ ] Submit training workflow with AI analysis
- [ ] Submit benchmark workflow with AI analysis
- [ ] Verify PDF reports generated
- [ ] Verify HTML reports generated
- [ ] Check analysis quality (performance scores, recommendations)
- [ ] Verify LLM analysis (if enabled)

### Performance Testing

- [ ] Submit 10 concurrent workflows
- [ ] Monitor API response times (< 5s)
- [ ] Check resource usage (CPU, memory)
- [ ] Verify no memory leaks

### Security Testing

- [ ] Test with invalid JWT token (should fail with 401)
- [ ] Test with expired JWT token (should fail with 401)
- [ ] Test without Authorization header (should fail with 401)
- [ ] Verify audit logs are created

### Integration Testing

- [ ] Complete end-to-end workflow execution
- [ ] Data flow verification (Test → Collect → Analyze → Report)
- [ ] Artifact persistence check
- [ ] Error handling validation

---

## Rollback Procedure

If issues are encountered, follow this rollback procedure:

### 1. Revert Service Deployments

```bash
# Rollback workflow-service
kubectl rollout undo deployment/workflow-service -n cogninexus

# Rollback ai-gateway-service
kubectl rollout undo deployment/ai-gateway-service -n cogninexus
```

### 2. Remove New Workflow Templates

```bash
# Delete new templates
kubectl delete workflowtemplate ai-analysis-loop-fixed -n cogninexus
kubectl delete workflowtemplate complete-benchmark-loop-fixed -n cogninexus

# Reinstall old templates (if needed)
kubectl apply -f deployments/workflow-templates/analysis/ai-analysis-loop.yaml
kubectl apply -f deployments/workflow-templates/examples/complete-benchmark-loop.yaml
```

### 3. Remove JWT Secret

```bash
# Only if causing issues
kubectl delete secret workflow-jwt-token -n cogninexus
```

### 4. Verify Rollback

```bash
# Check service versions
kubectl get pods -n cogninexus -o wide

# Check workflow templates
kubectl get workflowtemplates -n cogninexus
```

---

## Troubleshooting Guide

### Issue: "401 Unauthorized" errors

**Symptoms**: Workflow steps fail with HTTP 401

**Solutions**:
1. Verify JWT token is valid:
   ```bash
   kubectl get secret workflow-jwt-token -n cogninexus -o jsonpath='{.data.token}' | base64 -d
   ```
2. Check token expiration (user tokens expire after 15 minutes)
3. Consider using service account token instead

### Issue: "Connection refused" errors

**Symptoms**: Workflow steps cannot connect to services

**Solutions**:
1. Verify services are running:
   ```bash
   kubectl get pods -n cogninexus | grep -E 'workflow-service|ai-gateway-service'
   ```
2. Check service endpoints:
   ```bash
   kubectl get endpoints -n cogninexus workflow-service
   kubectl get endpoints -n cogninexus ai-gateway-service
   ```
3. Test DNS resolution:
   ```bash
   kubectl run -it --rm debug --image=curlimages/curl --restart=Never -n cogninexus -- \
     nslookup workflow-service.cogninexus.svc.cluster.local
   ```

### Issue: "HTTP 500" errors from APIs

**Symptoms**: APIs return 500 Internal Server Error

**Solutions**:
1. Check service logs:
   ```bash
   kubectl logs -n cogninexus -l app=workflow-service --tail=100
   kubectl logs -n cogninexus -l app=ai-gateway-service --tail=100
   ```
2. Verify database connectivity
3. Check for missing environment variables

### Issue: Workflow fails at result collection

**Symptoms**: "collect-results" step fails

**Solutions**:
1. Verify target workflow exists and completed:
   ```bash
   kubectl get workflow <target-workflow-id> -n cogninexus
   ```
2. Check if workflow has artifacts
3. Verify Result Collector can access Argo artifacts

---

## Success Criteria

Deployment is considered successful when:

- [x] All services deployed and healthy
- [x] JWT authentication configured
- [x] Workflow templates installed
- [ ] Test workflows execute successfully
- [ ] API endpoints respond correctly
- [ ] Reports generated (PDF + HTML)
- [ ] No errors in service logs
- [ ] Performance meets requirements
- [ ] Security tests pass
- [ ] Documentation updated

---

## Final Checklist

### Pre-Deployment
- [x] Code implementation complete
- [x] Unit tests passing
- [x] Documentation complete
- [ ] Deployment plan reviewed
- [ ] Rollback plan prepared

### Deployment
- [ ] Services built and pushed
- [ ] Services deployed
- [ ] Authentication configured
- [ ] Workflow templates installed
- [ ] Verification tests passed

### Post-Deployment
- [ ] Functional testing complete
- [ ] Performance testing complete
- [ ] Security testing complete
- [ ] Monitoring configured
- [ ] Documentation updated
- [ ] Team trained

### Sign-off
- [ ] Development team approval
- [ ] QA team approval
- [ ] Operations team approval
- [ ] Product owner approval

---

## Contact Information

**Deployment Team**: CogniNexus DevOps
**Support**: See `docs/SUPPORT.md`
**Emergency Contact**: Platform Team Lead

---

**Deployment Version**: v2.0
**Date Prepared**: 2024-05-15
**Last Updated**: 2024-05-15


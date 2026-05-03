# CogniNexus Kubernetes Deployment Guide

## Overview

This guide covers deploying CogniNexus to Kubernetes using Kustomize for environment-specific configuration management.

## Prerequisites

- Kubernetes 1.28+ cluster
- kubectl CLI configured
- Kustomize 5.0+ (bundled with kubectl 1.27+)
- NVIDIA GPU Operator installed (for GPU workloads)
- Sufficient cluster resources:
  - 16+ CPU cores
  - 32+ GB RAM
  - 100+ GB storage
  - NVIDIA GPUs (for compute workloads)

## Architecture

### Service Ports

| Service | Port | Component | Purpose |
|---------|------|-----------|---------|
| api-gateway | 8000 | Gateway | Main entry point, routing |
| platform-service | 8080 | Platform | Platform management, tenants |
| gpu-resource-service | 8081 | Compute | GPU resource management |
| job-manager-service | 8082 | Compute | Job lifecycle management |
| scheduler-service | 8083 | Compute | Job scheduling |
| observability-service | 8084 | Observability | Metrics, monitoring, alerts |
| billing-service | 8085 | Observability | Cost tracking, billing |
| audit-service | 8086 | Observability | Audit logging |
| image-service | 8087 | Platform | Container image management |
| workflow-service | 8088 | Platform | Argo workflow integration |
| ai-service | 8093 | AI | AI insights, assistant, reports |

### Service Dependencies

```mermaid
graph TD
    A[api-gateway] --> B[platform-service]
    A --> C[ai-service]
    A --> D[workflow-service]

    E[scheduler-service] --> F[gpu-resource-service]
    E --> G[job-manager-service]

    G --> F

    H[observability-service] --> I[billing-service]
    H --> J[audit-service]

    subgraph Infrastructure
        K[PostgreSQL]
        L[Redis]
        M[MinIO]
    end

    B --> K
    C --> K
    F --> K
    G --> K
    E --> K
    I --> K
    J --> K
```

## Deployment Steps

### 1. Prepare Secrets

Create required secrets before deployment:

```bash
# JWT Secret for authentication
kubectl create secret generic jwt-secret \
  --from-literal=secret-key="$(openssl rand -base64 32)" \
  -n cogninexus-prod

# Database credentials
kubectl create secret generic postgres-secret \
  --from-literal=username=cogninexus \
  --from-literal=password="$(openssl rand -base64 32)" \
  --from-literal=database=cogninexus \
  -n cogninexus-infra

# Redis password
kubectl create secret generic redis-secret \
  --from-literal=password="$(openssl rand -base64 32)" \
  -n cogninexus-infra

# MinIO credentials
kubectl create secret generic minio-secret \
  --from-literal=access-key=cogninexus \
  --from-literal=secret-key="$(openssl rand -base64 32)" \
  -n cogninexus-infra
```

### 2. Install NVIDIA GPU Operator (Optional)

If your cluster has NVIDIA GPUs:

```bash
# Add NVIDIA Helm repository
helm repo add nvidia https://helm.ngc.nvidia.com/nvidia
helm repo update

# Install GPU Operator
helm install gpu-operator nvidia/gpu-operator \
  --namespace gpu-operator-system \
  --create-namespace \
  --set driver.enabled=true \
  --set dcgm-exporter.enabled=true \
  --set node-feature-discovery.enabled=true
```

### 3. Deploy Infrastructure

Deploy PostgreSQL, Redis, and MinIO:

```bash
cd deployments/kubernetes

# Create namespaces
kubectl apply -f base/namespace.yaml

# Deploy infrastructure
kubectl apply -f base/postgresql.yaml
kubectl apply -f base/redis.yaml
kubectl apply -f base/minio.yaml
kubectl apply -f base/minio-config.yaml

# Wait for infrastructure to be ready
kubectl wait --for=condition=ready pod -l app=postgresql -n cogninexus-infra --timeout=300s
kubectl wait --for=condition=ready pod -l app=redis -n cogninexus-infra --timeout=300s
kubectl wait --for=condition=ready pod -l app=minio -n cogninexus-infra --timeout=300s
```

### 4. Deploy Services with Kustomize

Deploy all services using kustomization.yaml:

```bash
# Deploy all services
kubectl apply -k base/

# Verify deployments
kubectl get deployments -n cogninexus-prod
kubectl get services -n cogninexus-prod
kubectl get pods -n cogninexus-prod
```

### 5. Deploy Individual Services (Alternative)

If you prefer deploying services individually:

```bash
# Core services
kubectl apply -f base/platform-service.yaml
kubectl apply -f base/auth-service.yaml
kubectl apply -f base/api-gateway.yaml
kubectl apply -f base/api-gateway-routes.yaml

# Compute services
kubectl apply -f base/gpu-resource-service.yaml
kubectl apply -f base/job-manager-service.yaml
kubectl apply -f base/scheduler-service.yaml

# Observability services
kubectl apply -f base/observability-service.yaml
kubectl apply -f base/billing-service.yaml
kubectl apply -f base/audit-service.yaml

# AI & Workflow services
kubectl apply -f base/ai-service.yaml
kubectl apply -f base/workflow-service.yaml
kubectl apply -f base/image-service.yaml

# Ingress
kubectl apply -f base/ingress.yaml
```

### 6. Run Database Migrations

```bash
# Get platform-service pod name
POD=$(kubectl get pod -l app=platform-service -n cogninexus-prod -o jsonpath='{.items[0].metadata.name}')

# Run migrations
kubectl exec -it $POD -n cogninexus-prod -- /app/migrate up
```

### 7. Verify Deployment

Check that all services are running:

```bash
# Check pod status
kubectl get pods -n cogninexus-prod -w

# Check service endpoints
kubectl get svc -n cogninexus-prod

# Check logs
kubectl logs -l app=platform-service -n cogninexus-prod --tail=50

# Test health endpoints
kubectl run curl-test --image=curlimages/curl --rm -it --restart=Never -- \
  curl http://platform-service.cogninexus-prod.svc.cluster.local:8080/health
```

## Environment-Specific Deployments

### Development

```bash
kubectl apply -k overlays/dev/
```

### Staging

```bash
kubectl apply -k overlays/staging/
```

### Production

```bash
kubectl apply -k overlays/prod/
```

## Scaling

### Manual Scaling

```bash
# Scale specific service
kubectl scale deployment gpu-resource-service --replicas=3 -n cogninexus-prod

# Scale all compute services
kubectl scale deployment -l component=compute --replicas=3 -n cogninexus-prod
```

### Horizontal Pod Autoscaler (HPA)

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: gpu-resource-service-hpa
  namespace: cogninexus-prod
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: gpu-resource-service
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

## Monitoring

### Prometheus Integration

All services expose metrics on port 9090:

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: cogninexus-services
  namespace: cogninexus-prod
spec:
  selector:
    matchLabels:
      app.kubernetes.io/part-of: cogninexus
  endpoints:
  - port: metrics
    interval: 30s
    path: /metrics
```

### Grafana Dashboards

Import pre-built dashboards:

```bash
kubectl apply -f monitoring/grafana-dashboards/
```

## Troubleshooting

### Services Not Starting

```bash
# Check pod events
kubectl describe pod <pod-name> -n cogninexus-prod

# Check logs
kubectl logs <pod-name> -n cogninexus-prod --previous

# Check resource constraints
kubectl top pods -n cogninexus-prod
kubectl top nodes
```

### Database Connection Issues

```bash
# Test PostgreSQL connectivity
kubectl run psql-test --image=postgres:15 --rm -it --restart=Never -- \
  psql -h postgresql.cogninexus-infra.svc.cluster.local -U cogninexus -d cogninexus

# Check Redis connectivity
kubectl run redis-test --image=redis:7 --rm -it --restart=Never -- \
  redis-cli -h redis.cogninexus-infra.svc.cluster.local ping
```

### Service Discovery Issues

```bash
# Check Consul agents (if enabled)
kubectl get pods -l app=consul -n cogninexus-infra

# Test DNS resolution
kubectl run dns-test --image=busybox --rm -it --restart=Never -- \
  nslookup gpu-resource-service.cogninexus-prod.svc.cluster.local
```

### GPU Allocation Issues

```bash
# Check NVIDIA GPU Operator
kubectl get pods -n gpu-operator-system

# Verify GPU resources
kubectl describe node <gpu-node-name> | grep nvidia.com/gpu

# Check GPU device plugin
kubectl logs -l app=nvidia-device-plugin-daemonset -n gpu-operator-system
```

## Backup and Recovery

### Database Backup

```bash
# Backup PostgreSQL
kubectl exec -n cogninexus-infra postgresql-0 -- \
  pg_dump -U cogninexus cogninexus | gzip > cogninexus-backup-$(date +%Y%m%d).sql.gz

# Restore PostgreSQL
gunzip -c cogninexus-backup-20260507.sql.gz | \
  kubectl exec -i -n cogninexus-infra postgresql-0 -- \
  psql -U cogninexus -d cogninexus
```

### MinIO Backup

```bash
# Install MinIO client
kubectl run mc-client --image=minio/mc --rm -it --restart=Never -- sh

# Inside mc-client pod:
mc alias set minio http://minio.cogninexus-infra.svc.cluster.local:9000 <access-key> <secret-key>
mc mirror minio/cogninexus-artifacts /backup/
```

## Uninstallation

### Remove All Services

```bash
# Delete all CogniNexus resources
kubectl delete -k base/

# Delete namespaces
kubectl delete namespace cogninexus-prod
kubectl delete namespace cogninexus-infra

# Delete secrets
kubectl delete secret jwt-secret postgres-secret redis-secret minio-secret
```

## Security Best Practices

1. **Network Policies**: Restrict pod-to-pod communication
2. **Pod Security Policies**: Enforce security contexts
3. **RBAC**: Minimize service account permissions
4. **Secrets Management**: Use external secret stores (Vault, AWS Secrets Manager)
5. **Image Security**: Scan images for vulnerabilities
6. **TLS**: Enable TLS for all service-to-service communication

## Performance Tuning

### Database Optimization

```yaml
# PostgreSQL resource tuning
resources:
  requests:
    cpu: 2000m
    memory: 4Gi
  limits:
    cpu: 4000m
    memory: 8Gi

# Connection pooling
env:
  - name: DB_MAX_OPEN_CONNS
    value: "100"
  - name: DB_MAX_IDLE_CONNS
    value: "25"
  - name: DB_CONN_MAX_LIFETIME
    value: "5m"
```

### Redis Optimization

```yaml
# Redis persistence disabled for caching
config: |
  save ""
  maxmemory 2gb
  maxmemory-policy allkeys-lru
```

## Support

- Documentation: https://docs.cogninexus.com
- GitHub Issues: https://github.com/liqcui/cogninexus/issues
- Slack: #cogninexus-platform

## Version History

- **v0.1.0** (2026-05-07): Initial release with 14 microservices
  - Phase 1: AI service consolidation complete
  - Phase 2: Service architecture finalized
  - Full Kubernetes deployment support

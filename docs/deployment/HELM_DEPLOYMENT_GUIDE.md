# CogniNexus Helm Deployment Guide

Complete guide for deploying CogniNexus using Helm charts across different environments.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Environment-Specific Deployments](#environment-specific-deployments)
- [Configuration](#configuration)
- [Post-Deployment Setup](#post-deployment-setup)
- [Monitoring and Observability](#monitoring-and-observability)
- [Upgrades and Rollbacks](#upgrades-and-rollbacks)
- [Troubleshooting](#troubleshooting)
- [Best Practices](#best-practices)

## Prerequisites

### Required Tools

```bash
# Install kubectl (1.28+)
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/darwin/arm64/kubectl"
chmod +x kubectl
sudo mv kubectl /usr/local/bin/

# Install Helm (3.13+)
curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash

# Verify installations
kubectl version --client
helm version
```

### Kubernetes Cluster Requirements

- **Kubernetes Version**: 1.28 or higher
- **Storage**: Dynamic PV provisioner (e.g., AWS EBS, GCE PD, local-path)
- **Network**: CNI plugin installed (Calico, Flannel, Cilium)
- **GPU Nodes** (optional): NVIDIA GPU with proper drivers

### Verify Cluster Access

```bash
# Check cluster connection
kubectl cluster-info

# Verify node status
kubectl get nodes

# Check storage classes
kubectl get storageclass
```

## Quick Start

### 1. Clone Repository

```bash
git clone https://github.com/liqcui/cogninexus.git
cd cogninexus
```

### 2. Install Development Environment

```bash
# Create namespace
kubectl create namespace cogninexus-dev

# Install with development values
helm install cogninexus ./helm/cogninexus \
  --namespace cogninexus-dev \
  --values ./helm/cogninexus/values-dev.yaml \
  --wait
```

### 3. Verify Deployment

```bash
# Check pod status
kubectl get pods -n cogninexus-dev

# Check services
kubectl get svc -n cogninexus-dev

# Wait for all pods to be ready
kubectl wait --for=condition=ready pod \
  --all -n cogninexus-dev \
  --timeout=300s
```

### 4. Access API Gateway

```bash
# Port forward to API Gateway
kubectl port-forward -n cogninexus-dev \
  svc/cogninexus-api-gateway 8000:8000

# Test in another terminal
curl http://localhost:8000/health
```

## Environment-Specific Deployments

### Development Environment

**Characteristics:**
- Single replicas for all services
- Minimal resource requirements
- Local storage
- No TLS/Ingress
- Monitoring disabled

```bash
helm install cogninexus-dev ./helm/cogninexus \
  --namespace cogninexus-dev \
  --create-namespace \
  --values ./helm/cogninexus/values-dev.yaml \
  --set global.environment=dev
```

**Resource Requirements:**
- CPU: ~3 cores
- Memory: ~4 GB
- Storage: ~30 GB

### Staging Environment

**Characteristics:**
- 2 replicas for critical services
- Moderate resources
- HA database and cache
- TLS with staging certificates
- Full monitoring enabled

```bash
# Prerequisites: cert-manager installed
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.14.0/cert-manager.yaml

# Install staging
helm install cogninexus-staging ./helm/cogninexus \
  --namespace cogninexus-staging \
  --create-namespace \
  --values ./helm/cogninexus/values-staging.yaml \
  --set ingress.hosts[0].host=staging.cogninexus.io
```

**Resource Requirements:**
- CPU: ~15 cores
- Memory: ~20 GB
- Storage: ~150 GB

### Production Environment

**Characteristics:**
- 3+ replicas for all services
- High resource allocation
- HA cluster for database and cache
- Production TLS certificates
- Full monitoring and alerting
- Backup enabled

```bash
# Create production namespace
kubectl create namespace cogninexus-prod

# Create secrets for production
kubectl create secret generic cogninexus-secrets \
  -n cogninexus-prod \
  --from-literal=postgresql-password=$(openssl rand -base64 32) \
  --from-literal=redis-password=$(openssl rand -base64 32) \
  --from-literal=jwt-secret=$(openssl rand -base64 64)

# Install production
helm install cogninexus ./helm/cogninexus \
  --namespace cogninexus-prod \
  --values ./helm/cogninexus/values-prod.yaml \
  --set global.imageRegistry=registry.cogninexus.io/ \
  --set ingress.hosts[0].host=api.cogninexus.io \
  --wait \
  --timeout 15m
```

**Resource Requirements:**
- CPU: ~40 cores
- Memory: ~60 GB
- Storage: ~800 GB

## Configuration

### Custom Values Override

Create `custom-values.yaml`:

```yaml
# custom-values.yaml
global:
  environment: custom
  imageRegistry: "myregistry.io/"

# Override specific service
apiGateway:
  replicaCount: 5
  resources:
    requests:
      cpu: 2000m
      memory: 2Gi

# Database tuning
postgresql:
  replicaCount: 3
  persistence:
    size: 500Gi
  resources:
    requests:
      cpu: 4000m
      memory: 8Gi
    limits:
      cpu: 8000m
      memory: 16Gi

# Enable GPU support
gpu:
  enabled: true
  operator:
    enabled: true
  resourceLimits:
    nvidia.com/gpu: 16
```

Install with custom values:

```bash
helm install cogninexus ./helm/cogninexus \
  -f values-prod.yaml \
  -f custom-values.yaml \
  --namespace cogninexus
```

### Image Registry Configuration

For private registries:

```bash
# Create image pull secret
kubectl create secret docker-registry regcred \
  --docker-server=registry.cogninexus.io \
  --docker-username=myuser \
  --docker-password=mypassword \
  --docker-email=myemail@example.com \
  -n cogninexus

# Update values
helm install cogninexus ./helm/cogninexus \
  --set global.imageRegistry=registry.cogninexus.io/ \
  --set global.imagePullSecrets[0].name=regcred \
  -n cogninexus
```

### Ingress Configuration

#### NGINX Ingress Controller

```bash
# Install NGINX Ingress
helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx
helm repo update

helm install ingress-nginx ingress-nginx/ingress-nginx \
  --namespace ingress-nginx \
  --create-namespace \
  --set controller.service.type=LoadBalancer

# Deploy CogniNexus with Ingress
helm install cogninexus ./helm/cogninexus \
  --set ingress.enabled=true \
  --set ingress.className=nginx \
  --set ingress.hosts[0].host=cogninexus.example.com
```

#### TLS with cert-manager

```bash
# Install cert-manager
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.14.0/cert-manager.yaml

# Create ClusterIssuer
cat <<EOF | kubectl apply -f -
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: admin@cogninexus.io
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
    - http01:
        ingress:
          class: nginx
EOF

# Deploy with TLS
helm install cogninexus ./helm/cogninexus \
  --set ingress.enabled=true \
  --set ingress.tls[0].secretName=cogninexus-tls \
  --set ingress.tls[0].hosts[0]=cogninexus.example.com \
  --set ingress.annotations."cert-manager\.io/cluster-issuer"=letsencrypt-prod
```

## Post-Deployment Setup

### 1. Database Initialization

```bash
# Run migrations
kubectl exec -n cogninexus \
  $(kubectl get pod -n cogninexus -l app=api-gateway -o jsonpath='{.items[0].metadata.name}') \
  -- /app/migrate up

# Verify migrations
kubectl exec -n cogninexus \
  -it cogninexus-postgresql-0 \
  -- psql -U cogninexus -d cogninexus -c "\dt"
```

### 2. Create Admin User

```bash
# Create initial admin
kubectl exec -n cogninexus \
  $(kubectl get pod -n cogninexus -l app=auth-service -o jsonpath='{.items[0].metadata.name}') \
  -- /app/create-admin \
    --username admin \
    --email admin@cogninexus.io \
    --password changeme
```

### 3. Load Sample Data (Development Only)

```bash
# Load sample tenants and users
kubectl exec -n cogninexus \
  -it cogninexus-postgresql-0 \
  -- psql -U cogninexus -d cogninexus -f /scripts/seed-data.sql
```

### 4. Verify Service Health

```bash
# Check all service health endpoints
for svc in api-gateway auth-service gpu-resource-service; do
  echo "Checking $svc..."
  kubectl exec -n cogninexus \
    $(kubectl get pod -n cogninexus -l app=$svc -o jsonpath='{.items[0].metadata.name}') \
    -- wget -qO- http://localhost:8000/health
done
```

## Monitoring and Observability

### Access Prometheus

```bash
# Port forward
kubectl port-forward -n cogninexus svc/cogninexus-prometheus 9090:9090

# Open browser: http://localhost:9090
```

**Useful Queries:**
```promql
# Request rate by service
rate(http_requests_total[5m])

# Error rate
rate(http_requests_total{status=~"5.."}[5m])

# GPU utilization
dcgm_gpu_utilization

# Pod memory usage
container_memory_usage_bytes{namespace="cogninexus"}
```

### Access Grafana

```bash
# Port forward
kubectl port-forward -n cogninexus svc/cogninexus-grafana 3000:3000

# Get admin password
kubectl get secret -n cogninexus cogninexus-grafana \
  -o jsonpath="{.data.admin-password}" | base64 --decode

# Open browser: http://localhost:3000
```

**Pre-built Dashboards:**
- CogniNexus Overview
- Service Metrics
- GPU Utilization
- Database Performance
- Kubernetes Cluster

### View Logs

```bash
# Stream logs from all API Gateway pods
kubectl logs -n cogninexus -l app=api-gateway -f

# Logs from specific service
kubectl logs -n cogninexus -l app=auth-service --tail=100

# Logs from all services
kubectl logs -n cogninexus -l release=cogninexus --all-containers --tail=50
```

### Distributed Tracing (Optional)

```bash
# Install Jaeger
kubectl create namespace observability
kubectl apply -n observability -f https://raw.githubusercontent.com/jaegertracing/jaeger-operator/main/deploy/crds/jaegertracing.io_jaegers_crd.yaml
kubectl apply -n observability -f https://raw.githubusercontent.com/jaegertracing/jaeger-operator/main/deploy/service_account.yaml
kubectl apply -n observability -f https://raw.githubusercontent.com/jaegertracing/jaeger-operator/main/deploy/role.yaml
kubectl apply -n observability -f https://raw.githubusercontent.com/jaegertracing/jaeger-operator/main/deploy/role_binding.yaml
kubectl apply -n observability -f https://raw.githubusercontent.com/jaegertracing/jaeger-operator/main/deploy/operator.yaml
```

## Upgrades and Rollbacks

### Upgrade to New Version

```bash
# Update Helm repository
helm repo update

# Check what will change
helm diff upgrade cogninexus cogninexus/cogninexus \
  --namespace cogninexus \
  --values values-prod.yaml

# Perform upgrade
helm upgrade cogninexus cogninexus/cogninexus \
  --namespace cogninexus \
  --values values-prod.yaml \
  --wait \
  --timeout 10m

# Verify upgrade
kubectl rollout status deployment/cogninexus-api-gateway -n cogninexus
```

### Rollback

```bash
# View release history
helm history cogninexus -n cogninexus

# Rollback to previous release
helm rollback cogninexus -n cogninexus

# Rollback to specific revision
helm rollback cogninexus 3 -n cogninexus

# Verify rollback
kubectl get pods -n cogninexus -w
```

### Zero-Downtime Upgrades

Ensure proper rolling update configuration:

```yaml
# values.yaml
apiGateway:
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0

  readinessProbe:
    httpGet:
      path: /ready
      port: http
    initialDelaySeconds: 10
    periodSeconds: 5
    failureThreshold: 3
```

## Troubleshooting

### Pods Not Starting

```bash
# Check pod status
kubectl get pods -n cogninexus

# Describe problematic pod
kubectl describe pod <pod-name> -n cogninexus

# Check events
kubectl get events -n cogninexus --sort-by='.lastTimestamp'

# Common issues:
# 1. ImagePullBackOff - check image name and pull secrets
# 2. CrashLoopBackOff - check logs
# 3. Pending - check PVC and resource availability
```

### Database Connection Errors

```bash
# Check PostgreSQL pod
kubectl get pod -n cogninexus -l app=postgresql

# Test connectivity
kubectl exec -it -n cogninexus \
  $(kubectl get pod -n cogninexus -l app=api-gateway -o jsonpath='{.items[0].metadata.name}') \
  -- nc -zv cogninexus-postgresql 5432

# Check PostgreSQL logs
kubectl logs -n cogninexus cogninexus-postgresql-0

# Verify credentials
kubectl get secret -n cogninexus cogninexus-postgresql \
  -o jsonpath='{.data.postgres-password}' | base64 --decode
```

### Service Discovery Issues

```bash
# Check Consul cluster
kubectl exec -it -n cogninexus cogninexus-consul-0 -- consul members

# View registered services
kubectl exec -it -n cogninexus cogninexus-consul-0 -- consul catalog services

# Check service health
kubectl exec -it -n cogninexus cogninexus-consul-0 -- consul catalog nodes -service=auth-service
```

### Performance Issues

```bash
# Check resource utilization
kubectl top nodes
kubectl top pods -n cogninexus

# Check HPA status
kubectl get hpa -n cogninexus

# Identify bottlenecks
kubectl exec -n cogninexus \
  $(kubectl get pod -n cogninexus -l app=api-gateway -o jsonpath='{.items[0].metadata.name}') \
  -- wget -qO- http://localhost:6060/debug/pprof/profile?seconds=30 > cpu.prof
```

### GPU Issues

```bash
# Check GPU availability
kubectl get nodes -o custom-columns=NAME:.metadata.name,GPUs:.status.capacity.'nvidia\.com/gpu'

# Check GPU Operator
kubectl get pods -n gpu-operator-resources

# Verify DCGM Exporter
kubectl logs -n gpu-operator-resources -l app=nvidia-dcgm-exporter

# Test GPU allocation
kubectl run gpu-test --image=nvidia/cuda:11.8.0-base-ubuntu22.04 \
  --limits=nvidia.com/gpu=1 \
  --command -- nvidia-smi
```

## Best Practices

### 1. Resource Management

- Always set resource requests and limits
- Use HPA for auto-scaling
- Monitor resource utilization regularly
- Reserve resources for system components

### 2. Security

- Use RBAC with principle of least privilege
- Enable NetworkPolicies
- Rotate secrets regularly
- Use Pod Security Standards
- Enable audit logging

### 3. High Availability

- Deploy at least 3 replicas for critical services
- Use anti-affinity rules to spread pods across nodes
- Configure proper health checks
- Use PodDisruptionBudgets

### 4. Backup and Disaster Recovery

- Enable automated backups for PostgreSQL
- Test restore procedures regularly
- Use separate namespace for backups
- Store backups in different region/cloud

### 5. Monitoring

- Set up alerts for critical metrics
- Monitor all components (services, database, cache, GPU)
- Use distributed tracing for debugging
- Implement log aggregation

### 6. Upgrades

- Test upgrades in staging first
- Use blue-green or canary deployments for critical changes
- Keep rollback plan ready
- Monitor metrics closely after upgrades

## Next Steps

After successful deployment:

1. **Configure Monitoring Alerts**: Set up Prometheus AlertManager
2. **Set Up Backup Schedule**: Configure automated database backups
3. **Load Testing**: Verify system performance under load
4. **Security Audit**: Run security scans on deployed images
5. **Documentation**: Document custom configurations and procedures

## Support

- **Documentation**: https://docs.cogninexus.io
- **GitHub Issues**: https://github.com/liqcui/cogninexus/issues
- **Community**: https://github.com/liqcui/cogninexus/discussions

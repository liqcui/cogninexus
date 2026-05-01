# CogniNexus Deployment Guide

**Version**: 1.0.0
**Date**: 2026-05-01
**Status**: Production Ready

---

## Table of Contents

1. [Overview](#overview)
2. [Prerequisites](#prerequisites)
3. [Quick Start](#quick-start)
4. [Deployment Methods](#deployment-methods)
5. [Environment Configuration](#environment-configuration)
6. [Monitoring & Operations](#monitoring--operations)
7. [Troubleshooting](#troubleshooting)

---

## Overview

CogniNexus is a cloud-native GPU resource management platform designed for enterprise-scale deployment on Kubernetes.

**Key Features:**
- 11 microservices + 1 frontend application
- Kubernetes-native deployment
- Multi-environment support (dev/staging/production)
- Auto-scaling and high availability
- Comprehensive monitoring and alerting

---

## Prerequisites

### Required Software

| Tool | Version | Purpose |
|------|---------|---------|
| Kubernetes | 1.28+ | Container orchestration |
| Helm | 3.13+ | Package management |
| kubectl | 1.28+ | Kubernetes CLI |
| Docker | 24.0+ | Container runtime |
| Go | 1.22+ | Building services |
| Node.js | 18+ | Building frontend |

### Cluster Requirements

**Minimum (Development):**
- 3 nodes
- 12 CPU cores
- 24GB RAM
- 200GB storage

**Recommended (Production):**
- 10+ nodes (including GPU nodes)
- 50+ CPU cores
- 100GB+ RAM
- 1TB+ storage
- NVIDIA GPUs (optional but recommended)

### External Services (Production)

- Managed PostgreSQL (AWS RDS / GCP Cloud SQL / Azure Database)
- Managed Redis (AWS ElastiCache / GCP Memorystore / Azure Cache)
- Object Storage (S3 / GCS / Azure Blob)
- Load Balancer
- DNS provider
- SSL/TLS certificates

---

## Quick Start

### Option 1: Docker Compose (Local Development)

```bash
# Clone repository
git clone https://github.com/liqcui/cogninexus.git
cd cogninexus

# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Access services
# Frontend: http://localhost:3000
# Auth API: http://localhost:8080
# GPU API: http://localhost:8081

# Stop services
docker-compose down
```

### Option 2: Kubernetes with Helm

```bash
# Add Helm repository (if published)
helm repo add cogninexus https://charts.cogninexus.io
helm repo update

# Install CogniNexus
helm install cogninexus cogninexus/cogninexus \
  --namespace cogninexus \
  --create-namespace \
  --values values-production.yaml

# Check deployment status
kubectl get pods -n cogninexus
helm status cogninexus -n cogninexus
```

---

## Deployment Methods

### 1. Local Development with Docker Compose

**Use Case:** Local development and testing

```bash
# Build all Docker images
chmod +x scripts/build-docker-images.sh
./scripts/build-docker-images.sh

# Start services
docker-compose up -d

# Initialize database
docker-compose exec postgres psql -U cogninexus -d cogninexus -f /migrations/001_init_schema.up.sql
```

**Access:**
- Frontend: http://localhost:3000
- API Gateway: http://localhost:8080
- PostgreSQL: localhost:5432
- Redis: localhost:6379

### 2. Kubernetes Development Environment

**Use Case:** Development cluster

```bash
# Create namespace
kubectl create namespace cogninexus-dev

# Install with dev values
helm install cogninexus ./deployments/helm/cogninexus \
  --namespace cogninexus-dev \
  --values deployments/helm/cogninexus/values-dev.yaml

# Port forward to access services
kubectl port-forward -n cogninexus-dev svc/cogninexus-frontend 3000:3000
kubectl port-forward -n cogninexus-dev svc/cogninexus-auth-service 8080:8080
```

### 3. Staging Environment

**Use Case:** Pre-production testing

**Prerequisites:**
- Managed PostgreSQL instance
- Managed Redis instance
- SSL certificate

```bash
# Update values-staging.yaml with your database URLs
nano deployments/helm/cogninexus/values-staging.yaml

# Install
helm install cogninexus ./deployments/helm/cogninexus \
  --namespace cogninexus-staging \
  --create-namespace \
  --values deployments/helm/cogninexus/values-staging.yaml \
  --set config.databaseUrl="postgresql://user:pass@your-db:5432/cogninexus" \
  --set config.redisUrl="redis://:pass@your-redis:6379/0"

# Wait for rollout
kubectl rollout status deployment -n cogninexus-staging
```

### 4. Production Deployment

**Use Case:** Production workloads

**Step 1: Prepare Infrastructure**

```bash
# Create namespace
kubectl create namespace cogninexus

# Create secrets
kubectl create secret generic cogninexus-secrets \
  --from-literal=jwt-secret="your-secret-key" \
  --from-literal=database-url="postgresql://..." \
  --from-literal=redis-url="redis://..." \
  -n cogninexus

# Create TLS certificate (if using cert-manager)
kubectl apply -f - <<EOF
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: cogninexus-tls
  namespace: cogninexus
spec:
  secretName: cogninexus-tls
  issuerRef:
    name: letsencrypt-prod
    kind: ClusterIssuer
  dnsNames:
    - cogninexus.io
    - www.cogninexus.io
EOF
```

**Step 2: Deploy**

```bash
# Install CogniNexus
helm install cogninexus ./deployments/helm/cogninexus \
  --namespace cogninexus \
  --values deployments/helm/cogninexus/values-production.yaml \
  --set config.databaseUrl="$DATABASE_URL" \
  --set config.redisUrl="$REDIS_URL" \
  --set config.jwtSecret="$JWT_SECRET" \
  --wait \
  --timeout 10m

# Verify deployment
kubectl get pods -n cogninexus
kubectl get ingress -n cogninexus
```

**Step 3: Verify**

```bash
# Check all pods are running
kubectl get pods -n cogninexus --watch

# Check service endpoints
kubectl get svc -n cogninexus

# Test auth service
curl https://cogninexus.io/api/v1/health

# View logs
kubectl logs -f deployment/cogninexus-auth-service -n cogninexus
```

---

## Environment Configuration

### Development (values-dev.yaml)

- **Replicas**: 1 per service
- **Database**: In-cluster PostgreSQL
- **Redis**: In-cluster Redis
- **TLS**: Disabled
- **Monitoring**: Disabled
- **Resources**: Minimal

### Staging (values-staging.yaml)

- **Replicas**: 2 per service
- **Database**: Managed service
- **Redis**: Managed service
- **TLS**: Enabled (Let's Encrypt Staging)
- **Monitoring**: Enabled
- **Resources**: Medium

### Production (values-production.yaml)

- **Replicas**: 3+ per service
- **Database**: Managed service (RDS/Cloud SQL)
- **Redis**: Managed service (ElastiCache/Memorystore)
- **TLS**: Enabled (Let's Encrypt Production)
- **Monitoring**: Full stack
- **Resources**: Production-grade
- **Backup**: Enabled (daily)

---

## Building Docker Images

### Automated Build

```bash
# Build all images
chmod +x scripts/build-docker-images.sh
./scripts/build-docker-images.sh

# Build and push to registry
PUSH_IMAGES=true \
DOCKER_REGISTRY=docker.io \
DOCKER_ORG=cogninexus \
VERSION=1.0.0 \
./scripts/build-docker-images.sh
```

### Manual Build

```bash
# Build backend service
docker build \
  --build-arg SERVICE_NAME=auth-service \
  --build-arg SERVICE_PORT=8080 \
  -t cogninexus/auth-service:1.0.0 \
  -f Dockerfile \
  .

# Build frontend
docker build \
  -t cogninexus/frontend:1.0.0 \
  -f web/Dockerfile \
  web/

# Push to registry
docker push cogninexus/auth-service:1.0.0
docker push cogninexus/frontend:1.0.0
```

---

## Helm Chart Management

### Install

```bash
helm install cogninexus ./deployments/helm/cogninexus \
  --namespace cogninexus \
  --create-namespace \
  --values values-production.yaml
```

### Upgrade

```bash
helm upgrade cogninexus ./deployments/helm/cogninexus \
  --namespace cogninexus \
  --values values-production.yaml \
  --set frontend.image.tag=1.0.1
```

### Rollback

```bash
# List releases
helm history cogninexus -n cogninexus

# Rollback to previous version
helm rollback cogninexus -n cogninexus

# Rollback to specific revision
helm rollback cogninexus 3 -n cogninexus
```

### Uninstall

```bash
helm uninstall cogninexus -n cogninexus
```

---

## Monitoring & Operations

### Health Checks

```bash
# Check pod health
kubectl get pods -n cogninexus

# Check individual service health
kubectl exec -it deployment/cogninexus-auth-service -n cogninexus -- \
  curl http://localhost:8080/health

# Check all service endpoints
for svc in auth gpu jobs scheduler workflow monitor billing ai tenants images audit; do
  echo "Checking $svc..."
  kubectl port-forward svc/cogninexus-$svc-service 8080:8080 &
  sleep 2
  curl http://localhost:8080/health
  kill %1
done
```

### View Logs

```bash
# Tail logs for all services
kubectl logs -f -l app.kubernetes.io/name=cogninexus -n cogninexus

# Specific service logs
kubectl logs -f deployment/cogninexus-auth-service -n cogninexus

# View logs from all pods
stern cogninexus -n cogninexus
```

### Scaling

```bash
# Manual scaling
kubectl scale deployment cogninexus-auth-service \
  --replicas=5 \
  -n cogninexus

# Check HPA status
kubectl get hpa -n cogninexus

# Describe HPA
kubectl describe hpa cogninexus-auth-service -n cogninexus
```

### Database Migrations

```bash
# Run migrations
kubectl run db-migrate \
  --image=cogninexus/auth-service:1.0.0 \
  --restart=Never \
  --rm -it \
  -n cogninexus \
  -- /app/service migrate

# Or use a Job
kubectl apply -f - <<EOF
apiVersion: batch/v1
kind: Job
metadata:
  name: db-migrate
  namespace: cogninexus
spec:
  template:
    spec:
      containers:
      - name: migrate
        image: cogninexus/auth-service:1.0.0
        command: ["/app/service", "migrate"]
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: cogninexus-secrets
              key: database-url
      restartPolicy: Never
EOF
```

---

## Troubleshooting

### Common Issues

**1. Pods stuck in Pending**

```bash
# Check pod events
kubectl describe pod <pod-name> -n cogninexus

# Common causes:
# - Insufficient resources
# - Image pull errors
# - PVC not bound
```

**2. Service not accessible**

```bash
# Check service
kubectl get svc -n cogninexus

# Check endpoints
kubectl get endpoints -n cogninexus

# Port forward to test
kubectl port-forward svc/cogninexus-auth-service 8080:8080 -n cogninexus
curl http://localhost:8080/health
```

**3. Database connection errors**

```bash
# Check database secret
kubectl get secret cogninexus-secrets -n cogninexus -o yaml

# Test connection from pod
kubectl exec -it deployment/cogninexus-auth-service -n cogninexus -- \
  sh -c 'psql $DATABASE_URL -c "SELECT 1"'
```

**4. Image pull errors**

```bash
# Check image pull secrets
kubectl get secrets -n cogninexus

# Check pod events
kubectl describe pod <pod-name> -n cogninexus

# Verify image exists
docker pull cogninexus/auth-service:1.0.0
```

### Debug Commands

```bash
# Get all resources
kubectl get all -n cogninexus

# Describe problematic pod
kubectl describe pod <pod-name> -n cogninexus

# Get pod logs
kubectl logs <pod-name> -n cogninexus --previous

# Execute shell in pod
kubectl exec -it <pod-name> -n cogninexus -- /bin/sh

# Check resource usage
kubectl top pods -n cogninexus
kubectl top nodes
```

---

## Backup & Recovery

### Automated Backups

Backups are configured in values.yaml:

```yaml
backup:
  enabled: true
  schedule: "0 2 * * *"  # Daily at 2 AM
  retention: 30
  storage: 1Ti
```

### Manual Backup

```bash
# Backup PostgreSQL
kubectl exec deployment/cogninexus-postgresql -n cogninexus -- \
  pg_dump -U cogninexus cogninexus > backup-$(date +%Y%m%d).sql

# Backup to S3
kubectl exec deployment/cogninexus-postgresql -n cogninexus -- \
  pg_dump -U cogninexus cogninexus | \
  aws s3 cp - s3://cogninexus-backups/backup-$(date +%Y%m%d).sql
```

### Restore

```bash
# Restore from backup
cat backup-20260501.sql | \
kubectl exec -i deployment/cogninexus-postgresql -n cogninexus -- \
  psql -U cogninexus cogninexus
```

---

## Security Best Practices

1. **Use Secrets for sensitive data**
   ```bash
   kubectl create secret generic cogninexus-secrets \
     --from-literal=jwt-secret="..." \
     -n cogninexus
   ```

2. **Enable NetworkPolicies**
   ```yaml
   security:
     networkPolicy:
       enabled: true
   ```

3. **Use RBAC**
   ```yaml
   security:
     rbac:
       enabled: true
   ```

4. **Enable Pod Security Policies**
   ```yaml
   security:
     podSecurityPolicy:
       enabled: true
   ```

5. **Scan images for vulnerabilities**
   ```bash
   trivy image cogninexus/auth-service:1.0.0
   ```

---

## Support

For issues and questions:
- **Documentation**: https://docs.cogninexus.io
- **GitHub Issues**: https://github.com/liqcui/cogninexus/issues
- **Email**: support@cogninexus.io

---

**Last Updated**: 2026-05-01
**Version**: 1.0.0


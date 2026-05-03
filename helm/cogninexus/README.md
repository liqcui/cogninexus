# CogniNexus Helm Chart

Enterprise-grade GPU resource management platform for Kubernetes.

## Overview

CogniNexus is a comprehensive platform for managing GPU resources in Kubernetes clusters. This Helm chart deploys all necessary components including:

- API Gateway (single entry point)
- 10 backend microservices (auth, gpu-resource, workflow, job-manager, billing, monitor, scheduler, tenant, dashboard, settings)
- PostgreSQL database (with optional HA)
- Redis cache (standalone or cluster)
- Consul service discovery
- Monitoring stack (Prometheus + Grafana)
- NVIDIA GPU Operator integration

## Prerequisites

- Kubernetes 1.28+
- Helm 3.13+
- PV provisioner support (for persistent volumes)
- NVIDIA GPU nodes (if using GPU features)

## Installation

### Quick Start (Development)

```bash
# Add Helm repository (if published)
helm repo add cogninexus https://charts.cogninexus.io
helm repo update

# Install with default values (development)
helm install cogninexus cogninexus/cogninexus \
  --namespace cogninexus \
  --create-namespace

# Or install from local chart
helm install cogninexus ./helm/cogninexus \
  --namespace cogninexus \
  --create-namespace \
  --values ./helm/cogninexus/values-dev.yaml
```

### Staging Environment

```bash
helm install cogninexus ./helm/cogninexus \
  --namespace cogninexus-staging \
  --create-namespace \
  --values ./helm/cogninexus/values-staging.yaml
```

### Production Environment

```bash
helm install cogninexus ./helm/cogninexus \
  --namespace cogninexus-prod \
  --create-namespace \
  --values ./helm/cogninexus/values-prod.yaml
```

## Configuration

### Key Configuration Parameters

| Parameter | Description | Default |
|-----------|-------------|---------|
| `global.environment` | Environment name (dev/staging/prod) | `dev` |
| `global.imageRegistry` | Container image registry | `""` |
| `apiGateway.enabled` | Enable API Gateway | `true` |
| `apiGateway.replicaCount` | Number of API Gateway replicas | `3` |
| `postgresql.enabled` | Enable PostgreSQL | `true` |
| `redis.enabled` | Enable Redis | `true` |
| `consul.enabled` | Enable Consul | `true` |
| `gpu.enabled` | Enable GPU support | `true` |
| `ingress.enabled` | Enable Ingress | `true` |

### Service-Specific Configuration

Each service can be configured independently:

```yaml
authService:
  enabled: true
  replicaCount: 3
  image:
    repository: cogninexus/auth-service
    tag: "0.1.0"
    pullPolicy: IfNotPresent
  service:
    type: ClusterIP
    port: 8081
  resources:
    requests:
      cpu: 500m
      memory: 512Mi
    limits:
      cpu: 2000m
      memory: 1Gi
```

### Database Configuration

PostgreSQL can be configured for single instance or HA:

```yaml
postgresql:
  enabled: true
  replicaCount: 3  # HA mode
  persistence:
    enabled: true
    size: 200Gi
  resources:
    requests:
      cpu: 2000m
      memory: 4Gi
```

### Redis Configuration

Redis supports standalone or cluster mode:

```yaml
redis:
  enabled: true
  architecture: cluster  # or standalone
  cluster:
    nodes: 6
  persistence:
    enabled: true
    size: 50Gi
```

### Ingress Configuration

Configure external access with TLS:

```yaml
ingress:
  enabled: true
  className: nginx
  hosts:
    - host: api.cogninexus.io
      paths:
        - path: /
          pathType: Prefix
  tls:
    - secretName: cogninexus-prod-tls
      hosts:
        - api.cogninexus.io
```

### GPU Configuration

Enable NVIDIA GPU support:

```yaml
gpu:
  enabled: true
  operator:
    enabled: true
    dcgmExporter:
      enabled: true
  resourceLimits:
    nvidia.com/gpu: 32
```

## Customization

### Custom Values File

Create a custom values file:

```yaml
# my-values.yaml
global:
  environment: production
  imageRegistry: "myregistry.io/"

apiGateway:
  replicaCount: 5
  autoscaling:
    enabled: true
    minReplicas: 5
    maxReplicas: 20

postgresql:
  replicaCount: 5
  persistence:
    size: 500Gi
```

Apply custom values:

```bash
helm install cogninexus ./helm/cogninexus \
  --namespace cogninexus \
  --values my-values.yaml
```

### Environment-Specific Deployments

Use provided environment files:

```bash
# Development
helm install cogninexus ./helm/cogninexus -f values-dev.yaml

# Staging
helm install cogninexus ./helm/cogninexus -f values-staging.yaml

# Production
helm install cogninexus ./helm/cogninexus -f values-prod.yaml
```

## Upgrading

### Upgrade to New Version

```bash
# Update Helm repository
helm repo update

# Upgrade release
helm upgrade cogninexus cogninexus/cogninexus \
  --namespace cogninexus \
  --values my-values.yaml
```

### Rolling Back

```bash
# View release history
helm history cogninexus -n cogninexus

# Rollback to previous version
helm rollback cogninexus -n cogninexus

# Rollback to specific revision
helm rollback cogninexus 2 -n cogninexus
```

## Uninstalling

```bash
# Uninstall release
helm uninstall cogninexus --namespace cogninexus

# Delete namespace (optional)
kubectl delete namespace cogninexus
```

## Monitoring

### Access Prometheus

```bash
kubectl port-forward -n cogninexus svc/cogninexus-prometheus 9090:9090
# Access at http://localhost:9090
```

### Access Grafana

```bash
kubectl port-forward -n cogninexus svc/cogninexus-grafana 3000:3000
# Access at http://localhost:3000
# Default credentials: admin/admin
```

### Access Consul UI

```bash
kubectl port-forward -n cogninexus svc/cogninexus-consul-ui 8500:8500
# Access at http://localhost:8500
```

## Troubleshooting

### Check Pod Status

```bash
kubectl get pods -n cogninexus
kubectl describe pod <pod-name> -n cogninexus
```

### View Logs

```bash
# API Gateway logs
kubectl logs -n cogninexus -l app=api-gateway -f

# Specific service logs
kubectl logs -n cogninexus -l app=auth-service -f

# All services
kubectl logs -n cogninexus -l release=cogninexus -f --all-containers
```

### Common Issues

**Pods in CrashLoopBackOff:**
```bash
# Check events
kubectl get events -n cogninexus --sort-by='.lastTimestamp'

# Check logs
kubectl logs <pod-name> -n cogninexus --previous
```

**Database Connection Issues:**
```bash
# Check PostgreSQL pod
kubectl get pod -n cogninexus -l app=postgresql

# Test connection from service pod
kubectl exec -it -n cogninexus <service-pod> -- \
  nc -zv cogninexus-postgresql 5432
```

**Service Discovery Issues:**
```bash
# Check Consul members
kubectl exec -it -n cogninexus cogninexus-consul-0 -- consul members

# Check registered services
kubectl exec -it -n cogninexus cogninexus-consul-0 -- consul catalog services
```

## Development

### Testing Chart Locally

```bash
# Lint chart
helm lint ./helm/cogninexus

# Dry run (see generated manifests)
helm install cogninexus ./helm/cogninexus \
  --dry-run --debug \
  --namespace cogninexus

# Template specific values
helm template cogninexus ./helm/cogninexus \
  --values values-dev.yaml \
  --output-dir ./output
```

### Building Chart Package

```bash
# Package chart
helm package ./helm/cogninexus

# Generate index
helm repo index .
```

## Dependencies

This chart depends on:

- **bitnami/postgresql** - Database
- **bitnami/redis** - Caching
- **hashicorp/consul** - Service discovery

Dependencies are automatically installed when using `helm install`.

To update dependencies:

```bash
cd helm/cogninexus
helm dependency update
```

## Security

### Pod Security

All pods run with non-root user (UID 1000):

```yaml
securityContext:
  runAsNonRoot: true
  runAsUser: 1000
  fsGroup: 1000
```

### Network Policies

Network policies are enabled by default in production:

```yaml
networkPolicy:
  enabled: true
```

### RBAC

Minimal RBAC permissions are configured:

```yaml
rbac:
  create: true
  rules:
    - apiGroups: [""]
      resources: ["pods", "services"]
      verbs: ["get", "list", "watch"]
```

## Support

- **Documentation**: https://docs.cogninexus.io
- **Issues**: https://github.com/liqcui/cogninexus/issues
- **Discussions**: https://github.com/liqcui/cogninexus/discussions

## License

Copyright © 2026 CogniNexus. All rights reserved.

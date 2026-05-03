# Quick Start Guide

This guide will help you get CogniNexus up and running quickly in a development environment.

## Prerequisites

### Required Tools
- **Docker** (20.10+)
- **kubectl** (1.28+)
- **kind** (0.20+) or **minikube** (1.30+)
- **Helm** (3.12+)
- **Go** (1.22+) - for building from source
- **make** - for build automation

### Optional Tools
- **golangci-lint** - for code linting
- **migrate** - for database migrations

## Installation

### 1. Install Prerequisites

**macOS**:
```bash
brew install docker kubectl kind helm go make
```

**Linux**:
```bash
# Install Docker
curl -fsSL https://get.docker.com | sh

# Install kubectl
curl -LO "https://dl.k8s.io/release/$(curl -L -s https://dl.k8s.io/release/stable.txt)/bin/linux/amd64/kubectl"
sudo install -o root -g root -m 0755 kubectl /usr/local/bin/kubectl

# Install kind
go install sigs.k8s.io/kind@latest

# Install helm
curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash
```

### 2. Clone Repository

```bash
git clone https://github.com/liqcui/CogniNexus.git
cd CogniNexus
```

### 3. Setup Development Environment

```bash
# Create kind cluster and deploy infrastructure
make dev-setup

# Or manually:
./scripts/setup-dev-cluster.sh
```

This will:
- Create a kind cluster named `cogninexus`
- Deploy PostgreSQL
- Deploy Redis
- Create necessary namespaces

### 4. Run Database Migrations

First, port-forward PostgreSQL:
```bash
kubectl port-forward -n cogninexus svc/postgres 5432:5432 &
```

Then run migrations:
```bash
make migrate-up DB_URL="postgres://cogninexus:changeme@localhost:5432/cogninexus?sslmode=disable"
```

### 5. Set Environment Variables

Create a `.env` file:
```bash
cat > .env <<EOF
COGNINEXUS_AUTH_JWT_SECRET=your-super-secret-jwt-key-change-this
COGNINEXUS_DATABASE_PASSWORD=changeme
COGNINEXUS_REDIS_PASSWORD=
EOF
```

Load environment variables:
```bash
source .env
```

### 6. Build and Run Services

**Option A: Run locally** (for development):
```bash
# Build all services
make build

# Run auth service
make run-auth-service
```

**Option B: Deploy to Kubernetes**:
```bash
# Build Docker images
make docker-build

# Load images to kind cluster
kind load docker-image cogninexus/auth-service:latest --name cogninexus

# Deploy services
make deploy
```

### 7. Access the Application

Port-forward the auth service:
```bash
kubectl port-forward -n cogninexus svc/auth-service 8080:8080
```

Test the API:
```bash
# Health check
curl http://localhost:8080/health

# Expected response:
# {"status":"healthy","service":"auth-service","version":"v0.1.0"}
```

## Next Steps

### Deploy GPU Support

If you have NVIDIA GPUs:

1. **Install NVIDIA GPU Operator** (on real Kubernetes cluster with GPUs):
```bash
kubectl apply -f deployments/kubernetes/operators/nvidia-device-plugin.yaml
```

2. **Deploy DCGM Exporter** (GPU metrics):
```bash
kubectl apply -f deployments/kubernetes/operators/dcgm-exporter.yaml
```

### Deploy Additional Services

```bash
# GPU Resource Service
make run-gpu-resource-service

# Scheduler Service
make run-scheduler-service

# Workflow Service
make run-workflow-service
```

### Install Argo Workflows

```bash
kubectl create namespace argo
kubectl apply -n argo -f https://github.com/argoproj/argo-workflows/releases/download/v3.5.4/install.yaml
```

### Access Argo UI

```bash
kubectl -n argo port-forward svc/argo-server 2746:2746
```

Visit: https://localhost:2746

## Development Workflow

### Run Tests
```bash
make test
```

### Lint Code
```bash
make lint
```

### Format Code
```bash
make fmt
```

### Generate Code (Protocol Buffers)
```bash
make generate
```

## Configuration

Configuration is managed via `configs/config.yaml` and environment variables.

Environment variables override configuration file values and follow the pattern:
```
COGNINEXUS_<SECTION>_<KEY>
```

Example:
```bash
export COGNINEXUS_SERVER_HTTP_PORT=9000
export COGNINEXUS_DATABASE_HOST=localhost
```

## Troubleshooting

### Kind Cluster Issues

**Cluster not starting**:
```bash
# Delete and recreate cluster
kind delete cluster --name cogninexus
make dev-setup
```

### Database Connection Issues

**Cannot connect to PostgreSQL**:
```bash
# Check PostgreSQL is running
kubectl get pods -n cogninexus -l app=postgres

# Check logs
kubectl logs -n cogninexus -l app=postgres

# Verify port-forward
lsof -i :5432
```

### Service Not Starting

**Check logs**:
```bash
# For local run
make run-auth-service

# For Kubernetes deployment
kubectl logs -n cogninexus -l app=auth-service
```

**Common issues**:
- Missing JWT secret: Set `COGNINEXUS_AUTH_JWT_SECRET`
- Database not ready: Ensure migrations are run
- Port conflict: Change port in config or kill conflicting process

## Clean Up

### Delete Kind Cluster
```bash
make dev-clean
# or
kind delete cluster --name cogninexus
```

### Stop Local Services
```bash
# Kill port-forwards
pkill -f "port-forward"

# Stop running services
pkill -f "auth-service"
```

## Getting Help

- **Documentation**: [docs/](../README.md)
- **API Reference**: [docs/api/](../api/README.md)
- **Architecture**: [docs/architecture/](../architecture/README.md)
- **Issues**: [GitHub Issues](https://github.com/liqcui/CogniNexus/issues)

## What's Next?

- [User Guide](../user-guide/README.md) - Learn how to use CogniNexus
- [API Documentation](../api/README.md) - Explore the REST API
- [Development Guide](development.md) - Contributing to CogniNexus
- [Production Deployment](production.md) - Deploy to production

# CogniNexus - Quick Reference Guide

## 🚀 Quick Start (5 Minutes)

```bash
# 1. Clone and setup
git clone https://github.com/liqcui/CogniNexus.git
cd CogniNexus

# 2. Install dependencies
make install-deps

# 3. Create dev cluster
make dev-setup

# 4. Port-forward database
kubectl port-forward -n gpukubeai svc/postgres 5432:5432 &

# 5. Run migrations
make migrate-up DB_URL="postgres://gpukubeai:changeme@localhost:5432/gpukubeai?sslmode=disable"

# 6. Set JWT secret
export GPUKUBEAI_AUTH_JWT_SECRET=my-secret-key

# 7. Run auth service
make run-auth-service

# 8. Test
curl http://localhost:8080/health
```

## 📁 Project Structure

```
CogniNexus/
├── cmd/                    # Service entry points (11 services)
│   └── auth-service/       # ✅ Authentication service
├── internal/               # Service implementations
│   └── auth/              # ✅ JWT & password management
├── pkg/                    # Shared libraries
│   ├── config/            # ✅ Configuration management
│   ├── database/          # ✅ PostgreSQL client
│   ├── errors/            # ✅ Error handling
│   ├── k8s/               # ✅ Kubernetes client
│   ├── logger/            # ✅ Structured logging
│   └── middleware/        # ✅ HTTP middleware
├── configs/                # Configuration files
│   └── config.yaml        # ✅ Default configuration
├── migrations/             # Database migrations
│   └── 001_init_schema.*  # ✅ Initial schema
├── deployments/            # Kubernetes & Docker
│   ├── kubernetes/        # ✅ K8s manifests
│   └── docker/            # ✅ Dockerfiles
└── docs/                   # Documentation
    ├── architecture/      # ✅ Architecture docs
    └── deployment/        # ✅ Deployment guides
```

## 🛠️ Make Commands

### Build
```bash
make build                  # Build all services
make build-auth-service     # Build specific service
```

### Test & Quality
```bash
make test                   # Run tests
make test-coverage          # Coverage report
make lint                   # Run linter
make fmt                    # Format code
```

### Database
```bash
make migrate-up             # Apply migrations
make migrate-down           # Rollback migrations
make migrate-create NAME=x  # Create new migration
```

### Docker
```bash
make docker-build           # Build images
make docker-push            # Push to registry
```

### Kubernetes
```bash
make dev-setup              # Setup dev cluster
make deploy-infra           # Deploy PostgreSQL, Redis
make deploy                 # Deploy services
make undeploy               # Remove deployment
make dev-clean              # Delete dev cluster
```

### Development
```bash
make run-auth-service       # Run auth service locally
make clean                  # Clean build artifacts
```

## 🔧 Configuration

### Config File: `configs/config.yaml`
```yaml
server:
  http_port: "8080"
  grpc_port: "9090"

database:
  host: "localhost"
  port: 5432
  user: "gpukubeai"
  dbname: "gpukubeai"

redis:
  addresses: ["localhost:6379"]

kubernetes:
  in_cluster: false
  namespace: "default"
```

### Environment Variables
```bash
# Override any config value
GPUKUBEAI_SERVER_HTTP_PORT=9000
GPUKUBEAI_DATABASE_HOST=postgres.example.com
GPUKUBEAI_AUTH_JWT_SECRET=your-secret-key
```

## 🗄️ Database Schema

### Core Tables
- `tenants` - Multi-tenant organizations
- `users` - User accounts
- `roles` - RBAC roles
- `permissions` - Fine-grained permissions

### GPU Resources
- `gpu_nodes` - Physical GPU nodes
- `gpus` - Individual GPU devices
- `gpu_pools` - Resource pools per tenant

### Workloads
- `jobs` - Training/inference jobs
- `workflows` - ML pipelines
- `workflow_templates` - Reusable templates

### Operations
- `billing_records` - Usage metering
- `bills` - Monthly billing
- `audit_logs` - Audit trail

## 🔐 Security

### JWT Authentication
```go
// Generate token
token, _ := jwtManager.GenerateToken(userID, username, tenantID, roles)

// Validate token
claims, _ := jwtManager.ValidateToken(token)
```

### Password Hashing
```go
// Hash password
hash, _ := passwordManager.HashPassword("password123")

// Verify password
err := passwordManager.VerifyPassword(hash, "password123")
```

## 🐳 Docker

### Build Image
```bash
docker build -f deployments/docker/Dockerfile.auth-service -t gpukubeai/auth-service:latest .
```

### Run Container
```bash
docker run -p 8080:8080 \
  -e GPUKUBEAI_AUTH_JWT_SECRET=secret \
  -e GPUKUBEAI_DATABASE_HOST=postgres \
  gpukubeai/auth-service:latest
```

## ☸️ Kubernetes

### Deploy PostgreSQL
```bash
kubectl apply -f deployments/kubernetes/base/postgresql.yaml
```

### Deploy Redis
```bash
kubectl apply -f deployments/kubernetes/base/redis.yaml
```

### Deploy GPU Operators
```bash
kubectl apply -f deployments/kubernetes/operators/nvidia-device-plugin.yaml
kubectl apply -f deployments/kubernetes/operators/dcgm-exporter.yaml
```

### Port Forward
```bash
kubectl port-forward -n gpukubeai svc/postgres 5432:5432
kubectl port-forward -n gpukubeai svc/redis 6379:6379
kubectl port-forward -n gpukubeai svc/auth-service 8080:8080
```

## 📊 Monitoring

### GPU Metrics (DCGM Exporter)
```bash
# Check DCGM Exporter
kubectl get pods -n gpukubeai -l app=dcgm-exporter

# Access metrics
kubectl port-forward -n gpukubeai svc/dcgm-exporter 9400:9400
curl http://localhost:9400/metrics
```

### Service Health
```bash
# Health check
curl http://localhost:8080/health

# Readiness check
curl http://localhost:8080/ready
```

## 🔍 Troubleshooting

### Build Fails
```bash
# Clean and rebuild
make clean
go mod tidy
make build
```

### Database Connection Failed
```bash
# Check PostgreSQL is running
kubectl get pods -n gpukubeai -l app=postgres

# Check logs
kubectl logs -n gpukubeai -l app=postgres

# Verify port-forward
lsof -i :5432
```

### Service Won't Start
```bash
# Check required env vars
echo $GPUKUBEAI_AUTH_JWT_SECRET

# Run with debug logging
GPUKUBEAI_LOGGER_LEVEL=debug make run-auth-service
```

### Kind Cluster Issues
```bash
# Delete and recreate
kind delete cluster --name gpukubeai
make dev-setup
```

## 📚 Key Files

| File | Purpose |
|------|---------|
| `README.md` | Project overview |
| `IMPLEMENTATION_SUMMARY.md` | Implementation details |
| `PROJECT_STATUS.md` | Current status |
| `VERIFICATION_CHECKLIST.md` | Verification checklist |
| `CONTRIBUTING.md` | Contribution guidelines |
| `docs/deployment/quickstart.md` | Detailed setup guide |
| `docs/architecture/README.md` | Architecture documentation |

## 🎯 API Endpoints (Planned)

### Authentication
```
POST /api/v1/auth/login      # User login
POST /api/v1/auth/register   # User registration
POST /api/v1/auth/refresh    # Token refresh
POST /api/v1/auth/logout     # User logout
```

### GPU Resources
```
GET  /api/v1/gpu/nodes       # List GPU nodes
GET  /api/v1/gpu/pools       # List GPU pools
POST /api/v1/gpu/allocate    # Allocate GPUs
```

### Jobs
```
POST /api/v1/jobs            # Create job
GET  /api/v1/jobs            # List jobs
GET  /api/v1/jobs/:id        # Get job details
DELETE /api/v1/jobs/:id      # Delete job
```

## 🧪 Testing

### Run Tests
```bash
make test
```

### Run with Coverage
```bash
make test-coverage
open coverage.html
```

### Lint Code
```bash
make lint
```

## 📦 Dependencies

### Core
- Go 1.22+
- PostgreSQL 15+
- Redis 7+
- Kubernetes 1.28+

### Go Packages
- `gin-gonic/gin` - HTTP framework
- `spf13/viper` - Configuration
- `uber-go/zap` - Logging
- `golang-jwt/jwt` - JWT tokens
- `k8s.io/client-go` - Kubernetes client

## 🚦 Status

- ✅ Phase 1: Foundation Framework (Complete)
- 🔄 Phase 2: Core Services (In Progress)
- ⏳ Phase 3: Advanced Features (Planned)
- ⏳ Phase 4: AI Features (Planned)

## 📞 Support

- **Documentation**: `docs/`
- **Issues**: GitHub Issues
- **Discussions**: GitHub Discussions

## 📄 License

Apache License 2.0 - See [LICENSE](LICENSE)

---

**Version**: v0.1.0
**Status**: Foundation Complete ✅
**Next**: Phase 2 Implementation

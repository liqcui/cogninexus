# Quick Start: API Gateway

**Goal**: Get the CogniNexus API Gateway running in 5 minutes

---

## Prerequisites

- Go 1.22+ installed
- PostgreSQL running (port 5432)
- Redis running (port 6379)
- (Optional) Consul running (port 8500)

---

## Step 1: Start Backend Services

```bash
# Terminal 1: Auth Service
cd cmd/auth-service
go run main.go
# Starts on port 8081

# Terminal 2: GPU Resource Service
cd cmd/gpu-resource-service
go run main.go
# Starts on port 8082

# Terminal 3: Workflow Service
cd cmd/workflow-service
go run main.go
# Starts on port 8080
```

---

## Step 2: (Optional) Start Consul

```bash
# If you want dynamic service discovery
podman start consul

# Or start fresh
podman run -d --name=consul -p 8500:8500 \
  docker.io/hashicorp/consul:1.22.2 agent -dev -ui -client=0.0.0.0

# Verify
curl http://localhost:8500/v1/status/leader
# Should return: "127.0.0.1:8300"

# Enable Consul in config
vi configs/config.yaml
# Set: consul.enabled: true
```

**Skip this step if you want static-only mode (default)**

---

## Step 3: Start API Gateway

```bash
# Terminal 4: API Gateway
./scripts/start-api-gateway.sh

# Or manually
cd cmd/api-gateway
go run main.go
```

**Output:**
```
Starting API Gateway
Port: 8000
Config: configs/config.yaml
Routes: configs/gateway-routes.yaml

✓ Configuration files found
⚠ Consul is disabled - using static configuration only

API Gateway HTTP server listening on :8000
```

---

## Step 4: Test It

```bash
# Health check
curl http://localhost:8000/health

# Response:
# {
#   "status": "healthy",
#   "service": "api-gateway",
#   "version": "v0.1.0",
#   "discovery": "static",
#   "routes": 10
# }

# Gateway info
curl http://localhost:8000/gateway/info

# Test auth endpoint through gateway
curl http://localhost:8000/api/v1/auth/health

# Compare with direct access
curl http://localhost:8081/api/v1/auth/health
```

---

## Step 5: Use in Frontend

Update your frontend API configuration:

```typescript
// web/src/config/api.ts

// Before (direct service access)
export const API_BASE_URL = 'http://localhost:8081'

// After (through API Gateway)
export const API_BASE_URL = 'http://localhost:8000/api/v1'
```

**Now all frontend requests go through the gateway!**

---

## Configuration

### Static Mode (Default)

**Best for:** Development, simple deployments

```yaml
# configs/service-discovery.yaml
discovery:
  mode: static

  services:
    auth-service:
      endpoints: ["http://localhost:8081"]
```

### Hybrid Mode (Recommended for Production)

**Best for:** Production with high availability

```yaml
# configs/service-discovery.yaml
discovery:
  mode: hybrid

  services:
    auth-service:
      endpoints: ["http://localhost:8081"]  # Fallback

  consul:
    enabled: true
    address: "localhost:8500"
    fallback:
      strategy: "static"  # Use static if Consul fails
```

---

## Troubleshooting

### Gateway won't start

```bash
# Check if config files exist
ls -la configs/gateway-routes.yaml
ls -la configs/service-discovery.yaml

# Verify ports are available
lsof -i :8000
```

### "Route not found" error

```bash
# Check route configuration
grep "/api/v1/auth" configs/gateway-routes.yaml

# Verify gateway loaded routes
curl http://localhost:8000/gateway/info
```

### "Service unavailable" error

```bash
# Check if backend service is running
curl http://localhost:8081/health

# If using Consul, check service registration
curl http://localhost:8500/v1/catalog/services
```

---

## Architecture

```
Client
  ↓
API Gateway (Port 8000)
  ↓
  ├─→ Auth Service (Port 8081)
  ├─→ GPU Service (Port 8082)
  └─→ Workflow Service (Port 8080)
```

**Benefits:**
- ✅ Single entry point (port 8000)
- ✅ Services can update independently
- ✅ Easy to add auth, rate limiting, caching
- ✅ API versioning (/api/v1, /api/v2)

---

## What's Next?

1. **Test all endpoints**
   ```bash
   curl http://localhost:8000/api/v1/auth/health
   curl http://localhost:8000/api/v1/gpu/health
   curl http://localhost:8000/api/v1/workflows/health
   ```

2. **Update frontend to use gateway**
   ```typescript
   const API_BASE_URL = 'http://localhost:8000/api/v1'
   ```

3. **Monitor performance**
   ```bash
   # Load test
   ab -n 1000 -c 10 http://localhost:8000/api/v1/auth/health
   ```

---

## Documentation

- **Full Details**: [API_GATEWAY_PHASE1_COMPLETE.md](./API_GATEWAY_PHASE1_COMPLETE.md)
- **Architecture**: [ARCHITECTURE_UPDATED.md](./ARCHITECTURE_UPDATED.md)
- **Session Summary**: [API_GATEWAY_SESSION_COMPLETE.md](./API_GATEWAY_SESSION_COMPLETE.md)

---

**That's it! Your API Gateway is now running.** 🎉

All client requests now go through port 8000, and the gateway automatically routes them to the correct backend service.

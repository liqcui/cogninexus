# CogniNexus Integration Guide

## Overview

This guide explains how the four microservices integrate to provide end-to-end GPU workload management.

## Service Architecture

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │ HTTPS + JWT
       ▼
┌─────────────────────────────────────────┐
│          API Gateway (Future)           │
│         Apache APISIX (Planned)         │
└──────┬──────────────────────────────────┘
       │
       ▼
┌─────────────────────────────────────────┐
│         Microservices Layer             │
│                                         │
│  ┌──────────────┐  ┌──────────────┐   │
│  │ Auth Service │  │ GPU Resource │   │
│  │   :8080      │  │   :8081      │   │
│  └──────┬───────┘  └───────┬──────┘   │
│         │                  │           │
│  ┌──────▼──────┐  ┌────────▼──────┐   │
│  │ Job Manager │  │  Scheduler    │   │
│  │   :8082     │  │   :8083       │   │
│  └─────────────┘  └───────────────┘   │
└─────────────────────────────────────────┘
       │
       ▼
┌─────────────────────────────────────────┐
│      Shared Infrastructure              │
│  PostgreSQL │ Kubernetes │ Redis        │
└─────────────────────────────────────────┘
```

## Service Responsibilities

### 1. Auth Service (:8080)
**Purpose**: User authentication and authorization

**Responsibilities:**
- User registration and login
- JWT token generation and validation
- Multi-tenant management
- RBAC (Role-Based Access Control)

**Dependencies:**
- PostgreSQL (users, tenants, roles tables)

**Used By:**
- All other services (JWT validation)

### 2. GPU Resource Service (:8081)
**Purpose**: GPU inventory and allocation management

**Responsibilities:**
- Automatic GPU node discovery from Kubernetes
- GPU device tracking
- GPU pool management
- GPU allocation and release
- Utilization monitoring

**Dependencies:**
- PostgreSQL (gpu_nodes, gpus, gpu_pools tables)
- Kubernetes API (node discovery)

**Used By:**
- Scheduler Service (GPU availability queries)

### 3. Job Manager Service (:8082)
**Purpose**: Job lifecycle management

**Responsibilities:**
- Job CRUD operations
- Kubernetes Pod orchestration
- Job status monitoring
- Pod log retrieval
- Job statistics

**Dependencies:**
- PostgreSQL (jobs table)
- Kubernetes API (Pod management)

**Used By:**
- Scheduler Service (job status updates)

### 4. Scheduler Service (:8083)
**Purpose**: Intelligent job-to-GPU scheduling

**Responsibilities:**
- Priority-based job queuing
- Scheduling algorithm execution
- GPU-to-job matching
- Resource allocation coordination
- Queue management

**Dependencies:**
- GPU Resource Service (GPU availability)
- Job Manager Service (job updates)

**Uses:**
- GPU Resource Service
- Job Manager Service

## Integration Flow

### Complete Workflow: Job Submission to GPU Allocation

```
┌─────────┐
│ 1. User │
│ Login   │
└────┬────┘
     │ POST /api/v1/auth/login
     ▼
┌────────────┐
│ Auth Svc   │───► Generate JWT token
└────┬───────┘
     │ Return access_token
     ▼
┌─────────────┐
│ 2. User     │
│ Submit Job  │
└────┬────────┘
     │ POST /api/v1/jobs (with JWT)
     ▼
┌──────────────┐
│ Job Manager  │───► Create job record
│   Service    │───► Create Kubernetes Pod
└────┬─────────┘───► Status: pending → scheduled
     │
     │ Job created with ID
     ▼
┌──────────────┐
│ 3. Enqueue   │
│ to Scheduler │
└────┬─────────┘
     │ POST /api/v1/scheduler/enqueue
     ▼
┌──────────────┐
│ Scheduler    │───► Add to priority queue
│   Service    │
└────┬─────────┘
     │
     │ Background scheduling loop (every 5s)
     ▼
┌──────────────┐
│ 4. Scheduling│
│ Cycle        │
└────┬─────────┘
     │
     ├─► GET available GPUs from GPU Resource Service
     │
     ├─► Run scheduling algorithm (BestFit/FirstFit/etc)
     │
     ├─► Select optimal GPU allocation
     │
     ├─► POST allocate GPUs to GPU Resource Service
     │
     └─► PATCH update job status to Job Manager Service
         │
         ▼
┌──────────────┐
│ 5. Job       │
│ Running      │───► Pod starts on Kubernetes
└──────────────┘───► GPUs allocated to Pod
                ───► Status: scheduled → running
```

### Detailed Integration Points

#### Integration 1: Scheduler → GPU Resource Service

**Purpose**: Query available GPUs and allocate/release

**Endpoints Used:**
```bash
# Get available GPUs
GET /api/v1/gpu/devices?status=available
Authorization: Bearer <service-token>

# Allocate GPUs
POST /api/v1/gpu/allocate
{
  "pod_name": "job-pod-xyz",
  "namespace": "default",
  "gpu_count": 2,
  "gpu_ids": ["gpu-1", "gpu-2"]
}

# Release GPUs
POST /api/v1/gpu/release
{
  "allocation_id": "alloc-uuid"
}
```

**Adapter Pattern (Implemented):**
```go
// In scheduler service - pkg/httpclient/client.go provides HTTP utilities
type GPUResourceAdapter struct {
    client *httpclient.Client  // Reusable HTTP client
    logger *zap.Logger
}

func (a *GPUResourceAdapter) ListAvailableGPUs(ctx context.Context, tenantID string) ([]GPUInfo, error) {
    var response GPUDeviceResponse
    err := a.client.GetJSON(ctx, "/api/v1/gpu/devices?status=available", &response)
    if err != nil {
        return nil, fmt.Errorf("failed to fetch available GPUs: %w", err)
    }

    // Convert response to GPUInfo format
    gpus := make([]GPUInfo, len(response.GPUs))
    for i, gpu := range response.GPUs {
        gpus[i] = GPUInfo{
            ID:       gpu.ID,
            NodeID:   gpu.NodeID,
            NodeName: gpu.NodeName,
            Index:    gpu.Index,
            Model:    gpu.Model,
            MemoryGB: gpu.MemoryGB,
            Status:   gpu.Status,
        }
    }
    return gpus, nil
}
```

#### Integration 2: Scheduler → Job Manager Service

**Purpose**: Update job status and GPU assignments

**Endpoints Used:**
```bash
# Get pending jobs
GET /api/v1/jobs?status=pending
Authorization: Bearer <service-token>

# Update job status
PATCH /api/v1/jobs/:id/status
{
  "status": "scheduled"
}

# Update GPU allocation (custom endpoint - to be added)
PATCH /api/v1/jobs/:id/gpu-allocation
{
  "gpu_ids": ["gpu-1", "gpu-2"]
}
```

**Adapter Pattern (Implemented):**
```go
// In scheduler service - pkg/httpclient/client.go provides HTTP utilities
type JobManagerAdapter struct {
    client *httpclient.Client  // Reusable HTTP client
    logger *zap.Logger
}

func (a *JobManagerAdapter) UpdateJobStatus(ctx context.Context, jobID, status string) error {
    request := UpdateJobStatusRequest{
        Status: status,
    }

    err := a.client.PatchJSON(ctx, fmt.Sprintf("/api/v1/jobs/%s/status", jobID), request, nil)
    if err != nil {
        return fmt.Errorf("failed to update job status: %w", err)
    }
    return nil
}
```

#### Integration 3: Job Manager → Scheduler (Webhook/Event)

**Purpose**: Auto-enqueue new jobs

**Current Implementation**: Manual enqueue via API call

**Option A: Direct HTTP Call (Simple)** - For future implementation
```go
// In job manager service, after creating job
func (s *Service) CreateJob(ctx context.Context, req *CreateJobRequest) (*Job, error) {
    // ... create job ...

    // Enqueue to scheduler (would use httpclient package)
    go s.enqueueToScheduler(job)

    return job, nil
}
```

**Option B: Message Queue (Production)** - Recommended for large scale
```
Job Manager → NATS/Kafka → Scheduler
```

**Note**: Currently jobs must be manually enqueued to the scheduler using:
```bash
POST /api/v1/scheduler/enqueue
```

## Service-to-Service Authentication

### Option 1: Shared Secret JWT
Each service has a long-lived service account JWT for inter-service communication.

```bash
# Environment variable for each service
GPUKUBEAI_SERVICE_TOKEN=<long-lived-jwt>
```

### Option 2: mTLS (Production)
Mutual TLS for service-to-service authentication.

## HTTP Client Implementation

### Reusable HTTP Client Package

We've implemented a reusable HTTP client package at `pkg/httpclient/client.go` that all services can use for service-to-service communication:

```go
package httpclient

type Client struct {
    httpClient *http.Client
    baseURL    string
    token      string
    logger     *zap.Logger
}

type Config struct {
    BaseURL string
    Token   string
    Timeout time.Duration
}

func NewClient(cfg Config) *Client
```

**Features:**
- Automatic Bearer token authentication
- Configurable timeout (default 30s)
- JSON request/response helpers
- Comprehensive error handling
- Structured logging with zap
- HTTP methods: Get, Post, Patch, Delete
- JSON helpers: GetJSON, PostJSON, PatchJSON

**Example Usage:**
```go
// Create client
client := httpclient.NewClient(httpclient.Config{
    BaseURL: "http://gpu-resource-service:8081",
    Token:   serviceToken,
})

// GET with JSON response
var response GPUDeviceResponse
err := client.GetJSON(ctx, "/api/v1/gpu/devices?status=available", &response)

// POST with JSON request/response
request := AllocateGPURequest{
    PodName:   "job-pod",
    Namespace: "default",
    GPUCount:  2,
}
var allocResponse AllocateGPUResponse
err := client.PostJSON(ctx, "/api/v1/gpu/allocate", request, &allocResponse)

// PATCH with JSON request
statusReq := UpdateJobStatusRequest{Status: "running"}
err := client.PatchJSON(ctx, "/api/v1/jobs/job-123/status", statusReq, nil)
```

### Service Adapters

The scheduler service uses adapter interfaces to communicate with other services:

**GPUResourceAdapter** (`internal/scheduler/integration.go`):
- Wraps httpclient.Client with GPU service specific methods
- Converts between HTTP responses and internal models
- Provides methods: ListAvailableGPUs, AllocateGPUs, ReleaseGPUs

**JobManagerAdapter** (`internal/scheduler/integration.go`):
- Wraps httpclient.Client with job service specific methods
- Converts between HTTP responses and internal models
- Provides methods: GetPendingJobs, UpdateJobStatus, UpdateJobGPUAllocation

## Configuration

### Service Endpoints Configuration

The scheduler service uses environment variables to configure service endpoints:

```bash
# GPU Resource Service URL (default: http://localhost:8081)
export GPUKUBEAI_GPU_SERVICE_URL="http://gpu-resource-service:8081"

# Job Manager Service URL (default: http://localhost:8082)
export GPUKUBEAI_JOB_SERVICE_URL="http://job-manager-service:8082"

# Service-to-service authentication token
export GPUKUBEAI_SERVICE_TOKEN="eyJhbGc..."
```

**In scheduler-service/main.go:**
```go
// Get service URLs from environment variables or use defaults
gpuServiceURL := os.Getenv("GPUKUBEAI_GPU_SERVICE_URL")
if gpuServiceURL == "" {
    gpuServiceURL = "http://localhost:8081"
}

jobServiceURL := os.Getenv("GPUKUBEAI_JOB_SERVICE_URL")
if jobServiceURL == "" {
    jobServiceURL = "http://localhost:8082"
}

serviceToken := os.Getenv("GPUKUBEAI_SERVICE_TOKEN")

// Initialize adapters
gpuService := scheduler.NewGPUResourceAdapter(gpuServiceURL, serviceToken)
jobService := scheduler.NewJobManagerAdapter(jobServiceURL, serviceToken)
```

### Kubernetes Service Discovery

```yaml
# kubernetes/services.yaml
apiVersion: v1
kind: Service
metadata:
  name: auth-service
spec:
  selector:
    app: auth-service
  ports:
  - port: 8080
---
apiVersion: v1
kind: Service
metadata:
  name: gpu-resource-service
spec:
  selector:
    app: gpu-resource-service
  ports:
  - port: 8081
---
apiVersion: v1
kind: Service
metadata:
  name: job-manager-service
spec:
  selector:
    app: job-manager-service
  ports:
  - port: 8082
---
apiVersion: v1
kind: Service
metadata:
  name: scheduler-service
spec:
  selector:
    app: scheduler-service
  ports:
  - port: 8083
```

## Testing

### End-to-End Integration Test

Run the complete workflow test:

```bash
./scripts/test-e2e-integration.sh
```

**Test Coverage:**
1. ✅ User authentication (register/login)
2. ✅ GPU resource discovery
3. ✅ Job submission
4. ✅ Job enqueueing to scheduler
5. ✅ Scheduling cycle execution
6. ✅ Job status updates
7. ✅ Resource utilization verification

### Manual Integration Test

**Step 1: Start all services**
```bash
# Terminal 1: Auth Service
./bin/auth-service

# Terminal 2: GPU Resource Service
./bin/gpu-resource-service

# Terminal 3: Job Manager Service
./bin/job-manager-service

# Terminal 4: Scheduler Service
./bin/scheduler-service
```

**Step 2: Run workflow**
```bash
# 1. Login
TOKEN=$(curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"user","password":"pass"}' \
  | jq -r '.access_token')

# 2. Create job
JOB_ID=$(curl -X POST http://localhost:8080/api/v1/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"test","type":"training","image":"pytorch","gpu_count":2,"cpu_cores":4,"memory_gb":16}' \
  | jq -r '.job.id')

# 3. Enqueue to scheduler
curl -X POST http://localhost:8080/api/v1/scheduler/enqueue \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"job_id\":\"$JOB_ID\",\"gpu_count\":2,\"priority\":50}"

# 4. Trigger scheduling
curl -X POST http://localhost:8080/api/v1/scheduler/trigger \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"force":true}'

# 5. Check job status
curl -X GET http://localhost:8080/api/v1/jobs/$JOB_ID \
  -H "Authorization: Bearer $TOKEN" | jq '.status'
```

## Deployment

### Docker Compose (Local Development)

```yaml
version: '3.8'
services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"

  auth-service:
    build: .
    command: ./bin/auth-service
    environment:
      GPUKUBEAI_DATABASE_HOST: postgres
    ports:
      - "8080:8080"
    depends_on:
      - postgres

  gpu-resource-service:
    build: .
    command: ./bin/gpu-resource-service
    environment:
      GPUKUBEAI_DATABASE_HOST: postgres
    ports:
      - "8081:8080"
    depends_on:
      - postgres

  job-manager-service:
    build: .
    command: ./bin/job-manager-service
    environment:
      GPUKUBEAI_DATABASE_HOST: postgres
    ports:
      - "8082:8080"
    depends_on:
      - postgres

  scheduler-service:
    build: .
    command: ./bin/scheduler-service
    environment:
      GPUKUBEAI_DATABASE_HOST: postgres
      GPUKUBEAI_GPU_SERVICE_URL: http://gpu-resource-service:8080
      GPUKUBEAI_JOB_SERVICE_URL: http://job-manager-service:8080
    ports:
      - "8083:8080"
    depends_on:
      - postgres
      - gpu-resource-service
      - job-manager-service
```

### Kubernetes Deployment

See `deployments/kubernetes/` for complete manifests.

## Monitoring Integration

### Health Checks

All services expose:
- `GET /health` - Service health
- `GET /ready` - Readiness probe

### Metrics (Planned)

All services will expose Prometheus metrics at:
- `GET /metrics`

**Key Metrics:**
- `gpukubeai_jobs_total{status}` - Job counts by status
- `gpukubeai_scheduling_duration_seconds` - Scheduling latency
- `gpukubeai_gpu_utilization_percent` - GPU utilization
- `gpukubeai_api_requests_total{service,endpoint}` - API traffic

## Troubleshooting

### Issue: Scheduler can't reach GPU Resource Service

**Symptoms:**
- Scheduling fails with connection errors
- No GPUs found during scheduling

**Resolution:**
1. Check service endpoints in config
2. Verify network connectivity
3. Check service-to-service auth token

### Issue: Jobs stuck in pending

**Symptoms:**
- Jobs created but never scheduled
- Queue size not decreasing

**Resolution:**
1. Check if jobs are enqueued: `GET /api/v1/scheduler/queue`
2. Trigger manual scheduling: `POST /api/v1/scheduler/trigger`
3. Check scheduler logs for errors
4. Verify GPU availability: `GET /api/v1/gpu/utilization`

### Issue: GPU allocation failures

**Symptoms:**
- Scheduling succeeds but jobs don't get GPUs
- GPU Resource Service returns errors

**Resolution:**
1. Check GPU status: `GET /api/v1/gpu/devices`
2. Verify Kubernetes can schedule GPU pods
3. Check NVIDIA Device Plugin is running
4. Review GPU Resource Service logs

## Future Enhancements

### Planned Integrations

1. **API Gateway Integration**
   - Single entry point for all services
   - Unified authentication
   - Rate limiting and routing

2. **Event-Driven Architecture**
   - NATS/Kafka for async communication
   - Job events (created, scheduled, completed)
   - Resource events (GPU added, removed)

3. **Service Mesh**
   - Istio for traffic management
   - mTLS for service-to-service security
   - Observability and tracing

4. **Monitoring Stack**
   - Prometheus for metrics collection
   - Grafana for visualization
   - Jaeger for distributed tracing
   - Loki for log aggregation

## Summary

The integration architecture follows these principles:

1. **Loose Coupling**: Services communicate via HTTP APIs
2. **Service Discovery**: Kubernetes services for endpoint resolution
3. **Authentication**: JWT tokens for all API calls
4. **Async Processing**: Background loops for scheduling
5. **Idempotency**: All state-changing operations are idempotent
6. **Observability**: Health checks and metrics on all services

This design allows services to be developed, deployed, and scaled independently while maintaining a cohesive end-to-end workflow.

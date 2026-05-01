# CogniNexus Development Guidelines

This file combines CogniNexus-specific guidelines with behavioral guidelines to reduce common LLM coding mistakes.

## Project Context

CogniNexus is an enterprise-grade GPU resource management platform built on Kubernetes. It consists of:
- **11 backend microservices** written in Go 1.22+
- **1 frontend application** using Next.js 14 + React 18 + TypeScript
- **Kubernetes-native deployment** with Helm charts and CI/CD
- **Multi-tenant architecture** with RBAC, resource quotas, and isolation

### Technology Stack
- **Backend**: Go 1.22+, Gin HTTP framework, gRPC for internal communication
- **Frontend**: Next.js 14 (App Router), React 18, TypeScript 5.3, Ant Design 5
- **Database**: PostgreSQL 15+ (with Citus for sharding), Redis 7+ (clustering)
- **Messaging**: NATS JetStream, Kafka (for audit logs)
- **Orchestration**: Kubernetes 1.28+, Argo Workflows, Helm 3.13+
- **Monitoring**: Prometheus, VictoriaMetrics, Grafana, DCGM Exporter

### Module Path
All Go imports use: `github.com/liqcui/cogninexus`

---

## CogniNexus-Specific Guidelines

### 1. Microservices Architecture
- Each service is **independently deployable** with its own binary
- Services communicate via gRPC for internal calls, REST for external APIs
- All services must include health check endpoints (`/health`, `/ready`)
- Use context propagation for request tracing and cancellation
- Services must be stateless and horizontally scalable

### 2. Database Patterns
- **Tenant isolation**: All tables include `tenant_id` column
- **Connection pooling**: Use `pkg/database` connection pool
- **Transactions**: Use `db.BeginTx(ctx, ...)` with proper rollback
- **Prepared statements**: Always use parameterized queries (SQL injection prevention)
- **Migrations**: Use timestamped SQL files in `/migrations`

### 3. Kubernetes Integration
- Use `pkg/k8s` client wrapper, not raw `client-go`
- Watch for resource changes using informers, not polling
- Respect Pod SecurityContext (non-root user `cogninexus:1000`)
- Set resource requests and limits for all containers
- Use ConfigMaps for configuration, Secrets for sensitive data

### 4. Error Handling
- Wrap errors with context: `fmt.Errorf("failed to create GPU pool: %w", err)`
- Log errors with structured logging: `logger.Error("operation failed", "error", err, "user_id", userID)`
- Return gRPC status codes for internal APIs, HTTP status codes for REST
- Never expose internal error details to external clients

### 5. Testing Requirements
- Unit tests for all business logic (`*_test.go`)
- Table-driven tests preferred
- Mock external dependencies (databases, K8s API, external services)
- Integration tests for critical paths
- Test coverage target: 70%+

### 6. Frontend Patterns
- Use App Router file-based routing (`app/dashboard/*/page.tsx`)
- Zustand for state management, not Redux
- Ant Design components with custom theme
- TypeScript strict mode enabled
- API calls through `src/services/*.ts` modules

### 7. Security Requirements
- JWT authentication with 15-minute expiry
- bcrypt password hashing (cost factor 12)
- RBAC permission checks before all operations
- Input validation on all API endpoints
- Audit logging for sensitive operations
- No secrets in code or environment variables (use Kubernetes Secrets)

---

## Karpathy Guidelines: Reduce Common LLM Coding Mistakes

**Tradeoff:** These guidelines bias toward caution over speed. For trivial tasks, use judgment.

### 1. Think Before Coding

**Don't assume. Don't hide confusion. Surface tradeoffs.**

Before implementing:
- State your assumptions explicitly. If uncertain, ask.
- If multiple interpretations exist, present them - don't pick silently.
- If a simpler approach exists, say so. Push back when warranted.
- If something is unclear, stop. Name what's confusing. Ask.

**CogniNexus Examples:**
- "Add GPU scheduling" → Ask: Priority-based? Fair-share? Gang scheduling? Preemptive?
- "Improve monitoring" → Ask: Response time? Throughput? GPU utilization? Error rates?
- "Add tenant isolation" → Clarify: Namespace-level? Network policies? Data isolation? Resource quotas?

### 2. Simplicity First

**Minimum code that solves the problem. Nothing speculative.**

- No features beyond what was asked.
- No abstractions for single-use code.
- No "flexibility" or "configurability" that wasn't requested.
- No error handling for impossible scenarios.
- If you write 200 lines and it could be 50, rewrite it.

Ask yourself: "Would a senior engineer say this is overcomplicated?" If yes, simplify.

**CogniNexus Examples:**

❌ **Overengineered:**
```go
// 200 lines of strategy pattern for simple GPU allocation
type GPUAllocationStrategy interface {
    Allocate(ctx context.Context, req *AllocationRequest) (*GPUAssignment, error)
}

type FirstFitStrategy struct { /* ... */ }
type BestFitStrategy struct { /* ... */ }
type WorstFitStrategy struct { /* ... */ }
```

✅ **Simple (until you need multiple strategies):**
```go
// Allocate finds first available GPU in pool
func (s *Service) AllocateGPU(ctx context.Context, poolID string) (*GPU, error) {
    return s.repo.FindFirstAvailableGPU(ctx, poolID)
}
```

### 3. Surgical Changes

**Touch only what you must. Clean up only your own mess.**

When editing existing code:
- Don't "improve" adjacent code, comments, or formatting.
- Don't refactor things that aren't broken.
- Match existing style, even if you'd do it differently.
- If you notice unrelated dead code, mention it - don't delete it.

When your changes create orphans:
- Remove imports/variables/functions that YOUR changes made unused.
- Don't remove pre-existing dead code unless asked.

The test: Every changed line should trace directly to the user's request.

**CogniNexus Examples:**

❌ **Drive-by refactoring:**
```diff
  func (s *Service) CreateJob(ctx context.Context, req *CreateJobRequest) error {
-     // Validate input
-     if req.GPUCount <= 0 {
+     // Validate job creation request
+     gpuCount := req.GetGPUCount()
+     if gpuCount <= 0 || gpuCount > 100 {
          return fmt.Errorf("invalid GPU count")
      }
+
+     // Validate image format
+     if !strings.HasPrefix(req.Image, "docker.io/") {
+         return fmt.Errorf("invalid image registry")
+     }
```

✅ **Surgical (only fix the reported bug):**
```diff
  func (s *Service) CreateJob(ctx context.Context, req *CreateJobRequest) error {
      // Validate input
-     if req.GPUCount <= 0 {
+     if req.GPUCount == nil || *req.GPUCount <= 0 {
          return fmt.Errorf("invalid GPU count")
      }
```

### 4. Goal-Driven Execution

**Define success criteria. Loop until verified.**

Transform tasks into verifiable goals:
- "Add validation" → "Write tests for invalid inputs, then make them pass"
- "Fix the bug" → "Write a test that reproduces it, then make it pass"
- "Refactor X" → "Ensure tests pass before and after"

For multi-step tasks, state a brief plan:
```
1. [Step] → verify: [check]
2. [Step] → verify: [check]
3. [Step] → verify: [check]
```

Strong success criteria let you loop independently. Weak criteria ("make it work") require constant clarification.

**CogniNexus Examples:**

❌ **Vague approach:**
```
I'll improve the scheduler by:
1. Reviewing the code
2. Optimizing the algorithm
3. Testing performance
```

✅ **Verifiable goals:**
```
Plan for scheduler optimization (goal: reduce scheduling latency from 5s to <1s):

1. Add benchmark test for current performance
   Verify: Benchmark shows baseline ~5s for 100 pods

2. Profile scheduler to find bottleneck
   Verify: pprof shows 80% time in listAllGPUs()

3. Add caching for GPU list (5-second TTL)
   Verify: Benchmark shows <1s, existing tests pass

4. Measure production impact
   Verify: P95 scheduling latency <1s in staging
```

---

## Success Indicators

**These guidelines are working if:**
- Fewer unnecessary changes in git diffs
- Fewer rewrites due to overcomplication
- Clarifying questions come before implementation rather than after mistakes
- Code reviews focus on logic, not style drift
- New features don't break existing tests

---

## Quick Reference

| When | Do | Don't |
|------|-----|-------|
| **Unclear requirement** | Ask for clarification upfront | Guess and implement |
| **Simple feature** | One function, minimal code | Design pattern, abstraction |
| **Bug fix** | Change only affected lines | Refactor surrounding code |
| **Multi-step task** | Plan with verification steps | "I'll figure it out as I go" |
| **Adding dependency** | Check if already in go.mod | Add without checking |
| **Error handling** | Log with context, wrap errors | Generic error messages |
| **Database query** | Parameterized with tenant_id | String concatenation |
| **K8s resource** | Use pkg/k8s wrapper | Direct client-go calls |

---

**Last Updated**: 2026-05-01
**Version**: 1.0.0

Based on [Andrej Karpathy's observations](https://x.com/karpathy/status/2015883857489522876) on LLM coding pitfalls.

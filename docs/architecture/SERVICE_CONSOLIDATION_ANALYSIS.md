# CogniNexus 服务合并分析

**日期**: 2026-05-05
**目标**: 减少服务数量，降低架构复杂度，保持合理均衡
**原则**: 高内聚、低耦合，避免过度拆分

---

## 当前服务清单

### 核心业务服务 (10个)

| 服务名称 | 端口 | 主要职责 | 代码位置 |
|---------|------|---------|---------|
| **auth-service** | 8081 | 用户认证、授权、JWT | cmd/auth-service |
| **gpu-resource-service** | 8082 | GPU资源管理、节点监控 | cmd/gpu-resource-service |
| **workflow-service** | 8080 | 工作流编排、模板管理 | cmd/workflow-service |
| **job-manager-service** | 8084 | 作业管理、调度请求 | cmd/job-manager-service |
| **scheduler-service** | 8087 | GPU调度算法、资源分配 | cmd/scheduler-service |
| **billing-service** | 8085 | 计费、成本统计 | cmd/billing-service |
| **monitor-service** | 8086 | 监控指标、告警 | cmd/monitor-service |
| **tenant-service** | 8088 | 租户管理、资源配额 | cmd/tenant-service |
| **dashboard-service** | 8083 | 仪表盘数据聚合 | cmd/dashboard-service |
| **settings-service** | 8089 | 系统配置、LLM提供商 | cmd/settings-service |

### 辅助服务 (5个)

| 服务名称 | 端口 | 主要职责 | 代码位置 |
|---------|------|---------|---------|
| **api-gateway** | 8000 | 统一入口、路由转发 | cmd/api-gateway |
| **ai-gateway-service** | ? | AI模型网关 | cmd/ai-gateway-service |
| **audit-service** | ? | 审计日志 | cmd/audit-service |
| **image-service** | ? | 容器镜像管理 | cmd/image-service |
| **report-generator-service** | ? | 报表生成 | cmd/report-generator-service |

### 工具服务 (3个)

| 服务名称 | 主要职责 | 代码位置 |
|---------|---------|---------|
| **service-registry** | 服务注册中心 | cmd/service-registry |
| **user-tenant-service** | 用户-租户关系（重复？） | cmd/user-tenant-service |
| **cpu-benchmark/gpu-benchmark** | 性能测试工具 | cmd/*-benchmark |

**总计**: 18个服务目录

---

## 合并建议方案

### 方案概述

**目标**: 从 10 个核心业务服务 → **6 个核心服务**

### 合并策略

#### 1️⃣ **Platform Service** (平台基础服务)
**合并**: auth-service + tenant-service + settings-service

**理由**:
- **高内聚**: 三者都是平台级基础功能，不直接处理GPU业务
- **共享数据**: 用户、租户、权限密切相关
- **调用频繁**: 认证、租户验证、配置读取经常一起使用
- **变更频率**: 相对稳定，一起升级不会频繁

**API路由**:
```
POST   /api/v1/auth/login           # 登录
POST   /api/v1/auth/register        # 注册
GET    /api/v1/tenants              # 租户列表
POST   /api/v1/tenants              # 创建租户
GET    /api/v1/settings/llm         # LLM配置
PUT    /api/v1/settings/system      # 系统配置
```

**实现**:
```go
// internal/platform/
//   ├── auth/         # 认证模块
//   ├── tenant/       # 租户模块
//   ├── settings/     # 配置模块
//   └── handler.go    # 统一HTTP Handler
```

**端口**: 8081

---

#### 2️⃣ **Resource Service** (资源管理服务)
**保留**: gpu-resource-service (不合并)

**理由**:
- **核心业务**: GPU资源管理是平台的核心价值
- **独立性强**: 需要频繁与K8s API交互
- **性能要求高**: 实时监控GPU状态
- **变更频繁**: GPU驱动、DCGM等更新频繁

**API路由**:
```
GET    /api/v1/gpu/nodes            # GPU节点列表
GET    /api/v1/gpu/pools            # GPU资源池
POST   /api/v1/gpu/allocate         # 分配GPU
DELETE /api/v1/gpu/release          # 释放GPU
```

**端口**: 8082

---

#### 3️⃣ **Orchestration Service** (编排服务)
**合并**: workflow-service + job-manager-service + scheduler-service

**理由**:
- **业务连贯**: 工作流 → 作业 → 调度 是一个完整流程
- **强耦合**: Job Manager 必须调用 Scheduler
- **共享状态**: 作业状态、调度队列密切相关
- **简化事务**: 作业创建+调度可在一个事务内完成

**API路由**:
```
# Workflow APIs
POST   /api/v1/workflows            # 创建工作流
GET    /api/v1/workflows/:id        # 获取工作流
POST   /api/v1/workflows/:id/run    # 执行工作流

# Job APIs
POST   /api/v1/jobs                 # 创建作业
GET    /api/v1/jobs/:id             # 获取作业
DELETE /api/v1/jobs/:id             # 删除作业

# Scheduler APIs (内部使用，不暴露)
# 调度逻辑封装在 internal/orchestration/scheduler/
```

**实现**:
```go
// internal/orchestration/
//   ├── workflow/      # 工作流管理
//   ├── job/           # 作业管理
//   ├── scheduler/     # 调度算法
//   └── handler.go     # 统一HTTP Handler
```

**端口**: 8084

---

#### 4️⃣ **Observability Service** (可观测性服务)
**合并**: monitor-service + dashboard-service

**理由**:
- **数据来源相同**: 都从 Prometheus/DCGM 获取指标
- **功能互补**: Monitor收集原始指标，Dashboard聚合展示
- **低耦合外部**: 只读取指标，不修改业务状态
- **统一升级**: 监控和展示逻辑一起演进

**API路由**:
```
# Monitoring APIs
GET    /api/v1/metrics/gpu          # GPU指标
GET    /api/v1/metrics/jobs         # 作业指标
GET    /api/v1/alerts               # 告警列表

# Dashboard APIs
GET    /api/v1/dashboard/overview   # 总览
GET    /api/v1/dashboard/gpu        # GPU仪表盘
GET    /api/v1/dashboard/jobs       # 作业仪表盘
```

**实现**:
```go
// internal/observability/
//   ├── metrics/       # 指标收集
//   ├── dashboard/     # 数据聚合
//   ├── alerts/        # 告警管理
//   └── handler.go     # 统一HTTP Handler
```

**端口**: 8086

---

#### 5️⃣ **Billing Service** (计费服务)
**保留**: billing-service (不合并)

**理由**:
- **财务敏感**: 计费逻辑需要独立审计
- **独立升级**: 计费规则变更不应影响其他服务
- **合规要求**: 财务数据隔离
- **外部集成**: 可能对接第三方计费系统

**API路由**:
```
GET    /api/v1/billing/usage        # 用量统计
GET    /api/v1/billing/invoices     # 账单列表
POST   /api/v1/billing/charge       # 计费
```

**端口**: 8085

---

#### 6️⃣ **AI Gateway Service** (AI网关服务)
**合并**: ai-gateway-service + (workflow-service的AI生成部分)

**理由**:
- **统一AI调用**: 所有LLM请求通过此服务
- **模型切换**: DeepSeek、Ollama等多模型支持
- **Prompt管理**: 工作流生成的Prompt统一管理
- **速率限制**: AI调用频率控制

**API路由**:
```
POST   /api/v1/ai/chat              # AI对话
POST   /api/v1/ai/workflow/generate # 生成工作流
POST   /api/v1/ai/analyze           # 智能分析
GET    /api/v1/ai/providers         # LLM提供商列表
```

**端口**: 8090

---

### 辅助服务处理

#### ✅ 保留
- **api-gateway** (8000) - 必须保留，统一入口
- **audit-service** - 审计日志独立服务（合规要求）

#### ❌ 移除/合并
- **service-registry** → 使用 Consul 或 K8s DNS
- **user-tenant-service** → 合并到 Platform Service
- **image-service** → 合并到 Orchestration Service
- **report-generator-service** → 合并到 Observability Service

---

## 合并后的服务架构

### 最终服务列表 (7个核心服务)

| 服务名称 | 端口 | 职责范围 | 内部模块 |
|---------|------|---------|---------|
| **api-gateway** | 8000 | 统一入口、路由 | gateway |
| **platform-service** | 8081 | 认证、租户、配置 | auth, tenant, settings |
| **resource-service** | 8082 | GPU资源管理 | gpu, nodes, pools |
| **orchestration-service** | 8084 | 工作流、作业、调度 | workflow, job, scheduler |
| **billing-service** | 8085 | 计费统计 | billing, invoices |
| **observability-service** | 8086 | 监控、仪表盘、告警 | metrics, dashboard, alerts |
| **ai-gateway-service** | 8090 | AI模型调用、工作流生成 | llm, prompt, analysis |

---

## 收益分析

### 复杂度降低

| 指标 | 合并前 | 合并后 | 改善 |
|------|--------|--------|------|
| **核心服务数** | 10 | 6 | ↓ 40% |
| **服务间调用** | ~15 | ~8 | ↓ 47% |
| **配置文件数** | 10 | 6 | ↓ 40% |
| **部署复杂度** | 高 | 中 | ↓ |
| **监控目标数** | 10 | 6 | ↓ 40% |

### 开发效率提升

1. **减少服务间调用**
   - 原方案: Job Manager → Scheduler → GPU Resource (3次网络调用)
   - 新方案: Orchestration Service 内部调用 (0次网络调用)

2. **简化事务管理**
   - 原方案: 跨服务分布式事务
   - 新方案: 单服务本地事务

3. **降低运维成本**
   - 更少的日志流
   - 更少的健康检查
   - 更少的配置管理

### 保持灵活性

- ✅ 每个服务仍可独立部署
- ✅ 每个服务仍可独立扩展
- ✅ API契约保持清晰
- ✅ 服务边界明确

---

## 实施计划

### Phase 1: 准备阶段 (1周)

**目标**: 不影响现有功能的情况下准备合并

1. **创建新服务骨架**
```bash
mkdir -p cmd/platform-service
mkdir -p cmd/orchestration-service
mkdir -p cmd/observability-service

mkdir -p internal/platform/{auth,tenant,settings}
mkdir -p internal/orchestration/{workflow,job,scheduler}
mkdir -p internal/observability/{metrics,dashboard,alerts}
```

2. **编写合并文档**
   - API迁移计划
   - 数据库迁移方案
   - 配置迁移清单

3. **更新API Gateway路由**
```yaml
# configs/gateway-routes.yaml (新路由)
routes:
  # Platform Service
  - path: /api/v1/auth/*
    service: platform-service
    port: 8081

  - path: /api/v1/tenants/*
    service: platform-service
    port: 8081

  - path: /api/v1/settings/*
    service: platform-service
    port: 8081

  # Orchestration Service
  - path: /api/v1/workflows/*
    service: orchestration-service
    port: 8084

  - path: /api/v1/jobs/*
    service: orchestration-service
    port: 8084

  # Observability Service
  - path: /api/v1/metrics/*
    service: observability-service
    port: 8086

  - path: /api/v1/dashboard/*
    service: observability-service
    port: 8086
```

### Phase 2: Platform Service 合并 (3天)

**步骤**:

1. **迁移代码**
```bash
# 创建统一入口
cp cmd/auth-service/main.go cmd/platform-service/main.go

# 迁移内部实现
cp -r internal/auth internal/platform/
cp -r internal/tenant internal/platform/
cp -r internal/settings internal/platform/
```

2. **统一Handler**
```go
// cmd/platform-service/main.go
func main() {
    r := gin.Default()

    // 注册各模块路由
    authHandler := auth.NewHandler(db, redis)
    authHandler.RegisterRoutes(r.Group("/api/v1/auth"))

    tenantHandler := tenant.NewHandler(db)
    tenantHandler.RegisterRoutes(r.Group("/api/v1/tenants"))

    settingsHandler := settings.NewHandler(db)
    settingsHandler.RegisterRoutes(r.Group("/api/v1/settings"))

    r.Run(":8081")
}
```

3. **测试验证**
```bash
# 启动新服务
./platform-service

# 运行集成测试
./scripts/test-platform-service.sh
```

### Phase 3: Orchestration Service 合并 (5天)

**步骤**:

1. **迁移调度逻辑**
```go
// internal/orchestration/scheduler/scheduler.go
type Scheduler struct {
    gpuClient *gpu.Client
    repo      *repository
}

func (s *Scheduler) Schedule(ctx context.Context, job *Job) (*ScheduleResult, error) {
    // 原 scheduler-service 的逻辑
    // 直接调用 GPU Resource Service API（通过网关）
}
```

2. **统一作业管理**
```go
// internal/orchestration/job/manager.go
type Manager struct {
    scheduler *scheduler.Scheduler
    workflow  *workflow.Service
}

func (m *Manager) CreateJob(ctx context.Context, req *CreateJobRequest) (*Job, error) {
    // 1. 创建作业记录
    job := m.repo.CreateJob(req)

    // 2. 立即调度（内部调用，无网络开销）
    result, err := m.scheduler.Schedule(ctx, job)

    // 3. 更新作业状态
    m.repo.UpdateJobStatus(job.ID, result.Status)

    return job, nil
}
```

### Phase 4: Observability Service 合并 (3天)

**步骤**:

1. **合并指标收集和展示**
```go
// internal/observability/service.go
type Service struct {
    metrics   *metrics.Collector
    dashboard *dashboard.Aggregator
    alerts    *alerts.Manager
}

func (s *Service) GetDashboardData(ctx context.Context) (*DashboardData, error) {
    // 1. 从 metrics 模块获取原始数据
    rawMetrics := s.metrics.GetLatest()

    // 2. 使用 dashboard 模块聚合
    return s.dashboard.Aggregate(rawMetrics)
}
```

### Phase 5: 清理旧服务 (2天)

1. **标记旧服务为已废弃**
```go
// cmd/auth-service/main.go
func main() {
    log.Warn("auth-service is deprecated, use platform-service instead")
    log.Warn("This service will be removed in version 0.3.0")
    // ... 继续运行以支持过渡期
}
```

2. **更新文档**
   - README.md
   - API文档
   - 部署指南

3. **移除旧服务** (在下一个大版本)
```bash
rm -rf cmd/auth-service
rm -rf cmd/tenant-service
rm -rf cmd/settings-service
rm -rf cmd/job-manager-service
rm -rf cmd/scheduler-service
rm -rf cmd/monitor-service
rm -rf cmd/dashboard-service
```

---

## 迁移风险和缓解

### 风险1: 数据迁移失败

**缓解措施**:
- 先运行新旧服务并行
- 使用数据库视图保持兼容性
- 提供回滚脚本

### 风险2: API客户端破坏

**缓解措施**:
- API Gateway 同时支持新旧路由
- 提供 3 个月过渡期
- 发布迁移公告和示例代码

### 风险3: 性能下降

**缓解措施**:
- 合并前后性能测试
- 监控关键指标
- 支持横向扩展（多实例）

---

## 不合并的理由

### 为什么不合并所有服务？

**保留6个服务而非1个大服务的原因**:

1. **故障隔离**: GPU资源故障不影响计费
2. **独立扩展**: 监控服务可独立扩容
3. **团队组织**: 不同团队负责不同服务
4. **技术栈**: 允许未来使用不同语言/框架
5. **部署灵活性**: 部分服务可部署在边缘节点

### 为什么不进一步拆分？

**拒绝拆分成更多微服务的原因**:

1. **网络开销**: 过多RPC调用影响性能
2. **分布式事务**: 跨服务事务复杂
3. **运维成本**: 监控、日志、部署成本线性增长
4. **团队规模**: 小团队不需要过度拆分

---

## 对比分析

### 合并前 vs 合并后

#### 请求流程对比

**场景**: 用户创建GPU训练作业

**合并前** (10个服务):
```
Client
  → API Gateway (路由)
  → Auth Service (验证Token)
  → Tenant Service (检查配额)
  → Job Manager (创建作业)
  → Scheduler Service (调度)
  → GPU Resource Service (分配GPU)
  → Monitor Service (记录指标)
  → Billing Service (计费)

总耗时: ~500ms (8次网络调用)
```

**合并后** (6个服务):
```
Client
  → API Gateway (路由)
  → Platform Service (验证+检查配额，内部调用)
  → Orchestration Service (创建+调度，内部调用)
  → Resource Service (分配GPU)
  → Observability Service (记录指标)
  → Billing Service (计费)

总耗时: ~200ms (5次网络调用，40%性能提升)
```

#### 部署对比

**合并前**:
```yaml
# 10个Deployment
- auth-service (3 replicas)
- tenant-service (2 replicas)
- settings-service (2 replicas)
- job-manager-service (3 replicas)
- scheduler-service (3 replicas)
- workflow-service (3 replicas)
- monitor-service (2 replicas)
- dashboard-service (2 replicas)
- billing-service (2 replicas)
- gpu-resource-service (3 replicas)

Total: 25 Pods (最小配置)
```

**合并后**:
```yaml
# 6个Deployment
- platform-service (3 replicas)
- orchestration-service (3 replicas)
- observability-service (2 replicas)
- billing-service (2 replicas)
- resource-service (3 replicas)
- ai-gateway-service (2 replicas)

Total: 15 Pods (最小配置，40%资源节省)
```

---

## 总结

### 关键改进

| 改进点 | 影响 |
|--------|------|
| **服务数量** | 10 → 6 (↓40%) |
| **网络调用** | ↓47% |
| **部署复杂度** | ↓40% |
| **响应延迟** | ↓40% |
| **运维成本** | ↓30% |

### 推荐方案

**✅ 立即实施**:
- Platform Service 合并 (auth + tenant + settings)
- Observability Service 合并 (monitor + dashboard)

**⏳ 后续实施**:
- Orchestration Service 合并 (workflow + job + scheduler)

**🔍 观望**:
- Resource Service (保持独立)
- Billing Service (保持独立)
- AI Gateway (保持独立)

---

**创建时间**: 2026-05-05
**状态**: 方案设计
**下一步**: 评审通过后进入Phase 1实施

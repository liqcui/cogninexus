# CogniNexus 系统架构总览

**版本**: 2.0.0
**日期**: 2026-05-07
**状态**: ✅ Production Ready

---

## 目录

1. [系统概述](#1-系统概述)
2. [整体架构](#2-整体架构)
3. [核心服务](#3-核心服务)
4. [数据流](#4-数据流)
5. [技术栈](#5-技术栈)
6. [部署架构](#6-部署架构)
7. [代码组织](#7-代码组织)
8. [关键设计决策](#8-关键设计决策)

---

## 1. 系统概述

### 1.1 项目简介

**CogniNexus** 是一个企业级GPU资源管理和AI工作流编排平台，基于Kubernetes构建，提供：

- 🎯 **GPU资源管理**: 统一管理和调度GPU集群
- ⚙️ **工作流编排**: 基于Argo Workflows的可视化DAG编排
- 💰 **成本优化**: 实时计费和成本分析
- 📊 **监控告警**: 全链路可观测性
- 👥 **多租户**: 完整的租户隔离和RBAC权限控制
- 🤖 **AI集成**: 支持主流AI模型提供商（OpenAI, Anthropic, Meta等）

### 1.2 设计原则

| 原则 | 说明 | 实现方式 |
|------|------|----------|
| **云原生** | Kubernetes-first设计 | 所有服务以容器化方式部署在K8s上 |
| **微服务** | 服务解耦，独立部署 | 10+个独立微服务 |
| **API优先** | RESTful API为主 | 统一的API网关 |
| **可扩展** | 水平扩展能力 | 无状态服务 + 分布式存储 |
| **高可用** | 99.9%+ SLA | 多副本 + 健康检查 + 自动恢复 |
| **安全第一** | 企业级安全 | JWT认证 + RBAC + 审计日志 |

---

## 2. 整体架构

### 2.1 四层架构

```
┌──────────────────────────────────────────────────────────────────┐
│                       Layer 1: 用户界面层                         │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐                  │
│  │  Web UI    │  │ Mobile App │  │  CLI Tool  │                  │
│  │ (Next.js)  │  │            │  │            │                  │
│  └──────┬─────┘  └──────┬─────┘  └──────┬─────┘                  │
└─────────┼────────────────┼────────────────┼───────────────────────┘
          │                │                │
          └────────────────┼────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────────┐
│                   Layer 2: API网关层                             │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │  API Gateway (Port 8000)                                 │  │
│  │  • 统一路由                                               │  │
│  │  • 认证授权                                               │  │
│  │  • 限流熔断                                               │  │
│  │  • 服务发现                                               │  │
│  └──────────────────────────────────────────────────────────┘  │
└──────────────────────────┬──────────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────────┐
│                   Layer 3: 业务服务层                            │
│                                                                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │ Platform    │  │  Workflow   │  │  GPU        │             │
│  │ Service     │  │  Service    │  │  Service    │             │
│  │ (8081)      │  │  (8080)     │  │  (8082)     │             │
│  │             │  │             │  │             │             │
│  │ • Auth      │  │ • Argo      │  │ • 资源池    │             │
│  │ • Tenant    │  │ • DAG       │  │ • 调度      │             │
│  │ • Settings  │  │ • Templates │  │ • 监控      │             │
│  └─────────────┘  └─────────────┘  └─────────────┘             │
│                                                                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │ Monitor     │  │  Billing    │  │  Job        │             │
│  │ Service     │  │  Service    │  │  Manager    │             │
│  │ (8086)      │  │  (8085)     │  │  (8084)     │             │
│  │             │  │             │  │             │             │
│  │ • Metrics   │  │ • Usage     │  │ • 作业提交  │             │
│  │ • Alerts    │  │ • Billing   │  │ • 队列管理  │             │
│  │ • Logs      │  │ • Cost      │  │ • 状态追踪  │             │
│  └─────────────┘  └─────────────┘  └─────────────┘             │
└──────────────────────────┬──────────────────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────────────────┐
│                   Layer 4: 基础设施层                            │
│                                                                  │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │ PostgreSQL   │  │   Redis      │  │   Consul     │          │
│  │ (Citus)      │  │  (Cluster)   │  │  (Service    │          │
│  │              │  │              │  │  Discovery)  │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
│                                                                  │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │ Prometheus   │  │ Argo         │  │  Kubernetes  │          │
│  │ + Grafana    │  │ Workflows    │  │  Cluster     │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
└──────────────────────────────────────────────────────────────────┘
```

### 2.2 服务依赖图

```mermaid
graph TB
    Web[Web UI] --> Gateway[API Gateway]
    Gateway --> Platform[Platform Service]
    Gateway --> Workflow[Workflow Service]
    Gateway --> GPU[GPU Service]
    Gateway --> Monitor[Monitor Service]
    Gateway --> Billing[Billing Service]
    Gateway --> JobMgr[Job Manager]

    Platform --> DB[(PostgreSQL)]
    Workflow --> DB
    Workflow --> Argo[Argo Workflows]
    GPU --> DB
    GPU --> K8s[Kubernetes API]
    Monitor --> Prom[Prometheus]
    Monitor --> DB
    Billing --> DB
    JobMgr --> K8s
    JobMgr --> GPU

    Gateway --> Consul[Service Discovery]
    Platform -.注册.-> Consul
    Workflow -.注册.-> Consul
    GPU -.注册.-> Consul

    Monitor --> VictoriaMetrics
    Prom --> VictoriaMetrics
```

---

## 3. 核心服务

### 3.1 服务列表

| 服务名称 | 端口 | 职责 | 技术栈 | 状态 |
|---------|------|------|--------|------|
| **api-gateway** | 8000 | 统一API入口、路由、认证 | Go + Gin | ✅ 生产 |
| **platform-service** | 8081 | 认证、租户、设置管理 | Go + Gin | ✅ 整合完成 |
| **workflow-service** | 8080 | 工作流编排、模板管理 | Go + Argo | ✅ 生产 |
| **gpu-service** | 8082 | GPU资源管理、调度 | Go + K8s Client | ✅ 生产 |
| **job-manager-service** | 8084 | 作业提交、队列管理 | Go | ✅ 生产 |
| **billing-service** | 8085 | 用量计费、成本分析 | Go + PostgreSQL | ✅ 生产 |
| **monitor-service** | 8086 | 指标收集、告警管理 | Go + Prometheus | ✅ 生产 |
| **dashboard-service** | 8083 | 实时统计、Dashboard数据 | Go | ✅ 生产 |
| **scheduler-service** | 8087 | GPU调度算法 | Go | ✅ 生产 |
| ~~tenant-service~~ | ~~8088~~ | ~~租户管理~~ | - | ⚠️ 已整合到platform |
| ~~settings-service~~ | ~~8089~~ | ~~配置管理~~ | - | ⚠️ 已整合到platform |

### 3.2 服务职责矩阵

| 功能域 | 主服务 | 辅助服务 | 数据存储 |
|--------|--------|----------|----------|
| **认证授权** | platform-service | api-gateway (验证) | PostgreSQL (users, roles) |
| **工作流管理** | workflow-service | job-manager | PostgreSQL + Argo |
| **GPU调度** | gpu-service | scheduler-service | PostgreSQL + K8s |
| **成本计费** | billing-service | - | PostgreSQL (usage_records) |
| **监控告警** | monitor-service | dashboard-service | Prometheus + PostgreSQL |
| **AI集成** | platform-service | - | PostgreSQL (model_configs) |

---

## 4. 数据流

### 4.1 用户请求流程

```
用户操作 → Web UI → API Gateway → 业务服务 → 数据库/K8s
   ↑                                         ↓
   └─────────────── 响应 ←──────────────────┘
```

**详细步骤**:

1. **前端发起请求**
   ```typescript
   const response = await apiClient.post('/api/v1/workflows', workflowData);
   ```

2. **API Gateway处理**
   - 验证JWT Token
   - 提取用户信息（UserID, TenantID, Role）
   - 路由匹配 `/api/v1/workflows/*` → `workflow-service:8080`
   - 添加请求头（X-User-ID, X-Tenant-ID）

3. **业务服务处理**
   ```go
   func (h *Handler) CreateWorkflow(c *gin.Context) {
       userID := c.GetHeader("X-User-ID")
       tenantID := c.GetHeader("X-Tenant-ID")

       // 验证权限
       if !hasPermission(userID, "workflow:create") {
           return c.JSON(403, "Forbidden")
       }

       // 业务逻辑
       workflow := h.service.Create(tenantID, req)

       // 返回响应
       c.JSON(201, workflow)
   }
   ```

4. **数据持久化**
   - PostgreSQL：业务数据
   - Argo Workflows：工作流定义和执行状态

5. **响应返回**
   - 业务服务 → API Gateway → Web UI

### 4.2 工作流执行流程

```
用户提交工作流
    ↓
Workflow Service (验证、保存到DB)
    ↓
提交到 Argo Workflows
    ↓
Argo创建K8s Pods
    ↓
Pod执行任务（可能需要GPU）
    ↓
    ├→ GPU Service (申请GPU资源)
    ├→ Monitor Service (记录指标)
    └→ Billing Service (记录用量)
    ↓
任务完成，更新状态
    ↓
Workflow Service 更新DB
    ↓
通知用户（Webhook/Email）
```

### 4.3 GPU调度流程

```
Job Manager收到作业请求
    ↓
查询GPU Service可用资源
    ↓
Scheduler Service计算最优调度
    ↓
    ├→ 考虑因素：
    │   • GPU型号匹配
    │   • 资源利用率
    │   • 租户配额
    │   • 优先级
    ↓
GPU Service分配资源
    ↓
在K8s中创建Pod（带GPU annotation）
    ↓
K8s调度Pod到GPU节点
    ↓
Monitor Service开始监控GPU使用
    ↓
Billing Service开始计费
```

---

## 5. 技术栈

### 5.1 后端技术

| 层级 | 技术 | 版本 | 用途 |
|------|------|------|------|
| **编程语言** | Go | 1.22+ | 所有微服务 |
| **Web框架** | Gin | 1.9+ | HTTP API |
| **数据库** | PostgreSQL | 15+ | 主数据库 |
| **数据库扩展** | Citus | 12+ | 分布式分片 |
| **缓存** | Redis | 7+ | 缓存、会话 |
| **消息队列** | NATS JetStream | 2.10+ | 异步消息 |
| **服务发现** | Consul | 1.16+ | 服务注册与发现 |
| **容器编排** | Kubernetes | 1.28+ | 容器调度 |
| **工作流引擎** | Argo Workflows | 3.5+ | DAG编排 |
| **监控** | Prometheus + Grafana | - | 指标收集和可视化 |
| **日志** | Loki | - | 日志聚合 |
| **追踪** | Jaeger | - | 分布式追踪 |

### 5.2 前端技术

| 技术 | 版本 | 用途 |
|------|------|------|
| **框架** | Next.js | 14+ | React框架（App Router） |
| **UI库** | React | 18+ | 视图层 |
| **组件库** | Ant Design | 5+ | UI组件 |
| **状态管理** | Zustand | 4+ | 轻量级状态管理 |
| **HTTP客户端** | Axios | 1.6+ | API调用 |
| **图表** | ECharts | 5+ | 数据可视化 |
| **DAG可视化** | ReactFlow | 11+ | 工作流图形编辑 |
| **类型检查** | TypeScript | 5.3+ | 静态类型 |

### 5.3 DevOps工具链

```
代码仓库: GitHub
    ↓
CI/CD: GitHub Actions
    ↓
    ├→ 代码质量检查: golangci-lint, ESLint
    ├→ 单元测试: Go test, Jest
    ├→ 安全扫描: Trivy, Snyk
    ↓
容器镜像: Docker
    ↓
镜像仓库: Harbor / Docker Hub
    ↓
部署工具: Helm
    ↓
K8s集群: EKS / GKE / Self-hosted
    ↓
监控告警: Prometheus + Grafana + AlertManager
```

---

## 6. 部署架构

### 6.1 生产环境架构

```
                    ┌──────────────────┐
                    │  Cloud Load      │
                    │  Balancer        │
                    │  (AWS ALB/NLB)   │
                    └─────────┬────────┘
                              │
                    ┌─────────▼────────┐
                    │  Ingress Nginx   │
                    │  (K8s Ingress)   │
                    └─────────┬────────┘
                              │
              ┌───────────────┼───────────────┐
              │               │               │
         ┌────▼────┐    ┌────▼────┐    ┌────▼────┐
         │Gateway-1│    │Gateway-2│    │Gateway-3│
         │  Pod    │    │  Pod    │    │  Pod    │
         └────┬────┘    └────┬────┘    └────┬────┘
              │               │               │
              └───────────────┼───────────────┘
                              │
                    ┌─────────▼────────┐
                    │  Service Mesh    │
                    │  (Consul)        │
                    └─────────┬────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
   ┌────▼────┐          ┌────▼────┐          ┌────▼────┐
   │Platform │          │Workflow │          │   GPU   │
   │ Pods    │          │  Pods   │          │  Pods   │
   │(Replica │          │(Replica │          │(Replica │
   │  Set)   │          │  Set)   │          │  Set)   │
   └─────────┘          └─────────┘          └─────────┘

                    ┌──────────────────┐
                    │   Data Layer     │
                    │                  │
                    │ • PostgreSQL HA  │
                    │ • Redis Cluster  │
                    │ • S3 Storage     │
                    └──────────────────┘
```

### 6.2 高可用配置

| 组件 | 副本数 | 自动扩容 | 健康检查 |
|------|--------|----------|----------|
| API Gateway | 3+ | ✅ HPA | HTTP /health |
| Platform Service | 3+ | ✅ HPA | HTTP /health |
| Workflow Service | 3+ | ✅ HPA | HTTP /health |
| GPU Service | 2+ | ✅ HPA | HTTP /health |
| PostgreSQL | 3 (主+2从) | ❌ | TCP 5432 |
| Redis | 6 (3主+3从) | ❌ | TCP 6379 |
| Consul | 5 | ❌ | HTTP /v1/status/leader |

### 6.3 资源配额

**默认Pod资源配置**:

```yaml
# 小型服务（Dashboard, Monitor）
resources:
  requests:
    memory: "256Mi"
    cpu: "200m"
  limits:
    memory: "512Mi"
    cpu: "500m"

# 中型服务（Platform, Workflow）
resources:
  requests:
    memory: "512Mi"
    cpu: "500m"
  limits:
    memory: "1Gi"
    cpu: "1000m"

# 大型服务（GPU Service, Job Manager）
resources:
  requests:
    memory: "1Gi"
    cpu: "1000m"
  limits:
    memory: "2Gi"
    cpu: "2000m"
```

---

## 7. 代码组织

### 7.1 Monorepo结构

```
cogninexus/
├── cmd/                      # 服务入口点
│   ├── api-gateway/          # API网关服务
│   ├── platform-service/     # 平台服务
│   ├── workflow-service/     # 工作流服务
│   ├── gpu-service/          # GPU服务
│   ├── billing-service/      # 计费服务
│   ├── monitor-service/      # 监控服务
│   └── ...                   # 其他服务
│
├── internal/                 # 内部业务逻辑（不导出）
│   ├── platform/             # 平台相关（auth, tenant, settings）
│   ├── workflow/             # 工作流逻辑
│   ├── gpu/                  # GPU管理
│   ├── billing/              # 计费逻辑
│   ├── monitor/              # 监控逻辑
│   ├── scheduler/            # 调度器
│   ├── reports/              # 报告服务
│   ├── aigateway/            # AI网关
│   └── aiassistant/          # AI助手
│
├── pkg/                      # 可复用包（可导出）
│   ├── database/             # 数据库连接池
│   ├── gateway/              # API网关核心
│   ├── middleware/           # 中间件（RBAC, JWT等）
│   ├── k8s/                  # Kubernetes客户端封装
│   ├── errors/               # 统一错误处理
│   ├── logger/               # 日志封装
│   └── workflow/             # 工作流模板
│
├── migrations/               # 数据库迁移脚本
│   ├── 001_initial_schema.up.sql
│   ├── 002_add_gpu_pools.up.sql
│   ├── ...
│   └── 012_dashboard_api_support.up.sql
│
├── configs/                  # 配置文件
│   ├── config.yaml           # 服务配置
│   └── gateway-routes.yaml   # 网关路由配置
│
├── deployments/              # Kubernetes部署文件
│   ├── helm/                 # Helm Charts
│   │   ├── cogninexus/       # 主Chart
│   │   └── dependencies/     # 依赖Chart
│   └── k8s/                  # 原始K8s YAML
│
├── web/                      # 前端应用
│   ├── src/
│   │   ├── app/              # Next.js App Router
│   │   ├── components/       # React组件
│   │   ├── services/         # API服务层
│   │   ├── hooks/            # 自定义Hooks
│   │   └── utils/            # 工具函数
│   ├── public/               # 静态资源
│   └── package.json
│
├── docs/                     # 文档
│   ├── architecture/         # 架构文档
│   ├── api/                  # API文档
│   ├── deployment/           # 部署文档
│   ├── frontend/             # 前端文档
│   └── archive/              # 归档文档
│
├── scripts/                  # 工具脚本
│   ├── deploy.sh             # 部署脚本
│   ├── migrate.sh            # 数据库迁移
│   └── test.sh               # 测试脚本
│
├── go.mod                    # Go模块定义
├── go.sum                    # Go依赖锁定
└── README.md                 # 项目README
```

### 7.2 Go模块路径

所有Go导入使用统一模块路径：

```go
import (
    "github.com/liqcui/cogninexus/internal/workflow"
    "github.com/liqcui/cogninexus/pkg/database"
    "github.com/liqcui/cogninexus/pkg/middleware"
)
```

---

## 8. 关键设计决策

### 8.1 为什么选择Monorepo？

**优势**:
- ✅ 统一的依赖管理
- ✅ 代码共享和复用（pkg/目录）
- ✅ 原子性提交（跨服务修改）
- ✅ 简化CI/CD流程

**挑战**:
- ⚠️ 代码库大小（通过.git/sparse-checkout缓解）
- ⚠️ 构建时间（通过增量构建缓解）

### 8.2 为什么选择API Gateway模式？

**解决的问题**:
1. **前端复杂性**: 前端只需对接一个API地址
2. **认证集中化**: 统一的JWT验证逻辑
3. **服务解耦**: 后端服务变更对前端透明
4. **流量控制**: 统一限流、熔断
5. **可观测性**: 统一日志、追踪

### 8.3 为什么整合Platform Service？

**原因**:
- 减少服务数量（从20个→17个）
- auth、tenant、settings高度耦合
- 减少跨服务调用延迟
- 简化部署和运维

**整合后的优势**:
```
之前:
Web → Gateway → Auth Service → DB
                 ↓
              Tenant Service → DB
                 ↓
              Settings Service → DB

整合后:
Web → Gateway → Platform Service → DB (单次查询)
```

### 8.4 为什么使用PostgreSQL而非MongoDB？

**理由**:
1. **ACID事务**: 计费、租户数据需要强一致性
2. **关系型数据**: 用户、租户、权限等天然是关系型
3. **SQL查询**: 复杂的聚合查询（成本分析、报表）
4. **成熟生态**: Citus扩展支持分布式分片
5. **运维经验**: 团队更熟悉PostgreSQL

### 8.5 为什么选择Argo Workflows而非自研？

**对比**:

| 方案 | 优势 | 劣势 |
|------|------|------|
| **自研DAG引擎** | 完全可控、定制化 | 开发成本高、稳定性风险 |
| **Argo Workflows** | 成熟稳定、社区支持 | 学习曲线、定制化受限 |

**最终选择Argo的原因**:
- ✅ Kubernetes原生，与K8s深度集成
- ✅ 支持复杂DAG（并行、循环、条件）
- ✅ 可视化UI
- ✅ 活跃的社区和生态

---

## 附录A：服务端口完整列表

| 端口 | 服务 | 协议 | 说明 |
|------|------|------|------|
| 8000 | API Gateway | HTTP | 统一API入口 |
| 8080 | Workflow Service | HTTP | 工作流服务 |
| 8081 | Platform Service | HTTP | 认证+租户+设置 |
| 8082 | GPU Service | HTTP | GPU资源管理 |
| 8083 | Dashboard Service | HTTP | 仪表盘数据 |
| 8084 | Job Manager Service | HTTP | 作业管理 |
| 8085 | Billing Service | HTTP | 计费服务 |
| 8086 | Monitor Service | HTTP | 监控服务 |
| 8087 | Scheduler Service | HTTP | 调度服务 |
| 5432 | PostgreSQL | TCP | 数据库 |
| 6379 | Redis | TCP | 缓存 |
| 8500 | Consul | HTTP | 服务发现 |
| 9090 | Prometheus | HTTP | 指标收集 |
| 3000 | Grafana | HTTP | 可视化 |
| 2746 | Argo Server | HTTP | Argo UI |

## 附录B：数据库Schema概览

### 核心表（20+）

```sql
-- 用户和认证
users, tenants, roles, user_tenants, user_roles

-- GPU资源
gpu_pools, gpu_nodes, gpu_allocations

-- 工作流
workflows, workflow_templates, workflow_steps, workflow_executions

-- 计费
usage_records, bills, pricing_rules, budgets

-- 监控
alert_rules, alert_history, metrics_data

-- 报告
scheduled_reports, report_templates

-- AI
ai_model_stats, popular_prompts, ai_error_analysis
```

## 附录C：参考文档

- [API网关架构](API_GATEWAY_ARCHITECTURE.md)
- [代码重复分析](CODE_DUPLICATION_ANALYSIS.md)
- [Kubernetes部署指南](../deployment/K8S_DEPLOYMENT_GUIDE.md)
- [Dashboard后端实现](../DASHBOARD_BACKEND_IMPLEMENTATION.md)

---

**文档维护**: CogniNexus架构团队
**最后更新**: 2026-05-07
**审查周期**: 季度

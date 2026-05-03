# CogniNexus 服务解耦架构设计

**日期**: 2026-05-05  
**目标**: 确保服务独立性，避免服务间强耦合  
**原则**: 一个服务的变更不应影响其他服务

---

## 问题分析

### 当前架构的潜在问题

1. **服务发现引入的耦合风险**
   - 服务直接调用其他服务可能导致紧耦合
   - API变更可能影响所有调用方
   - 服务间依赖关系不清晰

2. **API版本管理缺失**
   - 没有明确的API版本策略
   - 服务更新可能破坏兼容性

3. **配置复杂度增加**
   - 需要同时支持静态配置和动态发现
   - 配置管理分散

---

## 解决方案：分层解耦架构

### 架构原则

```
┌─────────────────────────────────────────────────────────────┐
│                    核心原则                                  │
├─────────────────────────────────────────────────────────────┤
│ 1. 服务自治 - 每个服务独立部署、独立升级                    │
│ 2. API契约 - 使用明确的API版本和契约                       │
│ 3. 接口隔离 - 服务间通过定义良好的接口通信                  │
│ 4. 配置灵活 - 支持静态和动态配置，平滑切换                  │
│ 5. 降级友好 - Consul不可用时自动降级到静态模式              │
└─────────────────────────────────────────────────────────────┘
```

### 1. API 网关层（推荐架构）

**优点**: 完全解耦，统一入口，版本控制

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       ▼
┌─────────────────────────────────────────┐
│         API Gateway / Ingress           │
│  - 路由转发                              │
│  - API版本管理 (/v1, /v2)               │
│  - 认证鉴权                              │
│  - 负载均衡                              │
└──────────┬──────────────────────────────┘
           │
    ┌──────┴────────┬──────────┬──────────┐
    ▼               ▼          ▼          ▼
┌─────────┐  ┌─────────┐ ┌─────────┐ ┌─────────┐
│ Auth    │  │  GPU    │ │Workflow │ │ Billing │
│ Service │  │ Service │ │ Service │ │ Service │
│ v1.0    │  │ v2.0    │ │ v1.5    │ │ v1.0    │
└─────────┘  └─────────┘ └─────────┘ └─────────┘
     │            │           │           │
     └────────────┴───────────┴───────────┘
                  │
           ┌──────┴──────┐
           ▼             ▼
      ┌─────────┐   ┌─────────┐
      │ Static  │   │ Consul  │
      │  YAML   │   │Discovery│
      └─────────┘   └─────────┘
```

**配置示例 - API Gateway Routes**:

```yaml
# configs/gateway-routes.yaml
apiVersion: gateway.cogninexus.io/v1
kind: RouteConfig
routes:
  # Auth Service Routes
  - path: /api/v1/auth/*
    service: auth-service
    version: v1
    discovery:
      static: "localhost:8081"  # 静态配置
      consul: "auth-service"     # Consul服务名
      fallback: static           # 降级策略

  # GPU Resource Service Routes  
  - path: /api/v1/gpu/*
    service: gpu-resource-service
    version: v1
    discovery:
      static: "localhost:8082"
      consul: "gpu-resource-service"
      fallback: static

  # Workflow Service Routes
  - path: /api/v1/workflows/*
    service: workflow-service
    version: v1
    discovery:
      static: "localhost:8080"
      consul: "workflow-service"
      fallback: static
```

### 2. 服务接口契约（API Contract）

**使用 OpenAPI/Swagger 定义 API 契约**:

```yaml
# api/contracts/auth-service-v1.yaml
openapi: 3.0.0
info:
  title: Auth Service API
  version: 1.0.0
  description: Authentication and Authorization Service
  
paths:
  /api/v1/auth/login:
    post:
      summary: User login
      operationId: login
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/LoginRequest'
      responses:
        '200':
          description: Login successful
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/LoginResponse'
        '401':
          description: Invalid credentials

components:
  schemas:
    LoginRequest:
      type: object
      required:
        - username
        - password
      properties:
        username:
          type: string
        password:
          type: string
    
    LoginResponse:
      type: object
      properties:
        token:
          type: string
        expires_in:
          type: integer
```

**契约版本管理策略**:

```
api/
├── contracts/
│   ├── auth-service-v1.yaml      # 稳定版本
│   ├── auth-service-v2.yaml      # 新版本（向后兼容）
│   ├── gpu-service-v1.yaml
│   └── workflow-service-v1.yaml
└── versions/
    ├── CHANGELOG.md               # API变更日志
    └── COMPATIBILITY.md           # 兼容性矩阵
```

### 3. 服务间通信模式

**原则**: 服务间通过事件和消息解耦，避免直接调用

```
┌─────────────┐         ┌─────────────┐
│  Service A  │         │  Service B  │
│             │         │             │
│  ┌───────┐  │         │  ┌───────┐  │
│  │业务逻辑│  │         │  │业务逻辑│  │
│  └───┬───┘  │         │  └───▲───┘  │
│      │      │         │      │      │
│  ┌───▼────┐ │         │  ┌───┴────┐ │
│  │发布事件│ │         │  │订阅事件│ │
│  └───┬────┘ │         │  └───▲────┘ │
└──────┼──────┘         └──────┼──────┘
       │                       │
       └───────┐       ┌───────┘
               ▼       ▼
         ┌─────────────────┐
         │  Message Queue  │
         │  (NATS/Kafka)   │
         └─────────────────┘
```

**示例 - 异步事件通信**:

```go
// Service A: 发布事件
type JobCreatedEvent struct {
    JobID     string    `json:"job_id"`
    UserID    string    `json:"user_id"`
    GPUCount  int       `json:"gpu_count"`
    CreatedAt time.Time `json:"created_at"`
}

func (s *JobService) CreateJob(ctx context.Context, req *CreateJobRequest) error {
    // 创建作业
    job := s.createJob(req)
    
    // 发布事件（异步，不阻塞）
    event := JobCreatedEvent{
        JobID:     job.ID,
        UserID:    req.UserID,
        GPUCount:  req.GPUCount,
        CreatedAt: time.Now(),
    }
    
    s.eventPublisher.Publish("jobs.created", event)
    
    return nil
}

// Service B: 订阅事件
func (s *BillingService) Start() {
    s.eventSubscriber.Subscribe("jobs.created", s.handleJobCreated)
}

func (s *BillingService) handleJobCreated(event JobCreatedEvent) {
    // 创建账单记录
    s.createBillingRecord(event.JobID, event.UserID, event.GPUCount)
}
```

### 4. 配置管理策略

**统一配置中心 + 本地降级**:

```yaml
# configs/service-discovery.yaml
discovery:
  # 服务发现模式: static | consul | hybrid
  mode: hybrid
  
  # 静态配置（始终可用）
  static:
    auth-service:
      address: "localhost:8081"
      protocol: "http"
      version: "v1"
      
    gpu-resource-service:
      address: "localhost:8082"
      protocol: "http"
      version: "v1"
      
    workflow-service:
      address: "localhost:8080"
      protocol: "http"
      version: "v1"
  
  # Consul动态发现（可选）
  consul:
    enabled: false  # 默认关闭，避免强依赖
    address: "localhost:8500"
    datacenter: "dc1"
    
    # 降级策略
    fallback:
      strategy: "static"  # Consul失败时使用static
      timeout: "5s"       # 超时时间
      retries: 3          # 重试次数
```

**配置加载优先级**:

```
1. 环境变量（最高优先级）
   ↓
2. Consul KV Store（动态配置）
   ↓
3. 本地配置文件（config.yaml）
   ↓
4. 默认值（代码中的默认配置）
```

### 5. 服务独立性检查清单

```yaml
服务独立性检查:
  
  1. 部署独立性:
     - [ ] 服务可以独立编译
     - [ ] 服务可以独立部署
     - [ ] 服务可以独立升级（不影响其他服务）
     - [ ] 服务可以独立回滚
  
  2. 数据独立性:
     - [ ] 服务有独立的数据库Schema
     - [ ] 服务不直接访问其他服务的数据库
     - [ ] 跨服务数据访问通过API或事件
  
  3. API独立性:
     - [ ] API有明确的版本号（/v1, /v2）
     - [ ] 新版本向后兼容（至少保持2个版本）
     - [ ] API变更有明确的废弃公告期
     - [ ] API契约有文档和测试
  
  4. 配置独立性:
     - [ ] 服务配置存储在独立文件
     - [ ] 服务可以使用环境变量覆盖配置
     - [ ] 服务不依赖其他服务的配置
  
  5. 运行时独立性:
     - [ ] 服务可以单独启动（不依赖其他服务）
     - [ ] 服务有健康检查端点
     - [ ] 服务有优雅关闭机制
     - [ ] 服务依赖项可降级（如Consul不可用时降级）
```

---

## 实施方案

### Phase 1: API 网关和版本控制（优先级：高）

**目标**: 统一入口，API版本隔离

**步骤**:

1. **创建API网关服务**
```go
// cmd/api-gateway/main.go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/liqcui/cogninexus/pkg/gateway"
    "github.com/liqcui/cogninexus/pkg/registry"
)

func main() {
    // 加载路由配置
    routes, _ := gateway.LoadRoutes("configs/gateway-routes.yaml")
    
    // 初始化服务发现（支持静态和Consul）
    discoveryClient := registry.NewHybridRegistry(registry.HybridConfig{
        Mode:     registry.ModeHybrid,
        YAMLPath: "configs/service-discovery.yaml",
    })
    
    // 创建网关
    gw := gateway.New(gateway.Config{
        Routes:    routes,
        Discovery: discoveryClient,
    })
    
    // 启动网关
    router := gin.New()
    router.Any("/*path", gw.ProxyHandler())
    router.Run(":8000")
}
```

2. **路由配置**
```yaml
# configs/gateway-routes.yaml
routes:
  - path: /api/v1/auth/*
    service: auth-service
    timeout: 10s
    retry: 3
    circuitBreaker:
      enabled: true
      threshold: 5
      timeout: 30s
```

### Phase 2: 服务接口契约（优先级：高）

**目标**: 明确API契约，防止破坏性变更

1. **为每个服务创建OpenAPI规范**
```bash
# 生成API文档
swag init -g cmd/auth-service/main.go -o api/docs/auth-service

# 验证契约兼容性
./scripts/validate-api-contracts.sh
```

2. **API版本管理策略**
```go
// internal/auth/handler.go

// V1 API (稳定)
func (h *Handler) RegisterV1(group *gin.RouterGroup) {
    v1 := group.Group("/v1/auth")
    v1.POST("/login", h.LoginV1)
    v1.POST("/register", h.RegisterV1)
}

// V2 API (新功能，向后兼容V1)
func (h *Handler) RegisterV2(group *gin.RouterGroup) {
    v2 := group.Group("/v2/auth")
    v2.POST("/login", h.LoginV2)        // 支持OAuth
    v2.POST("/register", h.RegisterV2)  // 支持多因素认证
    v2.POST("/mfa/verify", h.VerifyMFA) // 新增功能
}
```

### Phase 3: 事件驱动架构（优先级：中）

**目标**: 服务间异步解耦

1. **事件发布订阅**
```go
// pkg/events/publisher.go
type EventPublisher interface {
    Publish(topic string, event interface{}) error
}

// pkg/events/subscriber.go
type EventSubscriber interface {
    Subscribe(topic string, handler EventHandler) error
}

// 使用示例
publisher.Publish("jobs.created", JobCreatedEvent{...})
subscriber.Subscribe("jobs.created", handleJobCreated)
```

### Phase 4: 配置中心（优先级：低）

**目标**: 统一配置管理，动态更新

1. **使用Consul KV或Kubernetes ConfigMap**
2. **配置热更新**
3. **配置版本管理**

---

## 迁移路径

### 当前架构 → 解耦架构

```
阶段1（立即实施）:
  ✅ 添加API版本号（/v1前缀）
  ✅ 创建服务发现配置文件
  ✅ 实现静态+Consul混合模式
  
阶段2（本周内）:
  ⏳ 实现API网关（基础版）
  ⏳ 为每个服务创建OpenAPI契约
  ⏳ 添加契约验证测试
  
阶段3（2周内）:
  ⏳ 实现事件发布订阅
  ⏳ 关键服务间改用事件通信
  ⏳ 添加断路器和降级机制
  
阶段4（1个月内）:
  ⏳ 完整API网关（监控、限流、鉴权）
  ⏳ 配置中心集成
  ⏳ 服务网格（Consul Connect）
```

---

## 配置示例

### 1. 服务发现配置（新增）

```yaml
# configs/service-discovery.yaml
version: "1.0"

# 服务发现配置
discovery:
  mode: hybrid  # static | consul | hybrid
  
  # 静态服务配置（始终生效）
  services:
    auth-service:
      endpoints:
        - "http://localhost:8081"
      version: "v1"
      healthCheck: "/health"
      
    gpu-resource-service:
      endpoints:
        - "http://localhost:8082"
      version: "v1"
      healthCheck: "/health"
      
    workflow-service:
      endpoints:
        - "http://localhost:8080"
      version: "v1"
      healthCheck: "/health"
  
  # Consul配置（可选）
  consul:
    enabled: false
    address: "localhost:8500"
    fallback: static  # Consul失败时使用static
```

### 2. API网关配置（新增）

```yaml
# configs/gateway.yaml
gateway:
  host: "0.0.0.0"
  port: 8000
  
  # 路由规则
  routes:
    - name: auth-routes
      path: /api/v1/auth/*
      service: auth-service
      methods: [GET, POST, PUT, DELETE]
      timeout: 10s
      
    - name: gpu-routes
      path: /api/v1/gpu/*
      service: gpu-resource-service
      methods: [GET, POST, PUT, DELETE]
      timeout: 15s
      
  # 中间件
  middleware:
    - cors
    - ratelimit
    - logger
    - recovery
```

---

## 最佳实践

### 1. 服务设计原则

```
✅ DO:
  - 每个服务有独立的数据库
  - 使用API版本号（/v1, /v2）
  - 通过事件进行服务间通信
  - 实现健康检查和优雅关闭
  - 配置支持环境变量覆盖
  - Consul不可用时自动降级

❌ DON'T:
  - 服务间直接访问数据库
  - 硬编码其他服务的地址
  - 没有版本号的API
  - 服务间同步阻塞调用
  - 强依赖Consul（必须可降级）
```

### 2. API设计原则

```
版本策略:
  - 使用URL路径版本: /api/v1/resource
  - 保持至少2个版本同时存在
  - 废弃API提前3个月公告
  - 使用语义化版本号
  
兼容性:
  - 新增字段不破坏兼容性
  - 字段废弃而不是删除
  - 使用可选参数
  - 默认值向后兼容
```

### 3. 配置优先级

```
1. 环境变量       （最高优先级，覆盖所有）
   例: CONSUL_ENABLED=true
   
2. 命令行参数     （开发调试）
   例: --consul-addr=localhost:8500
   
3. 配置文件       （标准配置）
   例: configs/config.yaml
   
4. 默认值         （代码中定义）
   例: const DefaultPort = 8080
```

---

## 总结

### 关键改进

1. **API网关层** - 统一入口，服务解耦
2. **版本管理** - 明确API契约，防止破坏性变更
3. **混合模式** - 静态配置 + Consul，平滑降级
4. **事件驱动** - 异步通信，减少服务间依赖
5. **配置分层** - 清晰的配置优先级和降级策略

### 复杂度管理

| 方面 | 静态模式 | 混合模式 | 优势 |
|------|---------|---------|------|
| **配置** | 简单 | 中等 | 灵活性高，可平滑迁移 |
| **部署** | 简单 | 中等 | 支持动态扩展 |
| **运维** | 简单 | 中等 | 故障自动发现 |
| **开发** | 简单 | 简单 | 对开发者透明 |

**建议**: 
- 开发环境: 使用静态模式（简单）
- 生产环境: 使用混合模式（可靠+灵活）

---

**创建时间**: 2026-05-05  
**状态**: 设计方案  
**下一步**: 实施Phase 1（API网关和版本控制）

# CogniNexus API网关架构

**版本**: 2.0.0
**日期**: 2026-05-07
**状态**: ✅ 生产就绪

---

## 目录

1. [架构概览](#1-架构概览)
2. [核心组件](#2-核心组件)
3. [路由配置](#3-路由配置)
4. [服务发现](#4-服务发现)
5. [认证授权](#5-认证授权)
6. [负载均衡](#6-负载均衡)
7. [前端集成](#7-前端集成)
8. [部署架构](#8-部署架构)
9. [监控告警](#9-监控告警)
10. [最佳实践](#10-最佳实践)

---

## 1. 架构概览

### 1.1 设计原则

CogniNexus采用**统一API网关模式**，所有前端请求通过单一入口进入后端微服务集群。

```
┌──────────────────────────────────────────────────────────────┐
│                     前端应用层                                │
│  ┌────────────┐  ┌────────────┐  ┌────────────┐              │
│  │ Web UI     │  │ Mobile App │  │ CLI Tool   │              │
│  │ (Next.js)  │  │            │  │            │              │
│  └──────┬─────┘  └──────┬─────┘  └──────┬─────┘              │
│         │                │                │                    │
│         └────────────────┼────────────────┘                    │
└──────────────────────────┼──────────────────────────────────────┘
                           │
                  All requests to
                  http://api.cogninexus.com
                           │
┌──────────────────────────▼──────────────────────────────────────┐
│                    API Gateway (Port 8000)                      │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │  • 路由匹配与转发                                         │  │
│  │  • 请求验证与限流                                         │  │
│  │  • 服务发现与负载均衡                                     │  │
│  │  • 统一认证授权                                           │  │
│  │  • 跨域处理 (CORS)                                        │  │
│  │  • 请求日志与追踪                                         │  │
│  └──────────────────────────────────────────────────────────┘  │
└──────────────────┬──────────────────────────────────────────────┘
                   │
    ┌──────────────┼──────────────┬──────────────┬──────────┐
    │              │              │              │          │
┌───▼───┐      ┌───▼───┐      ┌───▼───┐      ┌───▼───┐  ┌───▼───┐
│Platform│      │Workflow│     │  GPU  │      │Billing│  │Monitor│
│Service │      │Service │     │Service│      │Service│  │Service│
│ :8081  │      │ :8080  │     │ :8082 │      │ :8085 │  │ :8086 │
└────────┘      └────────┘     └───────┘      └───────┘  └───────┘
```

### 1.2 核心优势

| 优势 | 说明 | 实现方式 |
|------|------|----------|
| **统一入口** | 前端只需配置一个API地址 | NEXT_PUBLIC_API_URL=http://localhost:8000 |
| **服务解耦** | 后端服务变更对前端透明 | 路由配置与前端代码分离 |
| **集中认证** | 统一的JWT验证逻辑 | Gateway中间件 |
| **灵活路由** | 基于配置的动态路由 | YAML配置文件 |
| **可观测性** | 统一的日志和追踪 | 请求ID全链路传递 |
| **流量控制** | 限流、熔断、降级 | Middleware实现 |

---

## 2. 核心组件

### 2.1 文件结构

```
cmd/api-gateway/
├── main.go                    # 网关服务入口
└── config.yaml                # 服务配置

pkg/gateway/
├── gateway.go                 # 核心网关逻辑
├── routes.go                  # 路由管理器
├── middleware.go              # 中间件链
├── service_discovery.go       # 服务发现
└── load_balancer.go           # 负载均衡器

configs/
└── gateway-routes.yaml        # 路由配置文件
```

### 2.2 核心接口

#### Gateway接口

```go
// pkg/gateway/gateway.go
type Gateway interface {
    // 启动网关
    Start() error

    // 停止网关
    Stop() error

    // 注册路由
    RegisterRoute(route *Route) error

    // 刷新路由配置
    ReloadRoutes() error
}

type Route struct {
    Path        string            // 路径模式 (e.g., /api/v1/workflows/*)
    Method      string            // HTTP方法 (GET, POST, *, etc.)
    Service     string            // 目标服务名称
    Target      string            // 目标地址 (URL or service name)
    Timeout     time.Duration     // 超时时间
    Retry       int              // 重试次数
    Middleware  []MiddlewareFunc // 中间件链
}
```

#### 服务发现接口

```go
// pkg/gateway/service_discovery.go
type ServiceDiscovery interface {
    // 发现服务实例
    Discover(serviceName string) ([]*ServiceInstance, error)

    // 注册服务
    Register(instance *ServiceInstance) error

    // 注销服务
    Deregister(instanceID string) error

    // 健康检查
    HealthCheck(instanceID string) (bool, error)
}

type ServiceInstance struct {
    ID       string   // 实例ID
    Name     string   // 服务名称
    Address  string   // 服务地址
    Port     int      // 服务端口
    Metadata map[string]string // 元数据
    Status   string   // 状态 (healthy, unhealthy)
}
```

### 2.3 中间件链

```go
// pkg/gateway/middleware.go
type MiddlewareFunc func(http.Handler) http.Handler

var DefaultMiddlewareChain = []MiddlewareFunc{
    LoggingMiddleware,      // 1. 请求日志
    CORSMiddleware,         // 2. 跨域处理
    AuthMiddleware,         // 3. 认证验证
    RateLimitMiddleware,    // 4. 限流
    TracingMiddleware,      // 5. 链路追踪
    MetricsMiddleware,      // 6. 指标收集
}

// 执行顺序：
// Request → Logging → CORS → Auth → RateLimit → Tracing → Metrics → Handler
```

---

## 3. 路由配置

### 3.1 配置文件格式

**configs/gateway-routes.yaml**:

```yaml
# API网关路由配置
version: "2.0"
gateway:
  port: 8000
  host: "0.0.0.0"
  read_timeout: 30s
  write_timeout: 30s
  max_header_bytes: 1048576  # 1MB

# 全局中间件配置
middleware:
  cors:
    enabled: true
    allowed_origins:
      - "http://localhost:3000"
      - "https://app.cogninexus.com"
    allowed_methods: ["GET", "POST", "PUT", "DELETE", "OPTIONS"]
    allowed_headers: ["Authorization", "Content-Type", "X-Request-ID"]

  rate_limit:
    enabled: true
    requests_per_second: 100
    burst: 200

  auth:
    enabled: true
    jwt_secret: "${JWT_SECRET}"
    public_paths:
      - "/api/v1/auth/login"
      - "/api/v1/auth/register"
      - "/health"

# 服务发现配置
service_discovery:
  type: "consul"  # consul, static, kubernetes
  consul:
    address: "localhost:8500"
    datacenter: "dc1"

  # 静态配置（开发环境回退）
  static:
    platform-service: "http://localhost:8081"
    workflow-service: "http://localhost:8080"
    gpu-service: "http://localhost:8082"
    billing-service: "http://localhost:8085"
    monitor-service: "http://localhost:8086"

# 路由规则
routes:
  # Platform服务（认证、租户、设置）
  - path: "/api/v1/auth/*"
    service: platform-service
    timeout: 10s
    retry: 3
    load_balancing: round_robin

  - path: "/api/v1/tenants/*"
    service: platform-service
    timeout: 10s
    middleware:
      - auth
      - rbac

  # 工作流服务
  - path: "/api/v1/workflows/*"
    service: workflow-service
    timeout: 30s
    retry: 1
    circuit_breaker:
      enabled: true
      threshold: 10
      timeout: 60s

  # GPU资源服务
  - path: "/api/v1/gpus/*"
    service: gpu-service
    timeout: 15s

  # 计费服务
  - path: "/api/v1/billing/*"
    service: billing-service
    timeout: 20s

  # 监控服务
  - path: "/api/v1/monitor/*"
    service: monitor-service
    timeout: 10s

  # Dashboard API（整合端点）
  - path: "/api/v1/monitoring/*"
    service: monitor-service  # 注意：应统一为monitor
    timeout: 10s

  - path: "/api/v1/ai-insights/*"
    service: monitor-service
    timeout: 15s

  - path: "/api/v1/reports/*"
    service: workflow-service  # 或独立reports-service
    timeout: 30s

  - path: "/api/v1/ai-assistant/*"
    service: platform-service  # 或ai-service
    timeout: 20s

  # 健康检查
  - path: "/health"
    service: "static"
    target: "http://localhost:8000/health"
    auth_required: false
```

### 3.2 路由匹配规则

#### 路径匹配优先级

```
1. 精确匹配    /api/v1/workflows/123
2. 前缀匹配    /api/v1/workflows/*
3. 正则匹配    /api/v1/users/:id/profile
4. 默认路由    /*
```

#### 通配符支持

```yaml
# 单段通配符
/api/v1/workflows/*         # 匹配 /api/v1/workflows/abc
                            # 不匹配 /api/v1/workflows/abc/def

# 多段通配符
/api/v1/workflows/**        # 匹配所有子路径

# 命名参数
/api/v1/users/:userId       # 提取userId参数
```

### 3.3 动态路由更新

```go
// 热加载路由配置（无需重启）
POST /admin/gateway/reload
Authorization: Bearer <admin-token>

// 响应
{
  "message": "routes reloaded successfully",
  "routes_count": 25,
  "timestamp": "2026-05-07T10:30:00Z"
}
```

---

## 4. 服务发现

### 4.1 Consul集成

#### 服务注册

```go
// 每个服务启动时自动注册
func registerService() error {
    client, _ := consul.NewClient(&consul.Config{
        Address: "localhost:8500",
    })

    registration := &consul.AgentServiceRegistration{
        ID:      "workflow-service-1",
        Name:    "workflow-service",
        Port:    8080,
        Address: "10.0.1.5",
        Check: &consul.AgentServiceCheck{
            HTTP:     "http://10.0.1.5:8080/health",
            Interval: "10s",
            Timeout:  "5s",
        },
    }

    return client.Agent().ServiceRegister(registration)
}
```

#### 服务发现

```go
// Gateway从Consul查询可用实例
func (g *Gateway) discoverService(name string) ([]*ServiceInstance, error) {
    services, _, err := g.consul.Health().Service(name, "", true, nil)
    if err != nil {
        return nil, err
    }

    instances := make([]*ServiceInstance, 0)
    for _, service := range services {
        instances = append(instances, &ServiceInstance{
            ID:      service.Service.ID,
            Address: service.Service.Address,
            Port:    service.Service.Port,
            Status:  "healthy",
        })
    }
    return instances, nil
}
```

### 4.2 静态配置回退

```go
// 当Consul不可用时，使用静态配置
func (g *Gateway) getServiceAddress(name string) (string, error) {
    // 尝试Consul发现
    instances, err := g.discoverService(name)
    if err == nil && len(instances) > 0 {
        return g.loadBalancer.Select(instances), nil
    }

    // 回退到静态配置
    if addr, ok := g.staticConfig[name]; ok {
        return addr, nil
    }

    return "", fmt.Errorf("service not found: %s", name)
}
```

---

## 5. 认证授权

### 5.1 JWT认证流程

```
┌─────────┐                  ┌─────────┐                ┌─────────┐
│ Client  │                  │ Gateway │                │Platform │
└────┬────┘                  └────┬────┘                └────┬────┘
     │                            │                          │
     │  POST /auth/login          │                          │
     ├───────────────────────────>│                          │
     │                            │  Proxy to Platform       │
     │                            ├─────────────────────────>│
     │                            │                          │
     │                            │  {access_token, refresh} │
     │                            │<─────────────────────────┤
     │  Set-Cookie: jwt=...       │                          │
     │<───────────────────────────┤                          │
     │                            │                          │
     │  GET /workflows (+ jwt)    │                          │
     ├───────────────────────────>│                          │
     │                            │                          │
     │                  ┌─────────┴─────────┐                │
     │                  │ Verify JWT        │                │
     │                  │ Extract UserID    │                │
     │                  │ Check Permissions │                │
     │                  └─────────┬─────────┘                │
     │                            │                          │
     │                            │  Proxy (+ X-User-ID)     │
     │                            ├────────────────────────> │
     │                            │                          │
```

### 5.2 认证中间件实现

```go
// pkg/gateway/middleware.go
func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 跳过公开路径
        if isPublicPath(r.URL.Path) {
            next.ServeHTTP(w, r)
            return
        }

        // 提取JWT Token
        tokenString := extractToken(r)
        if tokenString == "" {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }

        // 验证JWT
        claims, err := jwtManager.Verify(tokenString)
        if err != nil {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        // 注入用户信息到请求头（供后端服务使用）
        r.Header.Set("X-User-ID", claims.UserID)
        r.Header.Set("X-Tenant-ID", claims.TenantID)
        r.Header.Set("X-User-Role", claims.Role)

        next.ServeHTTP(w, r)
    })
}
```

### 5.3 权限检查

```go
// RBAC权限验证
func RBACMiddleware(requiredPermission string) MiddlewareFunc {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            userRole := r.Header.Get("X-User-Role")

            if !hasPermission(userRole, requiredPermission) {
                http.Error(w, "Forbidden", http.StatusForbidden)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
```

---

## 6. 负载均衡

### 6.1 支持的算法

| 算法 | 说明 | 使用场景 |
|------|------|----------|
| Round Robin | 轮询 | 默认，适用于服务能力均等 |
| Least Connections | 最少连接 | 适用于长连接场景 |
| Random | 随机 | 简单场景 |
| Weighted Round Robin | 加权轮询 | 服务能力不均 |
| IP Hash | IP哈希 | 需要会话保持 |

### 6.2 实现示例

```go
// pkg/gateway/load_balancer.go
type LoadBalancer interface {
    Select(instances []*ServiceInstance) *ServiceInstance
}

// 轮询实现
type RoundRobinLB struct {
    current atomic.Uint64
}

func (lb *RoundRobinLB) Select(instances []*ServiceInstance) *ServiceInstance {
    if len(instances) == 0 {
        return nil
    }

    idx := lb.current.Add(1) % uint64(len(instances))
    return instances[idx]
}

// 加权轮询
type WeightedRoundRobinLB struct {
    weights map[string]int
    current atomic.Uint64
}

func (lb *WeightedRoundRobinLB) Select(instances []*ServiceInstance) *ServiceInstance {
    // 实现加权选择逻辑
    // ...
}
```

---

## 7. 前端集成

### 7.1 环境配置

```bash
# .env.local (开发环境)
NEXT_PUBLIC_API_URL=http://localhost:8000

# .env.production (生产环境)
NEXT_PUBLIC_API_URL=https://api.cogninexus.com
```

### 7.2 API客户端

```typescript
// web/src/services/api.ts
import axios, { AxiosInstance } from 'axios';

const apiClient: AxiosInstance = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8000',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// 请求拦截器：添加JWT
apiClient.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// 响应拦截器：自动刷新Token
apiClient.interceptors.response.use(
  (response) => response,
  async (error) => {
    if (error.response?.status === 401) {
      // Token过期，尝试刷新
      const refreshed = await refreshToken();
      if (refreshed) {
        return apiClient.request(error.config);
      }
      // 刷新失败，跳转登录
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export default apiClient;
```

### 7.3 服务层封装

```typescript
// web/src/services/workflowService.ts
import apiClient from './api';

export const workflowService = {
  // 获取工作流列表
  async listWorkflows(params?: ListWorkflowsParams) {
    const response = await apiClient.get('/api/v1/workflows', { params });
    return response.data;
  },

  // 创建工作流
  async createWorkflow(workflow: CreateWorkflowRequest) {
    const response = await apiClient.post('/api/v1/workflows', workflow);
    return response.data;
  },

  // 执行工作流
  async executeWorkflow(id: string, params: ExecuteParams) {
    const response = await apiClient.post(`/api/v1/workflows/${id}/execute`, params);
    return response.data;
  },
};
```

### 7.4 React Hooks集成

```typescript
// web/src/hooks/useWorkflows.ts
import { useQuery, useMutation } from '@tanstack/react-query';
import { workflowService } from '@/services/workflowService';

export function useWorkflows() {
  return useQuery({
    queryKey: ['workflows'],
    queryFn: () => workflowService.listWorkflows(),
    staleTime: 5 * 60 * 1000, // 5分钟缓存
  });
}

export function useCreateWorkflow() {
  return useMutation({
    mutationFn: workflowService.createWorkflow,
    onSuccess: () => {
      // 刷新工作流列表
      queryClient.invalidateQueries({ queryKey: ['workflows'] });
    },
  });
}
```

---

## 8. 部署架构

### 8.1 Kubernetes部署

```yaml
# k8s/api-gateway-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gateway
  namespace: cogninexus
spec:
  replicas: 3
  selector:
    matchLabels:
      app: api-gateway
  template:
    metadata:
      labels:
        app: api-gateway
    spec:
      containers:
      - name: gateway
        image: cogninexus/api-gateway:v2.0.0
        ports:
        - containerPort: 8000
        env:
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: jwt-secret
              key: secret
        - name: CONSUL_ADDRESS
          value: "consul.consul.svc.cluster.local:8500"
        resources:
          requests:
            memory: "256Mi"
            cpu: "200m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8000
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8000
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: api-gateway
  namespace: cogninexus
spec:
  type: LoadBalancer
  ports:
  - port: 80
    targetPort: 8000
  selector:
    app: api-gateway
```

### 8.2 高可用架构

```
                    ┌────────────────┐
                    │  Cloud LB      │
                    │ (ALB/NLB)      │
                    └────────┬───────┘
                             │
              ┌──────────────┼──────────────┐
              │              │              │
         ┌────▼────┐    ┌────▼────┐    ┌────▼────┐
         │Gateway-1│    │Gateway-2│    │Gateway-3│
         │ Pod     │    │ Pod     │    │ Pod     │
         └────┬────┘    └────┬────┘    └────┬────┘
              │              │              │
              └──────────────┼──────────────┘
                             │
                    ┌────────▼───────┐
                    │  Service Mesh  │
                    │   (Consul)     │
                    └────────┬───────┘
                             │
              ┌──────────────┼──────────────┬─────────┐
              │              │              │         │
         ┌────▼────┐    ┌────▼────┐    ┌────▼────┐ ┌─▼──┐
         │Platform │    │Workflow │    │  GPU    │ │... │
         │Service  │    │Service  │    │Service  │ └────┘
         └─────────┘    └─────────┘    └─────────┘
```

---

## 9. 监控告警

### 9.1 关键指标

```go
// 指标收集
var (
    gatewayRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "gateway_requests_total",
            Help: "Total number of requests",
        },
        []string{"service", "method", "status"},
    )

    gatewayRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "gateway_request_duration_seconds",
            Help: "Request duration in seconds",
            Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
        },
        []string{"service", "method"},
    )

    gatewayActiveConnections = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "gateway_active_connections",
            Help: "Number of active connections",
        },
    )
)
```

### 9.2 Grafana Dashboard

```json
{
  "dashboard": {
    "title": "API Gateway Metrics",
    "panels": [
      {
        "title": "Request Rate",
        "targets": [
          {
            "expr": "rate(gateway_requests_total[5m])",
            "legendFormat": "{{service}} - {{method}}"
          }
        ]
      },
      {
        "title": "P95 Latency",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, rate(gateway_request_duration_seconds_bucket[5m]))",
            "legendFormat": "{{service}}"
          }
        ]
      },
      {
        "title": "Error Rate",
        "targets": [
          {
            "expr": "rate(gateway_requests_total{status=~\"5..\"}[5m])",
            "legendFormat": "{{service}}"
          }
        ]
      }
    ]
  }
}
```

---

## 10. 最佳实践

### 10.1 路由设计原则

1. **RESTful风格**: 使用标准HTTP方法和资源路径
2. **版本控制**: 在路径中包含版本号 `/api/v1/`
3. **统一前缀**: 所有API使用相同前缀 `/api/`
4. **避免深层嵌套**: 路径层级不超过3层

### 10.2 超时配置建议

| 操作类型 | 推荐超时 | 说明 |
|---------|---------|------|
| 查询操作 (GET) | 10s | 快速查询 |
| 创建操作 (POST) | 15s | 需要写入 |
| 更新操作 (PUT) | 15s | 需要写入 |
| 删除操作 (DELETE) | 10s | 通常较快 |
| 长时间任务 | 30s+ | 异步处理 |

### 10.3 错误处理

```go
// 统一错误响应格式
type ErrorResponse struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details interface{} `json:"details,omitempty"`
    TraceID string `json:"trace_id"`
}

// 示例
{
  "code": "WORKFLOW_NOT_FOUND",
  "message": "Workflow with ID 'abc123' not found",
  "trace_id": "trace-xyz789"
}
```

### 10.4 安全建议

1. **HTTPS强制**: 生产环境必须使用HTTPS
2. **速率限制**: 防止API滥用
3. **输入验证**: Gateway层进行基础验证
4. **日志脱敏**: 不记录敏感信息（密码、Token）
5. **CORS限制**: 仅允许可信域名

---

## 附录A：端口分配表

| 服务 | 端口 | 说明 |
|------|------|------|
| api-gateway | 8000 | API网关 |
| workflow-service | 8080 | 工作流服务 |
| platform-service | 8081 | 平台服务 |
| gpu-service | 8082 | GPU资源服务 |
| dashboard-service | 8083 | 仪表盘服务 |
| job-manager-service | 8084 | 作业管理服务 |
| billing-service | 8085 | 计费服务 |
| monitor-service | 8086 | 监控服务 |
| scheduler-service | 8087 | 调度服务 |
| ~~tenant-service~~ | ~~8088~~ | ⚠️ 已整合到platform |
| ~~settings-service~~ | ~~8089~~ | ⚠️ 已整合到platform |

## 附录B：故障排查清单

```bash
# 1. 检查Gateway状态
curl http://localhost:8000/health

# 2. 检查路由配置
curl http://localhost:8000/admin/routes

# 3. 检查Consul连接
curl http://localhost:8500/v1/agent/services

# 4. 查看Gateway日志
kubectl logs -f deployment/api-gateway -n cogninexus

# 5. 测试特定路由
curl -v http://localhost:8000/api/v1/workflows

# 6. 查看Prometheus指标
curl http://localhost:8000/metrics
```

---

**文档维护**: CogniNexus架构团队
**最后更新**: 2026-05-07
**下次审查**: 季度审查

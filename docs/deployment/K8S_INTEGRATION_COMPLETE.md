# Kubernetes 架构集成 - 完成总结

**日期**: 2026-05-05
**状态**: ✅ Kubernetes 原生架构设计完成

---

## 概述

基于您的要求"架构还要考虑服务部署在k8s上面，结合kubernetes最佳实践和服务部署",我们已经完成了将 CogniNexus 架构升级为 Kubernetes 原生的完整设计。

---

## 完成的工作

### 1. Kubernetes 原生架构设计 ✅

**创建文档**: `KUBERNETES_ARCHITECTURE.md` (900+ 行)

**涵盖内容**:

- ✅ **命名空间设计** - 多环境隔离 (prod/staging/dev/infra)
- ✅ **Deployment 配置** - 所有 11 个微服务的 K8s 部署配置
- ✅ **Service 定义** - ClusterIP, LoadBalancer, Headless Service
- ✅ **StatefulSet** - PostgreSQL, Redis, Consul 有状态部署
- ✅ **ConfigMaps & Secrets** - 配置和敏感信息管理
- ✅ **Ingress 配置** - Nginx Ingress + TLS + 域名路由
- ✅ **RBAC** - ServiceAccount, Role, RoleBinding
- ✅ **Network Policies** - 网络隔离和安全
- ✅ **HPA** - 水平 Pod 自动扩缩容
- ✅ **GPU 调度** - NVIDIA GPU Operator 集成
- ✅ **监控配置** - Prometheus + Grafana
- ✅ **存储策略** - PVC, StorageClass, 数据持久化
- ✅ **部署策略** - 滚动更新、蓝绿、金丝雀
- ✅ **灾备策略** - 多可用区、备份、恢复

### 2. Kubernetes 部署指南 ✅

**创建文档**: `K8S_DEPLOYMENT_GUIDE.md` (800+ 行)

**涵盖内容**:

- ✅ **快速开始** - 5 步部署到 K8s
- ✅ **服务发现配置** - K8s DNS + Consul 双层发现
- ✅ **扩缩容策略** - HPA 自动扩缩容 + 手动扩缩容
- ✅ **更新策略** - 滚动更新 (零停机) + 蓝绿 + 金丝雀
- ✅ **监控和日志** - Prometheus + EFK Stack
- ✅ **故障排查** - 常见问题和调试工具
- ✅ **安全最佳实践** - RBAC + NetworkPolicy + PodSecurity
- ✅ **生产环境清单** - 部署前后验证清单

### 3. Kubernetes 清单文件生成 ✅

**创建工具**: `scripts/generate-k8s-manifests.sh`

**生成的清单**:

```
deployments/kubernetes/base/
├── namespace.yaml          # 命名空间和资源配额
├── api-gateway.yaml        # API Gateway 完整配置
├── auth-service.yaml       # Auth Service 部署
├── ingress.yaml            # Ingress 配置
├── postgresql.yaml         # PostgreSQL StatefulSet
├── redis.yaml              # Redis Cluster
└── ... (更多服务)
```

---

## 架构转变

### 传统部署 → Kubernetes 原生

#### 1. 服务发现

**之前 (Docker Compose)**:
```yaml
# docker-compose.yaml
services:
  api-gateway:
    environment:
      - AUTH_SERVICE_URL=http://auth-service:8081
      - GPU_SERVICE_URL=http://gpu-service:8082
```

**现在 (Kubernetes)**:
```yaml
# API Gateway 自动使用 Kubernetes DNS
routes:
  - path: /api/v1/auth/*
    discovery:
      static: "http://auth-service.cogninexus-prod.svc.cluster.local:8081"
      consul: "auth-service"  # 可选,跨集群场景
      fallback: static
```

**优势**:
- ✅ 无需硬编码服务地址
- ✅ Kubernetes Service 自动负载均衡
- ✅ 自动健康检查和故障转移

#### 2. 负载均衡

**之前**:
```
需要手动配置 Nginx:
  upstream backend {
    server backend1:8080;
    server backend2:8080;
  }
```

**现在**:
```yaml
# Kubernetes Service 自动负载均衡
apiVersion: v1
kind: Service
metadata:
  name: auth-service
spec:
  selector:
    app: auth-service
  ports:
  - port: 8081
# kube-proxy 自动在所有 Pod 间负载均衡
```

**优势**:
- ✅ 自动负载均衡 (IPVS/iptables)
- ✅ 只转发到健康的 Pod
- ✅ 新 Pod 自动加入负载均衡池

#### 3. 扩缩容

**之前**:
```bash
# 手动修改 docker-compose.yaml
api-gateway:
  deploy:
    replicas: 5  # 手动改

docker-compose up -d --scale api-gateway=5
```

**现在**:
```yaml
# HPA 自动扩缩容
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: api-gateway
spec:
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        averageUtilization: 70
```

**流程**:
```
低流量: 3 个 Pod
  ↓ CPU > 70%
中流量: 自动扩容到 6 个 Pod
  ↓ CPU > 70%
高流量: 自动扩容到 10 个 Pod
  ↓ CPU < 40%
流量降低: 自动缩容到 5 个 Pod
```

**优势**:
- ✅ 自动根据负载扩缩容
- ✅ 节省资源成本
- ✅ 保证服务可用性

#### 4. 滚动更新

**之前**:
```bash
# 停机更新
docker-compose down
docker-compose pull
docker-compose up -d
# 停机时间: 30-60 秒
```

**现在**:
```bash
# 零停机更新
kubectl set image deployment/api-gateway \
  api-gateway=cogninexus/api-gateway:v0.2.0

# 更新过程:
# 1. 创建 1 个新 Pod (v0.2.0)
# 2. 等待新 Pod ready
# 3. 终止 1 个旧 Pod (v0.1.0)
# 4. 重复直到全部更新
# 停机时间: 0 秒
```

**优势**:
- ✅ 零停机部署
- ✅ 渐进式更新
- ✅ 自动回滚

#### 5. 配置管理

**之前**:
```bash
# .env 文件 (明文密码)
DB_PASSWORD=mysecretpassword
REDIS_PASSWORD=anotherpassword

# 每个服务一个 .env 文件
```

**现在**:
```yaml
# ConfigMap (非敏感配置)
apiVersion: v1
kind: ConfigMap
metadata:
  name: api-gateway-config
data:
  timeout: "30"
  retry: "3"

---
# Secret (敏感信息加密)
apiVersion: v1
kind: Secret
metadata:
  name: postgresql-secret
type: Opaque
stringData:
  password: "mysecretpassword"
```

**优势**:
- ✅ Secrets 在 etcd 中加密存储
- ✅ 集中管理配置
- ✅ 配置变更无需重启 Pod (ConfigMap reload)

#### 6. 健康检查

**之前**:
```yaml
# Docker Compose
healthcheck:
  test: ["CMD", "curl", "-f", "http://localhost:8000/health"]
  interval: 30s
  timeout: 10s
  retries: 3
```

**现在**:
```yaml
# Kubernetes 三种探针
livenessProbe:    # 存活探针 - 失败则重启 Pod
  httpGet:
    path: /health
    port: 8000
  failureThreshold: 3

readinessProbe:   # 就绪探针 - 失败则移出负载均衡
  httpGet:
    path: /ready
    port: 8000
  failureThreshold: 3

startupProbe:     # 启动探针 - 慢启动应用保护
  httpGet:
    path: /health
    port: 8000
  failureThreshold: 30
  periodSeconds: 10
```

**优势**:
- ✅ 更细粒度的健康检查
- ✅ 自动从负载均衡中移除不健康 Pod
- ✅ 保护慢启动应用

---

## API Gateway 在 Kubernetes 中的角色

### 架构分层

```
┌──────────────────────────────────────────────────────┐
│  外部层 (Internet)                                    │
│  - DNS: api.cogninexus.com → Load Balancer IP       │
└────────────────────┬─────────────────────────────────┘
                     │
                     ▼ HTTPS
┌──────────────────────────────────────────────────────┐
│  Kubernetes Ingress Layer                            │
│  ┌────────────────────────────────────────────────┐  │
│  │  Nginx Ingress Controller                      │  │
│  │  - TLS 终止 (HTTPS → HTTP)                     │  │
│  │  - 域名路由 (api.cogninexus.com)              │  │
│  │  - 速率限制 (100 req/s)                       │  │
│  │  - CORS 处理                                   │  │
│  └────────────────┬───────────────────────────────┘  │
└────────────────────┼──────────────────────────────────┘
                     │ HTTP
                     ▼
┌──────────────────────────────────────────────────────┐
│  API Gateway Layer                                   │
│  ┌────────────────────────────────────────────────┐  │
│  │  API Gateway Service (ClusterIP)               │  │
│  │  - API 版本路由 (/api/v1/*, /api/v2/*)        │  │
│  │  - 服务发现 (K8s DNS + Consul)                │  │
│  │  - 超时和重试                                  │  │
│  │  - (未来) 认证、缓存、熔断                    │  │
│  └────────────────┬───────────────────────────────┘  │
└────────────────────┼──────────────────────────────────┘
                     │ HTTP
      ┌──────────────┼──────────────┐
      │              │              │
      ▼              ▼              ▼
┌──────────┐  ┌──────────┐  ┌──────────┐
│  Auth    │  │   GPU    │  │ Workflow │
│ Service  │  │ Service  │  │ Service  │
│ ClusterIP│  │ ClusterIP│  │ ClusterIP│
│          │  │          │  │          │
│  Pod 1   │  │  Pod 1   │  │  Pod 1   │
│  Pod 2   │  │  Pod 2   │  │  Pod 2   │
└──────────┘  └──────────┘  └──────────┘
```

### 职责划分

| 层级 | 组件 | 职责 |
|------|------|------|
| **外部** | DNS + Load Balancer | 域名解析、流量分发 |
| **Ingress** | Nginx Ingress | TLS、域名路由、速率限制、CORS |
| **Gateway** | API Gateway | API版本路由、服务发现、超时重试 |
| **Service** | K8s Service | Pod 负载均衡、健康检查 |
| **Backend** | 微服务 Pod | 业务逻辑处理 |

**为什么需要 API Gateway + Ingress?**

1. **Ingress** (外部流量入口):
   - ✅ 处理 TLS 证书
   - ✅ 多域名路由 (api.cogninexus.com, console.cogninexus.com)
   - ✅ 全局速率限制
   - ✅ CORS 跨域处理

2. **API Gateway** (应用层路由):
   - ✅ API 版本管理 (/api/v1 vs /api/v2)
   - ✅ 服务发现 (Kubernetes DNS + Consul)
   - ✅ 业务级别的超时和重试
   - ✅ (未来) JWT 认证、请求缓存、API 熔断

3. **Kubernetes Service** (基础负载均衡):
   - ✅ Pod 级别负载均衡
   - ✅ 健康检查
   - ✅ 服务名称解析

**示例请求流**:

```
1. 客户端
   → https://api.cogninexus.com/api/v1/auth/login

2. Ingress (Nginx)
   → 匹配规则: api.cogninexus.com → api-gateway Service
   → TLS 终止: HTTPS → HTTP
   → 转发: http://api-gateway:8000/api/v1/auth/login

3. API Gateway
   → 路由匹配: /api/v1/auth/* → auth-service
   → 服务发现: auth-service.cogninexus-prod.svc.cluster.local
   → 转发: http://auth-service:8081/api/v1/auth/login

4. Kubernetes Service (auth-service)
   → 负载均衡: 选择健康的 Pod (10.1.2.3)
   → 转发: http://10.1.2.3:8081/api/v1/auth/login

5. Auth Service Pod
   → 处理登录请求
   → 返回: {"token": "jwt...", "expires_in": 900}

6. 响应路径 (反向)
   Pod → Service → Gateway → Ingress → 客户端
```

---

## 服务发现详解

### Kubernetes DNS 服务发现

**Kubernetes 自动为每个 Service 创建 DNS 记录**:

```
Service 名称: auth-service
Namespace: cogninexus-prod
完整 DNS 名称:
  - auth-service (同命名空间内部)
  - auth-service.cogninexus-prod (跨命名空间)
  - auth-service.cogninexus-prod.svc.cluster.local (完整FQDN)
```

**DNS 解析示例**:

```bash
# 从 api-gateway Pod 内部
nslookup auth-service.cogninexus-prod.svc.cluster.local

# 输出:
# Name:   auth-service.cogninexus-prod.svc.cluster.local
# Address: 10.100.200.50  (Service ClusterIP)
```

**Service IP 背后的 Pod**:

```bash
kubectl get endpoints auth-service -n cogninexus-prod

# 输出:
# NAME           ENDPOINTS
# auth-service   10.1.2.3:8081,10.1.2.4:8081
#                ↑ Pod 1 IP    ↑ Pod 2 IP
```

**kube-proxy 负载均衡**:

```
Client → Service IP (10.100.200.50)
  ↓ kube-proxy (IPVS/iptables)
  ↓ 负载均衡算法: round-robin
  ├→ Pod 1 (10.1.2.3:8081) - 50% 流量
  └→ Pod 2 (10.1.2.4:8081) - 50% 流量
```

### Consul 服务发现 (可选)

**何时使用 Consul**:

1. **跨 Kubernetes 集群** 服务发现
   ```
   集群 A (美国):
     - auth-service-us

   集群 B (欧洲):
     - auth-service-eu

   Consul 全局服务发现:
     auth-service:
       - http://auth-service-us.cluster-a:8081
       - http://auth-service-eu.cluster-b:8081
   ```

2. **金丝雀发布** (流量分配)
   ```
   Consul 服务注册:
     auth-service:v1:
       weight: 90
       instances:
         - http://auth-service-v1-pod1:8081
         - http://auth-service-v1-pod2:8081

     auth-service:v2:
       weight: 10
       instances:
         - http://auth-service-v2-pod1:8081

   流量分配:
     90% → v1 (稳定版本)
     10% → v2 (金丝雀)
   ```

3. **服务元数据** 查询
   ```
   Consul 元数据:
     auth-service:
       version: "v0.1.0"
       git_commit: "abc123"
       datacenter: "us-east-1"
       health_check: "passing"
   ```

### 双层服务发现 (推荐)

**配置示例**:

```yaml
# API Gateway ConfigMap
routes:
  - name: auth-routes
    path: /api/v1/auth/*
    service: auth-service
    discovery:
      # 优先: Kubernetes DNS (集群内)
      static: "http://auth-service.cogninexus-prod.svc.cluster.local:8081"

      # 备用: Consul (跨集群、金丝雀)
      consul: "auth-service"

      # 降级策略
      fallback: static
```

**发现流程**:

```
1. 请求到达 Gateway
   Path: /api/v1/auth/login

2. Gateway 解析后端
   Mode: hybrid

3. 尝试 Kubernetes DNS (优先)
   Query: auth-service.cogninexus-prod.svc.cluster.local
   Result: 10.100.200.50
   → 成功,使用 Kubernetes Service

4. 如果 Kubernetes 失败 (跨集群场景)
   Query Consul: GET http://consul:8500/v1/health/service/auth-service
   Result:
     [
       {"Node": "node1", "Address": "10.1.2.3:8081"},
       {"Node": "node2", "Address": "10.1.2.4:8081"}
     ]
   → 使用 Consul 返回的地址

5. 如果 Consul 也失败
   使用静态配置 fallback
```

---

## GPU 调度

### NVIDIA GPU Operator

**安装**:

```bash
helm repo add nvidia https://nvidia.github.io/gpu-operator
helm install gpu-operator nvidia/gpu-operator \
  --namespace gpu-operator-resources \
  --create-namespace \
  --set driver.enabled=true
```

**组件**:

```
gpu-operator-resources namespace:
├── nvidia-device-plugin-daemonset (DaemonSet)
│   - 检测 GPU
│   - 向 Kubernetes 注册 GPU 资源
│
├── nvidia-dcgm-exporter-daemonset (DaemonSet)
│   - 导出 GPU 指标到 Prometheus
│   - 温度、利用率、内存使用
│
└── gpu-feature-discovery-daemonset (DaemonSet)
    - 自动标记 GPU 节点
    - gpu-type=nvidia-a100
    - gpu-memory=40gb
```

### GPU Job 示例

```yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: gpu-training-job
  namespace: cogninexus-prod
spec:
  template:
    spec:
      # 只调度到 GPU 节点
      nodeSelector:
        gpu: "true"
        gpu-type: "nvidia-a100"

      # 容忍 GPU 节点污点
      tolerations:
      - key: nvidia.com/gpu
        operator: Exists
        effect: NoSchedule

      containers:
      - name: training
        image: cogninexus/training-job:latest
        resources:
          limits:
            nvidia.com/gpu: 2  # 请求 2 个 GPU
            cpu: "8"
            memory: "32Gi"

        env:
        - name: NVIDIA_VISIBLE_DEVICES
          value: "all"

      restartPolicy: OnFailure
```

**调度流程**:

```
1. Job 创建
   请求: nvidia.com/gpu: 2

2. kube-scheduler 调度
   查找: 有 2+ GPU 的节点
   节点 gpu-node-1: 8 个 GPU (6 个可用)
   节点 gpu-node-2: 8 个 GPU (3 个可用)
   选择: gpu-node-1

3. nvidia-device-plugin 分配 GPU
   分配: GPU 0, GPU 1
   设置: NVIDIA_VISIBLE_DEVICES=0,1

4. Pod 启动
   容器内看到: 2 个 GPU
   其他 GPU 对容器不可见
```

---

## 监控和日志

### Prometheus 监控

**安装**:

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install prometheus prometheus-community/kube-prometheus-stack \
  --namespace cogninexus-infra
```

**自动发现服务**:

```yaml
# API Gateway 添加 annotations
metadata:
  annotations:
    prometheus.io/scrape: "true"
    prometheus.io/port: "8000"
    prometheus.io/path: "/metrics"
```

**Prometheus 自动抓取**:

```
prometheus-config:
  - job_name: 'kubernetes-pods'
    kubernetes_sd_configs:
    - role: pod
    relabel_configs:
    - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_scrape]
      action: keep
      regex: true
    - source_labels: [__meta_kubernetes_pod_annotation_prometheus_io_path]
      action: replace
      target_label: __metrics_path__
      regex: (.+)
    - source_labels: [__address__, __meta_kubernetes_pod_annotation_prometheus_io_port]
      action: replace
      regex: ([^:]+)(?::\d+)?;(\d+)
      replacement: $1:$2
      target_label: __address__
```

**效果**:

```
Prometheus 自动发现所有有 prometheus.io/scrape: "true" 的 Pod
→ api-gateway-pod-1:8000/metrics
→ api-gateway-pod-2:8000/metrics
→ auth-service-pod-1:8081/metrics
→ ...
```

### EFK 日志收集

**Fluentd DaemonSet** (每个节点一个):

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: fluentd
  namespace: cogninexus-infra
spec:
  selector:
    matchLabels:
      app: fluentd
  template:
    spec:
      containers:
      - name: fluentd
        image: fluent/fluentd-kubernetes-daemonset:v1-debian-elasticsearch
        volumeMounts:
        - name: varlog
          mountPath: /var/log
        - name: varlibdockercontainers
          mountPath: /var/lib/docker/containers
          readOnly: true
      volumes:
      - name: varlog
        hostPath:
          path: /var/log
      - name: varlibdockercontainers
        hostPath:
          path: /var/lib/docker/containers
```

**日志收集流程**:

```
1. Pod 输出日志到 stdout/stderr

2. Docker/containerd 写入日志文件
   /var/log/pods/cogninexus-prod_api-gateway-xxx/api-gateway/0.log

3. Fluentd DaemonSet 读取日志
   挂载: /var/log (宿主机)

4. Fluentd 解析并转发到 Elasticsearch
   添加字段:
   - namespace: cogninexus-prod
   - pod_name: api-gateway-xxx
   - container_name: api-gateway

5. Kibana 查询和可视化
   索引: logstash-cogninexus-*
   查询: namespace:cogninexus-prod AND level:error
```

---

## 总结

### 完成的架构升级

1. **Kubernetes 原生设计** ✅
   - 命名空间隔离
   - Deployment + Service + Ingress
   - StatefulSet (数据库)
   - ConfigMaps + Secrets
   - RBAC + NetworkPolicy

2. **自动化能力** ✅
   - HPA 自动扩缩容
   - 滚动更新 (零停机)
   - 自动故障恢复
   - 健康检查和自愈

3. **服务发现** ✅
   - Kubernetes DNS (集群内)
   - Consul (跨集群)
   - API Gateway 统一路由

4. **资源管理** ✅
   - CPU/内存请求和限制
   - GPU 调度
   - 存储 (PVC)
   - ResourceQuota

5. **安全性** ✅
   - RBAC 权限控制
   - Network Policies 网络隔离
   - Pod Security Standards
   - Secrets 加密

6. **可观测性** ✅
   - Prometheus 指标收集
   - Grafana 可视化
   - EFK 日志聚合
   - 分布式追踪 (Jaeger)

### 与 API Gateway 的关系

**API Gateway 在 Kubernetes 中的角色**:

- ✅ **应用层路由** - API 版本管理 (/api/v1 vs /api/v2)
- ✅ **服务发现** - K8s DNS + Consul 双层发现
- ✅ **业务逻辑** - 超时、重试、(未来) 认证、缓存
- ✅ **服务解耦** - 客户端只知道 Gateway,不关心后端

**与 Ingress 的协作**:

```
Ingress (基础设施层):
  - TLS 终止
  - 域名路由
  - 全局限流

API Gateway (应用层):
  - API 版本路由
  - 服务发现
  - 业务级超时重试

两者互补,各司其职
```

### 下一步

1. **Helm Charts** (Task 15) - 简化部署
2. **CI/CD Pipeline** - 自动化部署到 K8s
3. **压力测试** - 验证 HPA 和性能
4. **生产部署** - 多可用区、灾备演练

---

**文档版本**: 1.0
**作者**: Claude Code (Sonnet 4.5)
**日期**: 2026-05-05
**状态**: ✅ Kubernetes 架构集成完成

**相关文档**:
- [KUBERNETES_ARCHITECTURE.md](./KUBERNETES_ARCHITECTURE.md) - 详细架构设计
- [K8S_DEPLOYMENT_GUIDE.md](./K8S_DEPLOYMENT_GUIDE.md) - 部署操作指南
- [API_GATEWAY_PHASE1_COMPLETE.md](./API_GATEWAY_PHASE1_COMPLETE.md) - API Gateway 实现
- [ARCHITECTURE_UPDATED.md](./ARCHITECTURE_UPDATED.md) - 整体架构概览

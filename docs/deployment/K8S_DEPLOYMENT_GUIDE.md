# CogniNexus Kubernetes 部署指南

**版本**: 1.0
**日期**: 2026-05-05
**适用环境**: Kubernetes 1.28+

---

## 概述

本指南介绍如何将 CogniNexus 部署到 Kubernetes 集群，包括：

- ✅ **Kubernetes 原生架构** - 充分利用 K8s 特性
- ✅ **高可用部署** - 多副本、多可用区
- ✅ **自动扩缩容** - HPA 根据负载自动调整
- ✅ **服务发现** - Kubernetes DNS +  Consul
- ✅ **滚动更新** - 零停机部署
- ✅ **资源管理** - CPU/内存/GPU 请求和限制

---

## 架构对比

### 传统部署 vs Kubernetes 部署

| 方面 | 传统部署 (Docker Compose) | Kubernetes 部署 |
|------|--------------------------|----------------|
| **服务发现** | 硬编码 localhost:port | Kubernetes DNS自动 |
| **负载均衡** | 需手动配置 Nginx | Service自动负载均衡 |
| **扩缩容** | 手动调整 replicas | HPA自动扩缩容 |
| **健康检查** | Docker健康检查 | Liveness/Readiness探针 |
| **配置管理** | .env文件 | ConfigMaps + Secrets |
| **存储** | 本地卷 | PersistentVolumes (跨节点) |
| **更新策略** | 停机更新 | 滚动更新 (零停机) |
| **高可用** | 单节点 | 多节点、多可用区 |
| **GPU调度** | 手动分配 | K8s Device Plugin自动 |

### API Gateway 在 Kubernetes 中的作用

```
传统架构 (Docker Compose):
Client → Nginx (8000) → Services (8081, 8082, ...)

Kubernetes架构:
Client → Ingress → API Gateway Service → Backend Services
  ↓
  - Ingress: 外部流量入口 (TLS, 域名路由)
  - API Gateway: 服务路由、发现、熔断
  - Service: Kubernetes内部负载均衡
  - Backend: 具体业务服务
```

**优势**:

1. **Ingress** 处理:
   - TLS 终止
   - 域名路由 (api.cogninexus.com)
   - 速率限制

2. **API Gateway** 处理:
   - API版本路由 (/api/v1/*, /api/v2/*)
   - 服务发现 (Consul + K8s DNS)
   - 超时和重试
   - (未来) 认证、缓存、熔断

3. **Kubernetes Service** 处理:
   - Pod级别负载均衡
   - 健康检查
   - 自动服务注册

---

## 前置要求

### 1. Kubernetes 集群

**最低要求**:
- Kubernetes 版本: 1.28+
- 节点数量: 3+ (高可用)
- CPU: 50 cores (生产环境)
- 内存: 100Gi (生产环境)
- 存储: 1Ti SSD (数据库、日志)

**GPU 节点** (可选):
- NVIDIA GPU
- NVIDIA Driver 已安装
- nvidia-container-runtime 已配置

**推荐的 Kubernetes 发行版**:
- Google GKE
- Amazon EKS
- Azure AKS
- Self-managed (kubeadm)
- Rancher RKE2

### 2. 必需组件

```bash
# Ingress Controller
kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/main/deploy/static/provider/cloud/deploy.yaml

# Cert-Manager (TLS证书)
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.0/cert-manager.yaml

# Metrics Server (HPA需要)
kubectl apply -f https://github.com/kubernetes-sigs/metrics-server/releases/latest/download/components.yaml

# NVIDIA GPU Operator (GPU节点)
helm repo add nvidia https://nvidia.github.io/gpu-operator
helm install gpu-operator nvidia/gpu-operator \
  --namespace gpu-operator-resources \
  --create-namespace
```

### 3. 存储类 (StorageClass)

```bash
# 确保集群有默认的 StorageClass
kubectl get storageclass

# 应该看到类似输出:
# NAME            PROVISIONER             RECLAIMPOLICY   VOLUMEBINDINGMODE
# standard (default)   kubernetes.io/gce-pd    Delete          Immediate
# fast-ssd         kubernetes.io/gce-pd    Delete          WaitForFirstConsumer
```

如果没有，创建一个:

```yaml
# storageclass-fast-ssd.yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: fast-ssd
provisioner: kubernetes.io/gce-pd  # 或 ebs.csi.aws.com (AWS)
parameters:
  type: pd-ssd  # 或 gp3 (AWS)
  replication-type: regional-pd
allowVolumeExpansion: true
volumeBindingMode: WaitForFirstConsumer
```

---

## 快速开始

### 1. 创建命名空间

```bash
kubectl create namespace cogninexus-prod
kubectl create namespace cogninexus-infra
```

### 2. 创建 Secrets

```bash
# PostgreSQL密码
kubectl create secret generic postgresql-secret \
  --namespace cogninexus-infra \
  --from-literal=username=postgres \
  --from-literal=password=your-secure-password-here

# Redis密码
kubectl create secret generic redis-secret \
  --namespace cogninexus-infra \
  --from-literal=password=your-redis-password

# JWT密钥
kubectl create secret generic api-gateway-secret \
  --namespace cogninexus-prod \
  --from-literal=jwt-secret=your-super-secret-jwt-key
```

### 3. 部署基础设施层

```bash
# PostgreSQL
kubectl apply -f deployments/kubernetes/base/postgresql.yaml

# Redis
kubectl apply -f deployments/kubernetes/base/redis.yaml

# 等待 PostgreSQL 和 Redis 就绪
kubectl wait --for=condition=ready pod \
  -l app=postgresql \
  -n cogninexus-infra \
  --timeout=300s

kubectl wait --for=condition=ready pod \
  -l app=redis \
  -n cogninexus-infra \
  --timeout=300s
```

### 4. 部署应用服务

```bash
# API Gateway
kubectl apply -f deployments/kubernetes/base/api-gateway.yaml

# Auth Service
kubectl apply -f deployments/kubernetes/base/auth-service.yaml

# GPU Resource Service
kubectl apply -f deployments/kubernetes/base/gpu-resource-service.yaml

# Workflow Service
kubectl apply -f deployments/kubernetes/base/workflow-service.yaml

# 其他服务...
```

### 5. 部署 Ingress

```bash
# 首先创建 TLS 证书 (Let's Encrypt)
cat <<EOF | kubectl apply -f -
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: admin@cogninexus.com
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
    - http01:
        ingress:
          class: nginx
EOF

# 部署 Ingress
kubectl apply -f deployments/kubernetes/base/ingress.yaml
```

### 6. 验证部署

```bash
# 查看所有 Pod
kubectl get pods -n cogninexus-prod
kubectl get pods -n cogninexus-infra

# 查看 Services
kubectl get svc -n cogninexus-prod

# 查看 Ingress
kubectl get ingress -n cogninexus-prod

# 获取外部 IP
kubectl get svc -n ingress-nginx
```

**输出示例**:

```
NAME                                 TYPE           EXTERNAL-IP     PORT(S)
ingress-nginx-controller             LoadBalancer   35.123.45.67    80:30080/TCP,443:30443/TCP
```

### 7. 配置 DNS

将域名指向 Ingress 外部 IP:

```
api.cogninexus.com  →  A记录  →  35.123.45.67
```

### 8. 测试访问

```bash
# 测试 API Gateway (通过 Ingress)
curl https://api.cogninexus.com/health

# 响应:
# {
#   "status": "healthy",
#   "service": "api-gateway",
#   "version": "v0.1.0"
# }

# 测试认证接口
curl https://api.cogninexus.com/api/v1/auth/health
```

---

## 服务发现配置

### Kubernetes DNS vs Consul

**推荐配置: 双层服务发现**

```yaml
# API Gateway ConfigMap
apiVersion: v1
kind: ConfigMap
metadata:
  name: api-gateway-config
  namespace: cogninexus-prod
data:
  gateway-routes.yaml: |
    routes:
      - name: auth-routes
        path: /api/v1/auth/*
        service: auth-service
        discovery:
          # 优先使用 Kubernetes DNS
          static: "http://auth-service.cogninexus-prod.svc.cluster.local:8081"
          # Consul 作为备用 (跨集群场景)
          consul: "auth-service"
          fallback: static
```

**Kubernetes Service 自动服务发现**:

```
服务名称: auth-service
命名空间: cogninexus-prod

完整DNS名称:
  - auth-service                                    (同命名空间内)
  - auth-service.cogninexus-prod                    (同集群内)
  - auth-service.cogninexus-prod.svc.cluster.local  (完整FQDN)

访问方式:
  curl http://auth-service:8081  # 从同命名空间的Pod
  curl http://auth-service.cogninexus-prod.svc.cluster.local:8081  # 跨命名空间
```

**何时使用 Consul**:

1. 跨 Kubernetes 集群服务发现
2. 需要服务元数据 (版本、标签)
3. 金丝雀发布 (路由到特定版本)
4. 多数据中心部署

**示例: 跨集群服务发现**

```
集群 A (美国东部):
  - auth-service-east

集群 B (欧洲):
  - auth-service-eu

Consul配置:
  - auth-service:
      instances:
        - http://auth-service-east.cluster-a:8081
        - http://auth-service-eu.cluster-b:8081
```

---

## 扩缩容策略

### 水平 Pod 自动扩缩容 (HPA)

**API Gateway HPA 配置**:

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: api-gateway
  namespace: cogninexus-prod
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: api-gateway
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70  # CPU > 70% 时扩容
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80  # 内存 > 80% 时扩容
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300  # 缩容前等待 5 分钟
      policies:
      - type: Percent
        value: 50  # 每次最多缩容 50%
        periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 60  # 扩容前等待 1 分钟
      policies:
      - type: Percent
        value: 100  # 每次最多扩容 100% (翻倍)
        periodSeconds: 30
```

**扩缩容行为**:

```
初始: 3 个 Pod, CPU 30%
  ↓
流量增加, CPU 升至 75%
  ↓ 等待 60 秒 (stabilizationWindow)
  ↓
扩容: 3 → 6 个 Pod (翻倍)
  ↓
CPU 降至 50%
  ↓
流量继续增加, CPU 升至 80%
  ↓
扩容: 6 → 10 个 Pod (达到上限)
  ↓
流量减少, CPU 降至 40%
  ↓ 等待 300 秒
  ↓
缩容: 10 → 5 个 Pod (减少 50%)
```

### 手动扩缩容

```bash
# 扩容到 5 个副本
kubectl scale deployment api-gateway --replicas=5 -n cogninexus-prod

# 查看当前副本数
kubectl get deployment api-gateway -n cogninexus-prod

# 查看 HPA 状态
kubectl get hpa -n cogninexus-prod
```

---

## 更新策略

### 滚动更新 (推荐)

**零停机更新流程**:

```yaml
spec:
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1        # 最多多出 1 个 Pod
      maxUnavailable: 0  # 最少 0 个 Pod 不可用
```

**更新步骤**:

```bash
# 1. 更新镜像
kubectl set image deployment/api-gateway \
  api-gateway=cogninexus/api-gateway:v0.2.0 \
  -n cogninexus-prod

# 2. 查看更新状态
kubectl rollout status deployment/api-gateway -n cogninexus-prod

# 3. 查看更新历史
kubectl rollout history deployment/api-gateway -n cogninexus-prod

# 4. 如果有问题，回滚
kubectl rollout undo deployment/api-gateway -n cogninexus-prod
```

**更新过程**:

```
初始: 3 个 Pod (v0.1.0)
  ↓
创建 1 个新 Pod (v0.2.0)
  → 总共 4 个 Pod (3 old + 1 new)
  ↓
新 Pod ready 后, 终止 1 个旧 Pod
  → 总共 3 个 Pod (2 old + 1 new)
  ↓
重复上述过程
  ↓
最终: 3 个新 Pod (v0.2.0)
```

### 蓝绿部署

**适用场景**: 需要快速回滚的重大版本更新

```bash
# 1. 部署新版本 (green)
kubectl apply -f api-gateway-v2-deployment.yaml

# 2. 等待新版本就绪
kubectl wait --for=condition=available deployment/api-gateway-v2 \
  -n cogninexus-prod --timeout=300s

# 3. 切换流量 (修改 Service selector)
kubectl patch service api-gateway \
  -n cogninexus-prod \
  -p '{"spec":{"selector":{"version":"v0.2.0"}}}'

# 4. 验证新版本
curl https://api.cogninexus.com/gateway/info

# 5. 如果有问题，立即回滚
kubectl patch service api-gateway \
  -n cogninexus-prod \
  -p '{"spec":{"selector":{"version":"v0.1.0"}}}'

# 6. 确认无问题后，删除旧版本
kubectl delete deployment api-gateway-v1 -n cogninexus-prod
```

### 金丝雀部署

**需要 Istio/Linkerd/Flagger**

```yaml
apiVersion: flagger.app/v1beta1
kind: Canary
metadata:
  name: api-gateway
  namespace: cogninexus-prod
spec:
  targetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: api-gateway
  service:
    port: 8000
  analysis:
    interval: 1m
    threshold: 10
    maxWeight: 50
    stepWeight: 10
    metrics:
    - name: request-success-rate
      thresholdRange:
        min: 99
    - name: request-duration
      thresholdRange:
        max: 500
```

**金丝雀流程** (自动):

```
1. 部署新版本
   90% 流量 → v0.1.0
   10% 流量 → v0.2.0 (金丝雀)
   ↓ 监控 1 分钟

2. 成功 → 增加流量
   80% → v0.1.0
   20% → v0.2.0
   ↓ 监控 1 分钟

3. 逐步增加
   最终: 100% → v0.2.0

如果失败 (成功率 < 99%):
   自动回滚到 v0.1.0
```

---

## 监控和日志

### 指标收集 (Prometheus)

**安装 Prometheus**:

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install prometheus prometheus-community/kube-prometheus-stack \
  --namespace cogninexus-infra \
  --create-namespace
```

**服务监控配置**:

```yaml
# ServiceMonitor for API Gateway
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: api-gateway-monitor
  namespace: cogninexus-prod
spec:
  selector:
    matchLabels:
      app: api-gateway
  endpoints:
  - port: http
    interval: 30s
    path: /metrics
```

**关键指标**:

| 指标名称 | 说明 | 告警阈值 |
|---------|------|---------|
| `cogninexus_api_gateway_requests_total` | 总请求数 | N/A |
| `cogninexus_api_gateway_request_duration_seconds` | 请求延迟 | P95 > 500ms |
| `cogninexus_api_gateway_errors_total` | 错误数 | > 1% |
| `cogninexus_service_discovery_latency_seconds` | 服务发现延迟 | > 10ms |

### 日志收集

**使用 EFK Stack** (Elasticsearch + Fluentd + Kibana):

```bash
# 安装 ECK Operator
kubectl create -f https://download.elastic.co/downloads/eck/2.10.0/crds.yaml
kubectl apply -f https://download.elastic.co/downloads/eck/2.10.0/operator.yaml

# 部署 Elasticsearch
kubectl apply -f - <<EOF
apiVersion: elasticsearch.k8s.elastic.co/v1
kind: Elasticsearch
metadata:
  name: cogninexus-logs
  namespace: cogninexus-infra
spec:
  version: 8.11.0
  nodeSets:
  - name: default
    count: 3
    config:
      node.store.allow_mmap: false
EOF

# 部署 Fluentd DaemonSet (收集所有Pod日志)
kubectl apply -f deployments/kubernetes/logging/fluentd.yaml

# 部署 Kibana
kubectl apply -f - <<EOF
apiVersion: kibana.k8s.elastic.co/v1
kind: Kibana
metadata:
  name: cogninexus-logs
  namespace: cogninexus-infra
spec:
  version: 8.11.0
  count: 1
  elasticsearchRef:
    name: cogninexus-logs
EOF
```

**日志格式标准化**:

所有服务使用 JSON 格式日志:

```json
{
  "timestamp": "2026-05-05T12:00:00Z",
  "level": "info",
  "service": "api-gateway",
  "message": "Request completed",
  "request_id": "abc123",
  "method": "POST",
  "path": "/api/v1/auth/login",
  "status": 200,
  "duration_ms": 45,
  "user_id": "user-456"
}
```

---

## 故障排查

### 常见问题

#### 1. Pod 无法启动

```bash
# 查看 Pod 状态
kubectl get pods -n cogninexus-prod

# 查看 Pod 事件
kubectl describe pod api-gateway-xxxx -n cogninexus-prod

# 查看 Pod 日志
kubectl logs api-gateway-xxxx -n cogninexus-prod

# 常见原因:
# - 镜像拉取失败 (ImagePullBackOff)
# - 配置错误 (CrashLoopBackOff)
# - 资源不足 (Pending)
# - 健康检查失败
```

#### 2. 服务无法访问

```bash
# 检查 Service
kubectl get svc api-gateway -n cogninexus-prod

# 检查 Endpoints (Service 背后的 Pod IP)
kubectl get endpoints api-gateway -n cogninexus-prod

# 测试 Service 连通性 (从集群内)
kubectl run -it --rm debug --image=busybox --restart=Never -- sh
wget -O- http://api-gateway.cogninexus-prod.svc.cluster.local:8000/health

# 检查 NetworkPolicy
kubectl get networkpolicies -n cogninexus-prod
```

#### 3. Ingress 无法访问

```bash
# 检查 Ingress
kubectl get ingress -n cogninexus-prod
kubectl describe ingress cogninexus-ingress -n cogninexus-prod

# 检查 Ingress Controller 日志
kubectl logs -n ingress-nginx deployment/ingress-nginx-controller

# 检查 TLS 证书
kubectl get certificate -n cogninexus-prod
kubectl describe certificate cogninexus-tls -n cogninexus-prod

# 测试 DNS 解析
nslookup api.cogninexus.com
```

#### 4. HPA 不工作

```bash
# 检查 HPA 状态
kubectl get hpa -n cogninexus-prod
kubectl describe hpa api-gateway -n cogninexus-prod

# 检查 Metrics Server
kubectl get deployment metrics-server -n kube-system
kubectl top nodes
kubectl top pods -n cogninexus-prod

# 常见原因:
# - Metrics Server 未安装
# - Pod 未设置 resources.requests
```

### 调试工具

```bash
# 1. 进入 Pod 内部
kubectl exec -it api-gateway-xxxx -n cogninexus-prod -- /bin/sh

# 2. 端口转发到本地
kubectl port-forward svc/api-gateway 8000:8000 -n cogninexus-prod
curl http://localhost:8000/health

# 3. 查看资源使用情况
kubectl top pods -n cogninexus-prod
kubectl top nodes

# 4. 查看事件
kubectl get events -n cogninexus-prod --sort-by='.lastTimestamp'

# 5. 临时调试 Pod
kubectl run -it --rm debug \
  --image=nicolaka/netshoot \
  --restart=Never \
  -- /bin/bash
```

---

## 安全最佳实践

### 1. RBAC 配置

```yaml
# API Gateway ServiceAccount
apiVersion: v1
kind: ServiceAccount
metadata:
  name: api-gateway
  namespace: cogninexus-prod

---
# 只读 ConfigMaps 和 Secrets
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: api-gateway-role
  namespace: cogninexus-prod
rules:
- apiGroups: [""]
  resources: ["configmaps"]
  verbs: ["get", "list", "watch"]
- apiGroups: [""]
  resources: ["secrets"]
  verbs: ["get"]

---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: api-gateway-rolebinding
  namespace: cogninexus-prod
subjects:
- kind: ServiceAccount
  name: api-gateway
roleRef:
  kind: Role
  name: api-gateway-role
  apiGroup: rbac.authorization.k8s.io
```

### 2. Network Policies

**默认拒绝所有流量**:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny-all
  namespace: cogninexus-prod
spec:
  podSelector: {}
  policyTypes:
  - Ingress
  - Egress
```

**仅允许必要的流量**:

```yaml
# API Gateway只能访问后端服务
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: api-gateway-netpol
  namespace: cogninexus-prod
spec:
  podSelector:
    matchLabels:
      app: api-gateway
  policyTypes:
  - Egress
  egress:
  # 允许访问后端服务
  - to:
    - podSelector:
        matchLabels:
          tier: backend
    ports:
    - protocol: TCP
      port: 8081
    - protocol: TCP
      port: 8082
  # 允许 DNS
  - to:
    - namespaceSelector:
        matchLabels:
          name: kube-system
    ports:
    - protocol: UDP
      port: 53
```

### 3. Pod Security Standards

```yaml
# 在 Deployment 中强制安全上下文
spec:
  template:
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000
        seccompProfile:
          type: RuntimeDefault
      containers:
      - name: api-gateway
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities:
            drop:
            - ALL
```

---

## 生产环境清单

### 部署前检查

- [ ] Kubernetes 集群版本 ≥ 1.28
- [ ] 节点数量 ≥ 3 (高可用)
- [ ] Ingress Controller 已安装
- [ ] Cert-Manager 已安装 (TLS)
- [ ] Metrics Server 已安装 (HPA)
- [ ] 存储类 (StorageClass) 已配置
- [ ] GPU Operator 已安装 (GPU节点)
- [ ] 所有 Secrets 已创建
- [ ] DNS 记录已配置
- [ ] 监控系统已部署 (Prometheus)
- [ ] 日志系统已部署 (EFK)

### 部署后验证

- [ ] 所有 Pod 状态为 Running
- [ ] 所有 Service 有 Endpoints
- [ ] Ingress 可以从外部访问
- [ ] TLS 证书已签发
- [ ] HPA 正常工作
- [ ] Prometheus 正在收集指标
- [ ] 日志正在收集到 Elasticsearch
- [ ] 健康检查通过
- [ ] 进行负载测试
- [ ] 灾备恢复演练

---

## 总结

### Kubernetes 部署优势

1. **服务独立性** ✅
   - 每个服务独立 Deployment
   - 独立扩缩容、更新、回滚

2. **高可用性** ✅
   - 多副本、多可用区
   - 自动故障转移

3. **服务发现** ✅
   - Kubernetes DNS (集群内)
   - Ingress (外部访问)
   - Consul (跨集群)

4. **资源管理** ✅
   - CPU/内存/GPU 请求和限制
   - HPA 自动扩缩容
   - ResourceQuota 防止资源耗尽

5. **配置管理** ✅
   - ConfigMaps (配置)
   - Secrets (敏感信息)
   - 环境变量注入

6. **滚动更新** ✅
   - 零停机部署
   - 自动回滚
   - 蓝绿/金丝雀发布

### 下一步

1. **创建 Helm Charts** (简化部署)
2. **配置 CI/CD Pipeline** (自动化部署)
3. **设置监控告警** (生产监控)
4. **进行压力测试** (验证性能)
5. **灾备演练** (确保高可用)

---

**文档版本**: 1.0
**作者**: Claude Code
**日期**: 2026-05-05
**相关文档**:
- [KUBERNETES_ARCHITECTURE.md](./KUBERNETES_ARCHITECTURE.md)
- [API_GATEWAY_PHASE1_COMPLETE.md](./API_GATEWAY_PHASE1_COMPLETE.md)
- [ARCHITECTURE_UPDATED.md](./ARCHITECTURE_UPDATED.md)

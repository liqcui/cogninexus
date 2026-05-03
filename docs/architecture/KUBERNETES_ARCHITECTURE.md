# CogniNexus Kubernetes 原生架构设计

**版本**: 3.0
**日期**: 2026-05-05
**状态**: Kubernetes 原生架构 - 生产就绪

---

## 架构概述

CogniNexus 采用云原生架构，完全基于 Kubernetes 部署。本文档描述了如何利用 Kubernetes 最佳实践实现高可用、可扩展的 GPU 资源管理平台。

---

## 整体架构

```
┌──────────────────────────────────────────────────────────────────────┐
│                        External Layer (外部层)                        │
│                                                                       │
│  ┌─────────────────┐        ┌─────────────────┐                     │
│  │  External DNS   │        │   Let's Encrypt │                     │
│  │  (域名解析)      │        │   (TLS证书)      │                     │
│  └────────┬────────┘        └────────┬────────┘                     │
│           │                          │                               │
│           ▼                          ▼                               │
│  ┌──────────────────────────────────────────────┐                   │
│  │         Load Balancer (云厂商提供)             │                   │
│  │         IP: xxx.xxx.xxx.xxx                  │                   │
│  └────────────────────┬─────────────────────────┘                   │
└───────────────────────┼───────────────────────────────────────────────┘
                        │
                        │ HTTPS (443)
                        │
┌───────────────────────┼───────────────────────────────────────────────┐
│                       │        Kubernetes Cluster                     │
│                       │                                               │
│  ┌────────────────────▼────────────────────────┐                     │
│  │          Ingress Controller                 │                     │
│  │     (Nginx Ingress / Traefik)               │                     │
│  │                                              │                     │
│  │  Rules:                                      │                     │
│  │  - api.cogninexus.com → api-gateway:8000   │                     │
│  │  - console.cogninexus.com → frontend:3000  │                     │
│  │  - grafana.cogninexus.com → grafana:3000   │                     │
│  └────────────────────┬─────────────────────────┘                    │
│                       │                                               │
│          ┌────────────┼────────────┐                                 │
│          │            │            │                                 │
│          ▼            ▼            ▼                                 │
│  ┌──────────────────────────────────────────────────────────┐        │
│  │              Application Namespace                       │        │
│  │              (cogninexus-prod)                           │        │
│  │                                                          │        │
│  │  ┌────────────────────────────────────────────────┐     │        │
│  │  │          API Gateway Layer                     │     │        │
│  │  │                                                 │     │        │
│  │  │  ┌────────────────────────────────────────┐   │     │        │
│  │  │  │ Deployment: api-gateway                │   │     │        │
│  │  │  │ Replicas: 3                            │   │     │        │
│  │  │  │ Strategy: RollingUpdate                │   │     │        │
│  │  │  │ Resources:                             │   │     │        │
│  │  │  │   requests: cpu=200m, memory=256Mi     │   │     │        │
│  │  │  │   limits: cpu=1000m, memory=512Mi      │   │     │        │
│  │  │  │                                         │   │     │        │
│  │  │  │ Probes:                                │   │     │        │
│  │  │  │   liveness: /health                    │   │     │        │
│  │  │  │   readiness: /ready                    │   │     │        │
│  │  │  │   startup: /health (30s timeout)       │   │     │        │
│  │  │  └────────────────────────────────────────┘   │     │        │
│  │  │              │                                 │     │        │
│  │  │              ▼                                 │     │        │
│  │  │  ┌────────────────────────────────────────┐   │     │        │
│  │  │  │ Service: api-gateway                   │   │     │        │
│  │  │  │ Type: ClusterIP                        │   │     │        │
│  │  │  │ Port: 8000                             │   │     │        │
│  │  │  │ Selector: app=api-gateway              │   │     │        │
│  │  │  └────────────────────────────────────────┘   │     │        │
│  │  └─────────────────────┬────────────────────────┘     │        │
│  │                        │                               │        │
│  │          ┌─────────────┼─────────────┐                │        │
│  │          │             │             │                │        │
│  │          ▼             ▼             ▼                │        │
│  │  ┌──────────────────────────────────────────────┐     │        │
│  │  │        Backend Services Layer                │     │        │
│  │  │                                              │     │        │
│  │  │  ┌──────────────┐  ┌──────────────┐        │     │        │
│  │  │  │ auth-service │  │ gpu-resource │        │     │        │
│  │  │  │ Replicas: 2  │  │ -service     │        │     │        │
│  │  │  │ Port: 8081   │  │ Replicas: 3  │        │     │        │
│  │  │  │ ClusterIP    │  │ Port: 8082   │        │     │        │
│  │  │  └──────────────┘  │ ClusterIP    │        │     │        │
│  │  │                     └──────────────┘        │     │        │
│  │  │  ┌──────────────┐  ┌──────────────┐        │     │        │
│  │  │  │workflow-svc  │  │ job-manager  │        │     │        │
│  │  │  │ Replicas: 2  │  │ Replicas: 2  │        │     │        │
│  │  │  │ Port: 8080   │  │ Port: 8084   │        │     │        │
│  │  │  └──────────────┘  └──────────────┘        │     │        │
│  │  │                                              │     │        │
│  │  │  ... (6 more services)                      │     │        │
│  │  └──────────────────────────────────────────────┘     │        │
│  └────────────────────────────────────────────────────────┘        │
│                                                                     │
│  ┌──────────────────────────────────────────────────────────┐      │
│  │           Infrastructure Namespace                       │      │
│  │           (cogninexus-infra)                            │      │
│  │                                                          │      │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │      │
│  │  │ PostgreSQL   │  │    Redis     │  │   Consul     │  │      │
│  │  │ StatefulSet  │  │ StatefulSet  │  │ StatefulSet  │  │      │
│  │  │ Replicas: 3  │  │ Replicas: 6  │  │ Replicas: 3  │  │      │
│  │  │ (Primary +   │  │ (3M + 3S)    │  │ (HA Cluster) │  │      │
│  │  │  2 Replicas) │  │              │  │              │  │      │
│  │  │              │  │              │  │              │  │      │
│  │  │ PVC: 100Gi   │  │ PVC: 20Gi    │  │ PVC: 10Gi    │  │      │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  │      │
│  │                                                          │      │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │      │
│  │  │ Prometheus   │  │   Grafana    │  │    NATS      │  │      │
│  │  │ StatefulSet  │  │ Deployment   │  │ StatefulSet  │  │      │
│  │  │ Replicas: 2  │  │ Replicas: 1  │  │ Replicas: 3  │  │      │
│  │  │ PVC: 50Gi    │  │              │  │              │  │      │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  │      │
│  └──────────────────────────────────────────────────────────┘      │
│                                                                     │
│  ┌──────────────────────────────────────────────────────────┐      │
│  │            GPU Operator Namespace                        │      │
│  │            (gpu-operator-resources)                      │      │
│  │                                                          │      │
│  │  ┌──────────────────────────────────────────────┐       │      │
│  │  │  NVIDIA GPU Operator                         │       │      │
│  │  │  - Device Plugin (DaemonSet)                 │       │      │
│  │  │  - DCGM Exporter (DaemonSet)                 │       │      │
│  │  │  - GFD (GPU Feature Discovery)               │       │      │
│  │  │  - Container Toolkit                         │       │      │
│  │  └──────────────────────────────────────────────┘       │      │
│  └──────────────────────────────────────────────────────────┘      │
└───────────────────────────────────────────────────────────────────────┘
```

---

## Kubernetes 资源设计

### 1. Namespace 设计

**命名空间隔离策略**:

```yaml
# 生产环境命名空间
apiVersion: v1
kind: Namespace
metadata:
  name: cogninexus-prod
  labels:
    env: production
    team: cogninexus
    monitoring: enabled

---
# 基础设施命名空间
apiVersion: v1
kind: Namespace
metadata:
  name: cogninexus-infra
  labels:
    env: production
    tier: infrastructure
    monitoring: enabled

---
# GPU 相关命名空间
apiVersion: v1
kind: Namespace
metadata:
  name: gpu-operator-resources
  labels:
    tier: gpu
    monitoring: enabled

---
# 开发环境命名空间
apiVersion: v1
kind: Namespace
metadata:
  name: cogninexus-dev
  labels:
    env: development
    team: cogninexus

---
# 预发布环境命名空间
apiVersion: v1
kind: Namespace
metadata:
  name: cogninexus-staging
  labels:
    env: staging
    team: cogninexus
    monitoring: enabled
```

**命名空间用途**:

| 命名空间 | 用途 | 资源配额 |
|---------|------|----------|
| `cogninexus-prod` | 生产应用服务 | CPU: 50 cores, Memory: 100Gi |
| `cogninexus-infra` | 基础设施组件 | CPU: 30 cores, Memory: 80Gi |
| `gpu-operator-resources` | GPU 相关资源 | 无限制 (GPU节点) |
| `cogninexus-staging` | 预发布环境 | CPU: 20 cores, Memory: 40Gi |
| `cogninexus-dev` | 开发环境 | CPU: 10 cores, Memory: 20Gi |

---

### 2. API Gateway Deployment

**完整 Kubernetes 清单**:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gateway
  namespace: cogninexus-prod
  labels:
    app: api-gateway
    version: v0.1.0
    tier: gateway
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0  # 零停机更新
  selector:
    matchLabels:
      app: api-gateway
  template:
    metadata:
      labels:
        app: api-gateway
        version: v0.1.0
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8000"
        prometheus.io/path: "/metrics"
    spec:
      # 服务账号 (RBAC)
      serviceAccountName: api-gateway

      # 安全上下文
      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000

      # 反亲和性 - 确保 Pod 分散在不同节点
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
          - weight: 100
            podAffinityTerm:
              labelSelector:
                matchExpressions:
                - key: app
                  operator: In
                  values:
                  - api-gateway
              topologyKey: kubernetes.io/hostname

      # 容器定义
      containers:
      - name: api-gateway
        image: cogninexus/api-gateway:v0.1.0
        imagePullPolicy: IfNotPresent

        # 端口
        ports:
        - name: http
          containerPort: 8000
          protocol: TCP

        # 环境变量
        env:
        - name: GATEWAY_PORT
          value: "8000"
        - name: CONFIG_FILE
          value: "/etc/cogninexus/config.yaml"
        - name: ROUTES_FILE
          value: "/etc/cogninexus/gateway-routes.yaml"

        # 从 ConfigMap 读取配置
        - name: CONSUL_ENABLED
          valueFrom:
            configMapKeyRef:
              name: api-gateway-config
              key: consul.enabled
        - name: CONSUL_ADDRESS
          valueFrom:
            configMapKeyRef:
              name: api-gateway-config
              key: consul.address

        # 从 Secret 读取敏感信息
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: api-gateway-secret
              key: jwt-secret

        # 资源限制
        resources:
          requests:
            cpu: 200m
            memory: 256Mi
          limits:
            cpu: 1000m
            memory: 512Mi

        # 存活探针 (Liveness Probe)
        livenessProbe:
          httpGet:
            path: /health
            port: 8000
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 5
          successThreshold: 1
          failureThreshold: 3

        # 就绪探针 (Readiness Probe)
        readinessProbe:
          httpGet:
            path: /ready
            port: 8000
          initialDelaySeconds: 10
          periodSeconds: 5
          timeoutSeconds: 3
          successThreshold: 1
          failureThreshold: 3

        # 启动探针 (Startup Probe)
        startupProbe:
          httpGet:
            path: /health
            port: 8000
          initialDelaySeconds: 0
          periodSeconds: 5
          timeoutSeconds: 3
          successThreshold: 1
          failureThreshold: 6  # 30秒启动时间

        # 挂载配置文件
        volumeMounts:
        - name: config
          mountPath: /etc/cogninexus
          readOnly: true

      # 配置卷
      volumes:
      - name: config
        configMap:
          name: api-gateway-config
          items:
          - key: config.yaml
            path: config.yaml
          - key: gateway-routes.yaml
            path: gateway-routes.yaml

---
# Service 定义
apiVersion: v1
kind: Service
metadata:
  name: api-gateway
  namespace: cogninexus-prod
  labels:
    app: api-gateway
  annotations:
    prometheus.io/scrape: "true"
    prometheus.io/port: "8000"
spec:
  type: ClusterIP
  selector:
    app: api-gateway
  ports:
  - name: http
    port: 8000
    targetPort: 8000
    protocol: TCP
  sessionAffinity: None

---
# HorizontalPodAutoscaler (自动扩缩容)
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
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300  # 5分钟稳定期
      policies:
      - type: Percent
        value: 50
        periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 60
      policies:
      - type: Percent
        value: 100
        periodSeconds: 30
```

---

### 3. Backend Services Deployment

**Auth Service 示例**:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: auth-service
  namespace: cogninexus-prod
  labels:
    app: auth-service
    version: v0.1.0
    tier: backend
spec:
  replicas: 2
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: auth-service
  template:
    metadata:
      labels:
        app: auth-service
        version: v0.1.0
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8081"
    spec:
      serviceAccountName: auth-service

      securityContext:
        runAsNonRoot: true
        runAsUser: 1000
        fsGroup: 1000

      containers:
      - name: auth-service
        image: cogninexus/auth-service:v0.1.0
        imagePullPolicy: IfNotPresent

        ports:
        - name: http
          containerPort: 8081
        - name: grpc
          containerPort: 9090

        env:
        # 服务配置
        - name: SERVER_PORT
          value: "8081"
        - name: GRPC_PORT
          value: "9090"

        # 数据库连接
        - name: DB_HOST
          value: "postgresql.cogninexus-infra.svc.cluster.local"
        - name: DB_PORT
          value: "5432"
        - name: DB_NAME
          value: "cogninexus"
        - name: DB_USER
          valueFrom:
            secretKeyRef:
              name: postgresql-secret
              key: username
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgresql-secret
              key: password

        # Redis连接
        - name: REDIS_ADDRESS
          value: "redis.cogninexus-infra.svc.cluster.local:6379"
        - name: REDIS_PASSWORD
          valueFrom:
            secretKeyRef:
              name: redis-secret
              key: password

        # Consul服务发现
        - name: CONSUL_ENABLED
          value: "true"
        - name: CONSUL_ADDRESS
          value: "consul.cogninexus-infra.svc.cluster.local:8500"

        # JWT配置
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: auth-service-secret
              key: jwt-secret

        resources:
          requests:
            cpu: 100m
            memory: 256Mi
          limits:
            cpu: 500m
            memory: 512Mi

        livenessProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 30
          periodSeconds: 10
          timeoutSeconds: 5
          failureThreshold: 3

        readinessProbe:
          httpGet:
            path: /ready
            port: 8081
          initialDelaySeconds: 10
          periodSeconds: 5
          timeoutSeconds: 3
          failureThreshold: 3

        startupProbe:
          httpGet:
            path: /health
            port: 8081
          initialDelaySeconds: 0
          periodSeconds: 5
          failureThreshold: 12  # 60秒启动时间

---
apiVersion: v1
kind: Service
metadata:
  name: auth-service
  namespace: cogninexus-prod
  labels:
    app: auth-service
  annotations:
    # Consul自动注册
    consul.hashicorp.com/service-name: "auth-service"
    consul.hashicorp.com/service-port: "8081"
spec:
  type: ClusterIP
  selector:
    app: auth-service
  ports:
  - name: http
    port: 8081
    targetPort: 8081
  - name: grpc
    port: 9090
    targetPort: 9090
```

**其他服务类似配置** (gpu-resource-service, workflow-service, etc.)

---

### 4. StatefulSet for Databases

**PostgreSQL StatefulSet**:

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgresql
  namespace: cogninexus-infra
  labels:
    app: postgresql
spec:
  serviceName: postgresql
  replicas: 3  # 1 primary + 2 replicas
  selector:
    matchLabels:
      app: postgresql
  template:
    metadata:
      labels:
        app: postgresql
    spec:
      securityContext:
        fsGroup: 999  # postgres user

      containers:
      - name: postgresql
        image: postgres:15
        ports:
        - name: postgres
          containerPort: 5432

        env:
        - name: POSTGRES_DB
          value: "cogninexus"
        - name: POSTGRES_USER
          valueFrom:
            secretKeyRef:
              name: postgresql-secret
              key: username
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgresql-secret
              key: password
        - name: PGDATA
          value: /var/lib/postgresql/data/pgdata

        resources:
          requests:
            cpu: 500m
            memory: 1Gi
          limits:
            cpu: 2000m
            memory: 4Gi

        volumeMounts:
        - name: data
          mountPath: /var/lib/postgresql/data
        - name: config
          mountPath: /etc/postgresql

        livenessProbe:
          exec:
            command:
            - pg_isready
            - -U
            - postgres
          initialDelaySeconds: 30
          periodSeconds: 10

        readinessProbe:
          exec:
            command:
            - pg_isready
            - -U
            - postgres
          initialDelaySeconds: 10
          periodSeconds: 5

      volumes:
      - name: config
        configMap:
          name: postgresql-config

  volumeClaimTemplates:
  - metadata:
      name: data
    spec:
      accessModes: ["ReadWriteOnce"]
      storageClassName: fast-ssd
      resources:
        requests:
          storage: 100Gi

---
# Headless Service for StatefulSet
apiVersion: v1
kind: Service
metadata:
  name: postgresql
  namespace: cogninexus-infra
  labels:
    app: postgresql
spec:
  clusterIP: None
  selector:
    app: postgresql
  ports:
  - name: postgres
    port: 5432
    targetPort: 5432

---
# Service for external access (load balancer)
apiVersion: v1
kind: Service
metadata:
  name: postgresql-lb
  namespace: cogninexus-infra
  labels:
    app: postgresql
spec:
  type: ClusterIP
  selector:
    app: postgresql
    role: master  # Only primary pod
  ports:
  - name: postgres
    port: 5432
    targetPort: 5432
```

**Redis Cluster StatefulSet**:

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: redis
  namespace: cogninexus-infra
  labels:
    app: redis
spec:
  serviceName: redis
  replicas: 6  # 3 masters + 3 replicas
  selector:
    matchLabels:
      app: redis
  template:
    metadata:
      labels:
        app: redis
    spec:
      containers:
      - name: redis
        image: redis:7-alpine
        ports:
        - name: redis
          containerPort: 6379
        - name: cluster
          containerPort: 16379

        command:
        - redis-server
        args:
        - /etc/redis/redis.conf
        - --cluster-enabled yes
        - --cluster-config-file /data/nodes.conf
        - --cluster-node-timeout 5000
        - --appendonly yes
        - --protected-mode no

        env:
        - name: REDIS_PASSWORD
          valueFrom:
            secretKeyRef:
              name: redis-secret
              key: password

        resources:
          requests:
            cpu: 100m
            memory: 512Mi
          limits:
            cpu: 500m
            memory: 2Gi

        volumeMounts:
        - name: data
          mountPath: /data
        - name: config
          mountPath: /etc/redis

        livenessProbe:
          exec:
            command:
            - redis-cli
            - ping
          initialDelaySeconds: 30
          periodSeconds: 10

        readinessProbe:
          exec:
            command:
            - redis-cli
            - ping
          initialDelaySeconds: 10
          periodSeconds: 5

      volumes:
      - name: config
        configMap:
          name: redis-config

  volumeClaimTemplates:
  - metadata:
      name: data
    spec:
      accessModes: ["ReadWriteOnce"]
      storageClassName: fast-ssd
      resources:
        requests:
          storage: 20Gi
```

---

### 5. ConfigMaps 和 Secrets

**API Gateway ConfigMap**:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: api-gateway-config
  namespace: cogninexus-prod
data:
  consul.enabled: "true"
  consul.address: "consul.cogninexus-infra.svc.cluster.local:8500"

  config.yaml: |
    server:
      mode: "release"

    gateway:
      port: "8000"
      timeout: 30
      retry: 3

    consul:
      enabled: true
      address: "consul.cogninexus-infra.svc.cluster.local:8500"
      registry_mode: "hybrid"

    logger:
      level: "info"
      format: "json"
      output: "stdout"

  gateway-routes.yaml: |
    apiVersion: gateway.cogninexus.io/v1
    kind: RouteConfig
    routes:
      - name: auth-routes
        path: /api/v1/auth/*
        service: auth-service
        timeout: 10s
        retry: 3
        discovery:
          static: "http://auth-service.cogninexus-prod.svc.cluster.local:8081"
          consul: "auth-service"
          fallback: static

      - name: gpu-routes
        path: /api/v1/gpu/*
        service: gpu-resource-service
        timeout: 15s
        retry: 3
        discovery:
          static: "http://gpu-resource-service.cogninexus-prod.svc.cluster.local:8082"
          consul: "gpu-resource-service"
          fallback: static
      # ... more routes
```

**API Gateway Secret**:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: api-gateway-secret
  namespace: cogninexus-prod
type: Opaque
stringData:
  jwt-secret: "your-super-secret-jwt-key-change-in-production"
```

**PostgreSQL Secret**:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: postgresql-secret
  namespace: cogninexus-infra
type: Opaque
stringData:
  username: "postgres"
  password: "your-secure-postgres-password"
  database: "cogninexus"
```

---

### 6. Ingress 配置

**Nginx Ingress Controller**:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: cogninexus-ingress
  namespace: cogninexus-prod
  annotations:
    # Nginx specific
    nginx.ingress.kubernetes.io/rewrite-target: /
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/force-ssl-redirect: "true"

    # Rate limiting
    nginx.ingress.kubernetes.io/limit-rps: "100"
    nginx.ingress.kubernetes.io/limit-connections: "20"

    # CORS
    nginx.ingress.kubernetes.io/enable-cors: "true"
    nginx.ingress.kubernetes.io/cors-allow-origin: "https://console.cogninexus.com"
    nginx.ingress.kubernetes.io/cors-allow-methods: "GET, POST, PUT, DELETE, OPTIONS"

    # TLS
    cert-manager.io/cluster-issuer: "letsencrypt-prod"

    # Timeouts
    nginx.ingress.kubernetes.io/proxy-connect-timeout: "30"
    nginx.ingress.kubernetes.io/proxy-send-timeout: "30"
    nginx.ingress.kubernetes.io/proxy-read-timeout: "30"

    # Max body size
    nginx.ingress.kubernetes.io/proxy-body-size: "50m"

spec:
  ingressClassName: nginx
  tls:
  - hosts:
    - api.cogninexus.com
    - console.cogninexus.com
    secretName: cogninexus-tls

  rules:
  # API Gateway
  - host: api.cogninexus.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: api-gateway
            port:
              number: 8000

  # Frontend Console
  - host: console.cogninexus.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: frontend
            port:
              number: 3000

  # Grafana Monitoring
  - host: grafana.cogninexus.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: grafana
            port:
              number: 3000
```

---

### 7. RBAC (Role-Based Access Control)

**ServiceAccount 和 Role**:

```yaml
# API Gateway ServiceAccount
apiVersion: v1
kind: ServiceAccount
metadata:
  name: api-gateway
  namespace: cogninexus-prod

---
# Role for API Gateway (读取 ConfigMaps, Secrets)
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
# RoleBinding
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: api-gateway-rolebinding
  namespace: cogninexus-prod
subjects:
- kind: ServiceAccount
  name: api-gateway
  namespace: cogninexus-prod
roleRef:
  kind: Role
  name: api-gateway-role
  apiGroup: rbac.authorization.k8s.io
```

**GPU Resource Service ServiceAccount** (需要访问 Kubernetes API):

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: gpu-resource-service
  namespace: cogninexus-prod

---
# ClusterRole for GPU management
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: gpu-resource-manager
rules:
- apiGroups: [""]
  resources: ["nodes"]
  verbs: ["get", "list", "watch"]
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "list", "watch", "create", "delete"]
- apiGroups: ["apps"]
  resources: ["deployments", "statefulsets"]
  verbs: ["get", "list", "watch", "create", "update", "delete"]
- apiGroups: ["batch"]
  resources: ["jobs"]
  verbs: ["get", "list", "watch", "create", "delete"]
# GPU资源
- apiGroups: ["nvidia.com"]
  resources: ["gpus"]
  verbs: ["get", "list", "watch"]

---
# ClusterRoleBinding
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: gpu-resource-service-binding
subjects:
- kind: ServiceAccount
  name: gpu-resource-service
  namespace: cogninexus-prod
roleRef:
  kind: ClusterRole
  name: gpu-resource-manager
  apiGroup: rbac.authorization.k8s.io
```

---

### 8. Network Policies

**API Gateway Network Policy**:

```yaml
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
  - Ingress
  - Egress

  # 入站规则
  ingress:
  # 允许来自 Ingress Controller 的流量
  - from:
    - namespaceSelector:
        matchLabels:
          name: ingress-nginx
    ports:
    - protocol: TCP
      port: 8000

  # 允许来自 Prometheus 的流量 (metrics)
  - from:
    - namespaceSelector:
        matchLabels:
          name: cogninexus-infra
      podSelector:
        matchLabels:
          app: prometheus
    ports:
    - protocol: TCP
      port: 8000

  # 出站规则
  egress:
  # 允许访问所有后端服务
  - to:
    - podSelector:
        matchLabels:
          tier: backend
    ports:
    - protocol: TCP
      port: 8081
    - protocol: TCP
      port: 8082
    - protocol: TCP
      port: 8080
    # ... other service ports

  # 允许访问 Consul
  - to:
    - namespaceSelector:
        matchLabels:
          name: cogninexus-infra
      podSelector:
        matchLabels:
          app: consul
    ports:
    - protocol: TCP
      port: 8500

  # 允许 DNS 查询
  - to:
    - namespaceSelector:
        matchLabels:
          name: kube-system
      podSelector:
        matchLabels:
          k8s-app: kube-dns
    ports:
    - protocol: UDP
      port: 53
```

**Backend Service Network Policy**:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: backend-services-netpol
  namespace: cogninexus-prod
spec:
  podSelector:
    matchLabels:
      tier: backend

  policyTypes:
  - Ingress
  - Egress

  ingress:
  # 只允许来自 API Gateway 的流量
  - from:
    - podSelector:
        matchLabels:
          app: api-gateway
    ports:
    - protocol: TCP
      port: 8081
    - protocol: TCP
      port: 8082
    # ... other service ports

  # 允许来自 Prometheus 的流量
  - from:
    - namespaceSelector:
        matchLabels:
          name: cogninexus-infra
      podSelector:
        matchLabels:
          app: prometheus

  egress:
  # 允许访问数据库
  - to:
    - namespaceSelector:
        matchLabels:
          name: cogninexus-infra
      podSelector:
        matchLabels:
          app: postgresql
    ports:
    - protocol: TCP
      port: 5432

  # 允许访问 Redis
  - to:
    - namespaceSelector:
        matchLabels:
          name: cogninexus-infra
      podSelector:
        matchLabels:
          app: redis
    ports:
    - protocol: TCP
      port: 6379

  # 允许访问 Consul
  - to:
    - namespaceSelector:
        matchLabels:
          name: cogninexus-infra
      podSelector:
        matchLabels:
          app: consul
    ports:
    - protocol: TCP
      port: 8500

  # 允许 DNS
  - to:
    - namespaceSelector:
        matchLabels:
          name: kube-system
      podSelector:
        matchLabels:
          k8s-app: kube-dns
    ports:
    - protocol: UDP
      port: 53
```

---

## 服务发现策略

### Kubernetes DNS vs Consul

**推荐方案: 双层服务发现**

```
┌────────────────────────────────────────────────┐
│          Kubernetes DNS (内部)                  │
│  - Service: auth-service.cogninexus-prod.svc  │
│  - 自动负载均衡 (kube-proxy)                    │
│  - 无需配置                                      │
└────────────────────────────────────────────────┘
                      ▲
                      │
                      │ Fallback
                      │
┌────────────────────────────────────────────────┐
│          Consul (跨集群/多DC)                   │
│  - 健康检查                                      │
│  - 服务元数据                                    │
│  - 跨数据中心服务发现                            │
└────────────────────────────────────────────────┘
```

**API Gateway 配置**:

```yaml
# configs/gateway-routes.yaml (在 ConfigMap 中)
routes:
  - name: auth-routes
    path: /api/v1/auth/*
    service: auth-service
    discovery:
      # Kubernetes DNS (优先)
      static: "http://auth-service.cogninexus-prod.svc.cluster.local:8081"
      # Consul (备用)
      consul: "auth-service"
      # 策略: 优先 Kubernetes DNS, Consul 用于跨集群
      fallback: static
```

**优势**:

1. **Kubernetes DNS**:
   - ✅ 无需额外配置
   - ✅ 自动负载均衡 (kube-proxy IPVS)
   - ✅ 与 Kubernetes Service 原生集成

2. **Consul**:
   - ✅ 健康检查更丰富
   - ✅ 服务元数据 (版本, 标签)
   - ✅ 跨 Kubernetes 集群服务发现
   - ✅ 多数据中心支持

**何时使用哪种**:

| 场景 | 推荐方案 |
|------|---------|
| 同一 K8s 集群内服务调用 | Kubernetes DNS |
| 跨 K8s 集群服务调用 | Consul |
| 需要服务元数据 (版本/金丝雀) | Consul |
| 需要丰富的健康检查 | Consul |
| 多数据中心部署 | Consul |

---

## 存储策略

### StorageClass 定义

```yaml
# Fast SSD for databases
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: fast-ssd
provisioner: kubernetes.io/aws-ebs  # 或 pd.csi.storage.gke.io
parameters:
  type: gp3
  iops: "10000"
  throughput: "500"
  fsType: ext4
allowVolumeExpansion: true
volumeBindingMode: WaitForFirstConsumer

---
# Standard HDD for logs
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: standard-hdd
provisioner: kubernetes.io/aws-ebs
parameters:
  type: st1
  fsType: ext4
allowVolumeExpansion: true
volumeBindingMode: WaitForFirstConsumer
```

### PersistentVolumeClaim 使用

**PostgreSQL 数据持久化**:

```yaml
# 在 StatefulSet 的 volumeClaimTemplates 中定义
volumeClaimTemplates:
- metadata:
    name: data
  spec:
    accessModes: ["ReadWriteOnce"]
    storageClassName: fast-ssd
    resources:
      requests:
        storage: 100Gi
```

**共享配置存储** (多个 Pod 共享):

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: shared-config
  namespace: cogninexus-prod
spec:
  accessModes:
  - ReadWriteMany
  storageClassName: efs-sc  # AWS EFS 或 NFS
  resources:
    requests:
      storage: 10Gi
```

---

## 资源配额和限制

### Namespace 资源配额

```yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: cogninexus-prod-quota
  namespace: cogninexus-prod
spec:
  hard:
    # CPU 和内存
    requests.cpu: "50"
    requests.memory: "100Gi"
    limits.cpu: "100"
    limits.memory: "200Gi"

    # Pod 数量
    pods: "100"

    # 存储
    requests.storage: "500Gi"
    persistentvolumeclaims: "20"

    # Service 数量
    services: "20"
    services.loadbalancers: "5"

---
# LimitRange (默认资源限制)
apiVersion: v1
kind: LimitRange
metadata:
  name: cogninexus-prod-limits
  namespace: cogninexus-prod
spec:
  limits:
  # Pod 限制
  - type: Pod
    max:
      cpu: "4"
      memory: "8Gi"
    min:
      cpu: "50m"
      memory: "128Mi"

  # Container 限制
  - type: Container
    max:
      cpu: "2"
      memory: "4Gi"
    min:
      cpu: "50m"
      memory: "64Mi"
    default:
      cpu: "200m"
      memory: "256Mi"
    defaultRequest:
      cpu: "100m"
      memory: "128Mi"

  # PVC 限制
  - type: PersistentVolumeClaim
    max:
      storage: "200Gi"
    min:
      storage: "1Gi"
```

---

## GPU 节点管理

### NVIDIA GPU Operator

**安装 GPU Operator**:

```bash
# 添加 NVIDIA Helm repo
helm repo add nvidia https://nvidia.github.io/gpu-operator
helm repo update

# 安装 GPU Operator
helm install gpu-operator nvidia/gpu-operator \
  --namespace gpu-operator-resources \
  --create-namespace \
  --set driver.enabled=true \
  --set toolkit.enabled=true \
  --set devicePlugin.enabled=true \
  --set dcgmExporter.enabled=true \
  --set gfd.enabled=true
```

### GPU 节点标签

```bash
# 标记 GPU 节点
kubectl label nodes gpu-node-1 gpu=true
kubectl label nodes gpu-node-1 gpu-type=nvidia-a100
kubectl label nodes gpu-node-1 gpu-memory=40gb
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
    metadata:
      labels:
        app: gpu-training
    spec:
      # 节点选择器 - 只调度到 GPU 节点
      nodeSelector:
        gpu: "true"
        gpu-type: "nvidia-a100"

      # 容忍度 - GPU 节点可能有 taint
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
          requests:
            nvidia.com/gpu: 2
            cpu: "4"
            memory: "16Gi"

        env:
        - name: NVIDIA_VISIBLE_DEVICES
          value: "all"
        - name: NVIDIA_DRIVER_CAPABILITIES
          value: "compute,utility"

      restartPolicy: OnFailure
```

---

## 监控和可观测性

### Prometheus 监控

**ServiceMonitor 定义**:

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: api-gateway-monitor
  namespace: cogninexus-prod
  labels:
    app: api-gateway
spec:
  selector:
    matchLabels:
      app: api-gateway
  endpoints:
  - port: http
    interval: 30s
    path: /metrics
    scheme: http
```

**指标收集**:

```yaml
# API Gateway 需要暴露 Prometheus 指标
# 在 Deployment 的 Pod annotations 中:
annotations:
  prometheus.io/scrape: "true"
  prometheus.io/port: "8000"
  prometheus.io/path: "/metrics"
```

### 分布式追踪 (Jaeger)

**Sidecar 注入**:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gateway
spec:
  template:
    metadata:
      annotations:
        sidecar.jaegertracing.io/inject: "true"
    spec:
      containers:
      - name: api-gateway
        env:
        - name: JAEGER_AGENT_HOST
          value: "jaeger-agent.cogninexus-infra.svc.cluster.local"
        - name: JAEGER_AGENT_PORT
          value: "6831"
```

---

## 部署策略

### 滚动更新 (Rolling Update)

**默认策略 - 零停机部署**:

```yaml
spec:
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1        # 最多多出 1 个 Pod
      maxUnavailable: 0  # 最少 0 个 Pod 不可用 (零停机)
```

**更新流程**:

```
初始状态: 3 个 Pod running
  ↓
创建 1 个新 Pod (maxSurge=1)
  → 总共 4 个 Pod (3 old + 1 new)
  ↓
新 Pod ready 后,终止 1 个旧 Pod
  → 总共 3 个 Pod (2 old + 1 new)
  ↓
重复上述过程,直到所有旧 Pod 被替换
  ↓
最终状态: 3 个新 Pod running
```

### 蓝绿部署 (Blue/Green)

```yaml
# Blue Deployment (当前版本 v1.0)
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gateway-blue
spec:
  replicas: 3
  selector:
    matchLabels:
      app: api-gateway
      version: v1.0
  template:
    metadata:
      labels:
        app: api-gateway
        version: v1.0
    spec:
      containers:
      - name: api-gateway
        image: cogninexus/api-gateway:v1.0

---
# Green Deployment (新版本 v2.0)
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-gateway-green
spec:
  replicas: 3
  selector:
    matchLabels:
      app: api-gateway
      version: v2.0
  template:
    metadata:
      labels:
        app: api-gateway
        version: v2.0
    spec:
      containers:
      - name: api-gateway
        image: cogninexus/api-gateway:v2.0

---
# Service (切换流量)
apiVersion: v1
kind: Service
metadata:
  name: api-gateway
spec:
  selector:
    app: api-gateway
    version: v1.0  # 改为 v2.0 切换流量
  ports:
  - port: 8000
```

### 金丝雀部署 (Canary)

使用 Istio/Linkerd 或 Flagger:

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
      interval: 1m
    - name: request-duration
      thresholdRange:
        max: 500
      interval: 1m
```

**金丝雀流程**:

```
1. 部署新版本 (10% 流量)
   90% → v1.0
   10% → v2.0
   ↓ 监控 1 分钟

2. 成功 → 增加到 20%
   80% → v1.0
   20% → v2.0
   ↓ 监控 1 分钟

3. 逐步增加到 100%
   最终: 100% → v2.0
```

---

## 灾备和高可用

### 多可用区部署

**Pod 拓扑分布约束**:

```yaml
spec:
  topologySpreadConstraints:
  - maxSkew: 1
    topologyKey: topology.kubernetes.io/zone
    whenUnsatisfiable: DoNotSchedule
    labelSelector:
      matchLabels:
        app: api-gateway
  - maxSkew: 1
    topologyKey: kubernetes.io/hostname
    whenUnsatisfiable: ScheduleAnyway
    labelSelector:
      matchLabels:
        app: api-gateway
```

**效果**:

```
可用区 A: 1 个 Pod
可用区 B: 1 个 Pod
可用区 C: 1 个 Pod

单个可用区故障 → 2/3 Pod 仍然可用
```

### 数据库备份

**CronJob 定时备份**:

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: postgresql-backup
  namespace: cogninexus-infra
spec:
  schedule: "0 2 * * *"  # 每天凌晨 2 点
  jobTemplate:
    spec:
      template:
        spec:
          containers:
          - name: backup
            image: postgres:15
            command:
            - /bin/sh
            - -c
            - |
              pg_dump -h postgresql.cogninexus-infra.svc.cluster.local \
                -U postgres -d cogninexus \
                | gzip > /backup/cogninexus-$(date +%Y%m%d).sql.gz

              # 上传到 S3
              aws s3 cp /backup/cogninexus-$(date +%Y%m%d).sql.gz \
                s3://cogninexus-backups/postgresql/

              # 删除 30 天前的备份
              find /backup -name "*.sql.gz" -mtime +30 -delete

            env:
            - name: PGPASSWORD
              valueFrom:
                secretKeyRef:
                  name: postgresql-secret
                  key: password

            volumeMounts:
            - name: backup
              mountPath: /backup

          volumes:
          - name: backup
            persistentVolumeClaim:
              claimName: postgresql-backup

          restartPolicy: OnFailure
```

---

## 安全最佳实践

### Pod Security Standards

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: cogninexus-prod
  labels:
    pod-security.kubernetes.io/enforce: restricted
    pod-security.kubernetes.io/audit: restricted
    pod-security.kubernetes.io/warn: restricted
```

**Restricted 策略要求**:

- ✅ 非 root 用户运行
- ✅ 禁止特权容器
- ✅ 禁止 hostPath, hostNetwork, hostPID
- ✅ 只读根文件系统
- ✅ 禁止提升权限

**示例配置**:

```yaml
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

        volumeMounts:
        - name: tmp
          mountPath: /tmp

      volumes:
      - name: tmp
        emptyDir: {}
```

### Secrets 加密

**启用 Secrets 加密**:

```yaml
# kube-apiserver 配置
apiVersion: apiserver.config.k8s.io/v1
kind: EncryptionConfiguration
resources:
  - resources:
    - secrets
    providers:
    - aescbc:
        keys:
        - name: key1
          secret: <base64-encoded-secret>
    - identity: {}
```

**使用外部 Secrets 管理器**:

```yaml
# 使用 AWS Secrets Manager
apiVersion: external-secrets.io/v1beta1
kind: ExternalSecret
metadata:
  name: postgresql-secret
  namespace: cogninexus-infra
spec:
  refreshInterval: 1h
  secretStoreRef:
    name: aws-secrets-manager
    kind: ClusterSecretStore
  target:
    name: postgresql-secret
  data:
  - secretKey: password
    remoteRef:
      key: cogninexus/postgresql
      property: password
```

---

## 总结

### Kubernetes 架构优势

1. **服务独立性** ✅
   - 每个服务独立 Deployment
   - 独立扩缩容 (HPA)
   - 独立更新 (滚动/蓝绿/金丝雀)

2. **高可用性** ✅
   - 多副本部署
   - 多可用区分布
   - 自动故障转移

3. **资源管理** ✅
   - CPU/内存请求和限制
   - 命名空间资源配额
   - GPU 资源调度

4. **服务发现** ✅
   - Kubernetes DNS (集群内)
   - Consul (跨集群)
   - Ingress (外部访问)

5. **安全性** ✅
   - RBAC 权限控制
   - Network Policies 网络隔离
   - Pod Security Standards
   - Secrets 加密

6. **可观测性** ✅
   - Prometheus 指标收集
   - Jaeger 分布式追踪
   - Grafana 可视化
   - 结构化日志

### 下一步

1. **创建 Kubernetes 清单文件** (Task 14)
2. **创建 Helm Charts** (Task 15)
3. **配置 CI/CD Pipeline**
4. **部署到测试环境**

---

**文档版本**: 3.0
**作者**: Claude Code (Sonnet 4.5)
**日期**: 2026-05-05
**状态**: Kubernetes 原生架构设计完成 ✅

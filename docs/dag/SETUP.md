# Workflow DAG Setup Guide

## 问题排查与解决

### 1. 前端API连接错误

**问题**: `Failed to load steps: Network Error` 请求 `http://localhost:8000`

**原因**:
- 前端默认配置使用API Gateway (端口8000)
- 但API Gateway未启动
- workflow-service运行在端口8081

**解决方案**:

#### 方案A: 直接连接workflow-service（推荐开发环境）

已创建 `web/.env.development.local`:
```bash
NEXT_PUBLIC_API_URL=http://localhost:8081
NEXT_PUBLIC_DEV_MODE=true
```

**重启前端**:
```bash
cd web
lsof -ti:3000 | xargs kill -9 2>/dev/null
npm run dev
```

#### 方案B: 启动API Gateway（生产环境推荐）

```bash
# 启动API Gateway
cd cmd/api-gateway
go run main.go

# 保持默认配置
# NEXT_PUBLIC_API_URL=http://localhost:8000
```

### 2. PostgreSQL连接配置

**PostgreSQL部署在Kubernetes**

#### 2.1 获取PostgreSQL服务信息

```bash
# 查看PostgreSQL服务
kubectl get svc -n cogninexus | grep postgres

# 获取集群IP
kubectl get svc postgresql -n cogninexus -o jsonpath='{.spec.clusterIP}'

# 获取NodePort（如果配置了）
kubectl get svc postgresql -n cogninexus -o jsonpath='{.spec.ports[0].nodePort}'
```

#### 2.2 配置方式

**方式1: 端口转发（开发环境推荐）**

```bash
# 转发PostgreSQL端口到本地
kubectl port-forward svc/postgresql 5432:5432 -n cogninexus

# 在另一个终端启动workflow-service
# 使用 localhost:5432 连接
```

配置文件 `config/workflow-service.yaml`:
```yaml
database:
  host: localhost
  port: 5432
  user: postgres
  password: your-password
  dbname: cogninexus
  sslmode: disable
```

**方式2: 使用Service DNS（在Kubernetes内运行服务）**

如果workflow-service也运行在Kubernetes内：
```yaml
database:
  host: postgresql.cogninexus.svc.cluster.local
  port: 5432
  user: postgres
  password: your-password
  dbname: cogninexus
  sslmode: disable
```

**方式3: 使用外部IP/NodePort（开发机访问集群）**

```bash
# 创建NodePort服务
kubectl expose deployment postgresql \
  --type=NodePort \
  --name=postgresql-external \
  -n cogninexus

# 获取节点IP和端口
NODE_IP=$(kubectl get nodes -o jsonpath='{.items[0].status.addresses[?(@.type=="ExternalIP")].address}')
NODE_PORT=$(kubectl get svc postgresql-external -n cogninexus -o jsonpath='{.spec.ports[0].nodePort}')

echo "PostgreSQL可通过 $NODE_IP:$NODE_PORT 访问"
```

配置文件:
```yaml
database:
  host: <NODE_IP>
  port: <NODE_PORT>
  user: postgres
  password: your-password
  dbname: cogninexus
  sslmode: disable
```

#### 2.3 环境变量方式

```bash
# 设置环境变量
export COGNINEXUS_DB_HOST=localhost
export COGNINEXUS_DB_PORT=5432
export COGNINEXUS_DB_USER=postgres
export COGNINEXUS_DB_PASSWORD=your-password
export COGNINEXUS_DB_NAME=cogninexus

# 启动服务
go run cmd/workflow-service/main.go
```

#### 2.4 验证数据库连接

```bash
# 方式1: 使用psql
psql -h localhost -p 5432 -U postgres -d cogninexus -c "SELECT version();"

# 方式2: 使用Go测试
cat > test-db.go << 'EOF'
package main

import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
)

func main() {
    connStr := "host=localhost port=5432 user=postgres password=your-password dbname=cogninexus sslmode=disable"
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        panic(err)
    }
    defer db.Close()

    if err := db.Ping(); err != nil {
        panic(err)
    }

    fmt.Println("✓ Database connection successful!")
}
EOF

go run test-db.go
```

#### 2.5 运行数据库迁移

```bash
# 使用端口转发
kubectl port-forward svc/postgresql 5432:5432 -n cogninexus &

# 运行迁移
psql -h localhost -p 5432 -U postgres -d cogninexus -f migrations/005_workflow_dag_enhancements.up.sql

# 验证表已创建
psql -h localhost -p 5432 -U postgres -d cogninexus -c "\dt workflow*"
```

预期输出:
```
                        List of relations
 Schema |               Name                | Type  |  Owner
--------+-----------------------------------+-------+----------
 public | workflow_analysis_results         | table | postgres
 public | workflow_optimization_suggestions | table | postgres
 public | workflow_standards_comparisons    | table | postgres
 public | workflow_step_definitions         | table | postgres
 public | workflows                         | table | postgres
```

## 3. 完整启动流程

### 开发环境（推荐）

```bash
# 终端1: PostgreSQL端口转发
kubectl port-forward svc/postgresql 5432:5432 -n cogninexus

# 终端2: 启动workflow-service
cd /Users/liqcui/goproject/github.com/liqcui/cogninexus
export COGNINEXUS_DB_HOST=localhost
export COGNINEXUS_DB_PORT=5432
export COGNINEXUS_DB_USER=postgres
export COGNINEXUS_DB_PASSWORD=your-password
export COGNINEXUS_DB_NAME=cogninexus
go run cmd/workflow-service/main.go

# 终端3: 启动前端
cd web
npm run dev
```

### 生产环境

```bash
# 1. 构建Docker镜像
docker build -t cogninexus/workflow-service:latest -f docker/Dockerfile.workflow .

# 2. 部署到Kubernetes
kubectl apply -f k8s/workflow-service/deployment.yaml
kubectl apply -f k8s/workflow-service/service.yaml

# 3. 部署前端
docker build -t cogninexus/web:latest -f docker/Dockerfile.web ./web
kubectl apply -f k8s/web/deployment.yaml
```

## 4. 验证部署

### 4.1 检查服务状态

```bash
# 后端健康检查
curl http://localhost:8081/health

# 步骤列表API
curl http://localhost:8081/api/v1/workflow/steps | jq '.steps | length'

# 前端访问
open http://localhost:3000/dashboard/workflows
```

### 4.2 创建测试工作流

```bash
# 1. 访问 http://localhost:3000/dashboard/workflows
# 2. 点击 "DAG编辑器" 标签
# 3. 从左侧拖拽步骤到画布
# 4. 连接步骤
# 5. 点击 "Save & Submit"
```

## 5. 常见错误排查

### 错误1: "Failed to load steps: Network Error"

**检查**:
```bash
# 1. 检查workflow-service是否运行
lsof -i :8081

# 2. 检查前端环境变量
cat web/.env.development.local

# 3. 测试API
curl http://localhost:8081/api/v1/workflow/steps
```

**解决**: 确保 `NEXT_PUBLIC_API_URL=http://localhost:8081`

### 错误2: "Database connection failed"

**检查**:
```bash
# 1. 检查端口转发
lsof -i :5432

# 2. 测试连接
psql -h localhost -p 5432 -U postgres -c "SELECT 1;"

# 3. 检查密码
kubectl get secret postgresql-secret -n cogninexus -o jsonpath='{.data.password}' | base64 -d
```

### 错误3: "Table does not exist"

**解决**:
```bash
# 运行迁移
psql -h localhost -p 5432 -U postgres -d cogninexus -f migrations/005_workflow_dag_enhancements.up.sql

# 验证
psql -h localhost -p 5432 -U postgres -d cogninexus -c "\dt workflow*"
```

### 错误4: "No such host: postgresql.cogninexus.svc.cluster.local"

**原因**: workflow-service在本地运行，无法解析Kubernetes DNS

**解决**: 使用端口转发或NodePort

## 6. 配置文件示例

### config/workflow-service.yaml

```yaml
server:
  http_port: "8081"
  mode: "debug"  # debug, release

database:
  host: "localhost"  # 或 Kubernetes Service DNS
  port: 5432
  user: "postgres"
  password: "${COGNINEXUS_DB_PASSWORD}"  # 使用环境变量
  dbname: "cogninexus"
  sslmode: "disable"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: "5m"

logger:
  level: "info"
  format: "json"
  output: "stdout"

monitoring:
  enabled: true
  prometheus_port: "9090"
```

### web/.env.development.local

```bash
# Development - Direct service connection
NEXT_PUBLIC_API_URL=http://localhost:8081
NEXT_PUBLIC_WORKFLOW_API_URL=http://localhost:8080
NEXT_PUBLIC_DEV_MODE=true
```

## 7. Kubernetes配置示例

### PostgreSQL Port Forward Service

```yaml
# k8s/postgresql/port-forward-service.yaml
apiVersion: v1
kind: Service
metadata:
  name: postgresql-external
  namespace: cogninexus
spec:
  type: NodePort
  ports:
  - port: 5432
    targetPort: 5432
    nodePort: 30432  # 30000-32767 范围
  selector:
    app: postgresql
```

应用:
```bash
kubectl apply -f k8s/postgresql/port-forward-service.yaml
```

## 8. 快速故障恢复

```bash
# 完全重启脚本
cat > restart-all.sh << 'EOF'
#!/bin/bash
set -e

echo "1. 停止所有服务..."
pkill -f "workflow-service" || true
pkill -f "next-server" || true

echo "2. 启动PostgreSQL端口转发..."
kubectl port-forward svc/postgresql 5432:5432 -n cogninexus > /tmp/pg-forward.log 2>&1 &
sleep 2

echo "3. 启动workflow-service..."
cd /Users/liqcui/goproject/github.com/liqcui/cogninexus
export COGNINEXUS_DB_HOST=localhost
export COGNINEXUS_DB_PORT=5432
export COGNINEXUS_DB_USER=postgres
export COGNINEXUS_DB_PASSWORD=your-password
export COGNINEXUS_DB_NAME=cogninexus
go run cmd/workflow-service/main.go > /tmp/workflow-service.log 2>&1 &
sleep 5

echo "4. 启动前端..."
cd web
npm run dev > /tmp/nextjs.log 2>&1 &
sleep 5

echo "✓ 所有服务已启动"
echo "  - PostgreSQL: localhost:5432"
echo "  - Workflow Service: http://localhost:8081"
echo "  - Frontend: http://localhost:3000"
echo ""
echo "日志文件:"
echo "  - PostgreSQL: /tmp/pg-forward.log"
echo "  - Workflow: /tmp/workflow-service.log"
echo "  - Frontend: /tmp/nextjs.log"
EOF

chmod +x restart-all.sh
```

## 参考资料

- [PostgreSQL文档](https://www.postgresql.org/docs/)
- [Kubernetes服务发现](https://kubernetes.io/docs/concepts/services-networking/service/)
- [Next.js环境变量](https://nextjs.org/docs/basic-features/environment-variables)
- [端口转发](https://kubernetes.io/docs/tasks/access-application-cluster/port-forward-access-application-cluster/)

---

**最后更新**: 2026-05-05

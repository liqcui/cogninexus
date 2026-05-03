# AI自然语言工作流创建器测试指南

## 当前环境状态

### ✅ 已部署组件

1. **Kubernetes集群 (Kind)**
   - 集群名称: `cgnx-cluster`
   - 节点数: 4 (1 control-plane + 3 workers)
   - 状态: ✅ Running

2. **Argo Workflows**
   - 命名空间: `argo`
   - Argo Server: ✅ Running
   - Workflow Controller: ✅ Running
   - 测试状态: ✅ 已验证（hello-world工作流执行成功）

3. **Ollama本地LLM**
   - 模型: deepseek-r1:latest (5.2GB)
   - URL: http://localhost:11434
   - 状态: 可用

### 验证集群状态

```bash
# 查看集群节点
kubectl get nodes

# 查看Argo Workflows状态
kubectl get pods -n argo

# 查看已有工作流
kubectl get workflows -n argo
```

## 前端AI工作流生成测试

### 方法1: 使用前端演示模式（推荐）

前端已经实现了自动降级功能，当后端服务不可用时会进入演示模式。

1. **启动前端服务**
   ```bash
   cd web
   npm run dev
   ```

2. **访问工作流页面**
   - 打开浏览器：http://localhost:3000/dashboard/workflows
   - 点击 **AI快速创建** 标签页

3. **测试AI生成**
   - 输入工作流名称，例如："GPU性能测试"
   - 选择模板类别，例如："性能测试"
   - 输入自然语言描述：
     ```
     创建一个GPU性能测试工作流，需要：
     1. 检测GPU型号和数量
     2. 运行CUDA基准测试
     3. 测试内存带宽
     4. 收集并输出测试结果
     ```
   - 点击 **AI生成工作流** 按钮

4. **查看结果**
   - 前端会显示"演示模式"提示
   - 工作流名称和模板信息会显示在成功消息中
   - 💡 后端服务未启动时使用演示模式

### 方法2: 直接测试Ollama API（验证AI生成能力）

使用测试脚本直接调用Ollama生成工作流：

```bash
cd /Users/liqcui/goproject/github.com/liqcui/cogninexus
./test-ollama-direct.sh
```

**预期输出：**
```json
{
  "model": "deepseek-r1:latest",
  "created_at": "...",
  "message": {
    "role": "assistant",
    "content": "{\"name\":\"gpu-performance-test\",\"description\":\"GPU性能测试工作流\",\"steps\":[...]}"
  }
}
```

## 提交工作流到Kubernetes

### 使用kubectl直接提交

```bash
# 提交简单测试工作流
kubectl create -f k8s/test-workflow.yaml

# 提交GPU基准测试工作流
kubectl create -f k8s/gpu-benchmark-workflow.yaml

# 查看工作流执行状态
kubectl get workflows -n argo

# 查看工作流详情
kubectl describe workflow <workflow-name> -n argo

# 查看工作流日志
kubectl logs -n argo <pod-name> -c main
```

### 访问Argo UI（图形界面）

```bash
# 端口转发
kubectl port-forward -n argo svc/argo-server 2746:2746
```

然后访问：http://localhost:2746

## 完整后端集成（待数据库配置完成后）

### 前置条件

workflow-service需要PostgreSQL数据库。可以选择：

**选项1: 使用Docker启动PostgreSQL**
```bash
docker run -d \
  --name cogninexus-postgres \
  -e POSTGRES_USER=cogninexus \
  -e POSTGRES_PASSWORD=cogninexus \
  -e POSTGRES_DB=cogninexus \
  -p 5432:5432 \
  postgres:15
```

**选项2: 使用Kubernetes部署PostgreSQL**
```bash
# 创建PostgreSQL部署
kubectl create namespace cogninexus
kubectl apply -f k8s/postgres-deployment.yaml  # 需要创建此文件
```

### 启动workflow-service

配置完数据库后，使用以下脚本启动：

```bash
# 设置环境变量
export COGNINEXUS_AUTH_JWT_SECRET="dev-secret-key"
export COGNINEXUS_LLM_PROVIDER="local"
export COGNINEXUS_LLM_MODEL="deepseek-r1:latest"
export COGNINEXUS_LLM_BASE_URL="http://localhost:11434"
export COGNINEXUS_WORKFLOW_PORT="8084"
export COGNINEXUS_DB_HOST="localhost"
export COGNINEXUS_DB_PORT="5432"
export COGNINEXUS_DB_USER="cogninexus"
export COGNINEXUS_DB_PASSWORD="cogninexus"
export COGNINEXUS_DB_NAME="cogninexus"

# 启动服务
cd cmd/workflow-service
go run main.go
```

### 测试完整流程

1. **前端AI生成 → 后端处理 → Kubernetes执行**
   ```bash
   # 使用curl测试API
   curl -X POST http://localhost:8084/api/v1/ai/generate-template \
     -H "Content-Type: application/json" \
     -d '{
       "prompt": "创建GPU性能测试工作流，包含CUDA测试、内存测试和结果收集"
     }'
   ```

2. **提交生成的工作流**
   ```bash
   curl -X POST http://localhost:8084/api/v1/workflows \
     -H "Content-Type: application/json" \
     -d '{
       "name": "gpu-perf-test",
       "template_id": "gpu-benchmark",
       "parameters": {
         "gpu-type": "A100"
       }
     }'
   ```

3. **查看工作流状态**
   ```bash
   curl http://localhost:8084/api/v1/workflows
   ```

## 当前测试建议

**推荐测试路径：**

1. ✅ **Kubernetes + Argo Workflows** (已完成)
   - 集群运行正常
   - 工作流执行验证成功

2. ✅ **前端演示模式** (可用)
   - 访问 http://localhost:3000/dashboard/workflows
   - 测试AI快速创建界面
   - 验证前端用户体验

3. ✅ **Ollama AI生成** (可用)
   - 运行 `./test-ollama-direct.sh`
   - 验证DeepSeek-R1模型生成工作流定义

4. ⏳ **完整后端集成** (待数据库配置)
   - 需要启动PostgreSQL
   - 然后启动workflow-service
   - 测试完整的AI生成→提交→执行流程

## 故障排查

### 问题1: Argo Workflows Pod无法启动

```bash
# 检查Pod状态
kubectl describe pod -n argo <pod-name>

# 查看日志
kubectl logs -n argo -l app=workflow-controller --tail=50
```

### 问题2: 工作流提交后没有Pod

```bash
# 检查工作流状态
kubectl get workflows -n argo -o yaml

# 检查RBAC权限
kubectl get clusterrole argo-role -o yaml
```

### 问题3: 前端无法连接后端

- ✅ 这是正常的，前端会自动降级到演示模式
- 检查是否显示"后端服务未启动"提示
- 演示模式仍然可以展示AI工作流创建界面

## 技术栈总结

- **集群管理**: Kind (Kubernetes in Docker/Podman)
- **容器运行时**: Podman
- **工作流引擎**: Argo Workflows v3.5.5
- **本地LLM**: Ollama + DeepSeek-R1
- **前端**: Next.js 14 + React 18 + TypeScript
- **后端**: Go 1.22 + Gin框架
- **数据库**: PostgreSQL 15+ (待配置)

## 下一步

1. 配置PostgreSQL数据库
2. 启动完整的workflow-service
3. 测试端到端的AI工作流生成和执行
4. 在Argo UI中查看工作流执行详情
5. 集成更多工作流模板（LLM训练、数据处理等）

---

**创建时间**: 2026-05-04
**集群名称**: cgnx-cluster
**Argo命名空间**: argo
**前端端口**: 3000
**后端端口**: 8084 (待启动)
**Argo UI**: 2746

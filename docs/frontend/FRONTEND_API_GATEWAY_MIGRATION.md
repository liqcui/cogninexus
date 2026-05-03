# 前端 API Gateway 迁移指南

**日期**: 2026-05-05
**状态**: ✅ 配置已更新

---

## 概述

前端已更新为使用 API Gateway 作为所有后端请求的单一入口点。这样做的好处是:

- ✅ **单一入口点** - 前端只需要知道一个 URL
- ✅ **简化配置** - 不需要为每个服务配置不同的 URL
- ✅ **版本管理** - API Gateway 统一处理 API 版本
- ✅ **易于部署** - 生产环境只需要修改一个环境变量

---

## 已完成的更改

### 1. 更新 API 客户端配置 ✅

**文件**: `web/src/services/api.ts`

**之前**:
```typescript
const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
```

**之后**:
```typescript
// API Gateway is the single entry point for all backend services
// Default: http://localhost:8000 (API Gateway)
// Production: https://api.cogninexus.com
const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8000';
```

### 2. 更新环境变量 ✅

**文件**: `web/.env.local`

**之前**:
```bash
NEXT_PUBLIC_API_URL=http://localhost:8080
NEXT_PUBLIC_WORKFLOW_API_URL=http://localhost:8081
NEXT_PUBLIC_AI_GATEWAY_URL=http://localhost:8090
```

**之后**:
```bash
# API Gateway (single entry point for all backend services)
NEXT_PUBLIC_API_URL=http://localhost:8000

# Legacy URLs are now deprecated
# All requests go through the API Gateway
```

### 3. 创建统一 API 配置 ✅

**新文件**: `web/src/config/api.ts`

提供了统一的 API 端点配置和辅助函数:

```typescript
import { API_ENDPOINTS, getApiUrl } from '@/config/api';

// 使用预定义端点
const response = await fetch(API_ENDPOINTS.AUTH.LOGIN, {
  method: 'POST',
  body: JSON.stringify({ username, password })
});

// 使用动态端点
const workflowUrl = API_ENDPOINTS.WORKFLOWS.GET('workflow-123');

// 使用自定义路径
const customUrl = getApiUrl('custom/endpoint');
```

---

## 需要手动更新的文件

以下文件仍然包含硬编码的 URL，需要手动更新:

### 1. LLM 设置页面

**文件**: `web/src/app/dashboard/settings/llm/page.tsx`

**需要替换**:
```typescript
// ❌ 旧代码
const response = await fetch('http://localhost:8080/api/v1/settings/llm-providers');

// ✅ 新代码
import { API_ENDPOINTS } from '@/config/api';
const response = await fetch(API_ENDPOINTS.SETTINGS.LLM_PROVIDERS);
```

**所有需要更新的地方**:

```typescript
// Line ~XX: 获取 LLM 提供商列表
- const response = await fetch('http://localhost:8080/api/v1/settings/llm-providers');
+ const response = await fetch(API_ENDPOINTS.SETTINGS.LLM_PROVIDERS);

// Line ~XX: 删除 LLM 提供商
- await fetch(`http://localhost:8080/api/v1/settings/llm-providers/${id}`, {
+ await fetch(API_ENDPOINTS.SETTINGS.LLM_PROVIDER(id), {

// Line ~XX: 创建/更新 LLM 提供商
- const url = editingConfig
-   ? `http://localhost:8080/api/v1/settings/llm-providers/${editingConfig.id}`
-   : 'http://localhost:8080/api/v1/settings/llm-providers';
+ const url = editingConfig
+   ? API_ENDPOINTS.SETTINGS.LLM_PROVIDER(editingConfig.id)
+   : API_ENDPOINTS.SETTINGS.LLM_PROVIDERS;

// Line ~XX: 设置默认提供商
- await fetch(`http://localhost:8080/api/v1/settings/llm-providers/${id}/set-default`, {
+ await fetch(API_ENDPOINTS.SETTINGS.SET_DEFAULT(id), {

// Line ~XX: AI 聊天
- const response = await fetch('http://localhost:8080/api/v1/ai/chat', {
+ const response = await fetch(API_ENDPOINTS.AI.CHAT, {
```

### 2. GPU 页面

**文件**: `web/src/app/dashboard/gpu/page.tsx`

```typescript
// ❌ 旧代码
const response = await fetch('http://localhost:8080/api/gpu/nodes');

// ✅ 新代码
import { API_ENDPOINTS } from '@/config/api';
const response = await fetch(API_ENDPOINTS.GPU.NODES);
```

### 3. Workflow DAG 页面

**文件**: `web/src/app/dashboard/workflows/[id]/dag/page.tsx`

```typescript
// ❌ 旧代码
const WORKFLOW_API_URL = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';

// ✅ 新代码
import { API_ENDPOINTS } from '@/config/api';
const workflowUrl = API_ENDPOINTS.WORKFLOWS.DAG(id);
```

### 4. Workflows 列表页面

**文件**: `web/src/app/dashboard/workflows/page.tsx`

```typescript
// ❌ 旧代码
const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';

// ✅ 新代码
import { API_ENDPOINTS } from '@/config/api';
// 使用 API_ENDPOINTS.WORKFLOWS.*
```

---

## 迁移步骤

### 步骤 1: 更新导入

在每个需要修改的文件顶部添加:

```typescript
import { API_ENDPOINTS, getApiUrl } from '@/config/api';
```

### 步骤 2: 替换硬编码 URL

使用以下模式替换:

**模式 1: 简单端点**
```typescript
// 之前
await fetch('http://localhost:8080/api/v1/auth/login')

// 之后
await fetch(API_ENDPOINTS.AUTH.LOGIN)
```

**模式 2: 动态端点 (带 ID)**
```typescript
// 之前
await fetch(`http://localhost:8080/api/v1/workflows/${id}`)

// 之后
await fetch(API_ENDPOINTS.WORKFLOWS.GET(id))
```

**模式 3: 自定义路径**
```typescript
// 之前
await fetch('http://localhost:8080/api/v1/custom/endpoint')

// 之后
await fetch(getApiUrl('custom/endpoint'))
```

### 步骤 3: 删除环境变量引用

删除对以下环境变量的引用:
- `NEXT_PUBLIC_WORKFLOW_API_URL`
- `NEXT_PUBLIC_AI_GATEWAY_URL`

全部使用 `API_BASE_URL` (从 `@/config/api` 导入)

### 步骤 4: 测试

```bash
# 1. 启动 API Gateway
cd cmd/api-gateway
go run main.go

# 2. 启动前端
cd web
npm run dev

# 3. 测试所有功能
# - 登录/登出
# - GPU 节点列表
# - Workflow 列表
# - LLM 设置
```

---

## 请求流程

### 之前 (直接调用服务)

```
Frontend (localhost:3000)
  ↓
  ├─→ Auth Service (localhost:8081)
  ├─→ Workflow Service (localhost:8080)
  └─→ AI Gateway (localhost:8090)

问题:
- 前端需要知道所有服务的地址
- 跨域请求需要每个服务配置 CORS
- 部署复杂,需要配置多个 URL
```

### 之后 (通过 API Gateway)

```
Frontend (localhost:3000)
  ↓
API Gateway (localhost:8000)
  ↓
  ├─→ /api/v1/auth/* → Auth Service (8081)
  ├─→ /api/v1/workflows/* → Workflow Service (8080)
  ├─→ /api/v1/ai/* → AI Gateway (8090)
  └─→ /api/v1/gpu/* → GPU Service (8082)

优势:
✅ 前端只需要知道 API Gateway 地址
✅ CORS 只需在 Gateway 配置一次
✅ 部署简单,只需修改一个环境变量
✅ 易于添加认证、限流、缓存等功能
```

---

## 环境配置

### 开发环境

```bash
# web/.env.local
NEXT_PUBLIC_API_URL=http://localhost:8000
NEXT_PUBLIC_DEV_MODE=true
```

### 生产环境

```bash
# web/.env.production
NEXT_PUBLIC_API_URL=https://api.cogninexus.com
NEXT_PUBLIC_DEV_MODE=false
```

### Kubernetes 部署

```yaml
# Frontend Deployment ConfigMap
apiVersion: v1
kind: ConfigMap
metadata:
  name: frontend-config
  namespace: cogninexus-prod
data:
  NEXT_PUBLIC_API_URL: "http://api-gateway.cogninexus-prod.svc.cluster.local:8000"
```

---

## 验证清单

部署后验证所有功能:

- [ ] **认证功能**
  - [ ] 用户登录
  - [ ] 用户注册
  - [ ] Token 刷新
  - [ ] 用户登出

- [ ] **GPU 管理**
  - [ ] 查看 GPU 节点列表
  - [ ] 查看 GPU 详情
  - [ ] GPU 分配/释放

- [ ] **Workflow 管理**
  - [ ] 查看 workflow 列表
  - [ ] 创建新 workflow
  - [ ] 查看 workflow DAG
  - [ ] 执行 workflow
  - [ ] 删除 workflow

- [ ] **LLM 设置**
  - [ ] 查看 LLM 提供商列表
  - [ ] 添加 LLM 提供商
  - [ ] 编辑 LLM 提供商
  - [ ] 删除 LLM 提供商
  - [ ] 设置默认提供商
  - [ ] 测试 AI 聊天

- [ ] **Dashboard**
  - [ ] 查看统计数据
  - [ ] 查看作业列表

---

## 故障排查

### 问题 1: 无法连接到 API

**症状**:
```
Failed to fetch
ERR_CONNECTION_REFUSED
```

**检查**:
```bash
# 1. 确认 API Gateway 正在运行
curl http://localhost:8000/health

# 2. 检查前端环境变量
cat web/.env.local | grep API_URL

# 3. 检查浏览器控制台网络请求
# 确保请求发送到 localhost:8000 而不是 8080
```

### 问题 2: CORS 错误

**症状**:
```
Access to fetch at 'http://localhost:8000/api/v1/auth/login'
from origin 'http://localhost:3000' has been blocked by CORS policy
```

**解决**:

API Gateway 的 CORS 配置应该包含前端地址:

```go
// cmd/api-gateway/main.go
router.Use(middleware.CORSMiddleware())

// pkg/middleware/cors.go
func CORSMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
        c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }

        c.Next()
    }
}
```

### 问题 3: 404 Not Found

**症状**:
```
GET http://localhost:8000/api/v1/workflows 404 (Not Found)
```

**检查**:

1. 确认 Gateway 路由配置:
```bash
cat configs/gateway-routes.yaml | grep workflows
```

2. 确认后端服务正在运行:
```bash
curl http://localhost:8080/health  # Workflow Service
```

3. 测试 Gateway 路由:
```bash
curl http://localhost:8000/api/v1/workflows/health
```

---

## 总结

### 完成的工作 ✅

1. ✅ 更新 `web/src/services/api.ts` - API 客户端基础 URL
2. ✅ 更新 `web/.env.local` - 环境变量配置
3. ✅ 创建 `web/src/config/api.ts` - 统一 API 配置

### 待完成的工作 ⏳

以下文件需要手动更新以使用新的 API 配置:

1. ⏳ `web/src/app/dashboard/settings/llm/page.tsx`
2. ⏳ `web/src/app/dashboard/gpu/page.tsx`
3. ⏳ `web/src/app/dashboard/workflows/[id]/dag/page.tsx`
4. ⏳ `web/src/app/dashboard/workflows/page.tsx`

### 建议

**立即执行**:
1. 启动 API Gateway: `./scripts/start-api-gateway.sh`
2. 启动前端: `cd web && npm run dev`
3. 测试基本功能 (登录、查看页面)

**后续优化**:
1. 更新所有包含硬编码 URL 的页面
2. 添加 API 请求错误处理
3. 添加请求重试机制
4. 实现请求缓存

---

**文档版本**: 1.0
**作者**: Claude Code
**日期**: 2026-05-05
**状态**: ✅ 核心配置已完成,部分页面待更新

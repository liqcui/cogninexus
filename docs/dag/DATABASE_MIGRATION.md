# 数据库统一迁移指南

**日期**: 2026-05-05
**版本**: 1.0.0
**状态**: ✅ 完成

## 概述

CogniNexus已将所有workflow相关功能统一迁移到**`cogninexus`数据库**。

之前的`workflow_db`数据库仅用于开发测试，现已废弃。所有生产环境和新部署应使用`cogninexus`数据库。

## 数据库架构

### cogninexus 数据库（统一数据库）

包含所有CogniNexus功能的表：

```
用户和认证:
  - users
  - roles
  - permissions
  - user_roles

GPU资源管理:
  - gpu_pools
  - gpu_allocations
  - nodes

工作流相关:
  - workflows                             -- 工作流主表
  - workflow_templates                    -- 工作流模板
  - workflow_step_definitions             -- 步骤定义
  - workflow_analysis_results             -- AI分析结果
  - workflow_standards_comparisons        -- 标准对比
  - workflow_optimization_suggestions     -- 优化建议

其他:
  - audit_logs
  - settings
```

## 配置更新清单

以下文件已更新为使用`cogninexus`数据库：

### ✅ 配置文件

- [x] `configs/config.yaml` - 主配置文件
  ```yaml
  database:
    dbname: "cogninexus"  # 从 workflow_db 改为 cogninexus
  ```

### ✅ 启动脚本

- [x] `start-workflow-service-ollama.sh`
  ```bash
  export COGNINEXUS_DB_NAME="cogninexus"  # 从 workflow_db 改为 cogninexus
  ```

- [x] `start-workflow-fixed.sh`
  ```bash
  export COGNINEXUS_DB_NAME="cogninexus"
  ```

- [x] `scripts/start-all-services.sh`
  ```bash
  env DB_NAME=cogninexus DB_PASSWORD="" /tmp/cogninexus-bin/dashboard-service
  ```

- [x] `scripts/start-dag-dev.sh`
  ```bash
  DB_NAME=${COGNINEXUS_DB_NAME:-cogninexus}
  ```

### ✅ 数据库脚本

- [x] `scripts/apply-migrations.sh`
  ```bash
  DB_NAME=${DB_NAME:-cogninexus}
  ```

- [x] `scripts/cleanup-data.sh`
  ```bash
  DB_NAME="${COGNINEXUS_DB_NAME:-cogninexus}"
  ```

- [x] `scripts/seed-data.sh`
  ```bash
  DB_NAME="${COGNINEXUS_DB_NAME:-cogninexus}"
  ```

### ✅ 部署SQL

- [x] `migrations/DEPLOY_PRODUCTION.sql`
  ```sql
  -- Example:
  --   psql -h localhost -p 5432 -U postgres -d cogninexus -f migrations/DEPLOY_PRODUCTION.sql
  ```

### ✅ 文档

- [x] `docs/dag/DEPLOYMENT_VERIFICATION.md` - 所有workflow_db引用已更新为cogninexus
- [x] `docs/dag/DATABASE_MIGRATION.md` - 本文档

## 迁移步骤（如果从workflow_db迁移）

如果您之前使用`workflow_db`数据库，请按以下步骤迁移：

### 方案1: 重新部署（推荐用于开发环境）

最简单的方法是在`cogninexus`数据库中重新运行迁移：

```bash
# 1. 确保PostgreSQL可访问
kubectl port-forward -n cogninexus svc/postgresql 5432:5432

# 2. 运行生产部署SQL
psql -h localhost -p 5432 -U postgres -d cogninexus -f migrations/DEPLOY_PRODUCTION.sql

# 3. 验证表已创建
psql -h localhost -p 5432 -U postgres -d cogninexus -c "\dt workflow*"

# 4. 验证数据正确
psql -h localhost -p 5432 -U postgres -d cogninexus -c "SELECT COUNT(*) FROM workflow_step_definitions;"
```

预期输出：
```
 count
-------
     7
(1 行记录)
```

### 方案2: 数据迁移（用于生产环境有数据需要保留）

如果`workflow_db`中有重要数据需要迁移：

```bash
# 1. 导出workflow_db的数据
pg_dump -h localhost -p 5432 -U postgres \
  -t workflows \
  -t workflow_templates \
  -t workflow_step_definitions \
  -t workflow_analysis_results \
  -t workflow_standards_comparisons \
  -t workflow_optimization_suggestions \
  --data-only \
  --column-inserts \
  workflow_db > /tmp/workflow_data.sql

# 2. 在cogninexus数据库中运行表结构迁移
psql -h localhost -p 5432 -U postgres -d cogninexus -f migrations/DEPLOY_PRODUCTION.sql

# 3. 导入数据到cogninexus
psql -h localhost -p 5432 -U postgres -d cogninexus -f /tmp/workflow_data.sql

# 4. 验证数据
psql -h localhost -p 5432 -U postgres -d cogninexus -c "
  SELECT
    'workflows' as table_name, COUNT(*) as count FROM workflows
  UNION ALL
  SELECT 'workflow_step_definitions', COUNT(*) FROM workflow_step_definitions;
"
```

### 方案3: 保持两个数据库（不推荐）

如果必须保持`workflow_db`用于测试，可以修改环境变量：

```bash
# 使用workflow_db（仅用于测试）
export COGNINEXUS_DB_NAME="workflow_db"

# 使用cogninexus（生产推荐）
export COGNINEXUS_DB_NAME="cogninexus"
```

**注意**: 此方案不推荐，会导致配置混乱。

## 验证迁移成功

运行以下命令验证迁移成功：

```bash
# 1. 检查数据库连接
psql -h localhost -p 5432 -U postgres -d cogninexus -c "SELECT current_database();"

# 2. 检查workflow表存在
psql -h localhost -p 5432 -U postgres -d cogninexus -c "\dt workflow*"

# 3. 检查预设步骤定义
psql -h localhost -p 5432 -U postgres -d cogninexus -c "
  SELECT name, icon, category, is_custom
  FROM workflow_step_definitions
  ORDER BY category, name;
"

# 4. 启动workflow-service并测试
go run cmd/workflow-service/main.go &
sleep 3

# 5. 测试API
curl http://localhost:8081/api/v1/workflow/steps | jq '.steps | length'
# 应该返回: 7

# 6. 测试图标正确
curl http://localhost:8081/api/v1/workflow/steps | jq -r '.steps[] | "\(.name): \(.icon)"'
```

预期输出：
```
Model Evaluation: bar-chart
Result Collection: check-circle
Data Preprocessing: database
GPU Benchmark: dashboard
Model Performance Test: experiment
PyTorch Training: fire
TensorFlow Training: thunderbolt
```

## 环境变量配置

所有服务应使用以下环境变量：

```bash
export COGNINEXUS_DB_HOST="localhost"
export COGNINEXUS_DB_PORT="5432"
export COGNINEXUS_DB_USER="postgres"
export COGNINEXUS_DB_PASSWORD="your-password"
export COGNINEXUS_DB_NAME="cogninexus"          # 统一使用cogninexus
export COGNINEXUS_DB_SSL_MODE="disable"
```

## 常见问题

### Q1: 为什么要统一到cogninexus数据库？

**A**:
- 简化部署配置，避免多数据库管理
- 统一数据访问，便于跨服务查询
- 减少连接池资源消耗
- 符合单体数据库架构（未来可分片扩展）

### Q2: workflow_db数据库还需要保留吗？

**A**:
- **开发环境**: 可以删除，不再需要
- **生产环境**: 如果有重要数据，请先迁移再删除

### Q3: 如何删除workflow_db数据库？

**A**:
```bash
# 确保没有服务连接到workflow_db
psql -h localhost -p 5432 -U postgres -c "
  SELECT pg_terminate_backend(pid)
  FROM pg_stat_activity
  WHERE datname = 'workflow_db';
"

# 删除数据库
psql -h localhost -p 5432 -U postgres -c "DROP DATABASE workflow_db;"
```

**警告**: 删除前请确保已完成数据迁移！

### Q4: 迁移后API返回空数据怎么办？

**A**:
1. 检查服务配置的数据库名称
   ```bash
   ps aux | grep workflow-service
   ```
2. 检查环境变量
   ```bash
   echo $COGNINEXUS_DB_NAME
   ```
3. 重启服务
   ```bash
   pkill workflow-service
   go run cmd/workflow-service/main.go
   ```

### Q5: 如何验证服务连接到正确的数据库？

**A**:
查看日志中的数据库连接信息：
```bash
tail -f /tmp/workflow-service.log | grep -i database
```

预期输出：
```json
{"level":"info","msg":"PostgreSQL connection established","database":"cogninexus"}
```

## 回滚步骤（如果需要）

如果迁移后出现问题，可以临时回滚：

```bash
# 1. 停止所有服务
pkill workflow-service
pkill dashboard-service

# 2. 临时切换回workflow_db
export COGNINEXUS_DB_NAME="workflow_db"

# 3. 重启服务
go run cmd/workflow-service/main.go

# 4. 查看日志确认连接到workflow_db
tail -f /tmp/workflow-service.log
```

**注意**: 这只是临时措施，应尽快解决问题并重新迁移到cogninexus。

## 迁移时间线

- **2026-05-05 之前**: 开发测试使用`workflow_db`
- **2026-05-05**: 统一迁移到`cogninexus`数据库
- **2026-05-05 之后**: 所有新部署必须使用`cogninexus`

## 相关文档

- [生产部署验证](./DEPLOYMENT_VERIFICATION.md)
- [环境配置](./SETUP.md)
- [快速开始](./WORKFLOW_DAG_QUICKSTART.md)

## 支持

如有问题，请查看：
1. 本文档的"常见问题"部分
2. [SETUP.md](./SETUP.md) 故障排查部分
3. [GitHub Issues](https://github.com/liqcui/cogninexus/issues)

---

**最后更新**: 2026-05-05
**维护者**: CogniNexus Team
**状态**: ✅ 迁移完成

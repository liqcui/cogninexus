# CogniNexus Database Migration Guide

## 概述

本项目使用版本化的SQL migration文件来管理数据库schema的演进。所有migration文件位于 `migrations/` 目录。

## Migration 文件列表

### 001_init_schema (初始Schema)
**日期**: 2026-05-04
**状态**: ✅ 已应用

**创建的表**:
- `tenants` - 租户表
- `users` - 用户表
- `roles` - 角色表
- `permissions` - 权限表
- `role_permissions` - 角色权限映射
- `user_roles` - 用户角色映射
- `gpu_nodes` - GPU节点表
- `gpus` - GPU设备表
- `gpu_pools` - GPU资源池表
- `jobs` - 任务表
- `workflows` - 工作流表（基础版本）
- `workflow_templates` - 工作流模板表（基础版本）
- `billing_records` - 计费记录表
- `bills` - 账单表
- `audit_logs` - 审计日志表
- `api_keys` - API密钥表

**workflows 表结构** (初始版本):
```sql
CREATE TABLE workflows (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    tenant_id UUID NOT NULL,
    user_id UUID NOT NULL,
    argo_workflow_name VARCHAR(255),
    argo_namespace VARCHAR(255),
    status VARCHAR(32) DEFAULT 'pending',
    spec JSONB NOT NULL,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP
);
```

### 002_llm_providers (LLM提供商配置)
**日期**: 2026-05-04
**状态**: ✅ 已应用

**创建的表**:
- `llm_providers` - LLM提供商配置表

**功能**:
- 支持多个LLM提供商(OpenAI, Anthropic, DeepSeek, Ollama等)
- 存储API密钥、模型配置、超时设置等
- 支持设置默认提供商

### 003_workflow_template_enhancements (工作流模板增强)
**日期**: 2026-05-05
**状态**: ✅ 已应用

**修改的表**:
- `workflow_templates` - 添加向导和目录支持

**新增字段**:
```sql
ALTER TABLE workflow_templates ADD COLUMN:
- category VARCHAR(64) - 模板分类
- type VARCHAR(64) - 模板类型
- version VARCHAR(32) - 版本号
- author VARCHAR(255) - 作者
- tags TEXT[] - 标签数组
- icon VARCHAR(64) - 图标
- color VARCHAR(16) - 颜色
- gpu_required BOOLEAN - 是否需要GPU
- privileged_required BOOLEAN - 是否需要特权模式
- estimated_duration_minutes INTEGER - 预计执行时间
- is_builtin BOOLEAN - 是否内置模板
- display_order INTEGER - 显示顺序
- wizard_config JSONB - 向导配置
- ui_config JSONB - UI配置
- parameters JSONB - 参数定义
```

**新增索引**:
- `idx_workflow_templates_category` - 分类索引
- `idx_workflow_templates_is_builtin` - 内置模板索引
- `idx_workflow_templates_tags` - 标签GIN索引

### 004_add_workflow_fields (工作流字段增强)
**日期**: 2026-05-05
**状态**: ✅ 已应用

**修改的表**:
- `workflows` - 添加模板引用和参数支持

**新增字段**:
```sql
ALTER TABLE workflows ADD COLUMN:
- template_id VARCHAR(255) - 模板ID引用
- parameters JSONB - 工作流参数
```

**新增索引**:
- `idx_workflows_template_id` - 模板ID索引
- `idx_workflows_parameters` - 参数GIN索引

**用途**:
- 支持工作流向导功能
- 记录工作流来源模板
- 存储工作流运行时参数
- 支持闭环分析和报告生成

## Migration 应用顺序

所有migration必须按照数字顺序依次应用：

```
001_init_schema
  ↓
002_llm_providers
  ↓
003_workflow_template_enhancements
  ↓
004_add_workflow_fields
```

## 如何应用Migration

### 方法1: 手动应用（推荐用于生产环境）

```bash
# 1. 连接到数据库
PGPASSWORD=your_password psql -h hostname -p 5432 -U postgres -d workflow_db

# 2. 按顺序应用migration
\i migrations/001_init_schema.up.sql
\i migrations/002_llm_providers.up.sql
\i migrations/003_workflow_template_enhancements.up.sql
\i migrations/004_add_workflow_fields.up.sql

# 3. 验证
\dt  -- 查看所有表
\d workflows  -- 查看workflows表结构
```

### 方法2: 使用脚本应用

```bash
# 创建应用脚本
cat > apply-migrations.sh << 'EOF'
#!/bin/bash
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_NAME=${DB_NAME:-workflow_db}
DB_PASSWORD=${DB_PASSWORD:-postgres}

for migration in migrations/*_*.up.sql; do
    echo "Applying $migration..."
    PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f $migration
    if [ $? -eq 0 ]; then
        echo "✅ $migration applied successfully"
    else
        echo "❌ Failed to apply $migration"
        exit 1
    fi
done

echo "✅ All migrations applied successfully"
EOF

chmod +x apply-migrations.sh

# 运行脚本
./apply-migrations.sh
```

### 方法3: Kubernetes部署时应用

```yaml
# k8s/postgresql-init-job.yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: postgresql-migrations
  namespace: postgresql
spec:
  template:
    spec:
      initContainers:
      - name: wait-for-postgres
        image: postgres:15
        command: ['sh', '-c', 'until pg_isready -h postgresql -p 5432; do sleep 2; done']
      containers:
      - name: apply-migrations
        image: postgres:15
        env:
        - name: PGHOST
          value: postgresql
        - name: PGDATABASE
          value: workflow_db
        - name: PGUSER
          value: postgres
        - name: PGPASSWORD
          valueFrom:
            secretKeyRef:
              name: postgresql-secret
              key: password
        volumeMounts:
        - name: migrations
          mountPath: /migrations
        command:
        - /bin/bash
        - -c
        - |
          for f in /migrations/*_*.up.sql; do
            echo "Applying $f..."
            psql -f $f
          done
      volumes:
      - name: migrations
        configMap:
          name: postgresql-migrations
      restartPolicy: OnFailure
```

## 如何回滚Migration

如果需要回滚某个migration：

```bash
# 回滚最新的migration (004)
PGPASSWORD=postgres psql -h localhost -p 5432 -U postgres -d workflow_db \
  -f migrations/004_add_workflow_fields.down.sql

# 回滚到指定版本（例如回滚到002）
PGPASSWORD=postgres psql -h localhost -p 5432 -U postgres -d workflow_db \
  -f migrations/004_add_workflow_fields.down.sql
PGPASSWORD=postgres psql -h localhost -p 5432 -U postgres -d workflow_db \
  -f migrations/003_workflow_template_enhancements.down.sql
```

**警告**: 回滚可能导致数据丢失！仅在必要时使用。

## 验证Migration状态

### 检查所有表

```sql
-- 列出所有表
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'public'
ORDER BY table_name;
```

### 检查workflows表结构

```sql
-- 查看完整表结构
\d workflows

-- 检查特定列是否存在
SELECT column_name, data_type, is_nullable, column_default
FROM information_schema.columns
WHERE table_name = 'workflows'
ORDER BY ordinal_position;
```

### 检查索引

```sql
-- 查看workflows表的所有索引
SELECT indexname, indexdef
FROM pg_indexes
WHERE tablename = 'workflows';
```

## 常见问题

### Q: Migration失败了怎么办？

**A**:
1. 检查错误消息
2. 确认前置migration已经应用
3. 检查数据库权限
4. 如果是重复应用，使用`IF NOT EXISTS`语法（已包含在migration中）

### Q: 如何在已有数据库上应用Migration？

**A**:
1. 先备份数据库：`pg_dump workflow_db > backup.sql`
2. 检查哪些migration已应用：查看表结构
3. 只应用缺失的migration
4. 验证数据完整性

### Q: 生产环境如何安全应用Migration？

**A**:
1. 在staging环境先测试
2. 创建数据库备份
3. 在维护窗口期间应用
4. 准备回滚计划
5. 应用后验证应用功能

### Q: 如何创建新的Migration？

**A**:
1. 确定migration编号（当前最大+1）
2. 创建up和down文件：
   ```bash
   touch migrations/005_your_migration_name.up.sql
   touch migrations/005_your_migration_name.down.sql
   ```
3. 编写SQL语句（使用`IF NOT EXISTS`确保幂等性）
4. 在开发环境测试
5. 测试回滚（down.sql）
6. 提交到版本控制

## Migration最佳实践

### 1. 幂等性

所有migration应该是幂等的，可以安全地重复执行：

```sql
-- ✅ 好的做法
ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS template_id VARCHAR(255);

CREATE INDEX IF NOT EXISTS idx_workflows_template_id
ON workflows(template_id);

-- ❌ 不好的做法（重复执行会失败）
ALTER TABLE workflows
ADD COLUMN template_id VARCHAR(255);
```

### 2. 向后兼容

尽可能保持向后兼容：

```sql
-- ✅ 添加可选列（有默认值）
ALTER TABLE workflows
ADD COLUMN IF NOT EXISTS parameters JSONB DEFAULT '{}'::jsonb;

-- ⚠️ 添加必填列（需要数据迁移）
-- 分两步：先添加可选列，填充数据后再设置NOT NULL
```

### 3. 事务性

将相关的修改放在同一个migration中：

```sql
BEGIN;

ALTER TABLE workflows ADD COLUMN template_id VARCHAR(255);
CREATE INDEX idx_workflows_template_id ON workflows(template_id);
COMMENT ON COLUMN workflows.template_id IS 'Template reference';

COMMIT;
```

### 4. 文档化

每个migration都应该有清晰的注释：

```sql
-- Migration 004: Add workflow wizard support
-- Date: 2026-05-05
-- Purpose: Enable workflow creation via wizard with template reference
-- Dependencies: Requires 003_workflow_template_enhancements

-- Add template reference
ALTER TABLE workflows...
```

## 相关文档

- [Database Schema Documentation](DATABASE_SCHEMA.md)
- [Deployment Guide](DEPLOYMENT_GUIDE.md)
- [Workflow Wizard Fix](WORKFLOW_WIZARD_FIX_COMPLETE.md)

## 维护日志

| 日期 | Migration | 修改内容 | 应用者 |
|------|-----------|----------|--------|
| 2026-05-04 | 001 | 初始schema | System |
| 2026-05-04 | 002 | LLM providers | System |
| 2026-05-05 | 003 | Workflow template enhancements | System |
| 2026-05-05 | 004 | Workflow fields (template_id, parameters) | System |

---

**最后更新**: 2026-05-05
**当前版本**: 004
**状态**: ✅ 所有migration已验证

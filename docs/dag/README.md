# Workflow DAG Documentation

## 📚 文档索引

本目录包含CogniNexus工作流DAG功能的完整文档。

### 文档列表

1. **[DATABASE_MIGRATION.md](./DATABASE_MIGRATION.md)** - 🗄️ 数据库统一迁移指南
   - 数据库统一说明（cogninexus）
   - 配置文件更新清单
   - 迁移步骤（从workflow_db）
   - 验证和回滚

2. **[DEPLOYMENT_VERIFICATION.md](./DEPLOYMENT_VERIFICATION.md)** - 🚀 生产部署验证
   - 部署SQL状态检查
   - 生产就绪清单
   - 部署指令
   - 验证步骤

3. **[SETUP.md](./SETUP.md)** - 环境配置与问题排查
   - 前端API连接配置
   - PostgreSQL in Kubernetes配置
   - 端口转发设置
   - 常见错误排查

4. **[WORKFLOW_DAG_QUICKSTART.md](./WORKFLOW_DAG_QUICKSTART.md)** - 5分钟快速上手
   - 第一个工作流创建
   - 并行工作流示例
   - 工作流监控
   - 快速故障排查

5. **[WORKFLOW_DAG_GUIDE.md](./WORKFLOW_DAG_GUIDE.md)** - 完整功能指南
   - 功能特性详解
   - 架构设计
   - API参考
   - 最佳实践

6. **[WORKFLOW_DAG_IMPLEMENTATION.md](./WORKFLOW_DAG_IMPLEMENTATION.md)** - 实现文档
   - 已完成功能清单
   - 文件结构
   - 数据库设计
   - 技术栈详解

7. **[BUGFIXES.md](./BUGFIXES.md)** - 错误修复记录 (v1.0)
   - 已修复问题列表
   - 解决方案说明
   - 预防措施

8. **[BUGFIXES_V2.md](./BUGFIXES_V2.md)** - 🔧 错误修复记录 (v2.0)
   - 数据库Schema修复
   - API端点修复
   - 删除步骤UI实现
   - 迁移和回滚指南

9. **[CHANGES.md](./CHANGES.md)** - 变更日志
   - 功能更新记录
   - 版本历史

10. **[DAG_ENHANCEMENTS.md](./DAG_ENHANCEMENTS.md)** - 🎨 DAG功能增强 (v2.0)
   - 自定义步骤创建
   - 工作流模板加载
   - 从Workflow加载DAG
   - 增强的可视化效果

11. **[DAG_FEATURES_TEST.md](./DAG_FEATURES_TEST.md)** - 🧪 功能测试指南
    - 测试步骤
    - 验证清单
    - 常见问题排查

## 🚀 快速开始

### 一键启动开发环境

```bash
# 启动所有服务（PostgreSQL、Workflow Service、Frontend）
./scripts/start-dag-dev.sh

# 停止所有服务
./scripts/stop-dag-dev.sh
```

启动脚本会自动：
- ✅ 从Kubernetes转发PostgreSQL端口
- ✅ 启动workflow-service (端口8081)
- ✅ 启动前端 (端口3000)
- ✅ 配置正确的环境变量
- ✅ 验证数据库连接

### 手动启动

如果需要手动控制每个服务：

```bash
# 终端1: PostgreSQL端口转发
kubectl port-forward svc/postgresql 5432:5432 -n cogninexus

# 终端2: 启动workflow-service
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

## 📋 环境检查清单

启动前确保：

- [ ] Kubernetes集群可访问
- [ ] PostgreSQL已部署在Kubernetes
- [ ] kubectl配置正确
- [ ] Go 1.22+ 已安装
- [ ] Node.js 18+ 已安装
- [ ] 端口5432、8081、3000未被占用

验证命令：
```bash
# 检查Kubernetes
kubectl get pods -n cogninexus | grep postgres

# 检查Go
go version

# 检查Node.js
node --version

# 检查端口
lsof -i :5432,8081,3000
```

## 🔧 配置说明

### 前端配置

文件: `web/.env.development.local`
```bash
NEXT_PUBLIC_API_URL=http://localhost:8081
NEXT_PUBLIC_DEV_MODE=true
```

### 后端配置

环境变量：
```bash
COGNINEXUS_DB_HOST=localhost
COGNINEXUS_DB_PORT=5432
COGNINEXUS_DB_USER=postgres
COGNINEXUS_DB_PASSWORD=your-password
COGNINEXUS_DB_NAME=cogninexus
COGNINEXUS_DEVELOPMENT_MODE=true
```

或配置文件: `config/workflow-service.yaml`
```yaml
database:
  host: localhost
  port: 5432
  user: postgres
  password: your-password
  dbname: cogninexus
  sslmode: disable
```

## 🎯 访问地址

启动成功后访问：

- **工作流创建**: http://localhost:3000/dashboard/workflows
- **DAG编辑器**: http://localhost:3000/dashboard/workflows （点击"DAG编辑器"标签）
- **监控页面**: http://localhost:3000/dashboard/workflows/monitor
- **API健康检查**: http://localhost:8081/health
- **步骤列表API**: http://localhost:8081/api/v1/workflow/steps

## 📊 数据库表

DAG功能使用以下表：

```sql
workflow_step_definitions          -- 步骤定义
workflow_analysis_results          -- 分析结果
workflow_standards_comparisons     -- 标准对比
workflow_optimization_suggestions  -- 优化建议
workflows                          -- 工作流记录
```

查看表：
```bash
kubectl port-forward svc/postgresql 5432:5432 -n cogninexus &
psql -h localhost -p 5432 -U postgres -d cogninexus -c "\dt workflow*"
```

运行迁移：
```bash
psql -h localhost -p 5432 -U postgres -d cogninexus -f migrations/005_workflow_dag_enhancements.up.sql
```

## 🐛 常见问题

### 问题1: "Failed to load steps: Network Error"

**原因**: 前端无法连接到workflow-service

**解决**:
```bash
# 1. 检查workflow-service是否运行
curl http://localhost:8081/health

# 2. 检查前端环境变量
cat web/.env.development.local

# 3. 确保配置为: NEXT_PUBLIC_API_URL=http://localhost:8081
```

### 问题2: "Database connection failed"

**原因**: 无法连接到PostgreSQL

**解决**:
```bash
# 1. 检查端口转发
lsof -i :5432

# 2. 如果没有，启动端口转发
kubectl port-forward svc/postgresql 5432:5432 -n cogninexus

# 3. 测试连接
psql -h localhost -p 5432 -U postgres -c "SELECT 1;"
```

### 问题3: 端口被占用

**解决**:
```bash
# 查看占用端口的进程
lsof -i :8081

# 停止进程
lsof -ti:8081 | xargs kill -9

# 或使用停止脚本
./scripts/stop-dag-dev.sh
```

详细排查指南请查看 [SETUP.md](./SETUP.md)

## 📖 学习路径

**初学者** (第一次使用):
1. 阅读 [WORKFLOW_DAG_QUICKSTART.md](./WORKFLOW_DAG_QUICKSTART.md)
2. 运行 `./scripts/start-dag-dev.sh`
3. 创建第一个简单工作流
4. 查看监控页面观察执行状态

**进阶用户** (熟悉基础功能):
1. 阅读 [WORKFLOW_DAG_GUIDE.md](./WORKFLOW_DAG_GUIDE.md)
2. 创建并行工作流
3. 配置节点参数
4. 查看节点日志
5. 使用分析功能

**开发者** (需要扩展功能):
1. 阅读 [WORKFLOW_DAG_IMPLEMENTATION.md](./WORKFLOW_DAG_IMPLEMENTATION.md)
2. 了解架构设计
3. 查看API文档
4. 参考代码结构
5. 自定义步骤定义

**运维人员** (部署到生产):
1. **首先阅读** [DEPLOYMENT_VERIFICATION.md](./DEPLOYMENT_VERIFICATION.md) - 生产就绪检查
2. 运行生产部署SQL: `migrations/DEPLOY_PRODUCTION.sql`
3. 阅读 [SETUP.md](./SETUP.md) - 环境配置
4. 配置Kubernetes资源
5. 设置数据库连接
6. 配置监控告警
7. 备份和恢复策略

## 🔗 相关资源

### 内部文档
- [项目主README](../../README.md)
- [API文档](../api/README.md)
- [部署指南](../deployment/README.md)

### 外部文档
- [Argo Workflows](https://argoproj.github.io/argo-workflows/)
- [React Flow](https://reactflow.dev/)
- [Kubernetes](https://kubernetes.io/docs/)
- [PostgreSQL](https://www.postgresql.org/docs/)

## 📝 贡献指南

发现文档错误或需要补充？

1. 提交Issue描述问题
2. 或直接提交PR更新文档
3. 文档使用Markdown格式
4. 保持与现有风格一致

## 📞 获取帮助

- **Bug报告**: [GitHub Issues](https://github.com/liqcui/cogninexus/issues)
- **功能请求**: [GitHub Discussions](https://github.com/liqcui/cogninexus/discussions)
- **问题排查**: 查看 [SETUP.md](./SETUP.md) 常见问题部分

---

**文档版本**: v1.0.0
**最后更新**: 2026-05-05
**维护者**: CogniNexus Team

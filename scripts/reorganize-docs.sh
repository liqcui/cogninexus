#!/bin/bash

# CogniNexus 文档重组脚本
# 将临时文档归档，保持永久文档结构清晰

set -e

DOCS_ROOT="/Users/liqcui/goproject/github.com/liqcui/cogninexus/docs"
ARCHIVE_ROOT="${DOCS_ROOT}/archive"

echo "🗂️  开始重组CogniNexus文档..."
echo

# 创建归档目录结构
echo "📁 创建归档目录..."
mkdir -p "${ARCHIVE_ROOT}/checkpoints"
mkdir -p "${ARCHIVE_ROOT}/phases"
mkdir -p "${ARCHIVE_ROOT}/sessions"
mkdir -p "${ARCHIVE_ROOT}/implementations"
mkdir -p "${ARCHIVE_ROOT}/database"
mkdir -p "${ARCHIVE_ROOT}/deployment"
mkdir -p "${ARCHIVE_ROOT}/workflows"
mkdir -p "${ARCHIVE_ROOT}/misc"

# 统计
total_moved=0

# 移动检查点文档
echo
echo "📌 移动检查点文档..."
find "${DOCS_ROOT}" -maxdepth 1 -name "CHECKPOINT-*.md" -o -name "*checkpoint*.md" | while read file; do
    if [ -f "$file" ]; then
        mv "$file" "${ARCHIVE_ROOT}/checkpoints/"
        echo "  ✓ $(basename "$file")"
        ((total_moved++))
    fi
done

# 移动阶段文档
echo
echo "🔢 移动阶段文档..."
find "${DOCS_ROOT}" -maxdepth 1 -name "PHASE*.md" -o -name "*phase*.md" | while read file; do
    if [ -f "$file" ]; then
        mv "$file" "${ARCHIVE_ROOT}/phases/"
        echo "  ✓ $(basename "$file")"
        ((total_moved++))
    fi
done

# 移动会话总结文档
echo
echo "💬 移动会话总结文档..."
for pattern in "*SESSION*.md" "*_COMPLETE.md" "*SUMMARY*.md"; do
    find "${DOCS_ROOT}" -maxdepth 1 -name "$pattern" | while read file; do
        if [ -f "$file" ]; then
            mv "$file" "${ARCHIVE_ROOT}/sessions/"
            echo "  ✓ $(basename "$file")"
            ((total_moved++))
        fi
    done
done

# 移动数据库相关文档
echo
echo "🗄️  移动数据库相关文档..."
for pattern in "DATABASE_*.md" "*MIGRATION*.md" "*SCHEMA*.md"; do
    find "${DOCS_ROOT}" -maxdepth 1 -name "$pattern" | while read file; do
        if [ -f "$file" ]; then
            mv "$file" "${ARCHIVE_ROOT}/database/"
            echo "  ✓ $(basename "$file")"
            ((total_moved++))
        fi
    done
done

# 移动部署相关文档
echo
echo "🚀 移动部署相关文档..."
for pattern in "DEPLOYMENT_*.md" "DOCKER_*.md" "K8S_*.md" "*deployment*.md"; do
    find "${DOCS_ROOT}" -maxdepth 1 -name "$pattern" | while read file; do
        # 跳过已经在deployment/目录的文件
        if [ -f "$file" ] && [[ ! "$file" =~ ${DOCS_ROOT}/deployment/ ]]; then
            # 检查deployment/目录是否已有同名文件
            basename_file=$(basename "$file")
            if [ -f "${DOCS_ROOT}/deployment/${basename_file}" ]; then
                mv "$file" "${ARCHIVE_ROOT}/deployment/"
                echo "  ✓ $(basename "$file") (归档，deployment/已有新版)"
            else
                mv "$file" "${DOCS_ROOT}/deployment/"
                echo "  ✓ $(basename "$file") (移至deployment/)"
            fi
            ((total_moved++))
        fi
    done
done

# 移动工作流相关文档
echo
echo "⚙️  移动工作流相关文档..."
for pattern in "WORKFLOW_*.md" "DAG_*.md" "*workflow*.md"; do
    find "${DOCS_ROOT}" -maxdepth 1 -name "$pattern" | while read file; do
        # 跳过已经在dag/目录的文件
        if [ -f "$file" ] && [[ ! "$file" =~ ${DOCS_ROOT}/dag/ ]]; then
            basename_file=$(basename "$file")
            if [ -f "${DOCS_ROOT}/dag/${basename_file}" ]; then
                mv "$file" "${ARCHIVE_ROOT}/workflows/"
                echo "  ✓ $(basename "$file") (归档，dag/已有新版)"
            else
                # 检查是否是临时实现文档
                if [[ "$basename_file" =~ _IMPLEMENTATION|_FIXES|_STATUS ]]; then
                    mv "$file" "${ARCHIVE_ROOT}/implementations/"
                    echo "  ✓ $(basename "$file") (归档为实现文档)"
                else
                    mv "$file" "${DOCS_ROOT}/dag/"
                    echo "  ✓ $(basename "$file") (移至dag/)"
                fi
            fi
            ((total_moved++))
        fi
    done
done

# 移动实现相关文档
echo
echo "🛠️  移动实现相关文档..."
for pattern in "*IMPLEMENTATION*.md" "*FIXES*.md" "PURE_GO_*.md" "V2_API_*.md" "WEBUI_*.md" "*_STATUS.md"; do
    find "${DOCS_ROOT}" -maxdepth 1 -name "$pattern" | while read file; do
        if [ -f "$file" ]; then
            mv "$file" "${ARCHIVE_ROOT}/implementations/"
            echo "  ✓ $(basename "$file")"
            ((total_moved++))
        fi
    done
done

# 移动其他临时文档
echo
echo "📄 移动其他临时文档..."
for pattern in "*TODO*.md" "*NOTES*.md" "*TEMP*.md" "*.draft.md"; do
    find "${DOCS_ROOT}" -maxdepth 1 -name "$pattern" | while read file; do
        if [ -f "$file" ]; then
            mv "$file" "${ARCHIVE_ROOT}/misc/"
            echo "  ✓ $(basename "$file")"
            ((total_moved++))
        fi
    done
done

# 统计归档后的文件数量
echo
echo "📊 统计结果："
echo "  - 检查点文档: $(ls -1 "${ARCHIVE_ROOT}/checkpoints/" 2>/dev/null | wc -l | tr -d ' ')"
echo "  - 阶段文档: $(ls -1 "${ARCHIVE_ROOT}/phases/" 2>/dev/null | wc -l | tr -d ' ')"
echo "  - 会话文档: $(ls -1 "${ARCHIVE_ROOT}/sessions/" 2>/dev/null | wc -l | tr -d ' ')"
echo "  - 实现文档: $(ls -1 "${ARCHIVE_ROOT}/implementations/" 2>/dev/null | wc -l | tr -d ' ')"
echo "  - 数据库文档: $(ls -1 "${ARCHIVE_ROOT}/database/" 2>/dev/null | wc -l | tr -d ' ')"
echo "  - 部署文档: $(ls -1 "${ARCHIVE_ROOT}/deployment/" 2>/dev/null | wc -l | tr -d ' ')"
echo "  - 工作流文档: $(ls -1 "${ARCHIVE_ROOT}/workflows/" 2>/dev/null | wc -l | tr -d ' ')"
echo "  - 其他文档: $(ls -1 "${ARCHIVE_ROOT}/misc/" 2>/dev/null | wc -l | tr -d ' ')"
echo

# 统计剩余根目录文档
remaining=$(find "${DOCS_ROOT}" -maxdepth 1 -name "*.md" | wc -l | tr -d ' ')
echo "📁 根目录剩余文档: ${remaining}"

# 创建文档索引
echo
echo "📝 创建文档索引..."
cat > "${DOCS_ROOT}/README.md" << 'EOF'
# CogniNexus 文档中心

欢迎来到CogniNexus项目文档！本目录包含系统架构、API参考、部署指南等完整文档。

## 📚 文档结构

### 🏗️ 架构文档 (`architecture/`)
系统设计和架构决策
- [系统架构](architecture/SYSTEM_ARCHITECTURE.md)
- [API网关架构](architecture/API_GATEWAY_ARCHITECTURE.md)
- [代码重复分析](architecture/CODE_DUPLICATION_ANALYSIS.md)
- [Kubernetes架构](architecture/KUBERNETES_ARCHITECTURE.md)
- [服务整合分析](architecture/SERVICE_CONSOLIDATION_ANALYSIS.md)

### 📡 API文档 (`api/`)
后端API接口参考
- [Platform服务API](api/PLATFORM_SERVICE_API.md)
- [Observability服务API](api/OBSERVABILITY_SERVICE_API.md)
- [Workflow服务API](api/WORKFLOW_API.md)
- [Dashboard后端API](DASHBOARD_BACKEND_IMPLEMENTATION.md)

### 🚀 部署文档 (`deployment/`)
生产部署和运维指南
- [Kubernetes部署指南](deployment/K8S_DEPLOYMENT_GUIDE.md)
- [Helm Charts指南](deployment/HELM_DEPLOYMENT_GUIDE.md)
- [快速开始](deployment/quickstart.md)

### 🎨 前端文档 (`frontend/`)
Web UI开发文档
- [API网关迁移指南](frontend/FRONTEND_API_GATEWAY_MIGRATION.md)
- [Platform服务集成](frontend/PLATFORM_SERVICE_INTEGRATION.md)

### ⚙️ 工作流文档 (`dag/`)
Workflow和DAG相关文档
- [工作流DAG指南](dag/WORKFLOW_DAG_GUIDE.md)
- [DAG实现文档](dag/WORKFLOW_DAG_IMPLEMENTATION.md)

### 📦 归档文档 (`archive/`)
历史文档和会话记录
- `checkpoints/` - 开发检查点
- `phases/` - 项目阶段文档
- `sessions/` - 会话总结
- `implementations/` - 实现记录
- `database/` - 数据库迁移历史
- `workflows/` - 工作流历史文档

## 🔍 快速导航

### 新手入门
1. [系统架构概览](architecture/SYSTEM_ARCHITECTURE.md)
2. [本地开发环境搭建](deployment/quickstart.md)
3. [API网关使用指南](architecture/API_GATEWAY_ARCHITECTURE.md)

### 开发者
1. [API文档](api/)
2. [前端开发指南](frontend/)
3. [工作流开发](dag/WORKFLOW_DAG_GUIDE.md)

### 运维人员
1. [Kubernetes部署](deployment/K8S_DEPLOYMENT_GUIDE.md)
2. [监控告警配置](api/OBSERVABILITY_SERVICE_API.md)
3. [故障排查指南](deployment/TROUBLESHOOTING.md)

## 📝 文档规范

### 文档分类
- **永久文档**: 放在对应的子目录中（architecture/, api/, deployment/等）
- **临时文档**: 放在archive/对应分类中
- **会话记录**: 放在archive/sessions/

### 文档命名
- 使用大写字母和下划线：`SYSTEM_ARCHITECTURE.md`
- 版本号在文档内容中标注，不在文件名中
- 避免使用日期作为文件名

### 文档更新
- 每次重大更新需更新文档内的版本号和日期
- 旧版本文档移至archive/对应目录
- 在文档末尾注明维护者和最后更新时间

## 🤝 贡献指南

1. 新增文档请放在正确的目录
2. 更新现有文档时保留版本历史
3. 重要架构变更需更新相关所有文档
4. 提交PR时包含文档更新

## 📧 联系方式

- 项目主页: https://github.com/liqcui/cogninexus
- 问题反馈: https://github.com/liqcui/cogninexus/issues
- 文档维护: CogniNexus Documentation Team

---

**最后更新**: 2026-05-07
**文档版本**: 2.0.0
EOF

echo "  ✓ 创建 docs/README.md"

# 创建归档索引
cat > "${ARCHIVE_ROOT}/README.md" << 'EOF'
# 归档文档说明

本目录包含CogniNexus项目的历史文档、开发检查点和会话记录。

## 📂 目录结构

- `checkpoints/` - 开发过程中的检查点文档
- `phases/` - 项目阶段划分文档
- `sessions/` - 开发会话总结和完成报告
- `implementations/` - 具体功能实现记录
- `database/` - 数据库迁移和schema变更历史
- `deployment/` - 历史部署文档（已被deployment/目录的新版本替代）
- `workflows/` - 工作流相关历史文档
- `misc/` - 其他临时文档

## ⚠️ 注意事项

- 这些文档仅供历史参考，可能包含过时信息
- 请参考主docs目录获取最新文档
- 归档文档不再维护更新

## 🔍 查找文档

如需查找特定主题的文档：

```bash
# 搜索关键词
grep -r "关键词" .

# 列出所有Markdown文件
find . -name "*.md"
```

---

**归档时间**: 2026-05-07
EOF

echo "  ✓ 创建 docs/archive/README.md"

echo
echo "✅ 文档重组完成！"
echo
echo "📌 下一步："
echo "  1. 查看 docs/README.md 了解新的文档结构"
echo "  2. 检查 docs/ 根目录剩余文档是否需要进一步分类"
echo "  3. 更新项目根目录 README.md 中的文档链接"
echo "  4. 提交变更: git add docs/ && git commit -m 'docs: 重组文档结构'"
echo

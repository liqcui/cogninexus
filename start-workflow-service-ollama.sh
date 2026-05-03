#!/bin/bash

echo "========================================="
echo "CogniNexus Workflow Service with Ollama"
echo "========================================="
echo ""

# 检查Ollama是否运行
echo "1. 检查Ollama服务状态..."
if ! curl -s http://localhost:11434/api/tags > /dev/null 2>&1; then
    echo "❌ Ollama服务未运行"
    echo ""
    echo "请在另一个终端启动Ollama:"
    echo "  ollama serve"
    echo ""
    exit 1
fi

echo "✅ Ollama服务运行中"
echo ""

# 显示可用模型
echo "2. 可用的Ollama模型:"
ollama list
echo ""

# 数据库配置 (PostgreSQL in K8s, port-forwarded to localhost:5432)
export COGNINEXUS_DB_HOST="localhost"
export COGNINEXUS_DB_PORT="5432"
export COGNINEXUS_DB_USER="postgres"
export COGNINEXUS_DB_PASSWORD="postgres123"
export COGNINEXUS_DB_NAME="cogninexus"
export COGNINEXUS_DB_SSL_MODE="disable"

# 认证配置
export COGNINEXUS_AUTH_JWT_SECRET="dev-secret-key-change-in-production"

# 配置LLM环境变量
export COGNINEXUS_LLM_PROVIDER="local"
export COGNINEXUS_LLM_MODEL="granite3.3:2b"  # 更快的模型，10-30秒响应
export COGNINEXUS_LLM_BASE_URL="http://localhost:11434"

# 开发模式
export COGNINEXUS_DEVELOPMENT_MODE="true"

# Workflow Service配置
export COGNINEXUS_WORKFLOW_PORT="8084"

echo "3. 环境配置:"
echo "   Database: $COGNINEXUS_DB_HOST:$COGNINEXUS_DB_PORT/$COGNINEXUS_DB_NAME"
echo "   LLM Provider: $COGNINEXUS_LLM_PROVIDER (Ollama)"
echo "   LLM Model: $COGNINEXUS_LLM_MODEL"
echo "   Ollama URL: $COGNINEXUS_LLM_BASE_URL"
echo "   Development Mode: $COGNINEXUS_DEVELOPMENT_MODE"
echo ""

echo "4. 启动 Workflow Service..."
echo ""

# 切换到workflow-service目录并启动
cd cmd/workflow-service

go run main.go

#!/bin/bash

# Dashboard Service启动脚本

set -e

# 项目根目录
PROJECT_ROOT="/Users/liqcui/goproject/github.com/liqcui/cogninexus"

cd "$PROJECT_ROOT"

# 设置环境变量
export PORT=8080
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=cogninexus
export GIN_MODE=debug

echo "Starting Dashboard Service..."
echo "Port: $PORT"
echo "Database: $DB_HOST:$DB_PORT/$DB_NAME"
echo ""

# 启动服务
go run cmd/dashboard-service/main.go

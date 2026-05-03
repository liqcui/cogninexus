#!/bin/bash

echo "========================================="
echo "CogniNexus - 启动所有服务"
echo "========================================="
echo ""

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Function to check service
check_service() {
    local name=$1
    local check_cmd=$2

    if eval "$check_cmd" > /dev/null 2>&1; then
        echo -e "${GREEN}✅ $name${NC}"
        return 0
    else
        echo -e "${RED}❌ $name${NC}"
        return 1
    fi
}

echo "步骤1: 检查前置条件"
echo "-------------------"

check_service "Podman Machine" "podman machine list | grep -q 'Currently running'"
check_service "Kubernetes Cluster" "kubectl get nodes | grep -q Ready"
check_service "Argo Workflows" "kubectl get pods -n argo | grep -q Running"
check_service "PostgreSQL" "kubectl get pods -n postgresql | grep -q Running"
check_service "Ollama" "curl -s http://localhost:11434/api/tags"

echo ""
echo "步骤2: 启动端口转发"
echo "-------------------"

# Check if port-forward is already running
if lsof -i :5432 | grep -q kubectl; then
    echo -e "${GREEN}✅ PostgreSQL端口转发已运行${NC}"
else
    echo "启动PostgreSQL端口转发..."
    kubectl port-forward -n postgresql svc/postgresql 5432:5432 > /dev/null 2>&1 &
    sleep 2
    if lsof -i :5432 | grep -q kubectl; then
        echo -e "${GREEN}✅ PostgreSQL端口转发启动成功${NC}"
    else
        echo -e "${RED}❌ PostgreSQL端口转发启动失败${NC}"
    fi
fi

echo ""
echo "步骤3: 启动后端工作流服务"
echo "-------------------"

# Check if workflow service is already running
if curl -s http://localhost:8080/health | grep -q "healthy"; then
    echo -e "${GREEN}✅ 工作流服务已运行 (http://localhost:8080)${NC}"
else
    echo "启动工作流服务..."
    # Kill existing service if any
    pkill -f "workflow-service/main.go" > /dev/null 2>&1
    sleep 1

    # Start in background
    ./start-workflow-service-ollama.sh > /tmp/workflow-service.log 2>&1 &

    # Wait for service to start
    echo "等待服务启动..."
    for i in {1..15}; do
        if curl -s http://localhost:8080/health | grep -q "healthy"; then
            echo -e "${GREEN}✅ 工作流服务启动成功 (http://localhost:8080)${NC}"
            break
        fi
        echo -n "."
        sleep 1
    done

    if ! curl -s http://localhost:8080/health | grep -q "healthy"; then
        echo -e "${RED}❌ 工作流服务启动失败，查看日志: tail -f /tmp/workflow-service.log${NC}"
    fi
fi

echo ""
echo "步骤4: 启动前端开发服务器"
echo "-------------------"

# Check if frontend is already running
if curl -s http://localhost:3000 2>&1 | grep -q "CogniNexus"; then
    echo -e "${GREEN}✅ 前端服务已运行 (http://localhost:3000)${NC}"
else
    echo "启动前端服务..."
    # Kill existing process
    lsof -ti:3000 | xargs kill -9 > /dev/null 2>&1
    sleep 1

    # Start Next.js dev server
    cd web
    npm run dev > /tmp/frontend-dev.log 2>&1 &
    cd ..

    # Wait for frontend to start
    echo "等待前端启动..."
    for i in {1..20}; do
        if curl -s http://localhost:3000 2>&1 | grep -q "CogniNexus"; then
            echo -e "${GREEN}✅ 前端服务启动成功 (http://localhost:3000)${NC}"
            break
        fi
        echo -n "."
        sleep 1
    done

    if ! curl -s http://localhost:3000 2>&1 | grep -q "CogniNexus"; then
        echo -e "${YELLOW}⚠️  前端可能需要更多时间启动，查看日志: tail -f /tmp/frontend-dev.log${NC}"
    fi
fi

echo ""
echo "========================================="
echo "服务启动完成！"
echo "========================================="
echo ""
echo "访问地址:"
echo "  • 前端UI:      http://localhost:3000"
echo "  • 后端API:     http://localhost:8080"
echo "  • API健康检查: http://localhost:8080/health"
echo ""
echo "测试AI功能:"
echo "  • 浏览器访问: http://localhost:3000/dashboard/workflows"
echo "  • 点击 'AI智能创建' 标签"
echo "  • 输入自然语言描述并点击 'AI快速创建'"
echo ""
echo "查看日志:"
echo "  • 工作流服务: tail -f /tmp/workflow-service.log"
echo "  • 前端服务:   tail -f /tmp/frontend-dev.log"
echo ""
echo "停止所有服务:"
echo "  • pkill -f 'workflow-service/main.go'"
echo "  • pkill -f 'next-server'"
echo "  • pkill -f 'kubectl port-forward'"
echo ""

#!/bin/bash

# Stop DAG Development Environment

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${YELLOW}Stopping DAG Development Environment...${NC}"
echo ""

# Read PIDs from file if exists
if [ -f /tmp/dag-dev-pids.txt ]; then
    echo "Reading PIDs from /tmp/dag-dev-pids.txt"
    while read -r pid; do
        if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
            echo -e "${YELLOW}Killing process $pid${NC}"
            kill -9 "$pid" 2>/dev/null || true
        fi
    done < /tmp/dag-dev-pids.txt
    rm -f /tmp/dag-dev-pids.txt
fi

# Kill processes by port
echo ""
echo "Stopping processes by port..."

for port in 5432 8081 3000; do
    if lsof -ti:$port >/dev/null 2>&1; then
        echo -e "${YELLOW}Stopping process on port $port${NC}"
        lsof -ti:$port | xargs kill -9 2>/dev/null || true
    fi
done

# Kill port-forward processes
pkill -f "port-forward.*postgresql" 2>/dev/null || true

# Kill Go and Node processes related to our services
pkill -f "workflow-service/main.go" 2>/dev/null || true
pkill -f "next-server" 2>/dev/null || true

echo ""
echo -e "${GREEN}✓ All services stopped${NC}"
echo ""
echo "Log files (preserved):"
echo "  /tmp/pg-forward.log"
echo "  /tmp/workflow-service.log"
echo "  /tmp/nextjs.log"
echo ""

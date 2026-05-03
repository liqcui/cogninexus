#!/bin/bash

# CogniNexus - Start All Services
# This script starts dashboard service and workflow service in the correct order
# Port allocation is managed by configs/services.yaml

set -e

# Check if service registry tool exists
if [ ! -f "/tmp/service-registry" ]; then
    echo "Building service registry tool..."
    go build -o /tmp/service-registry cmd/service-registry/main.go
fi

# Validate service registry
echo "Validating service registry..."
if ! /tmp/service-registry validate; then
    echo "❌ Service registry validation failed. Please fix conflicts in configs/services.yaml"
    exit 1
fi
echo ""

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${GREEN}=== Starting CogniNexus Services ===${NC}"
echo ""

# Check if services are already running
if lsof -i:8080 -sTCP:LISTEN > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Port 8080 is already in use. Kill existing process? (y/n)${NC}"
    read -r response
    if [[ "$response" =~ ^[Yy]$ ]]; then
        lsof -ti:8080 | xargs kill -9
        echo -e "${GREEN}✓ Killed process on port 8080${NC}"
    fi
fi

if lsof -i:8081 -sTCP:LISTEN > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Port 8081 is already in use. Kill existing process? (y/n)${NC}"
    read -r response
    if [[ "$response" =~ ^[Yy]$ ]]; then
        lsof -ti:8081 | xargs kill -9
        echo -e "${GREEN}✓ Killed process on port 8081${NC}"
    fi
fi

# Create temp directory for binaries
mkdir -p /tmp/cogninexus-bin

echo ""
echo -e "${GREEN}Step 1: Building Workflow Service...${NC}"
go build -o /tmp/cogninexus-bin/workflow-service cmd/workflow-service/main.go
echo -e "${GREEN}✓ Workflow service built${NC}"

echo ""
echo -e "${GREEN}Step 2: Building Dashboard Service...${NC}"
go build -o /tmp/cogninexus-bin/dashboard-service cmd/dashboard-service/main.go
echo -e "${GREEN}✓ Dashboard service built${NC}"

echo ""
echo -e "${GREEN}Step 3: Starting Workflow Service (Port 8081)...${NC}"
/tmp/cogninexus-bin/workflow-service > /tmp/workflow-service.log 2>&1 &
WORKFLOW_PID=$!
sleep 2

# Check if workflow service started successfully
if curl -s http://localhost:8081/health > /dev/null; then
    echo -e "${GREEN}✓ Workflow service started successfully (PID: $WORKFLOW_PID)${NC}"
else
    echo -e "${RED}✗ Failed to start workflow service. Check /tmp/workflow-service.log${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}Step 4: Starting Dashboard Service (Port 8080)...${NC}"
env DB_NAME=cogninexus DB_PASSWORD="" /tmp/cogninexus-bin/dashboard-service > /tmp/dashboard-service.log 2>&1 &
DASHBOARD_PID=$!
sleep 2

# Check if dashboard service started successfully
if curl -s http://localhost:8080/health > /dev/null; then
    echo -e "${GREEN}✓ Dashboard service started successfully (PID: $DASHBOARD_PID)${NC}"
else
    echo -e "${RED}✗ Failed to start dashboard service. Check /tmp/dashboard-service.log${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}=== All Services Started ===${NC}"
echo ""
echo "Service Status:"
echo "  • Workflow Service:  http://localhost:8081 (PID: $WORKFLOW_PID)"
echo "  • Dashboard Service: http://localhost:8080 (PID: $DASHBOARD_PID)"
echo "  • Frontend:          http://localhost:3000 (start with: cd web && npm run dev)"
echo ""
echo "Logs:"
echo "  • Workflow:  tail -f /tmp/workflow-service.log"
echo "  • Dashboard: tail -f /tmp/dashboard-service.log"
echo ""
echo "To verify all services:"
echo "  bash scripts/verify-services.sh"
echo ""
echo "To stop services:"
echo "  lsof -ti:8080 | xargs kill -9  # Dashboard"
echo "  lsof -ti:8081 | xargs kill -9  # Workflow"

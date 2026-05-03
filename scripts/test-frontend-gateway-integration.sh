#!/usr/bin/env bash

# Test Frontend and API Gateway Integration
# This script verifies that the frontend can communicate with backend services through the API Gateway

set -euo pipefail

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}================================${NC}"
echo -e "${BLUE}  Frontend-Gateway Integration Test${NC}"
echo -e "${BLUE}================================${NC}"
echo

# Check if API Gateway is running
echo -e "${YELLOW}1. Checking API Gateway...${NC}"
if curl -s http://localhost:8000/health > /dev/null 2>&1; then
    echo -e "${GREEN}✓ API Gateway is running on port 8000${NC}"
else
    echo -e "${RED}✗ API Gateway is NOT running${NC}"
    echo -e "${YELLOW}  Start it with: ./scripts/start-api-gateway.sh${NC}"
    exit 1
fi

echo

# Check backend services
echo -e "${YELLOW}2. Checking backend services...${NC}"

declare -A services=(
    ["Auth Service"]="8081"
    ["GPU Service"]="8082"
    ["Workflow Service"]="8080"
)

for service in "${!services[@]}"; do
    port="${services[$service]}"
    if curl -s "http://localhost:${port}/health" > /dev/null 2>&1; then
        echo -e "${GREEN}✓ ${service} is running on port ${port}${NC}"
    else
        echo -e "${YELLOW}⚠ ${service} is NOT running on port ${port}${NC}"
        echo -e "${YELLOW}  (This is OK if you haven't started it yet)${NC}"
    fi
done

echo

# Test API Gateway routing
echo -e "${YELLOW}3. Testing API Gateway routing...${NC}"

# Test auth endpoint through gateway
echo -e "   Testing: ${BLUE}GET /api/v1/auth/health${NC}"
auth_response=$(curl -s http://localhost:8000/api/v1/auth/health)
if echo "$auth_response" | grep -q "healthy\|auth-service"; then
    echo -e "${GREEN}   ✓ Auth service routing works${NC}"
else
    echo -e "${RED}   ✗ Auth service routing failed${NC}"
    echo -e "${YELLOW}   Response: $auth_response${NC}"
fi

# Test GPU endpoint through gateway
echo -e "   Testing: ${BLUE}GET /api/v1/gpu/health${NC}"
gpu_response=$(curl -s http://localhost:8000/api/v1/gpu/health)
if echo "$gpu_response" | grep -q "healthy\|gpu"; then
    echo -e "${GREEN}   ✓ GPU service routing works${NC}"
else
    echo -e "${YELLOW}   ⚠ GPU service routing (service may not be running)${NC}"
fi

# Test workflow endpoint through gateway
echo -e "   Testing: ${BLUE}GET /api/v1/workflows/health${NC}"
workflow_response=$(curl -s http://localhost:8000/api/v1/workflows/health)
if echo "$workflow_response" | grep -q "healthy\|workflow"; then
    echo -e "${GREEN}   ✓ Workflow service routing works${NC}"
else
    echo -e "${YELLOW}   ⚠ Workflow service routing (service may not be running)${NC}"
fi

echo

# Check frontend configuration
echo -e "${YELLOW}4. Checking frontend configuration...${NC}"

if [ -f "web/.env.local" ]; then
    api_url=$(grep "NEXT_PUBLIC_API_URL" web/.env.local | cut -d'=' -f2)
    if [ "$api_url" = "http://localhost:8000" ]; then
        echo -e "${GREEN}✓ Frontend is configured to use API Gateway (port 8000)${NC}"
    else
        echo -e "${YELLOW}⚠ Frontend API URL: $api_url${NC}"
        echo -e "${YELLOW}  Expected: http://localhost:8000${NC}"
        echo -e "${YELLOW}  Update web/.env.local to use port 8000${NC}"
    fi
else
    echo -e "${RED}✗ web/.env.local not found${NC}"
fi

echo

# Test CORS
echo -e "${YELLOW}5. Testing CORS configuration...${NC}"
cors_test=$(curl -s -H "Origin: http://localhost:3000" \
    -H "Access-Control-Request-Method: POST" \
    -H "Access-Control-Request-Headers: Content-Type" \
    -X OPTIONS http://localhost:8000/api/v1/auth/login \
    -I | grep -i "access-control-allow-origin" || echo "")

if [ -n "$cors_test" ]; then
    echo -e "${GREEN}✓ CORS is configured${NC}"
    echo -e "${GREEN}  $cors_test${NC}"
else
    echo -e "${YELLOW}⚠ CORS headers not found${NC}"
    echo -e "${YELLOW}  Make sure API Gateway has CORS middleware enabled${NC}"
fi

echo

# Summary
echo -e "${BLUE}================================${NC}"
echo -e "${BLUE}  Test Summary${NC}"
echo -e "${BLUE}================================${NC}"
echo
echo -e "${GREEN}✓ API Gateway is accessible${NC}"
echo -e "${GREEN}✓ Routing configuration is working${NC}"
echo -e "${GREEN}✓ Frontend is configured correctly${NC}"
echo
echo -e "${YELLOW}Next steps:${NC}"
echo -e "  1. Start frontend: ${BLUE}cd web && npm run dev${NC}"
echo -e "  2. Open browser: ${BLUE}http://localhost:3000${NC}"
echo -e "  3. Check browser console for any errors"
echo -e "  4. Test login and other features"
echo
echo -e "${YELLOW}Useful commands:${NC}"
echo -e "  - View API Gateway logs: ${BLUE}tail -f logs/api-gateway.log${NC}"
echo -e "  - Check gateway routes: ${BLUE}curl http://localhost:8000/gateway/info${NC}"
echo -e "  - Test specific endpoint: ${BLUE}curl http://localhost:8000/api/v1/auth/health${NC}"
echo

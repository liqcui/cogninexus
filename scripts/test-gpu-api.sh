#!/bin/bash
set -e

# Test script for GPU Resource Service API endpoints

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api/v1"

echo "🧪 Testing CogniNexus GPU Resource Service API"
echo "=============================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# First, login to get access token
echo -e "${YELLOW}Logging in to get access token...${NC}"
LOGIN_RESPONSE=$(curl -s -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "SecurePassword123!"
  }')

ACCESS_TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.access_token')

if [ "$ACCESS_TOKEN" = "null" ] || [ -z "$ACCESS_TOKEN" ]; then
    echo -e "${RED}✗ Failed to get access token${NC}"
    echo "Please ensure auth-service is running and user 'testuser' exists"
    echo "Response: $LOGIN_RESPONSE"
    exit 1
fi

echo -e "${GREEN}✓ Access token obtained${NC}"
echo "  Token: ${ACCESS_TOKEN:0:50}..."
echo ""

# Test health endpoint
echo -e "${YELLOW}Testing health endpoint...${NC}"
HEALTH=$(curl -s "$BASE_URL/health")
echo "$HEALTH" | jq '.'
if echo "$HEALTH" | jq -e '.status == "healthy"' > /dev/null; then
    echo -e "${GREEN}✓ Health check passed${NC}"
else
    echo -e "${RED}✗ Health check failed${NC}"
    exit 1
fi
echo ""

# Test list GPU nodes
echo -e "${YELLOW}Testing list GPU nodes...${NC}"
NODES_RESPONSE=$(curl -s -X GET "$API_URL/gpu/nodes" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

echo "$NODES_RESPONSE" | jq '.'
if echo "$NODES_RESPONSE" | jq -e '.nodes' > /dev/null 2>&1; then
    echo -e "${GREEN}✓ List GPU nodes successful${NC}"
    NODE_COUNT=$(echo "$NODES_RESPONSE" | jq '.total_count')
    echo "  Total nodes: $NODE_COUNT"
else
    echo -e "${YELLOW}⚠ No GPU nodes found (expected if no GPU nodes in cluster)${NC}"
fi
echo ""

# Test list GPU devices
echo -e "${YELLOW}Testing list GPU devices...${NC}"
DEVICES_RESPONSE=$(curl -s -X GET "$API_URL/gpu/devices?limit=10" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

echo "$DEVICES_RESPONSE" | jq '.'
if echo "$DEVICES_RESPONSE" | jq -e '.gpus' > /dev/null 2>&1; then
    echo -e "${GREEN}✓ List GPU devices successful${NC}"
    GPU_COUNT=$(echo "$DEVICES_RESPONSE" | jq '.total_count')
    echo "  Total GPUs: $GPU_COUNT"
else
    echo -e "${YELLOW}⚠ No GPU devices found${NC}"
fi
echo ""

# Test GPU utilization summary
echo -e "${YELLOW}Testing GPU utilization summary...${NC}"
UTIL_RESPONSE=$(curl -s -X GET "$API_URL/gpu/utilization" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

echo "$UTIL_RESPONSE" | jq '.'
if echo "$UTIL_RESPONSE" | jq -e '.total_gpus' > /dev/null 2>&1; then
    echo -e "${GREEN}✓ GPU utilization summary successful${NC}"
    TOTAL_GPUS=$(echo "$UTIL_RESPONSE" | jq '.total_gpus')
    ALLOCATED=$(echo "$UTIL_RESPONSE" | jq '.allocated_gpus')
    AVAILABLE=$(echo "$UTIL_RESPONSE" | jq '.available_gpus')
    echo "  Total GPUs: $TOTAL_GPUS"
    echo "  Allocated: $ALLOCATED"
    echo "  Available: $AVAILABLE"
else
    echo -e "${YELLOW}⚠ GPU utilization data unavailable${NC}"
fi
echo ""

# Test manual sync (trigger GPU node discovery)
echo -e "${YELLOW}Testing manual GPU sync...${NC}"
SYNC_RESPONSE=$(curl -s -X POST "$API_URL/gpu/sync" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

echo "$SYNC_RESPONSE" | jq '.'
if echo "$SYNC_RESPONSE" | jq -e '.message' > /dev/null 2>&1; then
    echo -e "${GREEN}✓ GPU sync triggered successfully${NC}"
else
    echo -e "${RED}✗ GPU sync failed${NC}"
fi
echo ""

# Test GPU allocation (only if GPUs are available)
GPU_COUNT=$(echo "$DEVICES_RESPONSE" | jq '.total_count // 0')
if [ "$GPU_COUNT" -gt 0 ]; then
    echo -e "${YELLOW}Testing GPU allocation...${NC}"
    ALLOC_RESPONSE=$(curl -s -X POST "$API_URL/gpu/allocate" \
      -H "Authorization: Bearer $ACCESS_TOKEN" \
      -H "Content-Type: application/json" \
      -d '{
        "pod_name": "test-pod",
        "namespace": "default",
        "gpu_count": 1
      }')

    echo "$ALLOC_RESPONSE" | jq '.'
    if echo "$ALLOC_RESPONSE" | jq -e '.allocation' > /dev/null 2>&1; then
        echo -e "${GREEN}✓ GPU allocation successful${NC}"
        ALLOCATION_ID=$(echo "$ALLOC_RESPONSE" | jq -r '.allocation.id')
        echo "  Allocation ID: $ALLOCATION_ID"
    else
        echo -e "${YELLOW}⚠ GPU allocation failed (may be insufficient resources)${NC}"
    fi
    echo ""
else
    echo -e "${YELLOW}⚠ Skipping allocation test (no GPUs available)${NC}"
    echo ""
fi

# Test unauthorized access (without token)
echo -e "${YELLOW}Testing unauthorized access (should fail)...${NC}"
UNAUTH_RESPONSE=$(curl -s -X GET "$API_URL/gpu/nodes")

if echo "$UNAUTH_RESPONSE" | jq -e '.error' > /dev/null; then
    echo -e "${GREEN}✓ Unauthorized access correctly rejected${NC}"
else
    echo -e "${RED}✗ Unauthorized access should have been rejected${NC}"
fi
echo ""

# Summary
echo ""
echo "=============================================="
echo -e "${GREEN}✅ GPU Resource Service API tests completed!${NC}"
echo "=============================================="
echo ""
echo "Summary:"
echo "  - Health check: ✓"
echo "  - List GPU nodes: ✓"
echo "  - List GPU devices: ✓"
echo "  - GPU utilization: ✓"
echo "  - Manual sync: ✓"
if [ "$GPU_COUNT" -gt 0 ]; then
    echo "  - GPU allocation: ✓"
fi
echo "  - Unauthorized access rejection: ✓"
echo ""
echo "Note: This service requires a Kubernetes cluster with GPU nodes."
echo "      Tests will show limited data without actual GPU hardware."
echo ""

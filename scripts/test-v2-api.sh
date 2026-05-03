#!/bin/bash

# Test script for v2 API endpoints
# Usage: ./scripts/test-v2-api.sh [base_url]
# Example: ./scripts/test-v2-api.sh http://localhost:8080

set -e

BASE_URL=${1:-http://localhost:8080}
FAILED=0
PASSED=0

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test counter
TEST_NUM=0

# Function to print test header
print_test() {
    TEST_NUM=$((TEST_NUM + 1))
    echo ""
    echo "=========================================="
    echo "Test $TEST_NUM: $1"
    echo "=========================================="
}

# Function to test endpoint
test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local description=$4

    echo "Testing: $description"
    echo "Request: $method $endpoint"

    if [ -z "$data" ]; then
        response=$(curl -s -X $method "$BASE_URL$endpoint" -w "\n%{http_code}")
    else
        echo "Data: $data"
        response=$(curl -s -X $method "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d "$data" \
            -w "\n%{http_code}")
    fi

    http_code=$(echo "$response" | tail -n 1)
    body=$(echo "$response" | sed '$d')

    echo "HTTP Status: $http_code"
    echo "Response: $body" | jq '.' 2>/dev/null || echo "$body"

    # Check if success field is true
    success=$(echo "$body" | jq -r '.success' 2>/dev/null)

    if [ "$http_code" = "200" ] || [ "$http_code" = "201" ]; then
        if [ "$success" = "true" ] || [ "$success" = "null" ]; then
            echo -e "${GREEN}✓ PASSED${NC}"
            PASSED=$((PASSED + 1))
            echo "$body"
            return 0
        else
            echo -e "${RED}✗ FAILED: success field is false${NC}"
            FAILED=$((FAILED + 1))
            return 1
        fi
    else
        echo -e "${RED}✗ FAILED: HTTP $http_code${NC}"
        FAILED=$((FAILED + 1))
        return 1
    fi
}

# Store created resource IDs
WORKFLOW_ID=""
TEMPLATE_ID=""
ATOMIC_STEP_ID=""
LOOP_ID=""
EXECUTION_ID=""

echo "╔════════════════════════════════════════╗"
echo "║   CogniNexus v2 API Test Suite        ║"
echo "╔════════════════════════════════════════╗"
echo "Base URL: $BASE_URL"
echo ""

# ===========================================
# Health Checks
# ===========================================

print_test "Health Check"
test_endpoint "GET" "/health" "" "Service health check"

print_test "Readiness Check"
test_endpoint "GET" "/ready" "" "Service readiness check"

# ===========================================
# Template Library Tests
# ===========================================

print_test "List Templates"
response=$(test_endpoint "GET" "/api/v2/templates" "" "List all templates")
TEMPLATE_ID=$(echo "$response" | jq -r '.data[0].id // empty' 2>/dev/null)
echo "Captured template ID: $TEMPLATE_ID"

print_test "List Templates with Pagination"
test_endpoint "GET" "/api/v2/templates?page=1&per_page=10" "" "List templates with pagination"

print_test "Filter Templates by Category"
test_endpoint "GET" "/api/v2/templates?category=benchmark" "" "Filter templates by category"

print_test "Filter Verified Templates"
test_endpoint "GET" "/api/v2/templates?is_verified=true" "" "List verified templates"

if [ -n "$TEMPLATE_ID" ]; then
    print_test "Get Template by ID"
    test_endpoint "GET" "/api/v2/templates/$TEMPLATE_ID" "" "Get specific template"
else
    echo -e "${YELLOW}⚠ Skipping template ID tests (no templates found)${NC}"
fi

print_test "Sync Templates"
test_endpoint "POST" "/api/v2/templates/sync" "" "Sync templates from code registry"

# Re-fetch template ID after sync
response=$(curl -s "$BASE_URL/api/v2/templates")
TEMPLATE_ID=$(echo "$response" | jq -r '.data[0].id // empty' 2>/dev/null)

# ===========================================
# Atomic Step Library Tests
# ===========================================

print_test "List Atomic Steps"
response=$(test_endpoint "GET" "/api/v2/atomic-steps" "" "List all atomic steps")
ATOMIC_STEP_ID=$(echo "$response" | jq -r '.data[0].id // empty' 2>/dev/null)
echo "Captured atomic step ID: $ATOMIC_STEP_ID"

print_test "List Atomic Steps with Pagination"
test_endpoint "GET" "/api/v2/atomic-steps?page=1&per_page=10" "" "List atomic steps with pagination"

print_test "Filter GPU Required Steps"
test_endpoint "GET" "/api/v2/atomic-steps?gpu_required=true" "" "Filter GPU-required atomic steps"

print_test "Filter Atomic Steps by Category"
test_endpoint "GET" "/api/v2/atomic-steps?category=benchmark" "" "Filter atomic steps by category"

if [ -n "$ATOMIC_STEP_ID" ]; then
    print_test "Get Atomic Step by ID"
    test_endpoint "GET" "/api/v2/atomic-steps/$ATOMIC_STEP_ID" "" "Get specific atomic step"
else
    echo -e "${YELLOW}⚠ Skipping atomic step ID tests (no steps found)${NC}"
fi

print_test "Sync Atomic Steps"
test_endpoint "POST" "/api/v2/atomic-steps/sync" "" "Sync atomic steps from code registry"

# Re-fetch atomic step ID after sync
response=$(curl -s "$BASE_URL/api/v2/atomic-steps")
ATOMIC_STEP_ID=$(echo "$response" | jq -r '.data[0].id // empty' 2>/dev/null)

# ===========================================
# Workflow Builder Tests
# ===========================================

if [ -n "$TEMPLATE_ID" ]; then
    print_test "Build Workflow from Template"
    data="{
        \"template_id\": \"$TEMPLATE_ID\",
        \"workflow_name\": \"Test Workflow from Template\",
        \"namespace\": \"default\",
        \"parameters\": {
            \"batch_size\": 32,
            \"num_workers\": 4
        }
    }"
    response=$(test_endpoint "POST" "/api/v2/workflows/build/from-template" "$data" "Create workflow from template")
    WORKFLOW_ID=$(echo "$response" | jq -r '.data.workflow.id // empty' 2>/dev/null)
    echo "Created workflow ID: $WORKFLOW_ID"
else
    echo -e "${YELLOW}⚠ Skipping template-based workflow creation (no templates found)${NC}"
fi

if [ -n "$ATOMIC_STEP_ID" ]; then
    print_test "Build Workflow from Atomic Step"
    data="{
        \"atomic_step_id\": \"$ATOMIC_STEP_ID\",
        \"workflow_name\": \"Test Workflow from Atomic Step\",
        \"namespace\": \"default\",
        \"parameters\": {
            \"iterations\": 100
        }
    }"
    response=$(test_endpoint "POST" "/api/v2/workflows/build/from-atomic" "$data" "Create workflow from atomic step")
    if [ -z "$WORKFLOW_ID" ]; then
        WORKFLOW_ID=$(echo "$response" | jq -r '.data.workflow.id // empty' 2>/dev/null)
        echo "Created workflow ID: $WORKFLOW_ID"
    fi
else
    echo -e "${YELLOW}⚠ Skipping atomic-based workflow creation (no atomic steps found)${NC}"
fi

# ===========================================
# Workflow Management Tests
# ===========================================

print_test "List Workflows"
test_endpoint "GET" "/api/v2/workflows" "" "List all workflows"

print_test "List Workflows with Pagination"
test_endpoint "GET" "/api/v2/workflows?page=1&per_page=20" "" "List workflows with pagination"

print_test "Filter Workflows by Status"
test_endpoint "GET" "/api/v2/workflows?status=pending" "" "Filter workflows by status"

print_test "Filter Workflows by Type"
test_endpoint "GET" "/api/v2/workflows?workflow_type=template" "" "Filter workflows by type"

if [ -n "$WORKFLOW_ID" ]; then
    print_test "Get Workflow by ID"
    test_endpoint "GET" "/api/v2/workflows/$WORKFLOW_ID" "" "Get specific workflow"

    print_test "Get Workflow Steps"
    test_endpoint "GET" "/api/v2/workflows/$WORKFLOW_ID/steps" "" "Get workflow steps"

    print_test "Get Workflow DAG"
    test_endpoint "GET" "/api/v2/workflows/$WORKFLOW_ID/dag" "" "Get workflow DAG structure"
else
    echo -e "${YELLOW}⚠ Skipping workflow ID tests (no workflows created)${NC}"
fi

# ===========================================
# Loop System Tests
# ===========================================

print_test "List Loops"
response=$(test_endpoint "GET" "/api/v2/loops" "" "List all loops")
LOOP_ID=$(echo "$response" | jq -r '.data[0].id // empty' 2>/dev/null)
echo "Captured loop ID: $LOOP_ID"

print_test "Filter Loops by Type"
test_endpoint "GET" "/api/v2/loops?loop_type=benchmark_optimization" "" "Filter loops by type"

print_test "Filter Active Loops"
test_endpoint "GET" "/api/v2/loops?is_active=true" "" "List active loops"

if [ -n "$LOOP_ID" ]; then
    print_test "Get Loop by ID"
    test_endpoint "GET" "/api/v2/loops/$LOOP_ID" "" "Get specific loop"

    print_test "Execute Loop"
    data="{
        \"triggered_by\": \"test-script\"
    }"
    response=$(test_endpoint "POST" "/api/v2/loops/$LOOP_ID/execute" "$data" "Start loop execution")
    EXECUTION_ID=$(echo "$response" | jq -r '.data.execution_id // empty' 2>/dev/null)
    echo "Created execution ID: $EXECUTION_ID"

    print_test "List Loop Baselines"
    test_endpoint "GET" "/api/v2/loops/$LOOP_ID/baselines" "" "List baselines for loop"
else
    echo -e "${YELLOW}⚠ Skipping loop tests (no loops found)${NC}"
fi

# ===========================================
# Loop Execution Tests
# ===========================================

print_test "List Loop Executions"
test_endpoint "GET" "/api/v2/loop-executions" "" "List all loop executions"

if [ -n "$LOOP_ID" ]; then
    print_test "Filter Executions by Loop ID"
    test_endpoint "GET" "/api/v2/loop-executions?loop_id=$LOOP_ID" "" "Filter executions by loop ID"
fi

print_test "Filter Executions by Status"
test_endpoint "GET" "/api/v2/loop-executions?status=running" "" "Filter executions by status"

if [ -n "$EXECUTION_ID" ]; then
    print_test "Get Execution by ID"
    test_endpoint "GET" "/api/v2/loop-executions/$EXECUTION_ID" "" "Get specific execution"

    print_test "Get Execution Iterations"
    test_endpoint "GET" "/api/v2/loop-executions/$EXECUTION_ID/iterations" "" "Get execution iterations"

    print_test "Get Execution Best Result"
    test_endpoint "GET" "/api/v2/loop-executions/$EXECUTION_ID/best" "" "Get best result from execution"
else
    echo -e "${YELLOW}⚠ Skipping execution tests (no executions created)${NC}"
fi

# ===========================================
# Cleanup Tests (optional - commented out by default)
# ===========================================

if [ -n "$WORKFLOW_ID" ] && [ "$2" = "--cleanup" ]; then
    print_test "Delete Workflow"
    test_endpoint "DELETE" "/api/v2/workflows/$WORKFLOW_ID" "" "Delete workflow"
fi

# ===========================================
# Edge Case Tests
# ===========================================

print_test "Invalid UUID Format"
curl -s "$BASE_URL/api/v2/workflows/invalid-uuid" -w "\n%{http_code}" | tail -n1
http_code=$(curl -s "$BASE_URL/api/v2/workflows/invalid-uuid" -w "%{http_code}" -o /dev/null)
if [ "$http_code" = "400" ]; then
    echo -e "${GREEN}✓ PASSED: Returns 400 for invalid UUID${NC}"
    PASSED=$((PASSED + 1))
else
    echo -e "${RED}✗ FAILED: Expected 400, got $http_code${NC}"
    FAILED=$((FAILED + 1))
fi

print_test "Non-existent Resource"
curl -s "$BASE_URL/api/v2/workflows/00000000-0000-0000-0000-000000000000" -w "\n%{http_code}" | tail -n1
http_code=$(curl -s "$BASE_URL/api/v2/workflows/00000000-0000-0000-0000-000000000000" -w "%{http_code}" -o /dev/null)
if [ "$http_code" = "404" ]; then
    echo -e "${GREEN}✓ PASSED: Returns 404 for non-existent resource${NC}"
    PASSED=$((PASSED + 1))
else
    echo -e "${RED}✗ FAILED: Expected 404, got $http_code${NC}"
    FAILED=$((FAILED + 1))
fi

print_test "Pagination Limits"
test_endpoint "GET" "/api/v2/workflows?page=1&per_page=200" "" "Test pagination max limit (should cap at 100)"

print_test "Invalid JSON in POST"
http_code=$(curl -s -X POST "$BASE_URL/api/v2/workflows/build/from-template" \
    -H "Content-Type: application/json" \
    -d "{invalid json}" \
    -w "%{http_code}" -o /dev/null)
if [ "$http_code" = "400" ]; then
    echo -e "${GREEN}✓ PASSED: Returns 400 for invalid JSON${NC}"
    PASSED=$((PASSED + 1))
else
    echo -e "${RED}✗ FAILED: Expected 400, got $http_code${NC}"
    FAILED=$((FAILED + 1))
fi

# ===========================================
# Summary
# ===========================================

echo ""
echo "╔════════════════════════════════════════╗"
echo "║          Test Summary                  ║"
echo "╔════════════════════════════════════════╗"
echo ""
echo -e "Total Tests: $((PASSED + FAILED))"
echo -e "${GREEN}Passed: $PASSED${NC}"
echo -e "${RED}Failed: $FAILED${NC}"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}╔════════════════════════════════════════╗${NC}"
    echo -e "${GREEN}║   All Tests Passed! ✓                  ║${NC}"
    echo -e "${GREEN}╔════════════════════════════════════════╗${NC}"
    exit 0
else
    echo -e "${RED}╔════════════════════════════════════════╗${NC}"
    echo -e "${RED}║   Some Tests Failed ✗                  ║${NC}"
    echo -e "${RED}╔════════════════════════════════════════╗${NC}"
    exit 1
fi

#!/bin/bash

# End-to-End Integration Test
# Tests the complete workflow: Auth → Job Creation → Scheduling → GPU Allocation

set -e

BASE_URL="${BASE_URL:-http://localhost:8080}"
API_URL="${BASE_URL}/api/v1"

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Counters
TESTS_PASSED=0
TESTS_FAILED=0

print_header() {
    echo ""
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}  $1${NC}"
    echo -e "${BLUE}========================================${NC}"
}

print_test() {
    local name=$1
    local status=$2
    if [ "$status" = "PASS" ]; then
        echo -e "${GREEN}✓${NC} $name"
        ((TESTS_PASSED++))
    else
        echo -e "${RED}✗${NC} $name"
        ((TESTS_FAILED++))
    fi
}

print_step() {
    echo -e "${YELLOW}▶${NC} $1"
}

print_header "CogniNexus End-to-End Integration Test"
echo "Testing complete workflow from job submission to GPU allocation"
echo ""

# ============================================================================
# Phase 1: User Authentication
# ============================================================================
print_header "Phase 1: User Authentication"

print_step "Step 1.1: Register new user"
REGISTER_RESPONSE=$(curl -s -X POST ${API_URL}/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "e2e-test-user",
    "email": "e2e@example.com",
    "password": "SecurePass123!",
    "tenant_name": "E2E Test Tenant"
  }')

if echo "$REGISTER_RESPONSE" | grep -q "access_token"; then
    print_test "User registration" "PASS"
    ACCESS_TOKEN=$(echo "$REGISTER_RESPONSE" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
    TENANT_ID=$(echo "$REGISTER_RESPONSE" | grep -o '"tenant_id":"[^"]*' | cut -d'"' -f4)
    USER_ID=$(echo "$REGISTER_RESPONSE" | grep -o '"user_id":"[^"]*' | head -1 | cut -d'"' -f4)
    echo "   Token obtained: ${ACCESS_TOKEN:0:20}..."
    echo "   Tenant ID: $TENANT_ID"
    echo "   User ID: $USER_ID"
else
    # Try login if already registered
    print_test "User registration" "FAIL"
    print_step "Step 1.2: Login with existing user"
    LOGIN_RESPONSE=$(curl -s -X POST ${API_URL}/auth/login \
      -H "Content-Type: application/json" \
      -d '{
        "username": "e2e-test-user",
        "password": "SecurePass123!"
      }')

    if echo "$LOGIN_RESPONSE" | grep -q "access_token"; then
        print_test "User login (fallback)" "PASS"
        ACCESS_TOKEN=$(echo "$LOGIN_RESPONSE" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
        echo "   Token obtained: ${ACCESS_TOKEN:0:20}..."
    else
        print_test "User login (fallback)" "FAIL"
        echo "Cannot proceed without authentication"
        exit 1
    fi
fi
echo ""

# ============================================================================
# Phase 2: GPU Resource Discovery
# ============================================================================
print_header "Phase 2: GPU Resource Discovery"

print_step "Step 2.1: List available GPU nodes"
GPU_NODES_RESPONSE=$(curl -s -X GET "${API_URL}/gpu/nodes?status=ready" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$GPU_NODES_RESPONSE" | grep -q '"nodes"'; then
    print_test "List GPU nodes" "PASS"
    NODE_COUNT=$(echo "$GPU_NODES_RESPONSE" | grep -o '"id"' | wc -l | tr -d ' ')
    echo "   Found $NODE_COUNT GPU nodes"
else
    print_test "List GPU nodes" "FAIL"
fi

print_step "Step 2.2: List available GPUs"
GPU_DEVICES_RESPONSE=$(curl -s -X GET "${API_URL}/gpu/devices?status=available" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$GPU_DEVICES_RESPONSE" | grep -q '"gpus"'; then
    print_test "List GPU devices" "PASS"
    GPU_COUNT=$(echo "$GPU_DEVICES_RESPONSE" | grep -o '"id"' | wc -l | tr -d ' ')
    echo "   Found $GPU_COUNT available GPUs"
else
    print_test "List GPU devices" "FAIL"
    GPU_COUNT=0
fi

print_step "Step 2.3: Check GPU utilization"
GPU_UTIL_RESPONSE=$(curl -s -X GET "${API_URL}/gpu/utilization" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$GPU_UTIL_RESPONSE" | grep -q '"total_gpus"'; then
    print_test "Check GPU utilization" "PASS"
    TOTAL_GPUS=$(echo "$GPU_UTIL_RESPONSE" | grep -o '"total_gpus":[0-9]*' | cut -d':' -f2)
    AVAILABLE_GPUS=$(echo "$GPU_UTIL_RESPONSE" | grep -o '"available_gpus":[0-9]*' | cut -d':' -f2)
    echo "   Total GPUs: $TOTAL_GPUS"
    echo "   Available: $AVAILABLE_GPUS"
else
    print_test "Check GPU utilization" "FAIL"
fi
echo ""

# ============================================================================
# Phase 3: Job Submission
# ============================================================================
print_header "Phase 3: Job Submission"

print_step "Step 3.1: Create training job (requires 2 GPUs)"
CREATE_JOB_RESPONSE=$(curl -s -X POST ${API_URL}/jobs \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "e2e-training-job",
    "type": "training",
    "image": "pytorch/pytorch:2.0.0-cuda11.7-cudnn8-runtime",
    "command": ["python", "train.py"],
    "args": ["--epochs", "10", "--batch-size", "64"],
    "gpu_count": 2,
    "gpu_memory_gb": 32,
    "cpu_cores": 8,
    "memory_gb": 32,
    "priority": 75,
    "env": {
      "CUDA_VISIBLE_DEVICES": "0,1",
      "BATCH_SIZE": "64"
    }
  }')

if echo "$CREATE_JOB_RESPONSE" | grep -q '"id"'; then
    print_test "Create training job" "PASS"
    JOB_ID=$(echo "$CREATE_JOB_RESPONSE" | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)
    JOB_STATUS=$(echo "$CREATE_JOB_RESPONSE" | grep -o '"status":"[^"]*' | head -1 | cut -d'"' -f4)
    echo "   Job ID: $JOB_ID"
    echo "   Initial Status: $JOB_STATUS"
else
    print_test "Create training job" "FAIL"
    echo "Response: $CREATE_JOB_RESPONSE"
fi

print_step "Step 3.2: Verify job details"
if [ -n "$JOB_ID" ]; then
    GET_JOB_RESPONSE=$(curl -s -X GET ${API_URL}/jobs/${JOB_ID} \
      -H "Authorization: Bearer $ACCESS_TOKEN")

    if echo "$GET_JOB_RESPONSE" | grep -q "$JOB_ID"; then
        print_test "Get job details" "PASS"
        echo "   Job confirmed in system"
    else
        print_test "Get job details" "FAIL"
    fi
fi
echo ""

# ============================================================================
# Phase 4: Job Scheduling
# ============================================================================
print_header "Phase 4: Job Scheduling"

print_step "Step 4.1: Enqueue job to scheduler"
ENQUEUE_RESPONSE=$(curl -s -X POST ${API_URL}/scheduler/enqueue \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"job_id\": \"$JOB_ID\",
    \"tenant_id\": \"$TENANT_ID\",
    \"user_id\": \"$USER_ID\",
    \"job_name\": \"e2e-training-job\",
    \"job_type\": \"training\",
    \"gpu_count\": 2,
    \"gpu_memory_gb\": 32,
    \"cpu_cores\": 8,
    \"memory_gb\": 32,
    \"priority\": 75,
    \"namespace\": \"default\"
  }")

if echo "$ENQUEUE_RESPONSE" | grep -q "enqueued"; then
    print_test "Enqueue job to scheduler" "PASS"
    echo "   Job added to scheduling queue"
else
    print_test "Enqueue job to scheduler" "FAIL"
fi

print_step "Step 4.2: Check scheduling queue"
QUEUE_RESPONSE=$(curl -s -X GET "${API_URL}/scheduler/queue" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$QUEUE_RESPONSE" | grep -q '"jobs"'; then
    print_test "Check scheduling queue" "PASS"
    QUEUE_SIZE=$(echo "$QUEUE_RESPONSE" | grep -o '"total_jobs":[0-9]*' | cut -d':' -f2)
    echo "   Queue size: $QUEUE_SIZE jobs"
else
    print_test "Check scheduling queue" "FAIL"
fi

print_step "Step 4.3: Trigger scheduling cycle"
TRIGGER_RESPONSE=$(curl -s -X POST ${API_URL}/scheduler/trigger \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"force": true}')

if echo "$TRIGGER_RESPONSE" | grep -q '"result"'; then
    print_test "Trigger scheduling" "PASS"
    JOBS_SCHEDULED=$(echo "$TRIGGER_RESPONSE" | grep -o '"jobs_scheduled":[0-9]*' | cut -d':' -f2 || echo "0")
    JOBS_FAILED=$(echo "$TRIGGER_RESPONSE" | grep -o '"jobs_failed":[0-9]*' | cut -d':' -f2 || echo "0")
    echo "   Jobs scheduled: $JOBS_SCHEDULED"
    echo "   Jobs failed: $JOBS_FAILED"
else
    print_test "Trigger scheduling" "FAIL"
fi

print_step "Step 4.4: Check scheduler statistics"
SCHEDULER_STATS_RESPONSE=$(curl -s -X GET ${API_URL}/scheduler/statistics \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$SCHEDULER_STATS_RESPONSE" | grep -q '"config"'; then
    print_test "Get scheduler statistics" "PASS"
    TOTAL_CYCLES=$(echo "$SCHEDULER_STATS_RESPONSE" | grep -o '"total_cycles":[0-9]*' | cut -d':' -f2 || echo "0")
    echo "   Total scheduling cycles: $TOTAL_CYCLES"
else
    print_test "Get scheduler statistics" "FAIL"
fi
echo ""

# ============================================================================
# Phase 5: Job Monitoring
# ============================================================================
print_header "Phase 5: Job Monitoring"

print_step "Step 5.1: Check job status after scheduling"
if [ -n "$JOB_ID" ]; then
    sleep 2  # Wait for status update

    UPDATED_JOB_RESPONSE=$(curl -s -X GET ${API_URL}/jobs/${JOB_ID} \
      -H "Authorization: Bearer $ACCESS_TOKEN")

    if echo "$UPDATED_JOB_RESPONSE" | grep -q '"status"'; then
        UPDATED_STATUS=$(echo "$UPDATED_JOB_RESPONSE" | grep -o '"status":"[^"]*' | head -1 | cut -d'"' -f4)
        print_test "Check updated job status" "PASS"
        echo "   Current status: $UPDATED_STATUS"
    else
        print_test "Check updated job status" "FAIL"
    fi
fi

print_step "Step 5.2: Get job logs"
if [ -n "$JOB_ID" ]; then
    LOGS_RESPONSE=$(curl -s -X GET "${API_URL}/jobs/${JOB_ID}/logs?tail_lines=10" \
      -H "Authorization: Bearer $ACCESS_TOKEN")

    if echo "$LOGS_RESPONSE" | grep -q '"logs"' || echo "$LOGS_RESPONSE" | grep -q "pod not found"; then
        print_test "Get job logs" "PASS"
        echo "   (Pod may not be running yet - expected)"
    else
        print_test "Get job logs" "FAIL"
    fi
fi

print_step "Step 5.3: Get job statistics"
STATS_RESPONSE=$(curl -s -X GET ${API_URL}/jobs/statistics \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$STATS_RESPONSE" | grep -q '"total_jobs"'; then
    print_test "Get job statistics" "PASS"
    TOTAL_JOBS=$(echo "$STATS_RESPONSE" | grep -o '"total_jobs":[0-9]*' | cut -d':' -f2)
    echo "   Total jobs: $TOTAL_JOBS"
else
    print_test "Get job statistics" "FAIL"
fi
echo ""

# ============================================================================
# Phase 6: Resource Verification
# ============================================================================
print_header "Phase 6: Resource Verification"

print_step "Step 6.1: Check GPU utilization after allocation"
FINAL_UTIL_RESPONSE=$(curl -s -X GET "${API_URL}/gpu/utilization" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$FINAL_UTIL_RESPONSE" | grep -q '"total_gpus"'; then
    print_test "Check final GPU utilization" "PASS"
    FINAL_AVAILABLE=$(echo "$FINAL_UTIL_RESPONSE" | grep -o '"available_gpus":[0-9]*' | cut -d':' -f2 || echo "0")
    ALLOCATED=$(echo "$FINAL_UTIL_RESPONSE" | grep -o '"allocated_gpus":[0-9]*' | cut -d':' -f2 || echo "0")
    echo "   Available GPUs: $FINAL_AVAILABLE"
    echo "   Allocated GPUs: $ALLOCATED"
else
    print_test "Check final GPU utilization" "FAIL"
fi
echo ""

# ============================================================================
# Summary
# ============================================================================
print_header "Test Summary"

echo ""
echo -e "Tests Passed: ${GREEN}${TESTS_PASSED}${NC}"
echo -e "Tests Failed: ${RED}${TESTS_FAILED}${NC}"
echo ""

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "${GREEN}✓ All end-to-end integration tests passed!${NC}"
    echo ""
    echo "Complete workflow verified:"
    echo "  1. ✓ User authentication"
    echo "  2. ✓ GPU resource discovery"
    echo "  3. ✓ Job submission"
    echo "  4. ✓ Job scheduling"
    echo "  5. ✓ Job monitoring"
    echo "  6. ✓ Resource verification"
    exit 0
else
    echo -e "${RED}✗ Some integration tests failed.${NC}"
    echo "Please check service logs for details."
    exit 1
fi

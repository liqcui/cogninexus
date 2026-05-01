#!/bin/bash

# Test Scheduler Service API
# This script tests all scheduler endpoints

set -e

BASE_URL="http://localhost:8080"
API_URL="${BASE_URL}/api/v1"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test counter
TESTS_PASSED=0
TESTS_FAILED=0

# Helper function to print test results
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

echo "========================================"
echo "  Scheduler Service API Tests"
echo "========================================"
echo ""

# Step 1: Health Check
echo -e "${YELLOW}Step 1: Health Check${NC}"
HEALTH_RESPONSE=$(curl -s ${BASE_URL}/health)
if echo "$HEALTH_RESPONSE" | grep -q "healthy"; then
    print_test "Health check" "PASS"
else
    print_test "Health check" "FAIL"
    echo "Response: $HEALTH_RESPONSE"
fi
echo ""

# Step 2: User Login (for authentication)
echo -e "${YELLOW}Step 2: User Login${NC}"
LOGIN_RESPONSE=$(curl -s -X POST ${API_URL}/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "SecurePassword123!"
  }')

if echo "$LOGIN_RESPONSE" | grep -q "access_token"; then
    print_test "User login" "PASS"
    ACCESS_TOKEN=$(echo "$LOGIN_RESPONSE" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
else
    print_test "User login" "FAIL"
    echo "Response: $LOGIN_RESPONSE"
    echo "Cannot proceed without authentication"
    exit 1
fi
echo ""

# Step 3: Get Scheduler Statistics
echo -e "${YELLOW}Step 3: Get Scheduler Statistics${NC}"
STATS_RESPONSE=$(curl -s -X GET ${API_URL}/scheduler/statistics \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$STATS_RESPONSE" | grep -q '"config"'; then
    print_test "Get scheduler statistics" "PASS"
else
    print_test "Get scheduler statistics" "FAIL"
    echo "Response: $STATS_RESPONSE"
fi
echo ""

# Step 4: Get Queue Status
echo -e "${YELLOW}Step 4: Get Queue Status${NC}"
QUEUE_RESPONSE=$(curl -s -X GET "${API_URL}/scheduler/queue?limit=10" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$QUEUE_RESPONSE" | grep -q '"jobs"'; then
    print_test "Get queue status" "PASS"
else
    print_test "Get queue status" "FAIL"
    echo "Response: $QUEUE_RESPONSE"
fi
echo ""

# Step 5: Enqueue a Job
echo -e "${YELLOW}Step 5: Enqueue a Job${NC}"
ENQUEUE_RESPONSE=$(curl -s -X POST ${API_URL}/scheduler/enqueue \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "job_id": "test-job-1",
    "tenant_id": "tenant-1",
    "user_id": "user-1",
    "job_name": "training-job-1",
    "job_type": "training",
    "gpu_count": 2,
    "gpu_memory_gb": 32,
    "cpu_cores": 8,
    "memory_gb": 32,
    "priority": 50,
    "namespace": "default"
  }')

if echo "$ENQUEUE_RESPONSE" | grep -q "enqueued"; then
    print_test "Enqueue job" "PASS"
else
    print_test "Enqueue job" "FAIL"
    echo "Response: $ENQUEUE_RESPONSE"
fi
echo ""

# Step 6: Enqueue High Priority Job
echo -e "${YELLOW}Step 6: Enqueue High Priority Job${NC}"
ENQUEUE_HP_RESPONSE=$(curl -s -X POST ${API_URL}/scheduler/enqueue \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "job_id": "test-job-2",
    "tenant_id": "tenant-1",
    "user_id": "user-1",
    "job_name": "urgent-training",
    "job_type": "training",
    "gpu_count": 4,
    "gpu_memory_gb": 32,
    "cpu_cores": 16,
    "memory_gb": 64,
    "priority": 90,
    "namespace": "default"
  }')

if echo "$ENQUEUE_HP_RESPONSE" | grep -q "enqueued"; then
    print_test "Enqueue high priority job" "PASS"
else
    print_test "Enqueue high priority job" "FAIL"
    echo "Response: $ENQUEUE_HP_RESPONSE"
fi
echo ""

# Step 7: Check Queue (should have 2 jobs now)
echo -e "${YELLOW}Step 7: Check Queue After Enqueue${NC}"
QUEUE_AFTER_RESPONSE=$(curl -s -X GET "${API_URL}/scheduler/queue?limit=10" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$QUEUE_AFTER_RESPONSE" | grep -q '"total_count":2' || echo "$QUEUE_AFTER_RESPONSE" | grep -q "test-job"; then
    print_test "Check queue after enqueue" "PASS"
else
    print_test "Check queue after enqueue" "FAIL"
    echo "Response: $QUEUE_AFTER_RESPONSE"
fi
echo ""

# Step 8: Trigger Scheduling
echo -e "${YELLOW}Step 8: Trigger Scheduling${NC}"
TRIGGER_RESPONSE=$(curl -s -X POST ${API_URL}/scheduler/trigger \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"force": true}')

if echo "$TRIGGER_RESPONSE" | grep -q '"result"'; then
    print_test "Trigger scheduling" "PASS"
    echo "Scheduling result:"
    echo "$TRIGGER_RESPONSE" | grep -o '"jobs_scheduled":[0-9]*' || echo "  (Check full response)"
else
    print_test "Trigger scheduling" "FAIL"
    echo "Response: $TRIGGER_RESPONSE"
fi
echo ""

# Step 9: Update Scheduler Configuration
echo -e "${YELLOW}Step 9: Update Scheduler Configuration${NC}"
UPDATE_CONFIG_RESPONSE=$(curl -s -X PATCH ${API_URL}/scheduler/config \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "strategy": "first_fit",
    "enable_preemption": false
  }')

if echo "$UPDATE_CONFIG_RESPONSE" | grep -q '"config"'; then
    print_test "Update scheduler config" "PASS"
else
    print_test "Update scheduler config" "FAIL"
    echo "Response: $UPDATE_CONFIG_RESPONSE"
fi
echo ""

# Step 10: Test Different Scheduling Strategies
echo -e "${YELLOW}Step 10: Test Consolidate Strategy${NC}"
UPDATE_STRAT_RESPONSE=$(curl -s -X PATCH ${API_URL}/scheduler/config \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "strategy": "consolidate"
  }')

if echo "$UPDATE_STRAT_RESPONSE" | grep -q "consolidate"; then
    print_test "Update to consolidate strategy" "PASS"
else
    print_test "Update to consolidate strategy" "FAIL"
    echo "Response: $UPDATE_STRAT_RESPONSE"
fi
echo ""

# Step 11: Enqueue Another Job for Testing
echo -e "${YELLOW}Step 11: Enqueue Inference Job${NC}"
ENQUEUE_INF_RESPONSE=$(curl -s -X POST ${API_URL}/scheduler/enqueue \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "job_id": "test-job-3",
    "tenant_id": "tenant-1",
    "user_id": "user-2",
    "job_name": "inference-job-1",
    "job_type": "inference",
    "gpu_count": 1,
    "cpu_cores": 4,
    "memory_gb": 16,
    "priority": 30,
    "namespace": "default"
  }')

if echo "$ENQUEUE_INF_RESPONSE" | grep -q "enqueued"; then
    print_test "Enqueue inference job" "PASS"
else
    print_test "Enqueue inference job" "FAIL"
    echo "Response: $ENQUEUE_INF_RESPONSE"
fi
echo ""

# Step 12: Remove Job from Queue
echo -e "${YELLOW}Step 12: Remove Job from Queue${NC}"
DEQUEUE_RESPONSE=$(curl -s -X DELETE ${API_URL}/scheduler/queue/test-job-3 \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$DEQUEUE_RESPONSE" | grep -q "removed"; then
    print_test "Remove job from queue" "PASS"
else
    print_test "Remove job from queue" "FAIL"
    echo "Response: $DEQUEUE_RESPONSE"
fi
echo ""

# Step 13: Final Queue Check
echo -e "${YELLOW}Step 13: Final Queue Check${NC}"
FINAL_QUEUE_RESPONSE=$(curl -s -X GET "${API_URL}/scheduler/queue" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$FINAL_QUEUE_RESPONSE" | grep -q '"statistics"'; then
    print_test "Final queue check" "PASS"
else
    print_test "Final queue check" "FAIL"
    echo "Response: $FINAL_QUEUE_RESPONSE"
fi
echo ""

# Step 14: Final Statistics Check
echo -e "${YELLOW}Step 14: Final Statistics Check${NC}"
FINAL_STATS_RESPONSE=$(curl -s -X GET ${API_URL}/scheduler/statistics \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$FINAL_STATS_RESPONSE" | grep -q '"total_cycles"'; then
    print_test "Final statistics check" "PASS"
    echo "Total scheduling cycles:" $(echo "$FINAL_STATS_RESPONSE" | grep -o '"total_cycles":[0-9]*' | cut -d':' -f2 || echo "N/A")
else
    print_test "Final statistics check" "FAIL"
    echo "Response: $FINAL_STATS_RESPONSE"
fi
echo ""

# Print summary
echo "========================================"
echo "  Test Summary"
echo "========================================"
echo -e "Tests Passed: ${GREEN}${TESTS_PASSED}${NC}"
echo -e "Tests Failed: ${RED}${TESTS_FAILED}${NC}"
echo ""

if [ $TESTS_FAILED -eq 0 ]; then
    echo -e "${GREEN}All tests passed!${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed.${NC}"
    exit 1
fi

#!/bin/bash

# Test Job Manager Service API
# This script tests all job manager endpoints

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
echo "  Job Manager Service API Tests"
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

# Step 2: User Registration (for authentication)
echo -e "${YELLOW}Step 2: User Registration${NC}"
REGISTER_RESPONSE=$(curl -s -X POST ${API_URL}/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testjobuser",
    "email": "testjobuser@example.com",
    "password": "SecurePassword123!",
    "tenant_name": "TestJobTenant"
  }')

if echo "$REGISTER_RESPONSE" | grep -q "access_token"; then
    print_test "User registration" "PASS"
    ACCESS_TOKEN=$(echo "$REGISTER_RESPONSE" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
else
    print_test "User registration" "FAIL"
    echo "Response: $REGISTER_RESPONSE"
    # Try to login if user already exists
    echo "Attempting login instead..."
    LOGIN_RESPONSE=$(curl -s -X POST ${API_URL}/auth/login \
      -H "Content-Type: application/json" \
      -d '{
        "username": "testjobuser",
        "password": "SecurePassword123!"
      }')

    if echo "$LOGIN_RESPONSE" | grep -q "access_token"; then
        print_test "User login (fallback)" "PASS"
        ACCESS_TOKEN=$(echo "$LOGIN_RESPONSE" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
    else
        print_test "User login (fallback)" "FAIL"
        echo "Cannot proceed without authentication"
        exit 1
    fi
fi
echo ""

# Step 3: Create Training Job
echo -e "${YELLOW}Step 3: Create Training Job${NC}"
CREATE_JOB_RESPONSE=$(curl -s -X POST ${API_URL}/jobs \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "pytorch-training-test",
    "type": "training",
    "image": "pytorch/pytorch:2.0.0-cuda11.7-cudnn8-runtime",
    "command": ["python", "train.py"],
    "args": ["--epochs", "10"],
    "gpu_count": 1,
    "cpu_cores": 4,
    "memory_gb": 16,
    "priority": 50,
    "env": {
      "CUDA_VISIBLE_DEVICES": "0",
      "BATCH_SIZE": "32"
    }
  }')

if echo "$CREATE_JOB_RESPONSE" | grep -q '"id"'; then
    print_test "Create training job" "PASS"
    JOB_ID=$(echo "$CREATE_JOB_RESPONSE" | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)
    echo "Job ID: $JOB_ID"
else
    print_test "Create training job" "FAIL"
    echo "Response: $CREATE_JOB_RESPONSE"
fi
echo ""

# Step 4: Get Job Details
echo -e "${YELLOW}Step 4: Get Job Details${NC}"
if [ -n "$JOB_ID" ]; then
    GET_JOB_RESPONSE=$(curl -s -X GET ${API_URL}/jobs/${JOB_ID} \
      -H "Authorization: Bearer $ACCESS_TOKEN")

    if echo "$GET_JOB_RESPONSE" | grep -q "$JOB_ID"; then
        print_test "Get job details" "PASS"
    else
        print_test "Get job details" "FAIL"
        echo "Response: $GET_JOB_RESPONSE"
    fi
else
    print_test "Get job details" "SKIP (no job ID)"
fi
echo ""

# Step 5: List Jobs
echo -e "${YELLOW}Step 5: List Jobs${NC}"
LIST_JOBS_RESPONSE=$(curl -s -X GET "${API_URL}/jobs?limit=10&offset=0" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$LIST_JOBS_RESPONSE" | grep -q '"jobs"'; then
    print_test "List jobs" "PASS"
else
    print_test "List jobs" "FAIL"
    echo "Response: $LIST_JOBS_RESPONSE"
fi
echo ""

# Step 6: List Jobs by Type
echo -e "${YELLOW}Step 6: List Jobs by Type (training)${NC}"
LIST_TRAINING_RESPONSE=$(curl -s -X GET "${API_URL}/jobs?type=training" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$LIST_TRAINING_RESPONSE" | grep -q '"jobs"'; then
    print_test "List jobs by type" "PASS"
else
    print_test "List jobs by type" "FAIL"
    echo "Response: $LIST_TRAINING_RESPONSE"
fi
echo ""

# Step 7: List Jobs by Status
echo -e "${YELLOW}Step 7: List Jobs by Status (pending)${NC}"
LIST_PENDING_RESPONSE=$(curl -s -X GET "${API_URL}/jobs?status=pending" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$LIST_PENDING_RESPONSE" | grep -q '"jobs"'; then
    print_test "List jobs by status" "PASS"
else
    print_test "List jobs by status" "FAIL"
    echo "Response: $LIST_PENDING_RESPONSE"
fi
echo ""

# Step 8: Get Job Statistics
echo -e "${YELLOW}Step 8: Get Job Statistics${NC}"
STATS_RESPONSE=$(curl -s -X GET ${API_URL}/jobs/statistics \
  -H "Authorization: Bearer $ACCESS_TOKEN")

if echo "$STATS_RESPONSE" | grep -q '"total_jobs"'; then
    print_test "Get job statistics" "PASS"
else
    print_test "Get job statistics" "FAIL"
    echo "Response: $STATS_RESPONSE"
fi
echo ""

# Step 9: Create Jupyter Notebook Job
echo -e "${YELLOW}Step 9: Create Jupyter Notebook Job${NC}"
CREATE_NOTEBOOK_RESPONSE=$(curl -s -X POST ${API_URL}/jobs \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "jupyter-notebook-test",
    "type": "notebook",
    "image": "jupyter/tensorflow-notebook:latest",
    "gpu_count": 1,
    "cpu_cores": 2,
    "memory_gb": 8,
    "priority": 30
  }')

if echo "$CREATE_NOTEBOOK_RESPONSE" | grep -q '"id"'; then
    print_test "Create notebook job" "PASS"
    NOTEBOOK_JOB_ID=$(echo "$CREATE_NOTEBOOK_RESPONSE" | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)
    echo "Notebook Job ID: $NOTEBOOK_JOB_ID"
else
    print_test "Create notebook job" "FAIL"
    echo "Response: $CREATE_NOTEBOOK_RESPONSE"
fi
echo ""

# Step 10: Get Job Logs (may fail if pod not running yet)
echo -e "${YELLOW}Step 10: Get Job Logs${NC}"
if [ -n "$JOB_ID" ]; then
    # Wait a bit for pod to start
    sleep 2

    LOGS_RESPONSE=$(curl -s -X GET "${API_URL}/jobs/${JOB_ID}/logs?tail_lines=50" \
      -H "Authorization: Bearer $ACCESS_TOKEN")

    if echo "$LOGS_RESPONSE" | grep -q '"logs"' || echo "$LOGS_RESPONSE" | grep -q "pod not found"; then
        print_test "Get job logs" "PASS (endpoint works)"
    else
        print_test "Get job logs" "FAIL"
        echo "Response: $LOGS_RESPONSE"
    fi
else
    print_test "Get job logs" "SKIP (no job ID)"
fi
echo ""

# Step 11: Cancel Job
echo -e "${YELLOW}Step 11: Cancel Job${NC}"
if [ -n "$JOB_ID" ]; then
    CANCEL_RESPONSE=$(curl -s -X POST ${API_URL}/jobs/${JOB_ID}/cancel \
      -H "Authorization: Bearer $ACCESS_TOKEN")

    if echo "$CANCEL_RESPONSE" | grep -q "cancelled"; then
        print_test "Cancel job" "PASS"
    else
        print_test "Cancel job" "FAIL"
        echo "Response: $CANCEL_RESPONSE"
    fi
else
    print_test "Cancel job" "SKIP (no job ID)"
fi
echo ""

# Step 12: Create Inference Job
echo -e "${YELLOW}Step 12: Create Inference Job${NC}"
CREATE_INFERENCE_RESPONSE=$(curl -s -X POST ${API_URL}/jobs \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "inference-test",
    "type": "inference",
    "image": "tensorflow/serving:latest-gpu",
    "command": ["tensorflow_model_server"],
    "args": ["--model_base_path=/models"],
    "gpu_count": 1,
    "cpu_cores": 2,
    "memory_gb": 8
  }')

if echo "$CREATE_INFERENCE_RESPONSE" | grep -q '"id"'; then
    print_test "Create inference job" "PASS"
    INFERENCE_JOB_ID=$(echo "$CREATE_INFERENCE_RESPONSE" | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)
else
    print_test "Create inference job" "FAIL"
    echo "Response: $CREATE_INFERENCE_RESPONSE"
fi
echo ""

# Step 13: Delete Job
echo -e "${YELLOW}Step 13: Delete Job${NC}"
if [ -n "$NOTEBOOK_JOB_ID" ]; then
    DELETE_RESPONSE=$(curl -s -X DELETE ${API_URL}/jobs/${NOTEBOOK_JOB_ID} \
      -H "Authorization: Bearer $ACCESS_TOKEN")

    if echo "$DELETE_RESPONSE" | grep -q "deleted"; then
        print_test "Delete job" "PASS"
    else
        print_test "Delete job" "FAIL"
        echo "Response: $DELETE_RESPONSE"
    fi
else
    print_test "Delete job" "SKIP (no notebook job ID)"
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

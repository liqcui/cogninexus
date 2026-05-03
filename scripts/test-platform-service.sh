#!/bin/bash

# Integration Tests for Platform Service
# Tests all three modules: Auth, Tenant, Settings

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

BASE_URL="http://localhost:8081"
API_BASE="$BASE_URL/api/v1"

echo -e "${GREEN}================================${NC}"
echo -e "${GREEN}Platform Service Integration Tests${NC}"
echo -e "${GREEN}================================${NC}"
echo ""

# Test counter
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# Function to run a test
run_test() {
    local test_name=$1
    local method=$2
    local endpoint=$3
    local data=$4
    local expected_status=$5

    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    echo -e "${YELLOW}Test $TOTAL_TESTS: $test_name${NC}"

    if [ -z "$data" ]; then
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$API_BASE$endpoint" \
            -H "Content-Type: application/json" \
            ${TOKEN:+-H "Authorization: Bearer $TOKEN"})
    else
        response=$(curl -s -w "\n%{http_code}" -X "$method" "$API_BASE$endpoint" \
            -H "Content-Type: application/json" \
            ${TOKEN:+-H "Authorization: Bearer $TOKEN"} \
            -d "$data")
    fi

    status_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')

    if [ "$status_code" = "$expected_status" ]; then
        echo -e "${GREEN}✓ PASSED${NC} (Status: $status_code)"
        PASSED_TESTS=$((PASSED_TESTS + 1))
        echo "$body" | jq '.' 2>/dev/null || echo "$body"
    else
        echo -e "${RED}✗ FAILED${NC} (Expected: $expected_status, Got: $status_code)"
        FAILED_TESTS=$((FAILED_TESTS + 1))
        echo "$body"
    fi
    echo ""
}

# Check if service is running
echo -e "${YELLOW}Checking if platform service is running...${NC}"
if ! curl -s "$BASE_URL/health" > /dev/null; then
    echo -e "${RED}Error: Platform service is not running on $BASE_URL${NC}"
    echo "Please start the service first:"
    echo "  ./scripts/start-platform-service.sh"
    exit 1
fi
echo -e "${GREEN}✓ Service is running${NC}"
echo ""

# ============================================================
# Auth Module Tests
# ============================================================

echo -e "${GREEN}=== Auth Module Tests ===${NC}"
echo ""

# Test 1: Health Check
run_test "Health check" "GET" "/../health" "" "200"

# Test 2: Register new user
run_test "Register new user" "POST" "/auth/register" '{
  "username": "testuser",
  "email": "testuser@example.com",
  "password": "TestPassword123!",
  "tenant_name": "Test Tenant"
}' "201"

# Test 3: Login
LOGIN_RESPONSE=$(curl -s -X POST "$API_BASE/auth/login" \
    -H "Content-Type: application/json" \
    -d '{
      "username": "testuser",
      "password": "TestPassword123!"
    }')

TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.access_token // .token // empty' 2>/dev/null)

if [ -n "$TOKEN" ]; then
    echo -e "${GREEN}✓ Login successful, token obtained${NC}"
    echo "Token: ${TOKEN:0:20}..."
    echo ""
else
    echo -e "${RED}✗ Login failed, no token received${NC}"
    echo "$LOGIN_RESPONSE"
    echo ""
fi

# Test 4: Get current user (authenticated)
if [ -n "$TOKEN" ]; then
    run_test "Get current user (/auth/me)" "GET" "/auth/me" "" "200"
fi

# Test 5: Login with wrong password
run_test "Login with wrong password" "POST" "/auth/login" '{
  "username": "testuser",
  "password": "WrongPassword"
}' "401"

# ============================================================
# Tenant Module Tests
# ============================================================

echo -e "${GREEN}=== Tenant Module Tests ===${NC}"
echo ""

if [ -n "$TOKEN" ]; then
    # Test 6: List tenants
    run_test "List tenants" "GET" "/tenants" "" "200"

    # Test 7: Create tenant
    run_test "Create new tenant" "POST" "/tenants" '{
      "name": "Demo Tenant",
      "description": "Test tenant for demo"
    }' "201"

    # Test 8: List users
    run_test "List users" "GET" "/users" "" "200"

    # Test 9: List roles
    run_test "List roles" "GET" "/roles" "" "200"
else
    echo -e "${YELLOW}Skipping tenant tests (no auth token)${NC}"
    echo ""
fi

# ============================================================
# Settings Module Tests
# ============================================================

echo -e "${GREEN}=== Settings Module Tests ===${NC}"
echo ""

if [ -n "$TOKEN" ]; then
    # Test 10: List LLM providers
    run_test "List LLM providers" "GET" "/settings/llm-providers" "" "200"

    # Test 11: Create LLM provider
    run_test "Create LLM provider" "POST" "/settings/llm-providers" '{
      "name": "Test DeepSeek",
      "provider": "deepseek",
      "model": "deepseek-chat",
      "base_url": "https://api.deepseek.com",
      "temperature": 0.7,
      "max_tokens": 4096,
      "timeout": 60,
      "enabled": true,
      "description": "Test provider"
    }' "201"

    # Test 12: Get specific provider (using hardcoded ID from seed data)
    run_test "Get LLM provider by ID" "GET" "/settings/llm-providers/deepseek-chat" "" "200"
else
    echo -e "${YELLOW}Skipping settings tests (no auth token)${NC}"
    echo ""
fi

# ============================================================
# Test Summary
# ============================================================

echo -e "${GREEN}================================${NC}"
echo -e "${GREEN}Test Summary${NC}"
echo -e "${GREEN}================================${NC}"
echo "Total Tests:  $TOTAL_TESTS"
echo -e "${GREEN}Passed:       $PASSED_TESTS${NC}"
if [ $FAILED_TESTS -gt 0 ]; then
    echo -e "${RED}Failed:       $FAILED_TESTS${NC}"
else
    echo "Failed:       $FAILED_TESTS"
fi
echo ""

if [ $FAILED_TESTS -eq 0 ]; then
    echo -e "${GREEN}All tests passed! ✓${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed ✗${NC}"
    exit 1
fi

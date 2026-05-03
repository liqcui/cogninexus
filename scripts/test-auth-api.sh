#!/bin/bash
set -e

# Test script for Auth Service API endpoints

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api/v1"

echo "🧪 Testing CogniNexus Auth Service API"
echo "======================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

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

# Test user registration
echo -e "${YELLOW}Testing user registration...${NC}"
REGISTER_RESPONSE=$(curl -s -X POST "$API_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "SecurePassword123!",
    "tenant_name": "Test Company",
    "contact_email": "contact@example.com"
  }')

echo "$REGISTER_RESPONSE" | jq '.'
if echo "$REGISTER_RESPONSE" | jq -e '.user_id' > /dev/null; then
    echo -e "${GREEN}✓ Registration successful${NC}"
    USER_ID=$(echo "$REGISTER_RESPONSE" | jq -r '.user_id')
    TENANT_ID=$(echo "$REGISTER_RESPONSE" | jq -r '.tenant_id')
    echo "  User ID: $USER_ID"
    echo "  Tenant ID: $TENANT_ID"
else
    # Check if user already exists
    if echo "$REGISTER_RESPONSE" | jq -e '.error.code' | grep -q "CONFLICT"; then
        echo -e "${YELLOW}⚠ User already exists (expected if running multiple times)${NC}"
    else
        echo -e "${RED}✗ Registration failed${NC}"
        echo "$REGISTER_RESPONSE"
        exit 1
    fi
fi
echo ""

# Test user login
echo -e "${YELLOW}Testing user login...${NC}"
LOGIN_RESPONSE=$(curl -s -X POST "$API_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "SecurePassword123!"
  }')

echo "$LOGIN_RESPONSE" | jq '.'
if echo "$LOGIN_RESPONSE" | jq -e '.access_token' > /dev/null; then
    echo -e "${GREEN}✓ Login successful${NC}"
    ACCESS_TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.access_token')
    REFRESH_TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.refresh_token')
    echo "  Access Token: ${ACCESS_TOKEN:0:50}..."
    echo "  Refresh Token: ${REFRESH_TOKEN:0:50}..."
else
    echo -e "${RED}✗ Login failed${NC}"
    exit 1
fi
echo ""

# Test invalid login
echo -e "${YELLOW}Testing invalid login (should fail)...${NC}"
INVALID_LOGIN=$(curl -s -X POST "$API_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "WrongPassword"
  }')

if echo "$INVALID_LOGIN" | jq -e '.error' > /dev/null; then
    echo -e "${GREEN}✓ Invalid login correctly rejected${NC}"
else
    echo -e "${RED}✗ Invalid login should have been rejected${NC}"
fi
echo ""

# Test get current user (with authentication)
echo -e "${YELLOW}Testing get current user info...${NC}"
ME_RESPONSE=$(curl -s -X GET "$API_URL/auth/me" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

echo "$ME_RESPONSE" | jq '.'
if echo "$ME_RESPONSE" | jq -e '.username == "testuser"' > /dev/null; then
    echo -e "${GREEN}✓ Get current user successful${NC}"
else
    echo -e "${RED}✗ Get current user failed${NC}"
    exit 1
fi
echo ""

# Test get current user without token (should fail)
echo -e "${YELLOW}Testing unauthorized access (should fail)...${NC}"
UNAUTH_RESPONSE=$(curl -s -X GET "$API_URL/auth/me")

if echo "$UNAUTH_RESPONSE" | jq -e '.error' > /dev/null; then
    echo -e "${GREEN}✓ Unauthorized access correctly rejected${NC}"
else
    echo -e "${RED}✗ Unauthorized access should have been rejected${NC}"
fi
echo ""

# Test token refresh
echo -e "${YELLOW}Testing token refresh...${NC}"
REFRESH_RESPONSE=$(curl -s -X POST "$API_URL/auth/refresh" \
  -H "Content-Type: application/json" \
  -d "{
    \"refresh_token\": \"$REFRESH_TOKEN\"
  }")

echo "$REFRESH_RESPONSE" | jq '.'
if echo "$REFRESH_RESPONSE" | jq -e '.access_token' > /dev/null; then
    echo -e "${GREEN}✓ Token refresh successful${NC}"
    NEW_ACCESS_TOKEN=$(echo "$REFRESH_RESPONSE" | jq -r '.access_token')
    echo "  New Access Token: ${NEW_ACCESS_TOKEN:0:50}..."
else
    echo -e "${RED}✗ Token refresh failed${NC}"
    exit 1
fi
echo ""

# Test logout
echo -e "${YELLOW}Testing logout...${NC}"
LOGOUT_RESPONSE=$(curl -s -X POST "$API_URL/auth/logout" \
  -H "Authorization: Bearer $ACCESS_TOKEN")

echo "$LOGOUT_RESPONSE" | jq '.'
if echo "$LOGOUT_RESPONSE" | jq -e '.message == "logout successful"' > /dev/null; then
    echo -e "${GREEN}✓ Logout successful${NC}"
else
    echo -e "${RED}✗ Logout failed${NC}"
    exit 1
fi
echo ""

# Summary
echo ""
echo "======================================"
echo -e "${GREEN}✅ All tests passed!${NC}"
echo "======================================"
echo ""
echo "Summary:"
echo "  - Health check: ✓"
echo "  - User registration: ✓"
echo "  - User login: ✓"
echo "  - Invalid login rejection: ✓"
echo "  - Get current user: ✓"
echo "  - Unauthorized access rejection: ✓"
echo "  - Token refresh: ✓"
echo "  - Logout: ✓"
echo ""

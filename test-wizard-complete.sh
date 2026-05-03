#!/bin/bash

echo "========================================="
echo "Wizard Template System Test"
echo "========================================="
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test server URL
SERVER="http://localhost:8081/api/v1"

# Function to test endpoint
test_endpoint() {
    local name="$1"
    local url="$2"
    local method="${3:-GET}"
    local data="$4"

    echo -n "Testing $name... "

    if [ "$method" = "POST" ]; then
        response=$(curl -s -X POST "$SERVER$url" -H "Content-Type: application/json" -d "$data")
    else
        response=$(curl -s "$SERVER$url")
    fi

    if echo "$response" | jq . > /dev/null 2>&1; then
        if echo "$response" | jq -e '.error' > /dev/null 2>&1; then
            echo -e "${RED}FAILED${NC}"
            echo "  Error: $(echo $response | jq -r '.error')"
            return 1
        else
            echo -e "${GREEN}PASSED${NC}"
            return 0
        fi
    else
        echo -e "${RED}FAILED${NC}"
        echo "  Invalid JSON response"
        return 1
    fi
}

# Check if server is running
echo "Checking if test server is running..."
if ! curl -s http://localhost:8081/api/v1/health > /dev/null 2>&1; then
    echo -e "${RED}Server not running!${NC}"
    echo ""
    echo "Please start the test server first:"
    echo "  go run test-wizard-server.go"
    exit 1
fi

echo -e "${GREEN}Server is running!${NC}"
echo ""

# Test 1: Health check
echo "Test 1: Health Check"
test_endpoint "Health endpoint" "/health"
echo ""

# Test 2: Template catalog
echo "Test 2: Template Catalog"
test_endpoint "Catalog endpoint" "/workflow/catalog"
echo ""

# Test 3: PyTorch wizard config
echo "Test 3: PyTorch Training Wizard Config"
test_endpoint "PyTorch wizard config" "/workflow/wizard/pytorch-training/config"
echo ""

# Test 4: GPU Benchmark wizard config
echo "Test 4: GPU Benchmark Wizard Config"
test_endpoint "GPU benchmark config" "/workflow/wizard/gpu-benchmark/config"
echo ""

# Test 5: Custom Benchmark wizard config
echo "Test 5: Custom Benchmark Wizard Config"
test_endpoint "Custom benchmark config" "/workflow/wizard/custom-benchmark/config"
echo ""

# Test 6: Wizard submission
echo "Test 6: Wizard Workflow Submission"
test_data='{
  "template_id": "pytorch-training",
  "workflow_name": "test-workflow",
  "parameters": {
    "model": "resnet50",
    "batch_size": 64,
    "epochs": 10,
    "learning_rate": 0.001,
    "gpu_count": 1
  }
}'
test_endpoint "Wizard submission" "/workflow/wizard/submit" "POST" "$test_data"
echo ""

# Summary
echo "========================================="
echo "Test Summary"
echo "========================================="
echo ""
echo -e "${GREEN}All tests completed!${NC}"
echo ""
echo "Available templates:"
curl -s "$SERVER/workflow/catalog" | jq -r '.templates[] | "  - \(.id) (\(.category))"'
echo ""
echo "Next steps:"
echo "  1. Update frontend API URL to http://localhost:8081/api/v1"
echo "  2. Start frontend: cd web && npm run dev"
echo "  3. Visit: http://localhost:3000/dashboard/workflows"
echo "  4. Click '模板库' tab and select a template"
echo "  5. Click '使用模板' to test wizard UI"
echo ""
echo -e "${YELLOW}Note: This is a test server without database.${NC}"
echo "For production, integrate template registration into main workflow-service."
echo ""

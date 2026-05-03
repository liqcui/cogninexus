#!/bin/bash

# Test wizard API endpoint directly
echo "Testing Wizard API..."
echo ""

# Test 1: Get wizard config for pytorch-training template
echo "1. Testing GET /api/v1/workflow/wizard/pytorch-training/config"
curl -s http://localhost:8080/api/v1/workflow/wizard/pytorch-training/config | jq '.'
echo ""

# Test 2: Get wizard config for gpu-benchmark template
echo "2. Testing GET /api/v1/workflow/wizard/gpu-benchmark/config"
curl -s http://localhost:8080/api/v1/workflow/wizard/gpu-benchmark/config | jq '.'
echo ""

# Test 3: Submit wizard
echo "3. Testing POST /api/v1/workflow/wizard/submit"
curl -s -X POST http://localhost:8080/api/v1/workflow/wizard/submit \
  -H "Content-Type: application/json" \
  -d '{
    "template_id": "pytorch-training",
    "workflow_name": "test-workflow",
    "parameters": {
      "model": "resnet50",
      "batch_size": 64
    }
  }' | jq '.'
echo ""

echo "✅ Test complete"

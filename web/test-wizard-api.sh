#!/bin/bash

# Test Workflow Wizard API

WORKFLOW_API_BASE="${WORKFLOW_API_BASE:-http://localhost:8080}"

echo "=== Testing Workflow Wizard API ==="
echo "API Base: $WORKFLOW_API_BASE"
echo

# Test 1: Get Wizard Config for a template
echo "Test 1: Get Wizard Config"
curl -s "$WORKFLOW_API_BASE/api/v1/workflow/wizard/gpu-benchmark/config" | jq -C '.' 2>/dev/null || echo "Not available yet - need to start service"
echo
echo

# Test 2: List workflow categories
echo "Test 2: List Categories"
curl -s "$WORKFLOW_API_BASE/api/v1/workflow/categories" | jq -C '.' 2>/dev/null || echo "Not available yet"
echo
echo

# Test 3: Get template catalog
echo "Test 3: Get Template Catalog"
curl -s "$WORKFLOW_API_BASE/api/v1/workflow/catalog" | jq -C '.statistics' 2>/dev/null || echo "Not available yet"
echo

echo "=== Test Complete ==="

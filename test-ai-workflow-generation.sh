#!/bin/bash

echo "========================================="
echo "Test AI Workflow Generation"
echo "========================================="
echo ""

# Workflow service endpoint
WORKFLOW_API="http://localhost:8080"

# Test 1: Generate workflow from natural language
echo "Test 1: Generate PyTorch Training Workflow"
echo "-------------------------------------------"
echo "Request: Generate a PyTorch training workflow with 4 GPUs"
echo ""

response=$(curl -s -X POST "$WORKFLOW_API/api/v1/ai/generate-template" \
  -H "Content-Type: application/json" \
  -d '{
    "user_input": "Train a ResNet-50 model on ImageNet dataset using PyTorch with 4 A100 GPUs"
  }')

echo "Response:"
echo "$response" | jq '.' 2>/dev/null || echo "$response"
echo ""
echo ""

# Test 2: Simpler request
echo "Test 2: Generate Data Processing Workflow"
echo "-------------------------------------------"
echo "Request: Generate a simple data preprocessing workflow"
echo ""

response=$(curl -s -X POST "$WORKFLOW_API/api/v1/ai/generate-template" \
  -H "Content-Type: application/json" \
  -d '{
    "user_input": "Preprocess CSV data using pandas and save to Parquet format"
  }')

echo "Response:"
echo "$response" | jq '.' 2>/dev/null || echo "$response"
echo ""
echo ""

# Test 3: Check available templates
echo "Test 3: List Available Workflow Templates"
echo "-------------------------------------------"

response=$(curl -s "$WORKFLOW_API/api/v1/workflows/templates")

echo "Response:"
echo "$response" | jq '.' 2>/dev/null || echo "$response"
echo ""
echo ""

# Test 4: Test AI Chat
echo "Test 4: Test AI Chat"
echo "-------------------------------------------"

response=$(curl -s -X POST "$WORKFLOW_API/api/v1/ai/chat" \
  -H "Content-Type: application/json" \
  -d '{
    "messages": [
      {
        "role": "user",
        "content": "What are the best practices for training deep learning models on GPUs?"
      }
    ]
  }')

echo "Response:"
echo "$response" | jq '.' 2>/dev/null || echo "$response"
echo ""

echo "========================================="
echo "Tests Complete"
echo "========================================="

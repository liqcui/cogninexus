#!/bin/bash

# 测试Workflow API
# 使用方法: ./test-workflow-api.sh

WORKFLOW_API="http://localhost:8084"

echo "========================================="
echo "测试 Workflow Service API"
echo "========================================="
echo ""

# 1. 测试健康检查
echo "1. 测试健康检查..."
curl -s "${WORKFLOW_API}/health" | jq '.'
echo ""

# 2. 测试创建工作流
echo "2. 测试创建工作流..."
RESPONSE=$(curl -s -X POST "${WORKFLOW_API}/api/v1/workflows" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试工作流-'$(date +%s)'",
    "template_id": "gpu-benchmark",
    "parameters": {
      "description": "这是一个测试工作流"
    }
  }')

echo "$RESPONSE" | jq '.'

# 提取workflow ID
WORKFLOW_ID=$(echo "$RESPONSE" | jq -r '.workflow.id // empty')

if [ -z "$WORKFLOW_ID" ]; then
  echo "❌ 创建工作流失败"
  exit 1
fi

echo "✅ 工作流创建成功，ID: $WORKFLOW_ID"
echo ""

# 3. 测试列出工作流
echo "3. 测试列出工作流..."
curl -s "${WORKFLOW_API}/api/v1/workflows" | jq '.'
echo ""

# 4. 测试获取工作流详情
echo "4. 测试获取工作流详情 (ID: $WORKFLOW_ID)..."
curl -s "${WORKFLOW_API}/api/v1/workflows/${WORKFLOW_ID}" | jq '.'
echo ""

# 5. 测试获取统计信息
echo "5. 测试获取统计信息..."
curl -s "${WORKFLOW_API}/api/v1/workflows/statistics" | jq '.'
echo ""

echo "========================================="
echo "✅ 所有测试完成"
echo "========================================="

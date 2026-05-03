#!/bin/bash

echo "========================================="
echo "测试 Ollama AI 工作流生成"
echo "========================================="
echo ""

# 测试Ollama连接
echo "1. 测试Ollama连接..."
RESPONSE=$(curl -s http://localhost:11434/api/chat -d '{
  "model": "deepseek-r1:latest",
  "messages": [
    {
      "role": "system",
      "content": "你是一个专业的GPU工作流生成助手。请根据用户需求生成工作流定义。"
    },
    {
      "role": "user",
      "content": "创建一个GPU性能测试工作流，测试NVIDIA A100的计算能力"
    }
  ],
  "stream": false
}')

if [ $? -ne 0 ]; then
    echo "❌ Ollama连接失败"
    exit 1
fi

echo "✅ Ollama连接成功"
echo ""

echo "2. AI生成的响应:"
echo "$RESPONSE" | jq -r '.message.content' | head -50
echo ""

echo "========================================="
echo "✅ 测试完成"
echo "========================================="

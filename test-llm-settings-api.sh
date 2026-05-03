#!/bin/bash

# Test script for LLM Settings API
# Usage: ./test-llm-settings-api.sh

set -e

API_BASE="http://localhost:8080/api/v1/settings/llm-providers"

echo "========================================="
echo "Testing LLM Settings API"
echo "========================================="
echo ""

echo "1. List all providers"
echo "-------------------------------------"
curl -s "${API_BASE}" | jq .
echo ""

echo "2. Get specific provider (ollama-granite)"
echo "-------------------------------------"
curl -s "${API_BASE}/ollama-granite" | jq .
echo ""

echo "3. Create a new provider (OpenAI GPT-3.5)"
echo "-------------------------------------"
curl -s -X POST "${API_BASE}" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "OpenAI GPT-3.5 Turbo",
    "provider": "openai",
    "model": "gpt-3.5-turbo",
    "api_key": "sk-test-key-placeholder",
    "temperature": 0.7,
    "max_tokens": 4096,
    "timeout": 60,
    "enabled": true,
    "description": "Fast and cost-effective OpenAI model",
    "estimated_response_time": "5-15秒"
  }' | jq .
echo ""

echo "4. List providers again (should show new one)"
echo "-------------------------------------"
curl -s "${API_BASE}" | jq '.providers | length'
echo ""

echo "5. Update the OpenAI provider"
echo "-------------------------------------"
curl -s -X PUT "${API_BASE}/openai-gpt-3.5-turbo" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "OpenAI GPT-3.5 Turbo (Updated)",
    "provider": "openai",
    "model": "gpt-3.5-turbo",
    "api_key": "sk-test-key-placeholder-updated",
    "temperature": 0.8,
    "max_tokens": 8192,
    "timeout": 90,
    "enabled": true,
    "description": "Updated configuration",
    "estimated_response_time": "5-15秒"
  }' | jq .
echo ""

echo "6. Set DeepSeek as default"
echo "-------------------------------------"
curl -s -X POST "${API_BASE}/ollama-deepseek/set-default" | jq .
echo ""

echo "7. Verify default changed"
echo "-------------------------------------"
curl -s "${API_BASE}" | jq '.providers[] | select(.is_default == true) | .name'
echo ""

echo "8. Set Granite back as default"
echo "-------------------------------------"
curl -s -X POST "${API_BASE}/ollama-granite/set-default" | jq .
echo ""

echo "9. Try to delete default provider (should fail)"
echo "-------------------------------------"
curl -s -X DELETE "${API_BASE}/ollama-granite" | jq .
echo ""

echo "10. Delete the OpenAI provider (should succeed)"
echo "-------------------------------------"
curl -s -X DELETE "${API_BASE}/openai-gpt-3.5-turbo"
echo "Success (no content)"
echo ""

echo "11. Verify OpenAI provider deleted"
echo "-------------------------------------"
curl -s "${API_BASE}" | jq '.providers | length'
echo ""

echo "========================================="
echo "✅ All tests completed!"
echo "========================================="

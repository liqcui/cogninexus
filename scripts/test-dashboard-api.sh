#!/bin/bash

# Dashboard API测试脚本

echo "================================"
echo "Dashboard API 测试"
echo "================================"
echo ""

# API地址
API_URL="http://localhost:8080"

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试1: 健康检查
echo "测试1: 健康检查"
echo "GET $API_URL/health"
echo ""

response=$(curl -s -w "\n%{http_code}" $API_URL/health)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" == "200" ]; then
    echo -e "${GREEN}✓ 健康检查通过${NC}"
    echo "响应: $body"
else
    echo -e "${RED}✗ 健康检查失败 (HTTP $http_code)${NC}"
    echo "响应: $body"
fi

echo ""
echo "================================"
echo ""

# 测试2: 获取统计数据
echo "测试2: 获取Dashboard统计数据"
echo "GET $API_URL/api/dashboard/stats"
echo ""

response=$(curl -s -w "\n%{http_code}" $API_URL/api/dashboard/stats)
http_code=$(echo "$response" | tail -n1)
body=$(echo "$response" | head -n-1)

if [ "$http_code" == "200" ]; then
    echo -e "${GREEN}✓ 统计数据获取成功${NC}"
    echo "响应:"
    echo "$body" | python3 -m json.tool 2>/dev/null || echo "$body"
else
    echo -e "${RED}✗ 统计数据获取失败 (HTTP $http_code)${NC}"
    echo "响应: $body"
fi

echo ""
echo "================================"
echo ""

# 测试3: CORS测试
echo "测试3: CORS配置测试"
echo "OPTIONS $API_URL/api/dashboard/stats"
echo ""

cors_headers=$(curl -s -I -X OPTIONS \
    -H "Origin: http://localhost:3001" \
    -H "Access-Control-Request-Method: GET" \
    $API_URL/api/dashboard/stats | grep -i "access-control")

if [ -n "$cors_headers" ]; then
    echo -e "${GREEN}✓ CORS配置正确${NC}"
    echo "CORS Headers:"
    echo "$cors_headers"
else
    echo -e "${YELLOW}⚠ 未检测到CORS headers${NC}"
fi

echo ""
echo "================================"
echo ""

# 测试4: 响应时间测试
echo "测试4: 响应时间测试"
echo ""

total_time=$(curl -o /dev/null -s -w '%{time_total}' $API_URL/api/dashboard/stats)
echo "总响应时间: ${total_time}秒"

if (( $(echo "$total_time < 1.0" | bc -l) )); then
    echo -e "${GREEN}✓ 响应速度良好 (<1秒)${NC}"
elif (( $(echo "$total_time < 3.0" | bc -l) )); then
    echo -e "${YELLOW}⚠ 响应速度一般 (1-3秒)${NC}"
else
    echo -e "${RED}✗ 响应速度慢 (>3秒)${NC}"
fi

echo ""
echo "================================"
echo "测试完成"
echo "================================"

#!/bin/bash

echo "========================================="
echo "启动Podman Machine"
echo "========================================="
echo ""

# 检查Podman machine是否存在
if ! podman machine list 2>/dev/null | grep -q "podman-machine"; then
    echo "🔧 初始化Podman machine..."
    podman machine init
fi

# 检查machine状态
echo "📊 检查Podman machine状态..."
podman machine list

# 启动machine
if podman machine list | grep -q "Currently running"; then
    echo "✅ Podman machine已在运行"
else
    echo "🚀 启动Podman machine..."
    podman machine start
fi

echo ""
echo "验证Podman连接..."
sleep 2

if podman info &> /dev/null; then
    echo "✅ Podman运行正常！"
    echo ""
    podman info | head -15
else
    echo "❌ Podman连接失败"
    echo "请尝试:"
    echo "  podman machine stop"
    echo "  podman machine start"
    exit 1
fi

echo ""
echo "========================================="
echo "✅ Podman准备就绪"
echo "========================================="
echo ""
echo "下一步: 运行 ./setup-k8s-cluster.sh 创建Kubernetes集群"

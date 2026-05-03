#!/bin/bash

# Consul镜像快速下载脚本
# 支持多个国内镜像源，自动选择最快的源

set -e

CONSUL_VERSION="1.22.2"
ARCH=$(uname -m)

# 检测架构
if [[ "$ARCH" == "arm64" ]] || [[ "$ARCH" == "aarch64" ]]; then
    ARCH_TAG="linuxarm64"
    echo "✓ 检测到架构: ARM64"
elif [[ "$ARCH" == "x86_64" ]] || [[ "$ARCH" == "amd64" ]]; then
    ARCH_TAG="linuxamd64"
    echo "✓ 检测到架构: AMD64"
else
    echo "❌ 不支持的架构: $ARCH"
    exit 1
fi

# 检测容器运行时
if command -v podman &> /dev/null; then
    CONTAINER_CMD="podman"
    echo "✓ 使用Podman"
elif command -v docker &> /dev/null; then
    CONTAINER_CMD="docker"
    echo "✓ 使用Docker"
else
    echo "❌ 未找到Docker或Podman，请先安装"
    exit 1
fi

# 镜像源列表（按优先级排序）
declare -A MIRRORS=(
    ["华为云"]="swr.cn-north-4.myhuaweicloud.com/ddn-k8s/docker.io/hashicorp/consul:${CONSUL_VERSION}-${ARCH_TAG}"
    ["DaoCloud"]="docker.m.daocloud.io/hashicorp/consul:${CONSUL_VERSION}"
    ["阿里云"]="registry.cn-hangzhou.aliyuncs.com/google_containers/consul:${CONSUL_VERSION}"
    ["Docker Hub"]="docker.io/hashicorp/consul:${CONSUL_VERSION}"
)

TARGET_IMAGE="docker.io/hashicorp/consul:${CONSUL_VERSION}"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "  Consul镜像下载工具"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "目标镜像: $TARGET_IMAGE"
echo "容器工具: $CONTAINER_CMD"
echo ""

# 菜单选项
echo "请选择镜像源:"
echo ""
echo "1) 华为云镜像 (推荐 - 国内速度快) ✅"
echo "2) DaoCloud镜像"
echo "3) 阿里云镜像"
echo "4) Docker Hub (官方)"
echo "5) 自动选择 (依次尝试)"
echo ""
read -p "请输入选项 [1-5]: " choice

download_from_mirror() {
    local mirror_name=$1
    local mirror_url=$2
    
    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "📥 正在从 ${mirror_name} 下载..."
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo ""
    echo "镜像地址: $mirror_url"
    echo ""
    
    if $CONTAINER_CMD pull "$mirror_url"; then
        echo ""
        echo "✅ 下载成功！"
        echo ""
        
        # 如果不是目标tag，重新打标签
        if [[ "$mirror_url" != "$TARGET_IMAGE" ]]; then
            echo "📦 重新打标签为: $TARGET_IMAGE"
            $CONTAINER_CMD tag "$mirror_url" "$TARGET_IMAGE"
            echo "✅ 打标签完成"
        fi
        
        return 0
    else
        echo ""
        echo "❌ 从 ${mirror_name} 下载失败"
        return 1
    fi
}

case $choice in
    1)
        download_from_mirror "华为云" "${MIRRORS[华为云]}" || exit 1
        ;;
    2)
        download_from_mirror "DaoCloud" "${MIRRORS[DaoCloud]}" || exit 1
        ;;
    3)
        download_from_mirror "阿里云" "${MIRRORS[阿里云]}" || exit 1
        ;;
    4)
        download_from_mirror "Docker Hub" "${MIRRORS[Docker Hub]}" || exit 1
        ;;
    5)
        echo ""
        echo "🔄 自动模式：依次尝试各个镜像源..."
        echo ""
        
        SUCCESS=0
        for mirror_name in "华为云" "DaoCloud" "阿里云" "Docker Hub"; do
            if download_from_mirror "$mirror_name" "${MIRRORS[$mirror_name]}"; then
                SUCCESS=1
                break
            fi
            echo ""
            echo "⏭️  尝试下一个镜像源..."
            sleep 2
        done
        
        if [[ $SUCCESS -eq 0 ]]; then
            echo ""
            echo "❌ 所有镜像源均下载失败"
            echo ""
            echo "建议："
            echo "1. 检查网络连接"
            echo "2. 尝试使用代理"
            echo "3. 访问 https://docker.aityp.com/s/docker.io 获取镜像加速服务"
            exit 1
        fi
        ;;
    *)
        echo "❌ 无效选项"
        exit 1
        ;;
esac

# 验证镜像
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🔍 验证镜像..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

if $CONTAINER_CMD images "$TARGET_IMAGE" | grep -q consul; then
    echo "✅ 镜像验证成功！"
    echo ""
    $CONTAINER_CMD images "$TARGET_IMAGE"
    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "🎉 下载完成！"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo ""
    echo "下一步："
    echo ""
    echo "1. 启动Consul:"
    echo "   $CONTAINER_CMD run -d --name=consul -p 8500:8500 \\"
    echo "     $TARGET_IMAGE agent -dev -ui -client=0.0.0.0"
    echo ""
    echo "2. 验证运行:"
    echo "   curl http://localhost:8500/v1/status/leader"
    echo ""
    echo "3. 访问UI:"
    echo "   open http://localhost:8500/ui"
    echo ""
else
    echo "❌ 镜像验证失败"
    exit 1
fi

#!/bin/bash

set -e

echo "========================================="
echo "CogniNexus - 本地Kubernetes集群设置"
echo "使用Kind + 国内镜像加速"
echo "========================================="
echo ""

# 颜色定义
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# 检查依赖
echo -e "${BLUE}1. 检查依赖工具...${NC}"

if ! command -v kind &> /dev/null; then
    echo -e "${RED}❌ kind未安装${NC}"
    echo "安装方法:"
    echo "  brew install kind"
    exit 1
fi
echo -e "${GREEN}✅ kind已安装${NC}"

if ! command -v kubectl &> /dev/null; then
    echo -e "${RED}❌ kubectl未安装${NC}"
    echo "安装方法:"
    echo "  brew install kubectl"
    exit 1
fi
echo -e "${GREEN}✅ kubectl已安装${NC}"

# 检查容器运行时 (Docker或Podman)
CONTAINER_RUNTIME=""
if command -v podman &> /dev/null; then
    CONTAINER_RUNTIME="podman"
    export KIND_EXPERIMENTAL_PROVIDER=podman
    echo -e "${GREEN}✅ 使用Podman作为容器运行时${NC}"

    # 检查Podman是否运行
    if ! podman info &> /dev/null; then
        echo -e "${RED}❌ Podman未运行${NC}"
        echo "请先启动Podman服务"
        exit 1
    fi
    echo -e "${GREEN}✅ Podman正在运行${NC}"

elif command -v docker &> /dev/null; then
    CONTAINER_RUNTIME="docker"
    echo -e "${GREEN}✅ 使用Docker作为容器运行时${NC}"

    # 检查Docker是否运行
    if ! docker info &> /dev/null; then
        echo -e "${RED}❌ Docker未运行${NC}"
        echo "请先启动Docker Desktop"
        exit 1
    fi
    echo -e "${GREEN}✅ Docker正在运行${NC}"

else
    echo -e "${RED}❌ 未找到Docker或Podman${NC}"
    echo "请安装其中之一:"
    echo "  Podman: brew install podman"
    echo "  Docker: brew install --cask docker"
    exit 1
fi

echo ""

# 检查现有集群
echo -e "${BLUE}2. 检查现有集群...${NC}"
if kind get clusters 2>/dev/null | grep -q "cogninexus-dev"; then
    echo -e "${YELLOW}⚠️  集群 'cogninexus-dev' 已存在${NC}"
    read -p "是否删除现有集群并重新创建? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "删除现有集群..."
        kind delete cluster --name cogninexus-dev
        echo -e "${GREEN}✅ 已删除现有集群${NC}"
    else
        echo "使用现有集群"
        kubectl cluster-info --context kind-cogninexus-dev
        exit 0
    fi
fi

echo ""

# 创建集群
echo -e "${BLUE}3. 创建Kind集群...${NC}"
echo "配置文件: k8s/kind-cluster-config.yaml"
echo "集群名称: cogninexus-dev"
echo "节点数量: 1 control-plane + 2 workers"
echo ""

kind create cluster --config k8s/kind-cluster-config.yaml

echo ""
echo -e "${GREEN}✅ 集群创建成功${NC}"

# 等待节点就绪
echo ""
echo -e "${BLUE}4. 等待节点就绪...${NC}"
kubectl wait --for=condition=Ready nodes --all --timeout=300s

echo ""
echo -e "${GREEN}✅ 所有节点已就绪${NC}"

# 显示集群信息
echo ""
echo -e "${BLUE}5. 集群信息:${NC}"
echo ""
kubectl cluster-info --context kind-cogninexus-dev
echo ""
kubectl get nodes -o wide

echo ""
echo -e "${BLUE}6. 配置国内镜像加速...${NC}"
echo "已在集群配置中设置以下镜像源:"
echo "  - Docker Hub: registry.cn-hangzhou.aliyuncs.com"
echo "  - GCR: gcr.mirrors.ustc.edu.cn"
echo "  - K8s Registry: registry.cn-hangzhou.aliyuncs.com/google_containers"
echo "  - Quay: quay.mirrors.ustc.edu.cn"
echo -e "${GREEN}✅ 镜像加速配置完成${NC}"

echo ""
echo -e "${BLUE}7. 安装Argo Workflows...${NC}"

# 创建argo命名空间
kubectl create namespace argo || true

# 使用国内镜像安装Argo Workflows
echo "下载Argo Workflows安装清单..."

# 下载官方清单
curl -sSL https://github.com/argoproj/argo-workflows/releases/download/v3.5.2/install.yaml > /tmp/argo-install.yaml 2>/dev/null || {
    echo -e "${YELLOW}⚠️  无法下载官方清单，使用备用方法${NC}"
    kubectl apply -n argo -f https://raw.githubusercontent.com/argoproj/argo-workflows/stable/manifests/quick-start-postgres.yaml
}

if [ -f /tmp/argo-install.yaml ]; then
    # 替换为国内镜像
    sed -i '' 's|quay.io/argoproj|registry.cn-hangzhou.aliyuncs.com/argoproj|g' /tmp/argo-install.yaml 2>/dev/null || \
    sed -i 's|quay.io/argoproj|registry.cn-hangzhou.aliyuncs.com/argoproj|g' /tmp/argo-install.yaml

    # 应用配置
    kubectl apply -n argo -f /tmp/argo-install.yaml

    # 清理
    rm /tmp/argo-install.yaml
fi

echo ""
echo -e "${YELLOW}等待Argo Workflows Pod启动...${NC}"
kubectl wait --for=condition=Ready pods --all -n argo --timeout=300s || {
    echo -e "${YELLOW}⚠️  部分Pod可能需要更长时间启动${NC}"
    kubectl get pods -n argo
}

echo ""
echo -e "${GREEN}✅ Argo Workflows安装完成${NC}"

# 显示Argo状态
echo ""
echo -e "${BLUE}8. Argo Workflows状态:${NC}"
kubectl get pods -n argo

echo ""
echo "========================================="
echo -e "${GREEN}✅ 集群设置完成！${NC}"
echo "========================================="
echo ""
echo -e "${BLUE}集群信息:${NC}"
echo "  名称: cogninexus-dev"
echo "  Context: kind-cogninexus-dev"
echo "  节点数: $(kubectl get nodes --no-headers | wc -l | tr -d ' ')"
echo "  Argo命名空间: argo"
echo ""
echo -e "${BLUE}常用命令:${NC}"
echo "  查看集群: kubectl cluster-info"
echo "  查看节点: kubectl get nodes"
echo "  查看Pod: kubectl get pods -A"
echo "  查看Argo: kubectl get pods -n argo"
echo "  Argo UI: kubectl port-forward -n argo svc/argo-server 2746:2746"
echo "  删除集群: kind delete cluster --name cogninexus-dev"
echo ""
echo -e "${BLUE}下一步:${NC}"
echo "  1. 访问Argo UI: kubectl port-forward -n argo svc/argo-server 2746:2746"
echo "     然后访问 http://localhost:2746"
echo "  2. 提交测试工作流: kubectl apply -f k8s/test-workflow.yaml"
echo "  3. 配置CogniNexus使用此集群"
echo ""

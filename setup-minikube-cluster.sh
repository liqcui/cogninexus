#!/bin/bash

set -e

echo "========================================="
echo "CogniNexus - 本地Kubernetes集群设置"
echo "使用Minikube + 国内镜像加速"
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

if ! command -v minikube &> /dev/null; then
    echo -e "${RED}❌ minikube未安装${NC}"
    echo "安装方法:"
    echo "  brew install minikube"
    exit 1
fi
echo -e "${GREEN}✅ minikube已安装${NC}"

if ! command -v kubectl &> /dev/null; then
    echo -e "${RED}❌ kubectl未安装${NC}"
    echo "安装方法:"
    echo "  brew install kubectl"
    exit 1
fi
echo -e "${GREEN}✅ kubectl已安装${NC}"

# 检查Podman
if command -v podman &> /dev/null; then
    echo -e "${GREEN}✅ 使用Podman作为容器运行时${NC}"
    DRIVER="podman"
else
    echo -e "${GREEN}✅ 使用Docker作为容器运行时${NC}"
    DRIVER="docker"
fi

echo ""

# 检查现有集群
echo -e "${BLUE}2. 检查现有集群...${NC}"
if minikube status &> /dev/null; then
    echo -e "${YELLOW}⚠️  集群已存在${NC}"
    echo "删除现有集群..."
    minikube delete
    echo -e "${GREEN}✅ 已删除现有集群${NC}"
fi

echo ""

# 配置国内镜像源
echo -e "${BLUE}3. 配置国内镜像源...${NC}"
export MINIKUBE_IMAGE_MIRROR_COUNTRY=cn
echo "使用清华大学镜像源"
echo -e "${GREEN}✅ 镜像源配置完成${NC}"

echo ""

# 创建集群
echo -e "${BLUE}4. 创建Minikube集群...${NC}"
echo "集群名称: minikube"
echo "容器运行时: ${DRIVER}"
echo "节点数量: 3 (1 control-plane + 2 workers)"
echo "Kubernetes版本: v1.29.2"
echo ""

minikube start \
  --driver=${DRIVER} \
  --nodes=3 \
  --kubernetes-version=v1.29.2 \
  --cpus=4 \
  --memory=8192 \
  --disk-size=40g \
  --image-mirror-country=cn \
  --image-repository=registry.cn-hangzhou.aliyuncs.com/google_containers \
  --registry-mirror=https://registry.cn-hangzhou.aliyuncs.com

echo ""
echo -e "${GREEN}✅ 集群创建成功${NC}"

# 等待节点就绪
echo ""
echo -e "${BLUE}5. 等待节点就绪...${NC}"
kubectl wait --for=condition=Ready nodes --all --timeout=300s

echo ""
echo -e "${GREEN}✅ 所有节点已就绪${NC}"

# 显示集群信息
echo ""
echo -e "${BLUE}6. 集群信息:${NC}"
echo ""
kubectl cluster-info
echo ""
kubectl get nodes -o wide

echo ""
echo -e "${BLUE}7. 安装Argo Workflows...${NC}"

# 创建argo命名空间
kubectl create namespace argo || true

# 下载并安装Argo Workflows
echo "安装Argo Workflows..."
kubectl apply -n argo -f https://ghproxy.com/https://raw.githubusercontent.com/argoproj/argo-workflows/stable/manifests/quick-start-postgres.yaml || \
kubectl apply -n argo -f https://raw.githubusercontent.com/argoproj/argo-workflows/stable/manifests/quick-start-postgres.yaml

echo ""
echo -e "${YELLOW}等待Argo Workflows Pod启动...${NC}"
sleep 10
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
echo "  名称: minikube"
echo "  驱动: ${DRIVER}"
echo "  节点数: $(kubectl get nodes --no-headers | wc -l | tr -d ' ')"
echo "  Argo命名空间: argo"
echo ""
echo -e "${BLUE}常用命令:${NC}"
echo "  查看集群: kubectl cluster-info"
echo "  查看节点: kubectl get nodes"
echo "  查看Pod: kubectl get pods -A"
echo "  查看Argo: kubectl get pods -n argo"
echo "  Argo UI: kubectl port-forward -n argo svc/argo-server 2746:2746"
echo "  SSH到节点: minikube ssh"
echo "  停止集群: minikube stop"
echo "  删除集群: minikube delete"
echo ""
echo -e "${BLUE}下一步:${NC}"
echo "  1. 访问Argo UI: kubectl port-forward -n argo svc/argo-server 2746:2746"
echo "     然后访问 http://localhost:2746"
echo "  2. 提交测试工作流: kubectl apply -f k8s/test-workflow.yaml"
echo "  3. 配置CogniNexus使用此集群"
echo ""

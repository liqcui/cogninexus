#!/bin/bash
#
# Build All Benchmark Tools
# 构建所有基准测试工具的Docker镜像
#

set -e

# 颜色输出
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 配置
REGISTRY="${DOCKER_REGISTRY:-docker.io}"
NAMESPACE="${DOCKER_NAMESPACE:-cogninexus}"
TAG="${DOCKER_TAG:-latest}"

echo -e "${BLUE}======================================${NC}"
echo -e "${BLUE}  构建CogniNexus基准测试工具集${NC}"
echo -e "${BLUE}======================================${NC}"
echo ""
echo "Registry: $REGISTRY"
echo "Namespace: $NAMESPACE"
echo "Tag: $TAG"
echo ""

# 构建函数
build_image() {
    local tool_name=$1
    local tool_dir=$2

    echo -e "${GREEN}构建 ${tool_name}...${NC}"

    if [ ! -d "$tool_dir" ]; then
        echo -e "${YELLOW}警告: 目录 $tool_dir 不存在，跳过${NC}"
        return
    fi

    cd "$tool_dir"

    local image_name="${REGISTRY}/${NAMESPACE}/${tool_name}:${TAG}"

    echo "  镜像名称: $image_name"
    docker build -t "$image_name" .

    if [ $? -eq 0 ]; then
        echo -e "${GREEN}  ✅ 构建成功: $image_name${NC}"

        # 可选：推送到远程仓库
        if [ "$PUSH_TO_REGISTRY" = "true" ]; then
            echo "  推送镜像到远程仓库..."
            docker push "$image_name"
            echo -e "${GREEN}  ✅ 推送成功${NC}"
        fi
    else
        echo -e "${YELLOW}  ❌ 构建失败${NC}"
        return 1
    fi

    cd - > /dev/null
    echo ""
}

# 获取脚本所在目录
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

# 构建所有工具
build_image "cpu-benchmark" "cpu-benchmark"
build_image "gpu-benchmark" "gpu-benchmark"

# TODO: 其他工具（待实现）
# build_image "ai-training-benchmark" "ai-training-benchmark"
# build_image "inference-benchmark" "inference-benchmark"
# build_image "hpc-benchmark" "hpc-benchmark"
# build_image "stability-test" "stability-test"
# build_image "fault-injection" "fault-injection"

echo -e "${BLUE}======================================${NC}"
echo -e "${GREEN}✅ 所有镜像构建完成！${NC}"
echo -e "${BLUE}======================================${NC}"
echo ""
echo "使用方式:"
echo "  1. 通过Argo Workflows运行:"
echo "     argo submit ../deployments/workflow-templates/examples/complete-benchmark-loop.yaml"
echo ""
echo "  2. 直接运行容器:"
echo "     docker run ${REGISTRY}/${NAMESPACE}/cpu-benchmark:${TAG}"
echo "     docker run --gpus all ${REGISTRY}/${NAMESPACE}/gpu-benchmark:${TAG}"
echo ""
echo "  3. 推送到远程仓库:"
echo "     PUSH_TO_REGISTRY=true ./build_all.sh"
echo ""

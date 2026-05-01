#!/bin/bash

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  Report Generator Build Script${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""

# 默认配置
IMAGE_NAME="cogninexus/report-generator"
IMAGE_TAG="${IMAGE_TAG:-v1.0}"
REGISTRY="${REGISTRY:-}"
PUSH="${PUSH:-false}"

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case $1 in
        --tag)
            IMAGE_TAG="$2"
            shift 2
            ;;
        --registry)
            REGISTRY="$2"
            shift 2
            ;;
        --push)
            PUSH="true"
            shift
            ;;
        --help)
            echo "Usage: $0 [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --tag TAG        Image tag (default: v1.0)"
            echo "  --registry REG   Registry URL (e.g., docker.io, harbor.example.com)"
            echo "  --push           Push image to registry after build"
            echo "  --help           Show this help message"
            echo ""
            echo "Environment variables:"
            echo "  IMAGE_TAG        Override default tag"
            echo "  REGISTRY         Override default registry"
            echo "  PUSH             Set to 'true' to push image"
            echo ""
            echo "Examples:"
            echo "  $0 --tag latest"
            echo "  $0 --registry harbor.example.com --push"
            echo "  IMAGE_TAG=v2.0 PUSH=true $0"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# 构建完整的镜像名称
if [ -n "$REGISTRY" ]; then
    FULL_IMAGE_NAME="${REGISTRY}/${IMAGE_NAME}:${IMAGE_TAG}"
else
    FULL_IMAGE_NAME="${IMAGE_NAME}:${IMAGE_TAG}"
fi

echo -e "${YELLOW}Configuration:${NC}"
echo "  Image Name: $FULL_IMAGE_NAME"
echo "  Push to registry: $PUSH"
echo ""

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo -e "${RED}Error: Docker is not installed${NC}"
    exit 1
fi

# 进入脚本所在目录
cd "$(dirname "$0")"

# 构建镜像
echo -e "${YELLOW}Step 1: Building Docker image...${NC}"
docker build -t "$FULL_IMAGE_NAME" .

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ Image built successfully${NC}"
else
    echo -e "${RED}✗ Image build failed${NC}"
    exit 1
fi

# 显示镜像信息
echo ""
echo -e "${YELLOW}Image Information:${NC}"
docker images "$FULL_IMAGE_NAME" --format "table {{.Repository}}:{{.Tag}}\t{{.Size}}\t{{.CreatedAt}}"

# 推送镜像
if [ "$PUSH" = "true" ]; then
    echo ""
    echo -e "${YELLOW}Step 2: Pushing image to registry...${NC}"
    docker push "$FULL_IMAGE_NAME"

    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Image pushed successfully${NC}"
    else
        echo -e "${RED}✗ Image push failed${NC}"
        exit 1
    fi
fi

# 运行测试
echo ""
echo -e "${YELLOW}Step 3: Running test...${NC}"

# 检查示例文件是否存在
if [ ! -f "examples/sample_analysis_gpu.json" ]; then
    echo -e "${YELLOW}Warning: Sample data not found, skipping test${NC}"
else
    # 创建临时输出目录
    TEST_OUTPUT_DIR=$(mktemp -d)

    echo "  Running container with sample data..."
    docker run --rm \
        -v "$(pwd)/examples:/data:ro" \
        -v "$TEST_OUTPUT_DIR:/output" \
        "$FULL_IMAGE_NAME" \
        --input /data/sample_analysis_gpu.json \
        --output-dir /output \
        --format both

    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Test completed successfully${NC}"
        echo ""
        echo "  Generated files:"
        ls -lh "$TEST_OUTPUT_DIR"

        # 可选: 打开HTML报告
        if [ -f "$TEST_OUTPUT_DIR/report.html" ]; then
            echo ""
            echo -e "${YELLOW}Open HTML report? (y/n)${NC}"
            read -r response
            if [ "$response" = "y" ] || [ "$response" = "Y" ]; then
                if [[ "$OSTYPE" == "darwin"* ]]; then
                    open "$TEST_OUTPUT_DIR/report.html"
                elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
                    xdg-open "$TEST_OUTPUT_DIR/report.html" 2>/dev/null || echo "Please open: $TEST_OUTPUT_DIR/report.html"
                fi
            fi
        fi
    else
        echo -e "${RED}✗ Test failed${NC}"
        rm -rf "$TEST_OUTPUT_DIR"
        exit 1
    fi

    # 清理
    # rm -rf "$TEST_OUTPUT_DIR"
    echo -e "${YELLOW}Note: Test output saved in: $TEST_OUTPUT_DIR${NC}"
fi

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  Build completed successfully!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "Next steps:"
echo "  1. Test the image locally:"
echo "     docker run --rm -v \$(pwd)/examples:/data -v \$(pwd)/output:/output \\"
echo "       $FULL_IMAGE_NAME \\"
echo "       --input /data/sample_analysis_gpu.json --output-dir /output --format both"
echo ""
if [ "$PUSH" != "true" ]; then
    echo "  2. Push to registry:"
    echo "     docker push $FULL_IMAGE_NAME"
    echo ""
fi
echo "  3. Deploy to Kubernetes:"
echo "     kubectl apply -f ../../deployments/kubernetes/services/report-generator.yaml"
echo ""

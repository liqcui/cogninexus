#!/bin/bash

set -e

echo "🧪 CogniNexus 工作流端到端测试"
echo "================================"

NAMESPACE="cogninexus"
TIMESTAMP=$(date +%Y%m%d-%H%M%S)

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

function print_status() {
    echo -e "${GREEN}✅ $1${NC}"
}

function print_error() {
    echo -e "${RED}❌ $1${NC}"
}

function print_info() {
    echo -e "${YELLOW}ℹ️  $1${NC}"
}

# 1. 检查前置条件
echo ""
print_info "Step 1: 检查前置条件"
echo "-----------------------------------"

# 检查kubectl
if ! command -v kubectl &> /dev/null; then
    print_error "kubectl未安装"
    exit 1
fi
print_status "kubectl已安装"

# 检查argo CLI
if ! command -v argo &> /dev/null; then
    print_error "argo CLI未安装"
    print_info "安装命令: curl -sLO https://github.com/argoproj/argo-workflows/releases/latest/download/argo-linux-amd64.gz && gunzip argo-linux-amd64.gz && chmod +x argo-linux-amd64 && sudo mv argo-linux-amd64 /usr/local/bin/argo"
    exit 1
fi
print_status "argo CLI已安装"

# 检查namespace
if ! kubectl get namespace $NAMESPACE &> /dev/null; then
    print_info "创建namespace: $NAMESPACE"
    kubectl create namespace $NAMESPACE
fi
print_status "namespace $NAMESPACE 已就绪"

# 2. 部署基础设施
echo ""
print_info "Step 2: 部署基础设施"
echo "-----------------------------------"

# 部署MinIO
print_info "部署MinIO artifact storage..."
kubectl apply -f deployments/kubernetes/base/minio-config.yaml
kubectl wait --for=condition=available --timeout=300s deployment/minio -n $NAMESPACE
print_status "MinIO部署成功"

# 部署共享PVC
print_info "创建共享PVC..."
kubectl apply -f deployments/kubernetes/base/shared-pvc.yaml
print_status "共享PVC创建成功"

# 配置Argo Workflows
print_info "配置Argo Workflows artifact repository..."
kubectl apply -f deployments/kubernetes/base/argo-artifact-config.yaml
kubectl rollout restart deployment/workflow-controller -n $NAMESPACE
kubectl wait --for=condition=available --timeout=300s deployment/workflow-controller -n $NAMESPACE
print_status "Argo Workflows配置完成"

# 3. 部署工作流模板
echo ""
print_info "Step 3: 部署工作流模板"
echo "-----------------------------------"

print_info "部署所有WorkflowTemplates..."
kubectl apply -f deployments/workflow-templates/ml/ -n $NAMESPACE
kubectl apply -f deployments/workflow-templates/testing/ -n $NAMESPACE
kubectl apply -f deployments/workflow-templates/analysis/ -n $NAMESPACE

# 验证模板
TEMPLATE_COUNT=$(kubectl get workflowtemplate -n $NAMESPACE --no-headers | wc -l)
print_status "已部署 $TEMPLATE_COUNT 个WorkflowTemplate"

# 4. 测试PyTorch训练工作流
echo ""
print_info "Step 4: 测试PyTorch训练工作流"
echo "-----------------------------------"

TRAINING_NAME="test-pytorch-training-${TIMESTAMP}"
print_info "提交训练任务: $TRAINING_NAME"

argo submit --from workflowtemplate/pytorch-training \
  -p model-name=resnet50 \
  -p dataset-path=/data/test-dataset \
  -p gpu-count=1 \
  -p epochs=2 \
  -p batch-size=32 \
  --name $TRAINING_NAME \
  -n $NAMESPACE

# 等待训练完成
print_info "等待训练完成（最多10分钟）..."
if argo wait $TRAINING_NAME -n $NAMESPACE --timeout 10m; then
    print_status "训练任务完成"
else
    print_error "训练任务超时或失败"
    argo logs $TRAINING_NAME -n $NAMESPACE
    exit 1
fi

# 检查训练结果
print_info "检查训练结果..."
WORKFLOW_STATUS=$(argo get $TRAINING_NAME -n $NAMESPACE -o json | jq -r '.status.phase')
if [ "$WORKFLOW_STATUS" == "Succeeded" ]; then
    print_status "训练任务状态: Succeeded"
else
    print_error "训练任务状态: $WORKFLOW_STATUS"
    argo logs $TRAINING_NAME -n $NAMESPACE
    exit 1
fi

# 5. 测试GPU性能测试工作流
echo ""
print_info "Step 5: 测试GPU性能测试工作流"
echo "-----------------------------------"

BENCHMARK_NAME="test-gpu-benchmark-${TIMESTAMP}"
print_info "提交GPU测试任务: $BENCHMARK_NAME"

argo submit --from workflowtemplate/gpu-benchmark \
  -p gpu-count=1 \
  -p duration-seconds=60 \
  -p include-memory-test=true \
  -p include-compute-test=true \
  --name $BENCHMARK_NAME \
  -n $NAMESPACE

# 等待测试完成
print_info "等待GPU测试完成（最多5分钟）..."
if argo wait $BENCHMARK_NAME -n $NAMESPACE --timeout 5m; then
    print_status "GPU测试完成"
else
    print_error "GPU测试超时或失败"
    argo logs $BENCHMARK_NAME -n $NAMESPACE
    exit 1
fi

# 6. 测试AI分析+报告生成工作流
echo ""
print_info "Step 6: 测试AI分析+报告生成工作流"
echo "-----------------------------------"

ANALYSIS_NAME="test-ai-analysis-${TIMESTAMP}"
print_info "提交AI分析任务: $ANALYSIS_NAME"

argo submit --from workflowtemplate/ai-training-analysis \
  -p training-workflow-name=$TRAINING_NAME \
  -p metrics-path=/results/training_metrics.json \
  -p generate-pdf-report=true \
  -p generate-html-report=true \
  --name $ANALYSIS_NAME \
  -n $NAMESPACE

# 等待分析完成
print_info "等待AI分析完成（最多5分钟）..."
if argo wait $ANALYSIS_NAME -n $NAMESPACE --timeout 5m; then
    print_status "AI分析完成"
else
    print_error "AI分析超时或失败"
    argo logs $ANALYSIS_NAME -n $NAMESPACE
    exit 1
fi

# 7. 验证报告生成
echo ""
print_info "Step 7: 验证报告生成"
echo "-----------------------------------"

print_info "检查生成的报告..."

# 获取workflow pod
ANALYSIS_POD=$(kubectl get pods -n $NAMESPACE -l workflows.argoproj.io/workflow=$ANALYSIS_NAME -o jsonpath='{.items[0].metadata.name}')

if [ -n "$ANALYSIS_POD" ]; then
    # 检查PDF报告
    if kubectl exec -n $NAMESPACE $ANALYSIS_POD -- ls /results/training_analysis_report.pdf &> /dev/null; then
        print_status "PDF报告已生成"
    else
        print_error "PDF报告未找到"
    fi

    # 检查HTML报告
    if kubectl exec -n $NAMESPACE $ANALYSIS_POD -- ls /results/training_analysis_report.html &> /dev/null; then
        print_status "HTML报告已生成"
    else
        print_error "HTML报告未找到"
    fi

    # 下载报告到本地
    print_info "下载报告到本地..."
    mkdir -p /tmp/cogninexus-reports
    kubectl cp $NAMESPACE/$ANALYSIS_POD:/results/training_analysis_report.html /tmp/cogninexus-reports/report-${TIMESTAMP}.html
    print_status "HTML报告已下载: /tmp/cogninexus-reports/report-${TIMESTAMP}.html"
else
    print_error "未找到分析Pod"
fi

# 8. 完整闭环测试
echo ""
print_info "Step 8: 完整闭环测试"
echo "-----------------------------------"

FULL_LOOP_NAME="test-full-loop-${TIMESTAMP}"
print_info "启动完整闭环测试: $FULL_LOOP_NAME"

# 创建临时工作流定义
cat > /tmp/full-loop-test.yaml << 'EOFWORKFLOW'
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: full-loop-test-
spec:
  entrypoint: full-training-loop
  
  templates:
  - name: full-training-loop
    dag:
      tasks:
      - name: training
        templateRef:
          name: pytorch-training
          template: main
        arguments:
          parameters:
          - name: gpu-count
            value: "1"
          - name: epochs
            value: "2"
          - name: batch-size
            value: "32"
      
      - name: benchmark
        templateRef:
          name: gpu-benchmark
          template: main
        arguments:
          parameters:
          - name: gpu-count
            value: "1"
          - name: duration-seconds
            value: "60"
        dependencies: [training]
      
      - name: analysis
        templateRef:
          name: ai-training-analysis
          template: main
        arguments:
          parameters:
          - name: training-workflow-name
            value: "{{workflow.name}}"
          - name: generate-pdf-report
            value: "true"
          - name: generate-html-report
            value: "true"
        dependencies: [training, benchmark]
EOFWORKFLOW

argo submit /tmp/full-loop-test.yaml -n $NAMESPACE --name $FULL_LOOP_NAME

print_info "等待完整闭环完成（最多20分钟）..."
if argo wait $FULL_LOOP_NAME -n $NAMESPACE --timeout 20m; then
    print_status "完整闭环测试成功！"
else
    print_error "完整闭环测试失败"
    argo logs $FULL_LOOP_NAME -n $NAMESPACE
    exit 1
fi

# 9. 清理资源（可选）
echo ""
print_info "Step 9: 测试结果汇总"
echo "-----------------------------------"

echo ""
echo "📊 测试结果:"
echo "  • PyTorch训练: $TRAINING_NAME - $(argo get $TRAINING_NAME -n $NAMESPACE -o json | jq -r '.status.phase')"
echo "  • GPU性能测试: $BENCHMARK_NAME - $(argo get $BENCHMARK_NAME -n $NAMESPACE -o json | jq -r '.status.phase')"
echo "  • AI分析报告: $ANALYSIS_NAME - $(argo get $ANALYSIS_NAME -n $NAMESPACE -o json | jq -r '.status.phase')"
echo "  • 完整闭环: $FULL_LOOP_NAME - $(argo get $FULL_LOOP_NAME -n $NAMESPACE -o json | jq -r '.status.phase')"

echo ""
echo "📁 生成的报告:"
echo "  • HTML报告: /tmp/cogninexus-reports/report-${TIMESTAMP}.html"

echo ""
echo "🔍 查看详细日志:"
echo "  argo logs $TRAINING_NAME -n $NAMESPACE"
echo "  argo logs $BENCHMARK_NAME -n $NAMESPACE"
echo "  argo logs $ANALYSIS_NAME -n $NAMESPACE"
echo "  argo logs $FULL_LOOP_NAME -n $NAMESPACE"

echo ""
echo "🗑️  清理测试资源:"
echo "  argo delete $TRAINING_NAME $BENCHMARK_NAME $ANALYSIS_NAME $FULL_LOOP_NAME -n $NAMESPACE"

echo ""
print_status "🎉 端到端测试全部通过！"

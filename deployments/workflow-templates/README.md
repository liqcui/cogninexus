# CogniNexus Workflow Templates

本目录包含预定义的 Argo Workflows 模板，用于常见的机器学习训练、GPU性能测试和结果分析任务。

## 📁 目录结构

```
workflow-templates/
├── ml/                          # 机器学习训练模板
│   ├── pytorch-training.yaml   # PyTorch分布式训练
│   └── llm-finetuning.yaml     # LLM LoRA微调
├── testing/                     # 性能测试模板
│   └── gpu-benchmark.yaml      # GPU综合性能测试
└── analysis/                    # AI分析模板
    └── ai-training-analysis.yaml  # 训练结果AI分析+报告生成
```

## 🎮 ML训练模板

### 1. PyTorch分布式训练

**使用示例**:
```bash
argo submit --from workflowtemplate/pytorch-training \
  -p gpu-count=8 \
  -p epochs=100 \
  -p batch-size=256
```

### 2. LLM LoRA微调

**使用示例**:
```bash
argo submit --from workflowtemplate/llm-finetuning \
  -p base-model=meta-llama/Llama-2-7b-hf \
  -p dataset-name=alpaca \
  -p gpu-count=8
```

## 🧪 性能测试模板

### 3. GPU综合性能测试

**使用示例**:
```bash
argo submit --from workflowtemplate/gpu-benchmark \
  -p gpu-count=1 \
  -p duration-seconds=300
```

## 🤖 AI分析模板

### 4. 训练结果AI分析+报告生成

**使用示例**:
```bash
argo submit --from workflowtemplate/ai-training-analysis \
  -p metrics-path=/results/training_metrics.json \
  -p generate-pdf-report=true \
  -p generate-html-report=true
```

## 📦 部署工作流模板

```bash
# 部署所有模板
kubectl apply -f deployments/workflow-templates/ -R

# 查看已部署的模板
argo template list
```

## 🚀 完整闭环示例

```bash
# 1. 训练
TRAINING_NAME=$(argo submit --from workflowtemplate/pytorch-training \
  -p gpu-count=8 --generate-name pytorch-training- -o name)

# 2. 等待完成
argo wait $TRAINING_NAME

# 3. AI分析+生成报告
argo submit --from workflowtemplate/ai-training-analysis \
  -p training-workflow-name=$TRAINING_NAME \
  --name ${TRAINING_NAME}-analysis
```

---

**维护者**: CogniNexus团队
**最后更新**: 2026-05-02

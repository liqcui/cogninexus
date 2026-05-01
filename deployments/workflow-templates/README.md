# CogniNexus 工作流模板库

本目录包含预定义的Argo Workflows模板，用于快速执行常见的AI训练和性能测试任务。

## 📁 目录结构

```
workflow-templates/
├── ml/                      # 机器学习训练模板
│   ├── pytorch-training.yaml         # PyTorch分布式训练
│   └── llm-finetuning.yaml           # LLM LoRA微调
├── testing/                 # 性能测试模板
│   ├── gpu-benchmark.yaml            # GPU基准测试
│   └── comprehensive-benchmark.yaml  # 全维度性能测试
└── analysis/                # 结果分析模板（待补充）
```

## 📦 模板清单

### 机器学习训练模板

#### 1. PyTorch分布式训练 (`ml/pytorch-training.yaml`)

**用途**: ResNet/VGG/EfficientNet等模型的分布式训练

**参数**:
- `model-name`: 模型名称 (resnet50, vgg16, efficientnet-b0)
- `dataset-path`: 数据集路径
- `gpu-count`: GPU数量
- `epochs`: 训练轮数
- `batch-size`: Batch size (per GPU)
- `learning-rate`: 初始学习率
- `optimizer`: 优化器 (sgd, adam, adamw)

**示例**:
```bash
# 使用argo CLI提交
argo submit ml/pytorch-training.yaml \
  -p model-name=resnet50 \
  -p gpu-count=4 \
  -p epochs=100 \
  -p batch-size=256

# 或者使用kubectl
kubectl create -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: pytorch-training-
spec:
  workflowTemplateRef:
    name: pytorch-training
  arguments:
    parameters:
    - name: model-name
      value: "resnet50"
    - name: gpu-count
      value: "4"
EOF
```

**输出**:
- `/checkpoints/{model-name}/model.pth` - 最终模型
- `/checkpoints/{model-name}/metrics.json` - 训练指标
- `/checkpoints/{model-name}/checkpoint_epoch_*.pth` - 中间checkpoints

---

#### 2. LLM LoRA微调 (`ml/llm-finetuning.yaml`)

**用途**: Llama/Mistral/Qwen等大语言模型的LoRA微调

**参数**:
- `base-model`: 基础模型HuggingFace ID (meta-llama/Llama-2-7b-hf)
- `dataset-name`: 数据集名称 (alpaca, belle)
- `gpu-count`: GPU数量
- `max-steps`: 最大训练步数
- `lora-r`: LoRA rank (默认8)
- `lora-alpha`: LoRA alpha (默认32)
- `learning-rate`: 学习率 (默认2e-4)

**示例**:
```bash
argo submit ml/llm-finetuning.yaml \
  -p base-model=meta-llama/Llama-2-7b-hf \
  -p dataset-name=alpaca \
  -p gpu-count=8 \
  -p max-steps=1000
```

**输出**:
- `/models/merged/` - 合并LoRA后的完整模型
- `/checkpoints/lora/final/` - LoRA适配器
- `/checkpoints/lora/metrics.json` - 训练指标

---

### 性能测试模板

#### 3. GPU基准测试 (`testing/gpu-benchmark.yaml`)

**用途**: GPU压力测试和CUDA性能评估

**参数**:
- `gpu-count`: GPU数量
- `duration`: 压力测试时长（秒）
- `test-type`: 测试类型 (full, stress, cuda, memory)

**示例**:
```bash
# 完整测试
argo submit testing/gpu-benchmark.yaml \
  -p gpu-count=1 \
  -p duration=60 \
  -p test-type=full

# 仅压力测试
argo submit testing/gpu-benchmark.yaml \
  -p test-type=stress \
  -p duration=120
```

**测试内容**:
- GPU信息收集 (nvidia-smi)
- GPU压力测试 (gpu-burn)
- CUDA性能测试 (deviceQuery, bandwidthTest)
- 显存带宽测试

**输出**:
- `/results/summary.json` - 测试总结
- `/results/gpu_stress.json` - 压力测试结果
- `/results/cuda_benchmark.json` - CUDA测试结果

---

#### 4. 全维度性能测试 (`testing/comprehensive-benchmark.yaml`)

**用途**: GPU/CPU/内存/网络/存储综合评估

**参数**:
- `gpu-count`: GPU数量
- `test-duration`: 单项测试时长（秒）

**示例**:
```bash
argo submit testing/comprehensive-benchmark.yaml \
  -p gpu-count=1 \
  -p test-duration=60
```

**测试维度**:
1. **系统信息**: CPU核心、内存、磁盘、网络接口
2. **GPU性能**: nvidia-smi监控、利用率、温度、功耗
3. **CPU压力**: stress-ng多核压力测试
4. **内存带宽**: sysbench内存性能测试
5. **网络性能**: 连通性测试、DNS解析
6. **存储I/O**: fio顺序/随机读写测试

**输出**:
- `/results/comprehensive_summary.json` - 综合报告
- `/results/{test}_test.json` - 各项测试详细结果

---

## 🚀 快速开始

### 前置条件

1. **安装Argo Workflows**:
```bash
kubectl create namespace argo
kubectl apply -n argo -f https://github.com/argoproj/argo-workflows/releases/download/v3.5.0/install.yaml
```

2. **部署模板到Kubernetes**:
```bash
# 部署所有模板
kubectl apply -f ml/
kubectl apply -f testing/

# 或者单独部署
kubectl apply -f ml/pytorch-training.yaml
```

3. **创建必要的PVC**:
```bash
# 训练数据PVC
kubectl apply -f - <<EOF
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: training-data-pvc
  namespace: cogninexus
spec:
  accessModes:
  - ReadWriteMany
  resources:
    requests:
      storage: 100Gi
  storageClassName: nfs
EOF

# HuggingFace缓存PVC
kubectl apply -f - <<EOF
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: huggingface-cache-pvc
  namespace: cogninexus
spec:
  accessModes:
  - ReadWriteMany
  resources:
    requests:
      storage: 50Gi
  storageClassName: nfs
EOF
```

4. **创建MinIO凭据Secret**:
```bash
kubectl create secret generic minio-credentials \
  --from-literal=access-key=minioadmin \
  --from-literal=secret-key=minioadmin \
  -n cogninexus
```

### 使用方法

#### 方法1: 使用Argo CLI

```bash
# 安装Argo CLI
curl -sLO https://github.com/argoproj/argo-workflows/releases/download/v3.5.0/argo-linux-amd64.gz
gunzip argo-linux-amd64.gz
chmod +x argo-linux-amd64
sudo mv argo-linux-amd64 /usr/local/bin/argo

# 提交工作流
argo submit ml/pytorch-training.yaml -p model-name=resnet50

# 查看状态
argo list
argo get <workflow-name>
argo logs <workflow-name>

# 停止工作流
argo stop <workflow-name>
```

#### 方法2: 使用kubectl

```bash
# 从模板创建工作流实例
kubectl create -f - <<EOF
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: my-training-
  namespace: cogninexus
spec:
  workflowTemplateRef:
    name: pytorch-training
  arguments:
    parameters:
    - name: model-name
      value: "resnet18"
    - name: gpu-count
      value: "2"
    - name: epochs
      value: "50"
EOF

# 查看工作流
kubectl get workflows -n cogninexus
kubectl describe workflow <workflow-name> -n cogninexus
kubectl logs <pod-name> -n cogninexus
```

#### 方法3: 通过CogniNexus Web UI

1. 登录CogniNexus UI
2. 进入 "工作流" 页面
3. 点击 "创建工作流"
4. 选择预定义模板
5. 填写参数
6. 提交执行

---

## 📊 监控和日志

### 查看工作流状态

```bash
# 列出所有工作流
argo list -n cogninexus

# 查看详细信息
argo get <workflow-name> -n cogninexus

# 实时日志
argo logs <workflow-name> -f -n cogninexus

# 查看特定步骤日志
argo logs <workflow-name> -c <step-name> -n cogninexus
```

### 访问Argo UI

```bash
# 端口转发
kubectl -n argo port-forward deployment/argo-server 2746:2746

# 浏览器访问
open https://localhost:2746
```

---

## 🛠️ 自定义模板

### 创建自定义模板

1. 复制现有模板作为起点
2. 修改参数和容器配置
3. 部署到Kubernetes

示例：创建自定义训练模板

```yaml
apiVersion: argoproj.io/v1alpha1
kind: WorkflowTemplate
metadata:
  name: my-custom-training
  namespace: cogninexus
  labels:
    category: ml
    custom: "true"
spec:
  arguments:
    parameters:
    - name: my-param
      value: "default-value"

  templates:
  - name: main
    container:
      image: my-custom-image:latest
      command: [python3]
      args: ["/app/train.py", "--param={{workflow.parameters.my-param}}"]
      resources:
        limits:
          nvidia.com/gpu: "4"
```

### 模板最佳实践

1. **参数化**: 使用parameters使模板灵活可配置
2. **资源限制**: 明确指定GPU/CPU/内存需求
3. **错误处理**: 添加适当的验证和错误提示
4. **结果保存**: 将结果保存到持久化存储
5. **日志输出**: 添加清晰的日志和进度提示
6. **标签注释**: 使用labels和annotations便于分类和搜索

---

## 📝 故障排查

### 常见问题

**1. Pod pending状态**
```bash
# 检查Pod事件
kubectl describe pod <pod-name> -n cogninexus

# 常见原因:
# - 资源不足（GPU/内存）
# - PVC未绑定
# - 镜像拉取失败
```

**2. GPU不可用**
```bash
# 检查GPU节点
kubectl get nodes -l nvidia.com/gpu=true

# 检查Device Plugin
kubectl get pods -n kube-system | grep nvidia

# 验证GPU分配
kubectl describe pod <pod-name> -n cogninexus | grep nvidia.com/gpu
```

**3. 数据集加载失败**
```bash
# 检查PVC状态
kubectl get pvc -n cogninexus

# 进入Pod检查挂载
kubectl exec -it <pod-name> -n cogninexus -- ls -la /data
```

**4. 工作流卡住**
```bash
# 查看工作流状态
argo get <workflow-name> -n cogninexus

# 查看日志
argo logs <workflow-name> -n cogninexus

# 强制停止
argo stop <workflow-name> -n cogninexus
argo delete <workflow-name> -n cogninexus
```

---

## 🔗 相关资源

- [Argo Workflows官方文档](https://argoproj.github.io/argo-workflows/)
- [PyTorch官方文档](https://pytorch.org/docs/)
- [HuggingFace Transformers](https://huggingface.co/docs/transformers)
- [NVIDIA GPU Cloud](https://catalog.ngc.nvidia.com/)
- [CogniNexus文档](../../../docs/)

---

## 📞 支持

如有问题，请联系:
- **文档**: `/Users/liqcui/goproject/github.com/liqcui/cogninexus/docs/`
- **GitHub Issues**: https://github.com/liqcui/cogninexus/issues
- **Email**: support@cogninexus.io

---

**最后更新**: 2026-05-01
**版本**: 1.0.0
**维护者**: CogniNexus Team

# CogniNexus 基准测试工具集

独立于平台的标准化基准测试工具，支持通过工作流引擎编排，实现自动化测试→分析→报告生成闭环。

## 📦 工具分类

### 1. 基准跑分插件

| 工具名称 | 功能描述 | 容器镜像 |
|---------|---------|---------|
| CPU Benchmark | 测试CPU浮点/整数运算性能，对比Intel Xeon/AMD EPYC | `cogninexus/cpu-benchmark:latest` |
| GPU Benchmark | 测试GPU FP32/FP64/FP16/BF16性能，对比A100/H100 | `cogninexus/gpu-benchmark:latest` |
| Memory/Network/Storage Benchmark | 测试内存带宽、网络吞吐、磁盘IOPS | `cogninexus/system-benchmark:latest` |

### 2. 业务化压测插件

| 工具名称 | 功能描述 | 容器镜像 |
|---------|---------|---------|
| AI Training Benchmark | 基于ResNet-50/BERT-base的训练压测 | `cogninexus/ai-training-benchmark:latest` |
| Inference Service Benchmark | 推理服务QPS/延迟/错误率测试 | `cogninexus/inference-benchmark:latest` |
| HPC Benchmark | 基于MPI/OpenCL的并行计算压测 | `cogninexus/hpc-benchmark:latest` |

### 3. 稳定性测试插件

| 工具名称 | 功能描述 | 容器镜像 |
|---------|---------|---------|
| Long Running Stability | 7×24小时持续测试，监控硬件稳定性 | `cogninexus/stability-test:latest` |
| Fault Injection | 模拟GPU离线、网络中断、内存泄露等故障 | `cogninexus/fault-injection:latest` |

## 🏗️ 目录结构

```
services/benchmark-tools/
├── README.md                           # 本文件
├── cpu-benchmark/                      # CPU基准测试
│   ├── Dockerfile
│   ├── benchmark.sh
│   └── tests/
│       ├── linpack.py                 # LINPACK测试
│       ├── coremark.py                # CoreMark测试
│       └── stream.py                  # STREAM内存带宽测试
├── gpu-benchmark/                      # GPU基准测试
│   ├── Dockerfile
│   ├── benchmark.py
│   └── tests/
│       ├── fp32_gemm.py               # FP32矩阵乘法
│       ├── fp16_gemm.py               # FP16矩阵乘法
│       ├── mixed_precision.py         # 混合精度
│       └── memory_bandwidth.py        # 显存带宽
├── ai-training-benchmark/              # AI训练基准测试
│   ├── Dockerfile
│   ├── train_resnet50.py              # ResNet-50训练
│   ├── train_bert.py                  # BERT训练
│   ├── train_gpt2.py                  # GPT-2训练
│   └── requirements.txt
├── inference-benchmark/                # 推理服务基准测试
│   ├── Dockerfile
│   ├── benchmark_server.py            # 推理服务器
│   ├── load_generator.py              # 负载生成器
│   └── models/
│       ├── resnet50/
│       ├── bert-base/
│       └── gpt2-medium/
├── hpc-benchmark/                      # HPC基准测试
│   ├── Dockerfile
│   ├── mpi_benchmark.py               # MPI并行测试
│   ├── opencl_benchmark.py            # OpenCL测试
│   └── scripts/
├── stability-test/                     # 稳定性测试
│   ├── Dockerfile
│   ├── long_running_test.py           # 长时间运行测试
│   ├── monitor.py                     # 监控脚本
│   └── alerts/
└── fault-injection/                    # 故障注入测试
    ├── Dockerfile
    ├── fault_injector.py              # 故障注入器
    └── scenarios/
        ├── gpu_offline.yaml
        ├── network_partition.yaml
        └── memory_leak.yaml
```

## 🚀 快速开始

### 1. 构建所有容器镜像

```bash
cd services/benchmark-tools
./build_all.sh
```

### 2. 通过Argo Workflows运行单个测试

```bash
# CPU基准测试
argo submit workflows/cpu-benchmark-workflow.yaml

# GPU基准测试
argo submit workflows/gpu-benchmark-workflow.yaml -p gpu-count=4

# AI训练基准测试
argo submit workflows/ai-training-benchmark-workflow.yaml \
  -p model=resnet50 \
  -p batch-size=256 \
  -p epochs=100
```

### 3. 运行完整测试套件（含AI分析和报告生成）

```bash
# 完整闭环测试
argo submit workflows/full-benchmark-suite.yaml \
  -p enable-ai-analysis=true \
  -p generate-report=true
```

## 📊 输出格式

所有测试工具遵循统一的JSON输出格式：

```json
{
  "test_id": "cpu-benchmark-20260501-001",
  "test_type": "cpu_benchmark",
  "test_name": "LINPACK Benchmark",
  "start_time": "2026-05-01T10:00:00Z",
  "end_time": "2026-05-01T10:05:00Z",
  "duration_seconds": 300,
  "status": "success",
  "system_info": {
    "cpu_model": "Intel Xeon Platinum 8358",
    "cpu_cores": 32,
    "memory_gb": 256
  },
  "metrics": {
    "gflops": 1250.5,
    "baseline_gflops": 1000.0,
    "performance_ratio": 1.25,
    "percentile_rank": 85
  },
  "details": {
    "test_parameters": {...},
    "raw_results": {...}
  }
}
```

## 🔌 集成方式

### 方式1: Argo Workflows（推荐）

使用预定义的WorkflowTemplate：

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: gpu-benchmark-
spec:
  entrypoint: main
  templates:
  - name: main
    container:
      image: cogninexus/gpu-benchmark:latest
      command: [python3, benchmark.py]
      args:
      - --test-type=fp32
      - --duration=300
      - --output=/results/gpu_benchmark.json
      resources:
        limits:
          nvidia.com/gpu: "4"
```

### 方式2: Kubernetes Job

直接运行单次测试：

```yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: cpu-benchmark
spec:
  template:
    spec:
      containers:
      - name: benchmark
        image: cogninexus/cpu-benchmark:latest
        command: ["/app/benchmark.sh"]
        args: ["--output=/results/cpu_benchmark.json"]
      restartPolicy: Never
```

### 方式3: SSH远程执行

对于无法容器化的场景：

```bash
# 上传测试脚本
scp -r ./cpu-benchmark/ user@target-host:/tmp/

# 远程执行
ssh user@target-host "cd /tmp/cpu-benchmark && python3 benchmark.py --output=/tmp/results.json"

# 下载结果
scp user@target-host:/tmp/results.json ./results/
```

## 📈 与AI分析闭环集成

完整的测试流程：

```
1. 执行测试 (测试工具容器)
   ↓
2. 输出结果 (标准JSON)
   ↓
3. 结果收集 (ResultCollector)
   ↓
4. AI分析 (TrainingAnalyzer + LLM)
   ↓
5. 报告生成 (PDF/HTML Report Generator)
```

示例工作流：

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: benchmark-with-ai-analysis-
spec:
  entrypoint: main
  templates:
  - name: main
    steps:
    # Step 1: 运行GPU基准测试
    - - name: run-gpu-benchmark
        template: gpu-benchmark

    # Step 2: 运行AI训练基准测试
    - - name: run-ai-training-benchmark
        template: ai-training-benchmark

    # Step 3: 收集所有结果
    - - name: collect-results
        template: result-collector

    # Step 4: AI分析
    - - name: ai-analysis
        template: ai-analyzer

    # Step 5: 生成报告
    - - name: generate-report
        template: report-generator

  - name: gpu-benchmark
    container:
      image: cogninexus/gpu-benchmark:latest
      ...

  - name: ai-analyzer
    container:
      image: cogninexus/ai-analyzer:latest
      ...

  - name: report-generator
    container:
      image: cogninexus/report-generator:latest
      ...
```

## 🛠️ 开发指南

### 添加新的测试工具

1. 创建新目录：

```bash
mkdir -p services/benchmark-tools/my-new-benchmark
cd services/benchmark-tools/my-new-benchmark
```

2. 创建Dockerfile：

```dockerfile
FROM python:3.11-slim

WORKDIR /app

COPY requirements.txt .
RUN pip install -r requirements.txt

COPY benchmark.py .

ENTRYPOINT ["python3", "benchmark.py"]
```

3. 实现测试逻辑（benchmark.py）：

```python
import json
import argparse
from datetime import datetime

def run_benchmark(args):
    results = {
        "test_id": f"my-benchmark-{datetime.now().strftime('%Y%m%d-%H%M%S')}",
        "test_type": "my_benchmark",
        "start_time": datetime.utcnow().isoformat() + "Z",
        # ... 执行测试
        "metrics": {
            "score": 1234.5,
            # ... 其他指标
        },
        "status": "success"
    }

    # 输出JSON结果
    with open(args.output, 'w') as f:
        json.dump(results, f, indent=2)

    print(json.dumps(results, indent=2))

if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument('--output', default='/results/benchmark.json')
    args = parser.parse_args()

    run_benchmark(args)
```

4. 构建镜像：

```bash
docker build -t cogninexus/my-new-benchmark:latest .
docker push cogninexus/my-new-benchmark:latest
```

5. 创建Argo Workflow模板：

```yaml
apiVersion: argoproj.io/v1alpha1
kind: WorkflowTemplate
metadata:
  name: my-new-benchmark
spec:
  templates:
  - name: main
    container:
      image: cogninexus/my-new-benchmark:latest
      args: ["--output=/results/benchmark.json"]
    outputs:
      artifacts:
      - name: results
        path: /results/benchmark.json
```

## 📋 最佳实践

1. **统一输出格式**: 所有测试必须输出标准JSON格式
2. **错误处理**: 测试失败时设置`status: "failed"`并包含`error_message`
3. **可重复性**: 支持`--seed`参数确保结果可重复
4. **资源清理**: 测试结束后清理临时文件
5. **日志输出**: 使用结构化日志（JSON Lines）
6. **超时控制**: 设置合理的超时时间
7. **优雅退出**: 捕获SIGTERM信号并保存部分结果

## 🔗 相关文档

- [工作流模板库](../../deployments/workflow-templates/README.md)
- [AI分析服务](../../internal/ai/README.md)
- [报告生成服务](../report-generator/README.md)

---

**维护者**: CogniNexus Team
**更新日期**: 2026-05-01

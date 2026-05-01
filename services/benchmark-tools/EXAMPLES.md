# CogniNexus 基准测试工具 - 使用示例

本文档提供完整的使用示例，展示如何使用基准测试工具实现"测试→分析→报告"闭环。

---

## 📦 快速开始

### 1. 构建镜像

```bash
cd services/benchmark-tools
chmod +x build_all.sh
./build_all.sh
```

### 2. 部署工作流模板

```bash
# 部署完整闭环工作流模板
kubectl apply -f ../../deployments/workflow-templates/examples/complete-benchmark-loop.yaml
```

### 3. 运行完整测试闭环

```bash
# CPU基准测试 + AI分析 + 生成HTML报告
argo submit complete-benchmark-loop \
  -p test-type=cpu \
  -p enable-ai-analysis=true \
  -p enable-report-generation=true \
  -p report-format=html

# GPU基准测试 + AI分析 + 生成PDF+HTML报告
argo submit complete-benchmark-loop \
  -p test-type=gpu \
  -p gpu-count=4 \
  -p enable-ai-analysis=true \
  -p enable-report-generation=true \
  -p report-format=both \
  -p llm-model=claude-3-5-sonnet-20241022
```

---

## 🔧 独立运行测试工具

### CPU基准测试

```bash
# 方式1: Docker运行
docker run -v $(pwd)/results:/results \
  cogninexus/cpu-benchmark:latest \
  --output=/results/cpu_benchmark.json

# 方式2: Kubernetes Job
kubectl create -f - <<EOF
apiVersion: batch/v1
kind: Job
metadata:
  name: cpu-benchmark-job
spec:
  template:
    spec:
      containers:
      - name: benchmark
        image: cogninexus/cpu-benchmark:latest
        args: ["--output=/results/cpu_benchmark.json"]
        volumeMounts:
        - name: results
          mountPath: /results
      volumes:
      - name: results
        emptyDir: {}
      restartPolicy: Never
EOF

# 查看结果
kubectl logs job/cpu-benchmark-job
```

### GPU基准测试

```bash
# 方式1: Docker运行（需要nvidia-docker）
docker run --gpus all \
  -v $(pwd)/results:/results \
  cogninexus/gpu-benchmark:latest \
  --output=/results/gpu_benchmark.json \
  --quick

# 方式2: Kubernetes Pod（需要GPU节点）
kubectl create -f - <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: gpu-benchmark-pod
spec:
  containers:
  - name: benchmark
    image: cogninexus/gpu-benchmark:latest
    args: ["--output=/results/gpu_benchmark.json"]
    resources:
      limits:
        nvidia.com/gpu: "1"
    volumeMounts:
    - name: results
      mountPath: /results
  volumes:
  - name: results
    emptyDir: {}
  restartPolicy: Never
EOF

# 查看结果
kubectl logs gpu-benchmark-pod
```

---

## 🌊 工作流场景示例

### 场景1: 单个测试执行

```yaml
# single-test.yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: single-cpu-test-
spec:
  entrypoint: main
  templates:
  - name: main
    container:
      image: cogninexus/cpu-benchmark:latest
      args: ["--output=/results/cpu_benchmark.json", "--duration=30"]
      volumeMounts:
      - name: results
        mountPath: /results
    outputs:
      artifacts:
      - name: results
        path: /results/cpu_benchmark.json
  volumes:
  - name: results
    emptyDir: {}
```

运行:
```bash
argo submit single-test.yaml --watch
argo logs @latest
```

### 场景2: 多测试并行执行

```yaml
# parallel-tests.yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: parallel-tests-
spec:
  entrypoint: main
  templates:
  - name: main
    steps:
    - - name: cpu-test
        template: cpu-benchmark
      - name: gpu-test
        template: gpu-benchmark

  - name: cpu-benchmark
    container:
      image: cogninexus/cpu-benchmark:latest
      args: ["--output=/results/cpu_benchmark.json"]
      volumeMounts:
      - name: results
        mountPath: /results

  - name: gpu-benchmark
    container:
      image: cogninexus/gpu-benchmark:latest
      args: ["--output=/results/gpu_benchmark.json"]
      resources:
        limits:
          nvidia.com/gpu: "1"
      volumeMounts:
      - name: results
        mountPath: /results

  volumes:
  - name: results
    emptyDir: {}
```

### 场景3: 测试→分析→报告完整闭环

使用预定义模板：

```bash
# 执行完整闭环
argo submit complete-benchmark-loop \
  -p test-type=gpu \
  -p gpu-count=2 \
  -p enable-ai-analysis=true \
  -p enable-report-generation=true \
  -p report-format=both

# 查看进度
argo get @latest

# 查看日志
argo logs @latest --follow

# 下载报告
argo artifacts @latest html-report > benchmark_report.html
open benchmark_report.html
```

---

## 🔌 SSH远程执行模式

### 场景4: SSH到远程服务器运行测试

```yaml
# ssh-remote-test.yaml
apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: ssh-remote-test-
spec:
  entrypoint: main
  templates:
  - name: main
    steps:
    # Step 1: 上传测试脚本
    - - name: upload-scripts
        template: scp-upload

    # Step 2: 远程执行测试
    - - name: run-remote-test
        template: ssh-execute

    # Step 3: 下载结果
    - - name: download-results
        template: scp-download

  - name: scp-upload
    container:
      image: alpine:latest
      command: [sh, -c]
      args:
      - |
        apk add --no-cache openssh-client
        mkdir -p ~/.ssh
        echo "$SSH_PRIVATE_KEY" > ~/.ssh/id_rsa
        chmod 600 ~/.ssh/id_rsa

        # 上传CPU benchmark工具
        scp -o StrictHostKeyChecking=no -r \
          /tools/cpu-benchmark \
          $SSH_USER@$SSH_HOST:/tmp/

      env:
      - name: SSH_HOST
        value: "192.168.1.100"
      - name: SSH_USER
        value: "ubuntu"
      - name: SSH_PRIVATE_KEY
        valueFrom:
          secretKeyRef:
            name: ssh-key
            key: private-key
      volumeMounts:
      - name: tools
        mountPath: /tools

  - name: ssh-execute
    container:
      image: alpine:latest
      command: [sh, -c]
      args:
      - |
        apk add --no-cache openssh-client
        mkdir -p ~/.ssh
        echo "$SSH_PRIVATE_KEY" > ~/.ssh/id_rsa
        chmod 600 ~/.ssh/id_rsa

        # 远程执行测试
        ssh -o StrictHostKeyChecking=no $SSH_USER@$SSH_HOST \
          "cd /tmp/cpu-benchmark && python3 benchmark.py --output=/tmp/results.json"

      env:
      - name: SSH_HOST
        value: "192.168.1.100"
      - name: SSH_USER
        value: "ubuntu"
      - name: SSH_PRIVATE_KEY
        valueFrom:
          secretKeyRef:
            name: ssh-key
            key: private-key

  - name: scp-download
    container:
      image: alpine:latest
      command: [sh, -c]
      args:
      - |
        apk add --no-cache openssh-client
        mkdir -p ~/.ssh
        echo "$SSH_PRIVATE_KEY" > ~/.ssh/id_rsa
        chmod 600 ~/.ssh/id_rsa

        # 下载结果
        scp -o StrictHostKeyChecking=no \
          $SSH_USER@$SSH_HOST:/tmp/results.json \
          /results/benchmark.json

      env:
      - name: SSH_HOST
        value: "192.168.1.100"
      - name: SSH_USER
        value: "ubuntu"
      - name: SSH_PRIVATE_KEY
        valueFrom:
          secretKeyRef:
            name: ssh-key
            key: private-key
      volumeMounts:
      - name: results
        mountPath: /results
    outputs:
      artifacts:
      - name: results
        path: /results/benchmark.json

  volumes:
  - name: tools
    configMap:
      name: benchmark-tools
  - name: results
    emptyDir: {}
```

创建SSH密钥Secret：
```bash
kubectl create secret generic ssh-key \
  --from-file=private-key=$HOME/.ssh/id_rsa \
  -n cogninexus
```

---

## 📊 查看和分析结果

### 查看测试结果

```bash
# 获取工作流名称
argo list

# 查看详细信息
argo get <workflow-name>

# 查看日志
argo logs <workflow-name>

# 下载JSON结果
argo artifacts <workflow-name> test-results > results.json
cat results.json | jq .

# 下载HTML报告
argo artifacts <workflow-name> html-report > report.html
```

### 解析JSON结果

```python
import json

# 读取结果
with open('results.json', 'r') as f:
    results = json.load(f)

# 提取关键指标
print(f"测试类型: {results['test_type']}")
print(f"综合评分: {results['metrics']['overall_score']}/100")
print(f"性能等级: {results['metrics']['performance_level']}")

# CPU测试结果
if results['test_type'] == 'cpu_benchmark':
    print(f"LINPACK: {results['metrics']['linpack_gflops']} GFLOPS")
    print(f"CoreMark: {results['metrics']['coremark_score']}")
    print(f"STREAM: {results['metrics']['stream_bandwidth_gbps']} GB/s")

# GPU测试结果
elif results['test_type'] == 'gpu_benchmark':
    print(f"FP32: {results['metrics']['fp32_tflops']} TFLOPS")
    print(f"FP16: {results['metrics']['fp16_tflops']} TFLOPS")
    print(f"Memory BW: {results['metrics']['memory_bandwidth_gbps']} GB/s")
```

---

## 🔄 定期测试自动化

### 使用CronWorkflow定期执行

```yaml
# cron-benchmark.yaml
apiVersion: argoproj.io/v1alpha1
kind: CronWorkflow
metadata:
  name: daily-gpu-benchmark
spec:
  schedule: "0 2 * * *"  # 每天凌晨2点
  timezone: "Asia/Shanghai"
  workflowSpec:
    entrypoint: main
    templates:
    - name: main
      steps:
      # 运行GPU基准测试
      - - name: gpu-test
          template: gpu-benchmark

      # AI分析
      - - name: ai-analysis
          template: ai-analyzer

      # 发送报告
      - - name: send-report
          template: report-sender

    - name: gpu-benchmark
      container:
        image: cogninexus/gpu-benchmark:latest
        args: ["--output=/results/gpu_benchmark.json"]
        resources:
          limits:
            nvidia.com/gpu: "1"
        volumeMounts:
        - name: results
          mountPath: /results

    # ... 其他模板
```

---

## 🎯 高级用法

### 自定义基准测试参数

```bash
# CPU测试 - 快速模式
argo submit cpu-benchmark-workflow.yaml -p quick-mode=true -p duration=10

# GPU测试 - 指定矩阵大小
argo submit gpu-benchmark-workflow.yaml -p matrix-size=8192

# 多GPU测试
argo submit gpu-benchmark-workflow.yaml -p gpu-count=8
```

### 结果对比分析

```python
import json
import matplotlib.pyplot as plt

# 读取多次测试结果
results = []
for i in range(1, 6):
    with open(f'test_{i}_results.json', 'r') as f:
        results.append(json.load(f))

# 提取综合评分
scores = [r['metrics']['overall_score'] for r in results]

# 绘制趋势图
plt.plot(scores, marker='o')
plt.xlabel('Test Run')
plt.ylabel('Overall Score')
plt.title('Performance Trend')
plt.grid(True)
plt.savefig('performance_trend.png')
```

---

## 🐛 故障排查

### 常见问题

**1. GPU不可用**
```bash
# 检查GPU节点
kubectl get nodes -l nvidia.com/gpu=true

# 检查Device Plugin
kubectl get pods -n kube-system | grep nvidia

# 查看Pod事件
kubectl describe pod <pod-name>
```

**2. 容器拉取失败**
```bash
# 检查镜像是否存在
docker images | grep cogninexus

# 手动拉取
docker pull cogninexus/cpu-benchmark:latest

# 检查ImagePullPolicy
kubectl get pod <pod-name> -o yaml | grep imagePullPolicy
```

**3. 测试超时**
```bash
# 增加测试超时时间
argo submit ... --parameter timeout=3600

# 或在YAML中设置
spec:
  activeDeadlineSeconds: 3600
```

---

## 📚 参考资料

- [Argo Workflows文档](https://argoproj.github.io/argo-workflows/)
- [工作流模板库](../../deployments/workflow-templates/README.md)
- [AI分析服务](../../internal/ai/README.md)

---

**维护者**: CogniNexus Team
**更新日期**: 2026-05-01

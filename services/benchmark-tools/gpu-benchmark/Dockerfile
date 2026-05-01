FROM nvidia/cuda:12.0.0-devel-ubuntu22.04

LABEL maintainer="CogniNexus Team"
LABEL description="GPU Benchmark Tool - 独立于平台的GPU性能测试工具"

# 安装Python和系统依赖
RUN apt-get update && apt-get install -y \
    python3.11 \
    python3-pip \
    wget \
    git \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# 复制Python依赖
COPY requirements.txt .
RUN pip3 install --no-cache-dir -r requirements.txt

# 复制测试脚本
COPY benchmark.py .

# 创建结果输出目录
RUN mkdir -p /results

# 设置环境变量
ENV PYTHONUNBUFFERED=1
ENV CUDA_VISIBLE_DEVICES=all

ENTRYPOINT ["python3", "benchmark.py"]
CMD ["--output=/results/gpu_benchmark.json"]

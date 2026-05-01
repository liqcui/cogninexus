FROM python:3.11-slim

LABEL maintainer="CogniNexus Team"
LABEL description="CPU Benchmark Tool - 独立于平台的CPU性能测试工具"

# 安装系统依赖
RUN apt-get update && apt-get install -y \
    build-essential \
    gcc \
    g++ \
    gfortran \
    libblas-dev \
    liblapack-dev \
    stress-ng \
    sysbench \
    wget \
    curl \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# 复制Python依赖
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# 复制测试脚本
COPY benchmark.py .
COPY tests/ ./tests/

# 创建结果输出目录
RUN mkdir -p /results

# 设置环境变量
ENV PYTHONUNBUFFERED=1
ENV OMP_NUM_THREADS=auto

# 默认输出到标准输出和文件
ENTRYPOINT ["python3", "benchmark.py"]
CMD ["--output=/results/cpu_benchmark.json"]

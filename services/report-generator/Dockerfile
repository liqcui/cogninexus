FROM python:3.11-slim

LABEL maintainer="CogniNexus Team"
LABEL description="Report Generator Service - PDF and HTML report generation"

# 安装系统依赖
RUN apt-get update && apt-get install -y \
    wkhtmltopdf \
    libpango-1.0-0 \
    libpangoft2-1.0-0 \
    fonts-noto-cjk \
    fonts-noto-color-emoji \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# 复制依赖文件
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# 复制应用代码
COPY app/ ./app/
COPY templates/ ./templates/
COPY static/ ./static/

# 创建输出目录
RUN mkdir -p /output

# 设置环境变量
ENV PYTHONUNBUFFERED=1

# 暴露端口（如果需要HTTP服务）
EXPOSE 8080

# 默认执行报告生成
ENTRYPOINT ["python3", "-m", "app.main"]
CMD ["--help"]

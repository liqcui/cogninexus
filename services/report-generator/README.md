# Report Generator Service

专业的PDF和HTML格式报告生成服务，支持性能分析、基准测试等多种报告类型。

## 功能特性

- **多格式输出**: 支持PDF和HTML两种格式
- **专业设计**: 精美的渐变设计和响应式布局
- **交互式图表**: 集成ECharts实现动态可视化
- **丰富内容**: 包含性能指标、问题诊断、优化建议、AI分析等
- **中文支持**: 完善的CJK字体支持
- **打印友好**: PDF格式和HTML打印样式优化

## 目录结构

```
report-generator/
├── Dockerfile              # Docker镜像定义
├── requirements.txt        # Python依赖
├── README.md              # 本文档
├── app/
│   ├── __init__.py        # 包初始化
│   ├── main.py            # 主入口
│   ├── pdf_generator.py   # PDF生成器
│   └── html_generator.py  # HTML生成器
└── templates/
    └── report.html        # HTML报告模板
```

## 使用方法

### 1. Docker方式（推荐）

#### 构建镜像

```bash
cd services/report-generator
docker build -t cogninexus/report-generator:v1.0 .
```

#### 运行生成报告

```bash
# 生成PDF和HTML报告
docker run --rm \
  -v $(pwd)/data:/data \
  -v $(pwd)/output:/output \
  cogninexus/report-generator:v1.0 \
  --input /data/analysis_result.json \
  --output-dir /output \
  --format both

# 仅生成PDF
docker run --rm \
  -v $(pwd)/data:/data \
  -v $(pwd)/output:/output \
  cogninexus/report-generator:v1.0 \
  --input /data/analysis_result.json \
  --output-dir /output \
  --format pdf

# 仅生成HTML
docker run --rm \
  -v $(pwd)/data:/data \
  -v $(pwd)/output:/output \
  cogninexus/report-generator:v1.0 \
  --input /data/analysis_result.json \
  --output-dir /output \
  --format html
```

### 2. Kubernetes方式

创建ConfigMap存储分析数据:

```bash
kubectl create configmap analysis-data \
  --from-file=analysis_result.json
```

创建Job运行报告生成:

```yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: report-generation
spec:
  template:
    spec:
      containers:
      - name: report-generator
        image: cogninexus/report-generator:v1.0
        args:
          - "--input"
          - "/data/analysis_result.json"
          - "--output-dir"
          - "/output"
          - "--format"
          - "both"
        volumeMounts:
        - name: data
          mountPath: /data
        - name: output
          mountPath: /output
      volumes:
      - name: data
        configMap:
          name: analysis-data
      - name: output
        persistentVolumeClaim:
          claimName: report-output-pvc
      restartPolicy: Never
```

### 3. Python本地运行

#### 安装依赖

```bash
cd services/report-generator
pip install -r requirements.txt
```

#### 运行生成器

```bash
python -m app.main \
  --input /path/to/analysis_result.json \
  --output-dir /path/to/output \
  --format both
```

## 命令行参数

| 参数 | 简写 | 说明 | 默认值 |
|-----|------|------|-------|
| `--input` | `-i` | 输入的分析数据JSON文件 | 必需 |
| `--output-dir` | `-o` | 输出目录 | `/output` |
| `--format` | `-f` | 报告格式 (pdf/html/both) | `both` |
| `--pdf-output` | - | PDF报告输出路径（覆盖默认） | `{output_dir}/report.pdf` |
| `--html-output` | - | HTML报告输出路径（覆盖默认） | `{output_dir}/report.html` |
| `--template` | - | 报告模板 (default/minimal/detailed) | `default` |

## 输入数据格式

输入的JSON文件应包含以下字段:

```json
{
  "test_id": "test-20240515-001",
  "test_type": "gpu_benchmark",
  "analyzed_at": "2024-05-15T10:30:00Z",
  "performance_score": 85.5,
  "performance_level": "excellent",
  "issue_count": 2,
  "original_metrics": {
    "fp32_tflops": 19.5,
    "fp16_tflops": 78.2,
    "memory_bandwidth_gbps": 1555.0,
    "performance_ratios": {
      "fp32": 1.0,
      "fp16": 1.02,
      "memory": 0.98
    }
  },
  "issues": [
    {
      "severity": "warning",
      "category": "性能",
      "description": "FP16性能略低于基准",
      "evidence": "78.2 TFLOPS vs 基准 80.0 TFLOPS",
      "impact": "混合精度训练性能可能受影响"
    }
  ],
  "recommendations": [
    {
      "priority": "high",
      "title": "优化FP16计算性能",
      "description": "检查Tensor Core是否正确启用",
      "expected": "FP16性能提升5-10%",
      "code_example": "torch.set_float32_matmul_precision('high')"
    }
  ],
  "llm_deep_analysis": "# 深度分析\n\n## 性能总结\n整体性能优秀...",
  "analysis_type": "benchmark"
}
```

### 支持的测试类型

- `cpu_benchmark`: CPU基准测试
  - 必需字段: `linpack_gflops`, `coremark_score`, `stream_bandwidth_gbps`

- `gpu_benchmark`: GPU基准测试
  - 必需字段: `fp32_tflops`, `fp16_tflops`, `memory_bandwidth_gbps`

- `training_analysis`: 训练分析
  - 必需字段: `training_time`, `throughput`, `gpu_utilization`

## 输出示例

### PDF报告特性

- A4纸张大小，专业排版
- 彩色图表和表格
- 多页布局支持
- 打印优化

### HTML报告特性

- 响应式设计，支持移动端
- 交互式ECharts图表
  - 性能雷达图
  - 问题分布饼图
- 渐变背景设计
- 96pt大字体评分显示
- 支持浏览器打印

## 集成到工作流

在Argo Workflows中使用:

```yaml
- name: generate-report
  inputs:
    artifacts:
    - name: analysis-result
      path: /data/analysis_result.json
  container:
    image: cogninexus/report-generator:v1.0
    command: [python, -m, app.main]
    args:
      - "--input"
      - "/data/analysis_result.json"
      - "--output-dir"
      - "/output"
      - "--format"
      - "both"
    volumeMounts:
    - name: output
      mountPath: /output
  outputs:
    artifacts:
    - name: pdf-report
      path: /output/report.pdf
    - name: html-report
      path: /output/report.html
```

## 开发说明

### 添加新模板

1. 在 `templates/` 目录创建新的HTML模板
2. 在 `HTMLReportGenerator` 中添加模板选择逻辑
3. 更新 `--template` 参数的choices

### 自定义PDF样式

修改 `app/pdf_generator.py` 中的 `_create_custom_styles()` 方法:

```python
self.styles.add(ParagraphStyle(
    name='CustomTitle',
    parent=self.styles['Heading1'],
    fontSize=24,
    textColor=colors.HexColor('#2c3e50'),
    # 自定义其他样式属性...
))
```

### 添加新图表

在 `templates/report.html` 中添加ECharts配置:

```javascript
var myChart = echarts.init(document.getElementById('my-chart'));
var option = {
    // ECharts配置...
};
myChart.setOption(option);
```

## 故障排查

### PDF中文乱码

检查系统是否安装中文字体:

```bash
fc-list :lang=zh
```

如果没有，安装字体:

```bash
# Debian/Ubuntu
apt-get install fonts-noto-cjk

# CentOS/RHEL
yum install google-noto-sans-cjk-fonts
```

### HTML图表不显示

检查ECharts CDN是否可访问:

```bash
curl -I https://cdn.jsdelivr.net/npm/echarts@5/dist/echarts.min.js
```

如果不可访问，可以下载到本地并修改模板中的引用。

### 容器权限问题

确保输出目录有写权限:

```bash
chmod 777 output/
```

或者在Docker运行时指定用户:

```bash
docker run --user $(id -u):$(id -g) ...
```

## 许可证

MIT License

## 支持

如有问题，请提交Issue到项目仓库。

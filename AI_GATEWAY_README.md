# AI Gateway - 国产大模型支持文档

## 📋 概述

CogniNexus AI Gateway 是一个统一的LLM接入网关，优先支持国产大语言模型，提供OpenAI兼容的API接口。

## 🇨🇳 支持的国产大模型

### 1. DeepSeek (优先推荐) 🧠
- **模型**: DeepSeek-V3 67B
- **提供商**: DeepSeek AI
- **特性**:
  - 性能卓越，成本低廉
  - 32K上下文长度
  - OpenAI兼容API
- **优先级**: 10 (最高)
- **API文档**: https://platform.deepseek.com/docs

### 2. 通义千问 (阿里云) 🌐
- **模型**: Qwen2.5-72B (qwen-max)
- **提供商**: 阿里云
- **特性**:
  - 多模态能力
  - 中文优化
  - 8K上下文
- **优先级**: 9
- **API文档**: https://help.aliyun.com/zh/dashscope/

### 3. 百川大模型 🚀
- **模型**: Baichuan3-70B (Baichuan3-Turbo)
- **提供商**: 百川智能
- **特性**:
  - 专注中文场景
  - 搜索增强
  - 32K上下文
- **优先级**: 8
- **API文档**: https://platform.baichuan-ai.com/docs

### 4. 智谱AI 🌟
- **模型**: GLM-4-Plus
- **提供商**: 智谱AI
- **特性**:
  - 多模态理解
  - 代码生成能力强
  - 128K超长上下文
- **优先级**: 7
- **API文档**: https://open.bigmodel.cn/dev/api

### 5. MiniMax 💎
- **模型**: MiniMax-01 (abab6-chat)
- **提供商**: MiniMax
- **特性**:
  - 多模态大模型
  - 语音合成
  - 图像生成
- **优先级**: 6
- **状态**: 待启用

## 🌐 支持的国际模型

### 6. Claude 3.5 Sonnet (Anthropic)
- **模型**: claude-3-5-sonnet-20241022
- **特性**: 长文本处理，代码能力强，200K上下文
- **优先级**: 5

### 7. GPT-4 Turbo (OpenAI)
- **模型**: gpt-4-turbo
- **特性**: 通用能力强，推理准确，128K上下文
- **优先级**: 4

## 🏠 本地部署支持

### 8. 本地vLLM
- **模型**: Llama-3-70B
- **特性**: 数据安全，低延迟，无限调用
- **优先级**: 3
- **状态**: 配置中

---

## 📁 项目结构

```
cogninexus/
├── internal/ai/
│   └── gateway.go                 # AI网关核心实现
├── cmd/ai-gateway-service/
│   └── main.go                    # 服务入口（已存在）
├── configs/
│   └── ai-gateway.yaml           # 网关配置文件
├── COGNINEXUS_DEMO.html          # 演示页面（已更新）
├── DEMO_UPDATE_LOG.md            # 更新日志
└── AI_GATEWAY_README.md          # 本文档
```

---

## 🔧 配置说明

### 环境变量

需要设置以下环境变量（API Keys）：

```bash
# 国产大模型
export DEEPSEEK_API_KEY="sk-xxx..."
export QWEN_API_KEY="sk-xxx..."
export BAICHUAN_API_KEY="sk-xxx..."
export ZHIPU_API_KEY="xxx.xxx..."
export MINIMAX_API_KEY="xxx..."

# 国际模型
export ANTHROPIC_API_KEY="sk-ant-xxx..."
export OPENAI_API_KEY="sk-xxx..."
```

### 配置文件

配置文件位置: `configs/ai-gateway.yaml`

```yaml
# 全局配置
default_model: "deepseek"  # 默认使用DeepSeek
timeout: 30s
max_retries: 3
enable_cache: true
cache_ttl: 1h
enable_rate_limit: true
rate_limit: 100  # 每分钟100次请求

# 模型配置示例
deepseek:
  name: "DeepSeek"
  provider: "DeepSeek"
  api_key: "${DEEPSEEK_API_KEY}"
  api_base: "https://api.deepseek.com/v1"
  model: "deepseek-chat"
  max_tokens: 4096
  temperature: 0.7
  enabled: true
  priority: 10
```

---

## 🚀 快速开始

### 1. 安装依赖

```bash
cd cogninexus
go mod tidy
```

### 2. 配置API Keys

```bash
# 复制环境变量模板
cp .env.example .env

# 编辑.env文件，填入API Keys
vim .env

# 加载环境变量
source .env
```

### 3. 启动服务

```bash
# 启动AI Gateway Service
go run cmd/ai-gateway-service/main.go
```

服务将在 `http://localhost:8080` 启动。

### 4. 健康检查

```bash
curl http://localhost:8080/health
```

---

## 📚 API 使用

### OpenAI兼容接口

```bash
curl -X POST http://localhost:8080/api/v1/ai/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "X-User-ID: user123" \
  -d '{
    "model": "deepseek",
    "messages": [
      {
        "role": "user",
        "content": "你好，介绍一下DeepSeek"
      }
    ],
    "temperature": 0.7,
    "max_tokens": 1000
  }'
```

### 列出可用模型

```bash
curl http://localhost:8080/api/v1/ai/models \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 获取统计指标

```bash
curl http://localhost:8080/api/v1/ai/metrics \
  -H "Authorization: Bearer YOUR_TOKEN"
```

---

## 🎯 核心功能

### 1. 统一API接口
- OpenAI兼容格式
- 一次接入支持所有模型
- 自动格式转换

### 2. 智能路由
- 基于优先级选择模型
- 自动failover机制
- 负载均衡

### 3. 响应缓存
- 相同问题缓存响应
- 可配置TTL（默认1小时）
- 降低API调用成本

### 4. Token计量
- 精确统计输入输出Token
- 实时成本计算
- 租户级别统计

### 5. 限流控制
- 按用户/租户限流
- 可配置频率（默认100次/分钟）
- 防止资源滥用

### 6. 监控告警
- 实时指标统计
- 模型性能监控
- Prometheus兼容

---

## 📊 费用对比

每1K tokens价格（人民币）：

| 模型 | 输入 | 输出 | 成本优势 |
|------|------|------|----------|
| **DeepSeek** | ¥0.001 | ¥0.002 | ⭐⭐⭐⭐⭐ 最低 |
| **通义千问** | ¥0.002 | ¥0.006 | ⭐⭐⭐⭐ |
| **百川** | ¥0.002 | ¥0.006 | ⭐⭐⭐⭐ |
| **智谱AI** | ¥0.005 | ¥0.015 | ⭐⭐⭐ |
| MiniMax | ¥0.003 | ¥0.009 | ⭐⭐⭐ |
| Claude 3.5 | ¥0.015 | ¥0.045 | ⭐⭐ |
| GPT-4 | ¥0.03 | ¥0.06 | ⭐ |
| 本地vLLM | ¥0 | ¥0 | ⭐⭐⭐⭐⭐ 无API费用 |

**成本节省**:
- DeepSeek比GPT-4便宜 **30倍**
- 国产模型平均比国际模型便宜 **5-10倍**

---

## 🔐 安全性

### 1. 认证授权
- JWT Token认证
- RBAC权限控制
- 租户级别隔离

### 2. 数据安全
- API Key环境变量管理
- 敏感信息脱敏
- 审计日志

### 3. 限流保护
- 按用户限流
- 防止DDoS
- 成本控制

---

## 📈 监控指标

### 系统指标
- `total_requests` - 总请求数
- `success_requests` - 成功请求数
- `failed_requests` - 失败请求数
- `cache_hits` - 缓存命中数
- `avg_latency` - 平均延迟

### 模型指标
- `model_requests` - 模型请求数
- `model_success_count` - 模型成功数
- `model_fail_count` - 模型失败数
- `model_total_tokens` - Token消耗
- `model_avg_latency` - 模型平均延迟

---

## 🛠️ 开发指南

### 添加新模型

1. **更新配置文件** (`configs/ai-gateway.yaml`)

```yaml
new_model:
  name: "新模型"
  provider: "Provider"
  api_key: "${NEW_MODEL_API_KEY}"
  api_base: "https://api.example.com/v1"
  model: "model-name"
  max_tokens: 4096
  temperature: 0.7
  enabled: true
  priority: 6
```

2. **实现API调用函数** (`internal/ai/gateway.go`)

```go
func (g *AIGateway) callNewModelAPI(ctx context.Context, config *ModelConfig, req *ChatRequest) (*ChatResponse, error) {
    // 实现API调用逻辑
    // ...
}
```

3. **添加到路由** (`internal/ai/gateway.go`)

```go
switch config.Provider {
case "NewProvider":
    return g.callNewModelAPI(ctx, config, req)
// ...
}
```

---

## 🧪 测试

### 单元测试

```bash
go test ./internal/ai/...
```

### 集成测试

```bash
# 启动服务
go run cmd/ai-gateway-service/main.go &

# 运行测试
go test -tags=integration ./test/integration/...
```

### 性能测试

```bash
# 使用hey工具进行压测
hey -n 1000 -c 10 -m POST \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"model":"deepseek","messages":[{"role":"user","content":"测试"}]}' \
  http://localhost:8080/api/v1/ai/chat/completions
```

---

## 📖 演示页面

已更新HTML演示页面，包含：

### 新增内容
- **AI网关页面**: 展示所有支持的模型
- **架构图更新**: 添加AI智能网关层
- **8个模型卡片**: 4个国产 + 2个国际 + 2个待启用
- **调用统计图表**: 实时展示各模型调用量
- **功能特性介绍**: 6大核心功能

### 查看演示

```bash
open COGNINEXUS_DEMO.html
# 点击"AI网关"标签页
```

---

## 🌟 为什么选择国产大模型？

### 1. 自主可控 🇨🇳
- 数据不出境
- 符合国家法规
- 避免技术卡脖子

### 2. 成本优势 💰
- 价格更低（DeepSeek仅GPT-4的1/30）
- 长期使用节省显著
- 本地部署无API费用

### 3. 性能优异 ⚡
- 性能媲美国际一流模型
- 中文理解能力更强
- 低延迟（国内服务器）

### 4. 支持国产 🚀
- 推动国产AI发展
- 形成技术生态
- 增强产业竞争力

---

## 📞 技术支持

### 问题反馈
- GitHub Issues: https://github.com/liqcui/cogninexus/issues
- Email: support@cogninexus.io

### 文档资源
- [完整架构文档](./PHASE16_PROGRESS.md)
- [更新日志](./DEMO_UPDATE_LOG.md)
- [演示页面说明](./DEMO_README.md)

---

## 🔄 更新计划

### v1.1.0 (计划中)
- [ ] 添加文心一言支持
- [ ] 添加讯飞星火支持
- [ ] 实现A/B测试功能
- [ ] 性能对比报告生成

### v1.2.0 (计划中)
- [ ] 多模态支持（图像、语音）
- [ ] Prompt工程工具
- [ ] 模型微调管理
- [ ] 效果评测对比

---

## 📄 许可证

本项目遵循CogniNexus项目的整体许可证。

---

**更新时间**: 2026-05-01
**版本**: v1.0.0
**维护者**: CogniNexus团队

🇨🇳 **优先支持国产大模型，助力中国AI发展！**

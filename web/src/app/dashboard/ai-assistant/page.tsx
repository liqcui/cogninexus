'use client';

import { useState, useRef, useEffect } from 'react';
import { Card, Input, Button, Space, Typography, List, Tag, Avatar, Spin, Empty, Row, Col, Divider, message } from 'antd';
import {
  SendOutlined,
  RobotOutlined,
  UserOutlined,
  ClearOutlined,
  ThunderboltOutlined,
  BulbOutlined,
  CodeOutlined,
  BarChartOutlined,
  HistoryOutlined,
  StarOutlined,
} from '@ant-design/icons';

const { Text, Paragraph } = Typography;
const { TextArea } = Input;

interface Message {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  timestamp: string;
  metadata?: {
    type?: string;
    relatedWorkflows?: string[];
    suggestions?: string[];
  };
}

interface QuickAction {
  icon: any;
  text: string;
  query: string;
  color: string;
}

export default function AIAssistantPage() {
  const [messages, setMessages] = useState<Message[]>([
    {
      id: '1',
      role: 'assistant',
      content: '你好！我是CogniNexus AI助手。我可以帮助你：\n\n1. 🔄 **工作流相关问题** - 创建、调试、优化工作流\n2. 🤖 **机器学习任务** - 训练建议、模型选择、超参数调优\n3. 📊 **性能分析** - GPU利用率、训练速度、成本优化\n4. 🔧 **故障排查** - 错误诊断、日志分析、最佳实践\n\n有什么我可以帮助你的吗？',
      timestamp: new Date().toISOString(),
    },
  ]);
  const [inputValue, setInputValue] = useState('');
  const [loading, setLoading] = useState(false);
  const messagesEndRef = useRef<null | HTMLDivElement>(null);

  const quickActions: QuickAction[] = [
    {
      icon: <ThunderboltOutlined />,
      text: '如何优化GPU利用率？',
      query: '我的GPU利用率只有30%，如何提高到80%以上？',
      color: '#1890ff',
    },
    {
      icon: <CodeOutlined />,
      text: '创建PyTorch训练工作流',
      query: '帮我创建一个PyTorch模型训练的工作流，包括数据加载、训练、验证和保存模型',
      color: '#52c41a',
    },
    {
      icon: <BarChartOutlined />,
      text: '分析训练性能瓶颈',
      query: '我的训练速度很慢，帮我分析可能的性能瓶颈',
      color: '#faad14',
    },
    {
      icon: <BulbOutlined />,
      text: '推荐超参数配置',
      query: '对于图像分类任务，推荐的学习率、batch size和优化器是什么？',
      color: '#722ed1',
    },
  ];

  const recentTopics = [
    { icon: '🔄', text: '工作流DAG配置', count: 45 },
    { icon: '🎯', text: 'GPU资源分配', count: 38 },
    { icon: '📈', text: '训练速度优化', count: 32 },
    { icon: '💰', text: '成本节省建议', count: 28 },
    { icon: '🐛', text: 'CUDA错误排查', count: 24 },
  ];

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const handleSend = async () => {
    if (!inputValue.trim()) return;

    const userMessage: Message = {
      id: Date.now().toString(),
      role: 'user',
      content: inputValue,
      timestamp: new Date().toISOString(),
    };

    setMessages((prev) => [...prev, userMessage]);
    setInputValue('');
    setLoading(true);

    try {
      // 调用AI助手API
      const AI_SERVICE_BASE = process.env.NEXT_PUBLIC_AI_SERVICE_URL || 'http://localhost:8093';
      const token = localStorage.getItem('access_token');
      const headers: HeadersInit = {
        'Content-Type': 'application/json',
      };
      if (token) {
        headers['Authorization'] = `Bearer ${token}`;
      }

      const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-assistant/ai-assistant/chat`, {
        method: 'POST',
        headers,
        body: JSON.stringify({
          message: inputValue,
          history: messages.slice(-10), // 只发送最近10条消息作为上下文
        }),
      });

      if (response.ok) {
        const data = await response.json();
        const assistantMessage: Message = {
          id: (Date.now() + 1).toString(),
          role: 'assistant',
          content: data.response,
          timestamp: new Date().toISOString(),
          metadata: data.metadata,
        };
        setMessages((prev) => [...prev, assistantMessage]);
      } else {
        // 模拟回复（API失败时）
        const mockResponse = generateMockResponse(inputValue);
        setMessages((prev) => [...prev, mockResponse]);
      }
    } catch (error) {
      console.error('AI Assistant error:', error);
      // 模拟回复
      const mockResponse = generateMockResponse(inputValue);
      setMessages((prev) => [...prev, mockResponse]);
    } finally {
      setLoading(false);
    }
  };

  const generateMockResponse = (query: string): Message => {
    const lowerQuery = query.toLowerCase();

    let content = '';
    let metadata: Message['metadata'] = {};

    if (lowerQuery.includes('gpu') && lowerQuery.includes('利用率')) {
      content = `分析GPU利用率低的常见原因：

**1. 数据加载瓶颈**
- 使用 \`num_workers\` 增加数据加载线程
- 启用 \`pin_memory=True\` 加速数据传输
- 使用预处理和缓存策略

**2. Batch Size过小**
- 增加batch size至GPU内存的80%左右
- 使用梯度累积来模拟更大的batch size

**3. 模型计算不充分**
- 检查是否有频繁的CPU-GPU数据传输
- 使用混合精度训练（FP16）
- 避免在训练循环中使用Python循环

**建议的工作流配置**：
\`\`\`yaml
training:
  batch_size: 128
  num_workers: 8
  pin_memory: true
  mixed_precision: true
\`\`\`

需要我帮你创建优化后的工作流吗？`;

      metadata = {
        type: 'optimization',
        suggestions: [
          '增加num_workers到8',
          '启用mixed precision',
          '增大batch size',
        ],
      };
    } else if (lowerQuery.includes('工作流') || lowerQuery.includes('workflow')) {
      content = `关于工作流创建，我可以帮你：

**1. 选择工作流类型**
- 📦 从模板创建（推荐新手）
- 🔧 从原子步骤组装
- 💻 自定义DAG配置

**2. 常见工作流场景**
- **ML训练**: 数据准备 → 模型训练 → 评估 → 保存
- **推理服务**: 加载模型 → 预处理 → 推理 → 后处理
- **数据处理**: 提取 → 转换 → 加载（ETL）

**3. 最佳实践**
- 使用参数化配置
- 添加错误处理和重试
- 配置资源限制（CPU/GPU/内存）
- 启用日志和监控

你想创建哪种类型的工作流？`;

      metadata = {
        type: 'workflow',
        relatedWorkflows: ['ml-training-template', 'inference-pipeline'],
      };
    } else if (lowerQuery.includes('训练') || lowerQuery.includes('train')) {
      content = `训练优化建议：

**性能优化**
- ✅ 使用混合精度训练（可提速2-3倍）
- ✅ 启用梯度检查点节省内存
- ✅ 使用分布式训练加速（多GPU）

**超参数建议**
- Learning Rate: 1e-4 到 1e-3（使用学习率调度器）
- Batch Size: 尽可能大（受限于GPU内存）
- Optimizer: AdamW（通用）或 SGD with Momentum（图像）

**监控指标**
- 训练损失（应持续下降）
- 验证损失（关注过拟合）
- GPU利用率（目标>70%）
- 训练速度（samples/sec）

需要我帮你配置训练工作流吗？`;

      metadata = {
        type: 'training',
        suggestions: [
          '启用混合精度',
          '使用AdamW优化器',
          '配置学习率调度器',
        ],
      };
    } else {
      content = `我理解你的问题了。让我从以下几个方面帮助你：

**1. 相关功能**
- 查看工作流模板库
- 检查GPU资源使用情况
- 分析历史任务性能

**2. 推荐操作**
- 🔄 创建新工作流
- 📊 查看性能报告
- 💡 获取优化建议

**3. 常见问题**
- 如何提高训练速度？
- 如何降低成本？
- 如何调试失败的任务？

你可以具体描述一下遇到的问题，我会提供更详细的帮助。`;

      metadata = {
        type: 'general',
      };
    }

    return {
      id: (Date.now() + 1).toString(),
      role: 'assistant',
      content,
      timestamp: new Date().toISOString(),
      metadata,
    };
  };

  const handleQuickAction = (action: QuickAction) => {
    setInputValue(action.query);
  };

  const handleClear = () => {
    setMessages([
      {
        id: '1',
        role: 'assistant',
        content: '对话已清空。有什么新问题我可以帮助你吗？',
        timestamp: new Date().toISOString(),
      },
    ]);
    message.success('对话已清空');
  };

  return (
    <div style={{ padding: 0 }}>
      <Row gutter={16}>
        {/* 主对话区 */}
        <Col xs={24} lg={18}>
          <Card
            bordered={false}
            style={{
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
              height: 'calc(100vh - 200px)',
              display: 'flex',
              flexDirection: 'column',
            }}
            bodyStyle={{
              padding: 0,
              flex: 1,
              display: 'flex',
              flexDirection: 'column',
            }}
          >
            {/* 对话历史 */}
            <div
              style={{
                flex: 1,
                overflowY: 'auto',
                padding: '16px',
                background: '#fafafa',
              }}
            >
              <List
                dataSource={messages}
                renderItem={(msg) => (
                  <div
                    style={{
                      marginBottom: 16,
                      display: 'flex',
                      justifyContent: msg.role === 'user' ? 'flex-end' : 'flex-start',
                    }}
                  >
                    <div
                      style={{
                        maxWidth: '70%',
                        display: 'flex',
                        gap: 12,
                        flexDirection: msg.role === 'user' ? 'row-reverse' : 'row',
                      }}
                    >
                      <Avatar
                        icon={msg.role === 'user' ? <UserOutlined /> : <RobotOutlined />}
                        style={{
                          background: msg.role === 'user' ? '#1890ff' : '#52c41a',
                          flexShrink: 0,
                        }}
                      />
                      <div
                        style={{
                          background: msg.role === 'user' ? '#1890ff' : '#fff',
                          color: msg.role === 'user' ? '#fff' : '#000',
                          padding: '12px 16px',
                          borderRadius: 8,
                          boxShadow: '0 2px 8px rgba(0,0,0,0.08)',
                        }}
                      >
                        <Paragraph
                          style={{
                            margin: 0,
                            whiteSpace: 'pre-wrap',
                            color: msg.role === 'user' ? '#fff' : '#000',
                          }}
                        >
                          {msg.content}
                        </Paragraph>
                        {msg.metadata?.suggestions && (
                          <div style={{ marginTop: 12 }}>
                            <Divider style={{ margin: '8px 0', borderColor: '#d9d9d9' }} />
                            <Text style={{ fontSize: 11, color: msg.role === 'user' ? '#fff' : '#999' }}>
                              快速操作：
                            </Text>
                            <div style={{ marginTop: 8 }}>
                              <Space size={4} wrap>
                                {msg.metadata.suggestions.map((s, i) => (
                                  <Tag key={i} color="blue" style={{ margin: 0, fontSize: 11 }}>
                                    {s}
                                  </Tag>
                                ))}
                              </Space>
                            </div>
                          </div>
                        )}
                        <div style={{ marginTop: 8 }}>
                          <Text
                            style={{
                              fontSize: 10,
                              color: msg.role === 'user' ? 'rgba(255,255,255,0.7)' : '#999',
                            }}
                          >
                            {new Date(msg.timestamp).toLocaleTimeString('zh-CN')}
                          </Text>
                        </div>
                      </div>
                    </div>
                  </div>
                )}
              />
              {loading && (
                <div style={{ textAlign: 'center', padding: 20 }}>
                  <Spin tip="AI正在思考..." />
                </div>
              )}
              <div ref={messagesEndRef} />
            </div>

            {/* 输入区 */}
            <div style={{ padding: '16px', background: '#fff', borderTop: '1px solid #f0f0f0' }}>
              <Space.Compact style={{ width: '100%' }}>
                <TextArea
                  value={inputValue}
                  onChange={(e) => setInputValue(e.target.value)}
                  onPressEnter={(e) => {
                    if (!e.shiftKey) {
                      e.preventDefault();
                      handleSend();
                    }
                  }}
                  placeholder="输入你的问题... (Shift+Enter换行，Enter发送)"
                  autoSize={{ minRows: 1, maxRows: 4 }}
                  style={{ flex: 1 }}
                />
                <Button
                  type="primary"
                  icon={<SendOutlined />}
                  onClick={handleSend}
                  loading={loading}
                  disabled={!inputValue.trim()}
                >
                  发送
                </Button>
              </Space.Compact>
            </div>
          </Card>
        </Col>

        {/* 侧边栏 */}
        <Col xs={24} lg={6}>
          <Space direction="vertical" style={{ width: '100%' }} size={16}>
            {/* 快捷操作 */}
            <Card
              title={
                <Space>
                  <ThunderboltOutlined style={{ color: '#1890ff' }} />
                  <Text strong style={{ fontSize: 13 }}>
                    快捷操作
                  </Text>
                </Space>
              }
              size="small"
              bordered={false}
              style={{ boxShadow: '0 2px 8px rgba(0,0,0,0.06)' }}
              bodyStyle={{ padding: '12px' }}
            >
              <Space direction="vertical" style={{ width: '100%' }} size={8}>
                {quickActions.map((action, index) => (
                  <Button
                    key={index}
                    block
                    size="small"
                    onClick={() => handleQuickAction(action)}
                    style={{
                      textAlign: 'left',
                      height: 'auto',
                      padding: '8px 12px',
                      borderLeft: `3px solid ${action.color}`,
                    }}
                  >
                    <Space>
                      {action.icon}
                      <Text style={{ fontSize: 12 }}>{action.text}</Text>
                    </Space>
                  </Button>
                ))}
              </Space>
            </Card>

            {/* 热门话题 */}
            <Card
              title={
                <Space>
                  <StarOutlined style={{ color: '#faad14' }} />
                  <Text strong style={{ fontSize: 13 }}>
                    热门话题
                  </Text>
                </Space>
              }
              size="small"
              bordered={false}
              style={{ boxShadow: '0 2px 8px rgba(0,0,0,0.06)' }}
              bodyStyle={{ padding: '12px' }}
            >
              <List
                size="small"
                dataSource={recentTopics}
                renderItem={(item) => (
                  <List.Item
                    style={{ padding: '8px 0', cursor: 'pointer' }}
                    onClick={() => setInputValue(item.text)}
                  >
                    <Space style={{ width: '100%', justifyContent: 'space-between' }}>
                      <Space>
                        <span style={{ fontSize: 16 }}>{item.icon}</span>
                        <Text style={{ fontSize: 12 }}>{item.text}</Text>
                      </Space>
                      <Tag color="blue" style={{ fontSize: 10 }}>
                        {item.count}
                      </Tag>
                    </Space>
                  </List.Item>
                )}
              />
            </Card>

            {/* 操作按钮 */}
            <Card
              size="small"
              bordered={false}
              style={{ boxShadow: '0 2px 8px rgba(0,0,0,0.06)' }}
              bodyStyle={{ padding: '12px' }}
            >
              <Space direction="vertical" style={{ width: '100%' }} size={8}>
                <Button
                  block
                  size="small"
                  icon={<ClearOutlined />}
                  onClick={handleClear}
                  danger
                >
                  清空对话
                </Button>
                <Button
                  block
                  size="small"
                  icon={<HistoryOutlined />}
                  onClick={() => message.info('对话历史功能开发中...')}
                >
                  对话历史
                </Button>
              </Space>
            </Card>
          </Space>
        </Col>
      </Row>
    </div>
  );
}

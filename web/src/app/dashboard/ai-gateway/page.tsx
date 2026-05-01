'use client';

import { useEffect, useState } from 'react';
import {
  Card,
  Table,
  Tag,
  Space,
  Button,
  Row,
  Col,
  Typography,
  Statistic,
  Tabs,
  Input,
  message,
  Modal,
  Form,
  Select,
  InputNumber,
  Drawer,
  Descriptions,
  Progress,
} from 'antd';
import {
  RobotOutlined,
  ReloadOutlined,
  PlusOutlined,
  ThunderboltOutlined,
  MessageOutlined,
  SendOutlined,
  ApiOutlined,
  BarChartOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  DollarOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import DashboardLayout from '@/components/DashboardLayout';
import dayjs from 'dayjs';

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

// Mock data types
interface LLMModel {
  id: string;
  name: string;
  provider: string;
  model_type: string;
  max_tokens: number;
  status: string;
  endpoint: string;
  created_at: string;
}

interface ChatMessage {
  role: 'user' | 'assistant' | 'system';
  content: string;
  timestamp: string;
}

interface GPURecommendation {
  model: string;
  min_gpus: number;
  recommended_gpus: number;
  gpu_type: string;
  estimated_tokens_per_sec: number;
  cost_per_hour: number;
}

export default function AIGatewayPage() {
  const [loading, setLoading] = useState(false);
  const [models, setModels] = useState<LLMModel[]>([]);
  const [selectedModel, setSelectedModel] = useState<LLMModel | null>(null);
  const [modelModalVisible, setModelModalVisible] = useState(false);
  const [chatMessages, setChatMessages] = useState<ChatMessage[]>([]);
  const [chatInput, setChatInput] = useState('');
  const [chatLoading, setChatLoading] = useState(false);
  const [selectedModelForChat, setSelectedModelForChat] = useState<string>('');
  const [recommendationDrawerVisible, setRecommendationDrawerVisible] = useState(false);
  const [recommendations, setRecommendations] = useState<GPURecommendation[]>([]);
  const [form] = Form.useForm();
  const [stats, setStats] = useState({
    totalModels: 0,
    activeModels: 0,
    totalRequests: 0,
    totalTokens: 0,
  });

  useEffect(() => {
    loadModels();
  }, []);

  const loadModels = async () => {
    setLoading(true);
    try {
      // Simulate loading LLM models
      const mockModels: LLMModel[] = [
        {
          id: '1',
          name: 'GPT-4',
          provider: 'OpenAI',
          model_type: 'gpt-4',
          max_tokens: 8192,
          status: 'active',
          endpoint: 'https://api.openai.com/v1/chat/completions',
          created_at: dayjs().subtract(30, 'days').toISOString(),
        },
        {
          id: '2',
          name: 'Claude 3 Opus',
          provider: 'Anthropic',
          model_type: 'claude-3-opus-20240229',
          max_tokens: 200000,
          status: 'active',
          endpoint: 'https://api.anthropic.com/v1/messages',
          created_at: dayjs().subtract(15, 'days').toISOString(),
        },
        {
          id: '3',
          name: 'Llama 3 70B',
          provider: 'Local vLLM',
          model_type: 'meta-llama/Meta-Llama-3-70B',
          max_tokens: 8192,
          status: 'active',
          endpoint: 'http://vllm-service:8000/v1/chat/completions',
          created_at: dayjs().subtract(7, 'days').toISOString(),
        },
        {
          id: '4',
          name: 'Mixtral 8x7B',
          provider: 'Local vLLM',
          model_type: 'mistralai/Mixtral-8x7B-Instruct-v0.1',
          max_tokens: 32768,
          status: 'inactive',
          endpoint: 'http://vllm-service:8001/v1/chat/completions',
          created_at: dayjs().subtract(3, 'days').toISOString(),
        },
      ];

      setModels(mockModels);
      setStats({
        totalModels: mockModels.length,
        activeModels: mockModels.filter(m => m.status === 'active').length,
        totalRequests: 15847,
        totalTokens: 2458932,
      });

      if (mockModels.length > 0 && !selectedModelForChat) {
        setSelectedModelForChat(mockModels[0].id);
      }
    } catch (error) {
      console.error('Failed to load models:', error);
      message.error('Failed to load models');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateModel = async (values: any) => {
    try {
      message.success('Model created successfully');
      setModelModalVisible(false);
      form.resetFields();
      loadModels();
    } catch (error) {
      message.error('Failed to create model');
    }
  };

  const handleToggleModel = async (id: string, currentStatus: string) => {
    try {
      const newStatus = currentStatus === 'active' ? 'inactive' : 'active';
      message.success(`Model ${newStatus === 'active' ? 'activated' : 'deactivated'}`);
      loadModels();
    } catch (error) {
      message.error('Failed to toggle model status');
    }
  };

  const handleDeleteModel = async (id: string) => {
    try {
      message.success('Model deleted successfully');
      loadModels();
    } catch (error) {
      message.error('Failed to delete model');
    }
  };

  const handleSendMessage = async () => {
    if (!chatInput.trim() || !selectedModelForChat) {
      return;
    }

    const userMessage: ChatMessage = {
      role: 'user',
      content: chatInput,
      timestamp: new Date().toISOString(),
    };

    setChatMessages([...chatMessages, userMessage]);
    setChatInput('');
    setChatLoading(true);

    try {
      // Simulate API call
      await new Promise(resolve => setTimeout(resolve, 1500));

      const assistantMessage: ChatMessage = {
        role: 'assistant',
        content: `This is a simulated response from the LLM model. In production, this would be the actual response from the selected model (${models.find(m => m.id === selectedModelForChat)?.name}).`,
        timestamp: new Date().toISOString(),
      };

      setChatMessages(prev => [...prev, assistantMessage]);
    } catch (error) {
      message.error('Failed to send message');
    } finally {
      setChatLoading(false);
    }
  };

  const handleGetRecommendations = async () => {
    try {
      // Simulate GPU recommendations
      const mockRecommendations: GPURecommendation[] = [
        {
          model: 'Llama 3 70B',
          min_gpus: 2,
          recommended_gpus: 4,
          gpu_type: 'NVIDIA A100 80GB',
          estimated_tokens_per_sec: 45,
          cost_per_hour: 12.5,
        },
        {
          model: 'Mixtral 8x7B',
          min_gpus: 1,
          recommended_gpus: 2,
          gpu_type: 'NVIDIA A100 40GB',
          estimated_tokens_per_sec: 60,
          cost_per_hour: 6.8,
        },
        {
          model: 'GPT-3.5 Fine-tuned',
          min_gpus: 1,
          recommended_gpus: 1,
          gpu_type: 'NVIDIA V100 32GB',
          estimated_tokens_per_sec: 80,
          cost_per_hour: 3.2,
        },
      ];

      setRecommendations(mockRecommendations);
      setRecommendationDrawerVisible(true);
    } catch (error) {
      message.error('Failed to get recommendations');
    }
  };

  const modelColumns: ColumnsType<LLMModel> = [
    {
      title: 'Model Name',
      dataIndex: 'name',
      key: 'name',
      render: (name: string) => (
        <Space>
          <RobotOutlined />
          <Text strong>{name}</Text>
        </Space>
      ),
    },
    {
      title: 'Provider',
      dataIndex: 'provider',
      key: 'provider',
      render: (provider: string) => {
        const colors: Record<string, string> = {
          'OpenAI': 'green',
          'Anthropic': 'purple',
          'Local vLLM': 'blue',
        };
        return <Tag color={colors[provider] || 'default'}>{provider}</Tag>;
      },
    },
    {
      title: 'Model Type',
      dataIndex: 'model_type',
      key: 'model_type',
      render: (type: string) => <Text code>{type}</Text>,
    },
    {
      title: 'Max Tokens',
      dataIndex: 'max_tokens',
      key: 'max_tokens',
      align: 'right',
      render: (tokens: number) => tokens.toLocaleString(),
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag
          icon={status === 'active' ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
          color={status === 'active' ? 'success' : 'default'}
        >
          {status.charAt(0).toUpperCase() + status.slice(1)}
        </Tag>
      ),
    },
    {
      title: 'Created',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => dayjs(date).format('YYYY-MM-DD'),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_, record) => (
        <Space>
          <Button
            type="link"
            size="small"
            onClick={() => handleToggleModel(record.id, record.status)}
          >
            {record.status === 'active' ? 'Deactivate' : 'Activate'}
          </Button>
          <Button
            type="link"
            size="small"
            onClick={() => setSelectedModel(record)}
          >
            View
          </Button>
          <Button
            type="link"
            size="small"
            danger
            onClick={() => handleDeleteModel(record.id)}
          >
            Delete
          </Button>
        </Space>
      ),
    },
  ];

  return (
    <DashboardLayout>
      <div style={{ marginBottom: 24 }}>
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Title level={2} style={{ margin: 0 }}>AI Gateway</Title>
          <Space>
            <Button icon={<ReloadOutlined />} onClick={loadModels}>
              Refresh
            </Button>
            <Button
              icon={<ThunderboltOutlined />}
              onClick={handleGetRecommendations}
            >
              GPU Recommendations
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setModelModalVisible(true)}
            >
              Add Model
            </Button>
          </Space>
        </Space>
      </div>

      {/* Statistics Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total Models"
              value={stats.totalModels}
              prefix={<RobotOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Active Models"
              value={stats.activeModels}
              prefix={<CheckCircleOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total Requests"
              value={stats.totalRequests}
              prefix={<ApiOutlined />}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total Tokens"
              value={stats.totalTokens}
              prefix={<BarChartOutlined />}
              valueStyle={{ color: '#fa8c16' }}
            />
          </Card>
        </Col>
      </Row>

      <Tabs
        items={[
          {
            key: 'models',
            label: `Models (${models.length})`,
            children: (
              <Card>
                <Table
                  columns={modelColumns}
                  dataSource={models}
                  rowKey="id"
                  loading={loading}
                  pagination={{
                    pageSize: 10,
                    showTotal: (total) => `Total ${total} models`,
                  }}
                />
              </Card>
            ),
          },
          {
            key: 'playground',
            label: 'Chat Playground',
            children: (
              <Card>
                <Space direction="vertical" style={{ width: '100%' }} size="large">
                  <Space>
                    <Text strong>Select Model:</Text>
                    <Select
                      style={{ width: 300 }}
                      value={selectedModelForChat}
                      onChange={setSelectedModelForChat}
                    >
                      {models.filter(m => m.status === 'active').map(model => (
                        <Select.Option key={model.id} value={model.id}>
                          {model.name} ({model.provider})
                        </Select.Option>
                      ))}
                    </Select>
                  </Space>

                  <Card
                    style={{ height: 400, overflowY: 'auto' }}
                    bodyStyle={{ padding: 16 }}
                  >
                    {chatMessages.length === 0 ? (
                      <div style={{ textAlign: 'center', padding: 40, color: '#999' }}>
                        <MessageOutlined style={{ fontSize: 48, marginBottom: 16 }} />
                        <Paragraph>Start a conversation with the AI model</Paragraph>
                      </div>
                    ) : (
                      <Space direction="vertical" style={{ width: '100%' }} size="middle">
                        {chatMessages.map((msg, index) => (
                          <div
                            key={index}
                            style={{
                              display: 'flex',
                              justifyContent: msg.role === 'user' ? 'flex-end' : 'flex-start',
                            }}
                          >
                            <Card
                              size="small"
                              style={{
                                maxWidth: '70%',
                                background: msg.role === 'user' ? '#1890ff' : '#f0f0f0',
                                color: msg.role === 'user' ? '#fff' : '#000',
                              }}
                            >
                              <Paragraph
                                style={{
                                  margin: 0,
                                  color: msg.role === 'user' ? '#fff' : '#000',
                                }}
                              >
                                {msg.content}
                              </Paragraph>
                              <Text
                                style={{
                                  fontSize: 12,
                                  color: msg.role === 'user' ? 'rgba(255,255,255,0.7)' : '#999',
                                }}
                              >
                                {dayjs(msg.timestamp).format('HH:mm:ss')}
                              </Text>
                            </Card>
                          </div>
                        ))}
                      </Space>
                    )}
                  </Card>

                  <Space.Compact style={{ width: '100%' }}>
                    <TextArea
                      value={chatInput}
                      onChange={(e) => setChatInput(e.target.value)}
                      placeholder="Type your message..."
                      autoSize={{ minRows: 2, maxRows: 4 }}
                      onPressEnter={(e) => {
                        if (!e.shiftKey) {
                          e.preventDefault();
                          handleSendMessage();
                        }
                      }}
                    />
                    <Button
                      type="primary"
                      icon={<SendOutlined />}
                      onClick={handleSendMessage}
                      loading={chatLoading}
                      disabled={!chatInput.trim() || !selectedModelForChat}
                    >
                      Send
                    </Button>
                  </Space.Compact>
                </Space>
              </Card>
            ),
          },
        ]}
      />

      {/* Create Model Modal */}
      <Modal
        title="Add LLM Model"
        open={modelModalVisible}
        onCancel={() => {
          setModelModalVisible(false);
          form.resetFields();
        }}
        footer={null}
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleCreateModel}
        >
          <Form.Item
            name="name"
            label="Model Name"
            rules={[{ required: true, message: 'Please enter model name' }]}
          >
            <Input placeholder="e.g., GPT-4" />
          </Form.Item>

          <Form.Item
            name="provider"
            label="Provider"
            rules={[{ required: true, message: 'Please select provider' }]}
          >
            <Select>
              <Select.Option value="OpenAI">OpenAI</Select.Option>
              <Select.Option value="Anthropic">Anthropic</Select.Option>
              <Select.Option value="Local vLLM">Local vLLM</Select.Option>
              <Select.Option value="Azure OpenAI">Azure OpenAI</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item
            name="model_type"
            label="Model Type"
            rules={[{ required: true, message: 'Please enter model type' }]}
          >
            <Input placeholder="e.g., gpt-4, claude-3-opus-20240229" />
          </Form.Item>

          <Form.Item
            name="endpoint"
            label="API Endpoint"
            rules={[{ required: true, message: 'Please enter endpoint' }]}
          >
            <Input placeholder="https://api.openai.com/v1/chat/completions" />
          </Form.Item>

          <Form.Item
            name="max_tokens"
            label="Max Tokens"
            rules={[{ required: true, message: 'Please enter max tokens' }]}
          >
            <InputNumber min={1} max={200000} style={{ width: '100%' }} />
          </Form.Item>

          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit">
                Create Model
              </Button>
              <Button onClick={() => setModelModalVisible(false)}>
                Cancel
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      {/* GPU Recommendations Drawer */}
      <Drawer
        title="GPU Recommendations"
        open={recommendationDrawerVisible}
        onClose={() => setRecommendationDrawerVisible(false)}
        width={700}
      >
        <Space direction="vertical" style={{ width: '100%' }} size="large">
          {recommendations.map((rec, index) => (
            <Card key={index} title={rec.model}>
              <Descriptions column={1} bordered>
                <Descriptions.Item label="Minimum GPUs">
                  <Tag color="orange">{rec.min_gpus}</Tag>
                </Descriptions.Item>
                <Descriptions.Item label="Recommended GPUs">
                  <Tag color="green">{rec.recommended_gpus}</Tag>
                </Descriptions.Item>
                <Descriptions.Item label="GPU Type">
                  <Space>
                    <ThunderboltOutlined style={{ color: '#1890ff' }} />
                    <Text>{rec.gpu_type}</Text>
                  </Space>
                </Descriptions.Item>
                <Descriptions.Item label="Performance">
                  <Text strong>{rec.estimated_tokens_per_sec} tokens/sec</Text>
                </Descriptions.Item>
                <Descriptions.Item label="Cost">
                  <Space>
                    <DollarOutlined style={{ color: '#52c41a' }} />
                    <Text>${rec.cost_per_hour.toFixed(2)}/hour</Text>
                  </Space>
                </Descriptions.Item>
              </Descriptions>
            </Card>
          ))}
        </Space>
      </Drawer>
    </DashboardLayout>
  );
}

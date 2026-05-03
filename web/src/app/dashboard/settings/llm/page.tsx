'use client';

import { useState, useEffect } from 'react';
import {
  Card,
  Form,
  Input,
  Select,
  Button,
  Space,
  Table,
  Modal,
  message,
  Tag,
  Popconfirm,
  Switch,
  Divider,
  Alert,
  Tabs,
} from 'antd';
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  RobotOutlined,
  KeyOutlined,
  LinkOutlined,
  ThunderboltOutlined,
  StarOutlined,
} from '@ant-design/icons';

const { Option } = Select;
const { TextArea } = Input;

// LLM Provider configuration interface
interface LLMConfig {
  id: string;
  name: string;
  provider: 'openai' | 'anthropic' | 'deepseek' | 'local';
  model: string;
  apiKey?: string;
  baseUrl?: string;
  temperature: number;
  maxTokens: number;
  timeout: number;
  enabled: boolean;
  isDefault: boolean;
  description?: string;
  estimatedResponseTime?: string;
}

export default function LLMSettingsPage() {
  const [configs, setConfigs] = useState<LLMConfig[]>([]);
  const [isModalVisible, setIsModalVisible] = useState(false);
  const [editingConfig, setEditingConfig] = useState<LLMConfig | null>(null);
  const [form] = Form.useForm();
  const [testingProvider, setTestingProvider] = useState<string | null>(null);

  // Load configurations from backend
  useEffect(() => {
    loadConfigurations();
  }, []);

  const loadConfigurations = async () => {
    try {
      const response = await fetch('http://localhost:8080/api/v1/settings/llm-providers');
      if (response.ok) {
        const data = await response.json();
        setConfigs(data.providers || []);
      }
    } catch (error) {
      console.error('Failed to load LLM configurations:', error);
      // Load default configurations
      setConfigs([
        {
          id: 'ollama-granite',
          name: 'Ollama - Granite 3.3',
          provider: 'local',
          model: 'granite3.3:2b',
          baseUrl: 'http://localhost:11434',
          temperature: 0.7,
          maxTokens: 4096,
          timeout: 60,
          enabled: true,
          isDefault: true,
          description: '快速本地模型',
          estimatedResponseTime: '10-30秒',
        },
        {
          id: 'ollama-deepseek',
          name: 'Ollama - DeepSeek R1',
          provider: 'local',
          model: 'deepseek-r1:latest',
          baseUrl: 'http://localhost:11434',
          temperature: 0.7,
          maxTokens: 8192,
          timeout: 180,
          enabled: true,
          isDefault: false,
          description: '高质量本地模型',
          estimatedResponseTime: '60-120秒',
        },
      ]);
    }
  };

  const handleAdd = () => {
    setEditingConfig(null);
    form.resetFields();
    setIsModalVisible(true);
  };

  const handleEdit = (config: LLMConfig) => {
    setEditingConfig(config);
    form.setFieldsValue(config);
    setIsModalVisible(true);
  };

  const handleDelete = async (id: string) => {
    try {
      await fetch(`http://localhost:8080/api/v1/settings/llm-providers/${id}`, {
        method: 'DELETE',
      });
      message.success('删除成功');
      loadConfigurations();
    } catch (error) {
      // Fallback to local deletion
      setConfigs(configs.filter(c => c.id !== id));
      message.success('删除成功');
    }
  };

  const handleSave = async (values: any) => {
    const configData: LLMConfig = {
      ...values,
      id: editingConfig?.id || `custom-${Date.now()}`,
      enabled: values.enabled ?? true,
      isDefault: false,
    };

    try {
      const method = editingConfig ? 'PUT' : 'POST';
      const url = editingConfig
        ? `http://localhost:8080/api/v1/settings/llm-providers/${editingConfig.id}`
        : 'http://localhost:8080/api/v1/settings/llm-providers';

      await fetch(url, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(configData),
      });

      message.success(editingConfig ? '更新成功' : '添加成功');
      setIsModalVisible(false);
      loadConfigurations();
    } catch (error) {
      // Fallback to local storage
      if (editingConfig) {
        setConfigs(configs.map(c => (c.id === editingConfig.id ? configData : c)));
      } else {
        setConfigs([...configs, configData]);
      }
      message.success(editingConfig ? '更新成功' : '添加成功');
      setIsModalVisible(false);
    }
  };

  const handleSetDefault = async (id: string) => {
    try {
      await fetch(`http://localhost:8080/api/v1/settings/llm-providers/${id}/set-default`, {
        method: 'POST',
      });
      message.success('已设置为默认');
      loadConfigurations();
    } catch (error) {
      // Fallback to local update
      setConfigs(configs.map(c => ({ ...c, isDefault: c.id === id })));
      message.success('已设置为默认');
    }
  };

  const handleTest = async (config: LLMConfig) => {
    setTestingProvider(config.id);
    try {
      const response = await fetch('http://localhost:8080/api/v1/ai/chat', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          messages: [{ role: 'user', content: 'Hello' }],
          llm_provider: config.id,
        }),
      });

      if (response.ok) {
        message.success(`${config.name} 测试成功！`);
      } else {
        message.error(`${config.name} 测试失败`);
      }
    } catch (error) {
      message.error(`${config.name} 连接失败: ${error}`);
    } finally {
      setTestingProvider(null);
    }
  };

  const columns = [
    {
      title: '名称',
      dataIndex: 'name',
      key: 'name',
      render: (text: string, record: LLMConfig) => (
        <Space>
          <RobotOutlined />
          <span style={{ fontWeight: 500 }}>{text}</span>
          {record.isDefault && <Tag color="blue">默认</Tag>}
          {!record.enabled && <Tag color="red">已禁用</Tag>}
        </Space>
      ),
    },
    {
      title: '提供商',
      dataIndex: 'provider',
      key: 'provider',
      render: (provider: string) => {
        const providerLabels: Record<string, { label: string; color: string }> = {
          local: { label: 'Ollama (本地)', color: 'green' },
          openai: { label: 'OpenAI', color: 'blue' },
          anthropic: { label: 'Anthropic', color: 'purple' },
          deepseek: { label: 'DeepSeek', color: 'orange' },
        };
        const info = providerLabels[provider] || { label: provider, color: 'default' };
        return <Tag color={info.color}>{info.label}</Tag>;
      },
    },
    {
      title: '模型',
      dataIndex: 'model',
      key: 'model',
      render: (text: string) => <code style={{ fontSize: 12 }}>{text}</code>,
    },
    {
      title: '配置',
      key: 'config',
      render: (_: any, record: LLMConfig) => (
        <Space direction="vertical" size={0}>
          {record.baseUrl && (
            <div style={{ fontSize: 12 }}>
              <LinkOutlined /> {record.baseUrl}
            </div>
          )}
          {record.apiKey && (
            <div style={{ fontSize: 12 }}>
              <KeyOutlined /> {record.apiKey.substring(0, 10)}...
            </div>
          )}
          <div style={{ fontSize: 12 }}>
            <ThunderboltOutlined /> Temperature: {record.temperature}
          </div>
        </Space>
      ),
    },
    {
      title: '状态',
      key: 'status',
      render: (_: any, record: LLMConfig) => (
        <Space direction="vertical" size={0}>
          {record.enabled ? (
            <Tag color="success" icon={<CheckCircleOutlined />}>
              已启用
            </Tag>
          ) : (
            <Tag color="error" icon={<CloseCircleOutlined />}>
              已禁用
            </Tag>
          )}
          {record.estimatedResponseTime && (
            <Tag color="default">{record.estimatedResponseTime}</Tag>
          )}
        </Space>
      ),
    },
    {
      title: '操作',
      key: 'actions',
      render: (_: any, record: LLMConfig) => (
        <Space>
          {!record.isDefault && (
            <Button size="small" onClick={() => handleSetDefault(record.id)}>
              设为默认
            </Button>
          )}
          <Button
            size="small"
            loading={testingProvider === record.id}
            onClick={() => handleTest(record)}
          >
            测试
          </Button>
          <Button size="small" icon={<EditOutlined />} onClick={() => handleEdit(record)}>
            编辑
          </Button>
          <Popconfirm
            title="确认删除此配置？"
            onConfirm={() => handleDelete(record.id)}
            okText="确认"
            cancelText="取消"
          >
            <Button size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <div style={{ padding: 24 }}>
      <Card
        title={
          <Space>
            <RobotOutlined />
            <span>LLM 提供商配置</span>
          </Space>
        }
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={handleAdd}>
            添加配置
          </Button>
        }
      >
        <Alert
          message="配置说明"
          description={
            <div>
              <p>• 配置多个LLM提供商，在创建工作流时可以选择使用哪个模型</p>
              <p>• 本地Ollama模型无需API Key，配置BaseURL即可</p>
              <p>• OpenAI、Anthropic等云端服务需要配置API Key</p>
              <p>• 可以设置一个默认模型，未指定时自动使用</p>
            </div>
          }
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
        />

        <Table
          columns={columns}
          dataSource={configs}
          rowKey="id"
          pagination={false}
        />
      </Card>

      <Modal
        title={editingConfig ? '编辑LLM配置' : '添加LLM配置'}
        open={isModalVisible}
        onCancel={() => setIsModalVisible(false)}
        footer={null}
        width={700}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSave}
          initialValues={{
            provider: 'local',
            temperature: 0.7,
            maxTokens: 4096,
            timeout: 60,
            enabled: true,
          }}
        >
          <Form.Item
            label="配置名称"
            name="name"
            rules={[{ required: true, message: '请输入配置名称' }]}
          >
            <Input placeholder="例如: OpenAI GPT-4" />
          </Form.Item>

          <Form.Item
            label="提供商类型"
            name="provider"
            rules={[{ required: true, message: '请选择提供商' }]}
          >
            <Select>
              <Option value="local">Ollama (本地)</Option>
              <Option value="openai">OpenAI</Option>
              <Option value="anthropic">Anthropic (Claude)</Option>
              <Option value="deepseek">DeepSeek</Option>
            </Select>
          </Form.Item>

          <Form.Item
            label="模型名称"
            name="model"
            rules={[{ required: true, message: '请输入模型名称' }]}
            extra="例如: gpt-4, claude-3-sonnet-20240229, granite3.3:2b"
          >
            <Input placeholder="模型名称" />
          </Form.Item>

          <Form.Item
            noStyle
            shouldUpdate={(prevValues, currentValues) =>
              prevValues.provider !== currentValues.provider
            }
          >
            {({ getFieldValue }) =>
              getFieldValue('provider') === 'local' ? (
                <Form.Item
                  label="Base URL"
                  name="baseUrl"
                  rules={[{ required: true, message: '请输入Ollama地址' }]}
                >
                  <Input placeholder="http://localhost:11434" />
                </Form.Item>
              ) : (
                <>
                  <Form.Item label="Base URL (可选)" name="baseUrl">
                    <Input placeholder="留空使用默认URL" />
                  </Form.Item>
                  <Form.Item
                    label="API Key"
                    name="apiKey"
                    rules={[{ required: true, message: '请输入API Key' }]}
                  >
                    <Input.Password placeholder="sk-..." />
                  </Form.Item>
                </>
              )
            }
          </Form.Item>

          <Divider>高级设置</Divider>

          <Form.Item label="Temperature" name="temperature">
            <Input type="number" step="0.1" min="0" max="2" />
          </Form.Item>

          <Form.Item label="Max Tokens" name="maxTokens">
            <Input type="number" min="1" max="32000" />
          </Form.Item>

          <Form.Item label="超时时间 (秒)" name="timeout">
            <Input type="number" min="10" max="300" />
          </Form.Item>

          <Form.Item label="预计响应时间 (用于UI显示)" name="estimatedResponseTime">
            <Input placeholder="例如: 10-30秒" />
          </Form.Item>

          <Form.Item label="描述" name="description">
            <TextArea rows={2} placeholder="可选的配置描述" />
          </Form.Item>

          <Form.Item name="enabled" valuePropName="checked">
            <Space>
              <Switch />
              <span>启用此配置</span>
            </Space>
          </Form.Item>

          <Form.Item style={{ marginBottom: 0 }}>
            <Space style={{ float: 'right' }}>
              <Button onClick={() => setIsModalVisible(false)}>取消</Button>
              <Button type="primary" htmlType="submit">
                保存
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

'use client';

import React, { useEffect, useState } from 'react';
import {
  Card,
  Row,
  Col,
  Space,
  Tag,
  Button,
  Typography,
  Divider,
  Badge,
  Empty,
  message,
  Tabs,
} from 'antd';
import {
  StarFilled,
  DownloadOutlined,
  RocketOutlined,
  ExperimentOutlined,
  BarChartOutlined,
  PlayCircleOutlined,
  ClockCircleOutlined,
  ApiOutlined,
  FileTextOutlined,
} from '@ant-design/icons';
import Link from 'next/link';

const { Title, Text, Paragraph } = Typography;

interface WorkflowTemplate {
  id: string;
  name: string;
  description: string;
  category: string;
  tags: string[];
  author: string;
  rating: number;
  downloads: number;
  favorites: number;
  version: string;
  createdAt: string;
  updatedAt: string;
  thumbnail?: string;
  dagData?: any;
  yaml?: string;
  parameters?: any[];
}

const categories = [
  { value: 'all', label: '全部', icon: <BarChartOutlined /> },
  { value: 'ml', label: '机器学习', icon: <ExperimentOutlined /> },
  { value: 'performance', label: '性能测试', icon: <RocketOutlined /> },
  { value: 'analysis', label: '结果分析', icon: <BarChartOutlined /> },
  { value: 'stability', label: '稳定性', icon: <ClockCircleOutlined /> },
  { value: 'business', label: '业务场景', icon: <ApiOutlined /> },
];

// Mock templates data based on the screenshot
const mockTemplates: WorkflowTemplate[] = [
  {
    id: '1',
    name: 'PyTorch分布式训练',
    description: '支持ResNet/VGG/EfficientNet等模型的分布式训练',
    category: 'ml',
    tags: ['PyTorch', 'DDP', 'ResNet'],
    author: 'CogniNexus Team',
    rating: 4.9,
    downloads: 2156,
    favorites: 342,
    version: '2.0.0',
    thumbnail: '🧠',
    createdAt: '2024-01-15T10:00:00Z',
    updatedAt: '2024-04-20T15:30:00Z',
  },
  {
    id: '2',
    name: 'LLM LoRA微调',
    description: '大语言模型LoRA微调，支持Llama/Mistral/Qwen等模型',
    category: 'ml',
    tags: ['HuggingFace', 'LoRA', 'Llama'],
    author: 'AI Research Lab',
    rating: 4.8,
    downloads: 1892,
    favorites: 687,
    version: '3.0.0',
    thumbnail: '🦙',
    createdAt: '2024-03-01T10:00:00Z',
    updatedAt: '2024-05-01T09:00:00Z',
  },
  {
    id: '3',
    name: 'GPU基准测试',
    description: 'GPU压力测试和CUDA性能评估',
    category: 'performance',
    tags: ['CUDA', 'Benchmark', 'Stress'],
    author: 'Performance Team',
    rating: 4.8,
    downloads: 3421,
    favorites: 512,
    version: '1.8.0',
    thumbnail: '🎮',
    createdAt: '2024-01-20T14:00:00Z',
    updatedAt: '2024-04-25T16:00:00Z',
  },
  {
    id: '4',
    name: '全维度性能测试',
    description: 'GPU/CPU/内存/网络/存储综合评估',
    category: 'performance',
    tags: ['Comprehensive', 'System'],
    author: 'CogniNexus Team',
    rating: 4.7,
    downloads: 2789,
    favorites: 423,
    version: '2.1.0',
    thumbnail: '⚡',
    createdAt: '2024-02-10T08:00:00Z',
    updatedAt: '2024-04-15T12:00:00Z',
  },
  {
    id: '5',
    name: '内存/网络/磁盘测试',
    description: '内存带宽、网络吞吐、磁盘IO性能测试',
    category: 'performance',
    tags: ['Memory', 'Network', 'Disk'],
    author: 'Infrastructure Team',
    rating: 4.6,
    downloads: 1567,
    favorites: 298,
    version: '1.5.0',
    thumbnail: '💾',
    createdAt: '2024-01-25T10:00:00Z',
    updatedAt: '2024-04-10T14:00:00Z',
  },
  {
    id: '6',
    name: 'AI分析闭环',
    description: '自动收集工作流结果并进行AI智能分析',
    category: 'analysis',
    tags: ['AI', 'LLM', 'Automation'],
    author: 'AI Team',
    rating: 4.9,
    downloads: 1234,
    favorites: 456,
    version: '2.5.0',
    thumbnail: '🤖',
    createdAt: '2024-03-15T09:00:00Z',
    updatedAt: '2024-05-02T11:00:00Z',
  },
  {
    id: '7',
    name: 'AI训练结果分析',
    description: '深度学习训练过程和结果的智能分析',
    category: 'analysis',
    tags: ['Training', 'Analysis'],
    author: 'ML Team',
    rating: 4.7,
    downloads: 987,
    favorites: 234,
    version: '1.9.0',
    thumbnail: '📊',
    createdAt: '2024-02-20T10:00:00Z',
    updatedAt: '2024-04-18T15:00:00Z',
  },
  {
    id: '8',
    name: '长时间稳定性测试',
    description: '7x24小时压力测试，验证系统长期稳定性',
    category: 'stability',
    tags: ['Stability', '24/7', 'Stress'],
    author: 'QA Team',
    rating: 4.8,
    downloads: 1456,
    favorites: 367,
    version: '1.6.0',
    thumbnail: '⏱️',
    createdAt: '2024-02-05T08:00:00Z',
    updatedAt: '2024-04-22T16:00:00Z',
  },
  {
    id: '9',
    name: '故障注入测试',
    description: '模拟各种故障场景，测试系统鲁棒性',
    category: 'stability',
    tags: ['Fault', 'Injection', 'Chaos'],
    author: 'Reliability Team',
    rating: 4.6,
    downloads: 892,
    favorites: 198,
    version: '1.3.0',
    thumbnail: '💥',
    createdAt: '2024-02-28T10:00:00Z',
    updatedAt: '2024-04-12T14:00:00Z',
  },
  {
    id: '10',
    name: '推理性能测试',
    description: 'AI模型推理服务性能测试（ResNet-50, BERT等）',
    category: 'performance',
    tags: ['Inference', 'Performance'],
    author: 'Inference Team',
    rating: 4.7,
    downloads: 1123,
    favorites: 289,
    version: '2.0.0',
    thumbnail: '🚀',
    createdAt: '2024-03-10T09:00:00Z',
    updatedAt: '2024-04-28T13:00:00Z',
  },
  {
    id: '11',
    name: '科学计算测试',
    description: '高性能科学计算工作负载性能评估',
    category: 'performance',
    tags: ['Scientific', 'HPC'],
    author: 'HPC Team',
    rating: 4.5,
    downloads: 756,
    favorites: 167,
    version: '1.4.0',
    thumbnail: '🔬',
    createdAt: '2024-03-20T11:00:00Z',
    updatedAt: '2024-04-30T10:00:00Z',
  },
  {
    id: '12',
    name: '完整ML训练闭环',
    description: '数据准备→模型训练→评估→部署整路流程',
    category: 'business',
    tags: ['End-to-End', 'Production'],
    author: 'MLOps Team',
    rating: 4.9,
    downloads: 2345,
    favorites: 789,
    version: '3.1.0',
    thumbnail: '🔄',
    createdAt: '2024-04-01T08:00:00Z',
    updatedAt: '2024-05-05T12:00:00Z',
  },
];

export default function TemplatesMarketPage() {
  const [activeTab, setActiveTab] = useState('templates');
  const [templates, setTemplates] = useState<WorkflowTemplate[]>(mockTemplates);
  const [filteredTemplates, setFilteredTemplates] = useState<WorkflowTemplate[]>(mockTemplates);
  const [selectedCategory, setSelectedCategory] = useState('all');

  useEffect(() => {
    filterTemplates();
  }, [selectedCategory]);

  const filterTemplates = () => {
    let filtered = templates;

    // Filter by category
    if (selectedCategory !== 'all') {
      filtered = filtered.filter((t) => t.category === selectedCategory);
    }

    // Sort by downloads
    filtered = [...filtered].sort((a, b) => b.downloads - a.downloads);

    setFilteredTemplates(filtered);
  };

  const handleImport = async (template: WorkflowTemplate) => {
    try {
      // Simulate import API call - this will open the wizard
      await new Promise((resolve) => setTimeout(resolve, 500));
      message.success(`正在启动模板向导：${template.name}`);

      // Update downloads count
      setTemplates((prev) =>
        prev.map((t) =>
          t.id === template.id ? { ...t, downloads: t.downloads + 1 } : t
        )
      );
    } catch (error) {
      message.error('启动模板失败');
    }
  };

  return (
    <>
      <div style={{ marginBottom: 16 }}>
        <Title level={2} style={{ marginBottom: 8 }}>📚 工作流资源库</Title>
        <Text type="secondary">
          预定义的工作流模板和原子步骤，快速构建AI训练和测试流程
        </Text>
      </div>

      <Tabs
        activeKey={activeTab}
        onChange={setActiveTab}
        size="large"
        items={[
          {
            key: 'templates',
            label: (
              <span>
                <FileTextOutlined /> 工作流模板
              </span>
            ),
            children: (
              <>
                {/* Category Filters */}
                <div style={{ marginBottom: 24 }}>
                  <Space size="middle" wrap>
                    {categories.map((cat) => (
                      <Button
                        key={cat.value}
                        type={selectedCategory === cat.value ? 'primary' : 'default'}
                        icon={cat.icon}
                        onClick={() => setSelectedCategory(cat.value)}
                        size="large"
                      >
                        {cat.label}
                      </Button>
                    ))}
                  </Space>
                </div>

                <div>


      {/* Templates Grid */}
      {filteredTemplates.length === 0 ? (
        <Empty description="未找到相关模板" />
      ) : (
        <Row gutter={[16, 16]}>
          {filteredTemplates.map((template) => {
            const categoryColors: Record<string, string> = {
              ml: '#722ed1',
              performance: '#faad14',
              analysis: '#13c2c2',
              stability: '#52c41a',
              business: '#1890ff',
            };
            const categoryLabels: Record<string, string> = {
              ml: 'ML训练',
              performance: '性能测试',
              analysis: 'AI分析',
              stability: '稳定性',
              business: '业务场景',
            };

            return (
              <Col key={template.id} xs={24} sm={12} lg={8}>
                <Badge.Ribbon
                  text={categoryLabels[template.category] || template.category}
                  color={categoryColors[template.category] || 'blue'}
                >
                  <Card
                    hoverable
                    style={{ height: '100%' }}
                  >
                    <div style={{ display: 'flex', alignItems: 'flex-start', marginBottom: 12 }}>
                      <div
                        style={{
                          fontSize: 48,
                          marginRight: 16,
                          flexShrink: 0,
                        }}
                      >
                        {template.thumbnail || '📦'}
                      </div>
                      <div style={{ flex: 1, minWidth: 0 }}>
                        <Title level={4} style={{ marginBottom: 4 }}>
                          {template.name}
                        </Title>
                        <Paragraph
                          ellipsis={{ rows: 2 }}
                          type="secondary"
                          style={{ marginBottom: 8, fontSize: 13 }}
                        >
                          {template.description}
                        </Paragraph>
                      </div>
                    </div>

                    <Space split={<Divider type="vertical" />} style={{ marginBottom: 12 }}>
                      <Space size={4}>
                        <StarFilled style={{ color: '#faad14', fontSize: 14 }} />
                        <Text strong>{template.rating}</Text>
                      </Space>
                      <Space size={4}>
                        <DownloadOutlined style={{ fontSize: 14 }} />
                        <Text>{template.downloads.toLocaleString()}次</Text>
                      </Space>
                    </Space>

                    <div style={{ marginBottom: 12 }}>
                      <Space wrap size={[4, 4]}>
                        {template.tags.map((tag) => (
                          <Tag key={tag} style={{ margin: 0 }}>
                            {tag}
                          </Tag>
                        ))}
                      </Space>
                    </div>

                    <Button
                      type="primary"
                      block
                      icon={<PlayCircleOutlined />}
                      onClick={() => handleImport(template)}
                    >
                      使用模板
                    </Button>
                  </Card>
                </Badge.Ribbon>
              </Col>
            );
          })}
        </Row>
      )}
                </div>
              </>
            ),
          },
          {
            key: 'atomic-steps',
            label: (
              <span>
                <ApiOutlined /> 原子步骤库
              </span>
            ),
            children: (
              <div style={{ textAlign: 'center', padding: '60px 20px' }}>
                <ApiOutlined style={{ fontSize: 64, color: '#1890ff', marginBottom: 24 }} />
                <Title level={3}>原子步骤库</Title>
                <Paragraph type="secondary" style={{ marginBottom: 24 }}>
                  30个生产级原子步骤，覆盖数据处理、训练、评估、分析、基准测试和稳定性测试全流程
                </Paragraph>
                <Link href="/dashboard/atomic-steps">
                  <Button type="primary" size="large" icon={<ApiOutlined />}>
                    前往原子步骤库
                  </Button>
                </Link>
              </div>
            ),
          },
        ]}
      />
    </>
  );
}

'use client';

import React, { useEffect, useState } from 'react';
import {
  Card,
  Row,
  Col,
  Input,
  Select,
  Space,
  Tag,
  Button,
  Modal,
  Typography,
  Divider,
  Rate,
  Statistic,
  Badge,
  Tabs,
  Empty,
  message,
  Drawer,
} from 'antd';
import {
  SearchOutlined,
  StarOutlined,
  StarFilled,
  DownloadOutlined,
  EyeOutlined,
  RocketOutlined,
  ExperimentOutlined,
  BarChartOutlined,
  FileTextOutlined,
  PlayCircleOutlined,
  CopyOutlined,
  HeartOutlined,
  HeartFilled,
  ClockCircleOutlined,
} from '@ant-design/icons';
import DashboardLayout from '@/components/DashboardLayout';
import WorkflowDAG from '@/components/WorkflowDAG';
import { workflowService } from '@/services';
import dayjs from 'dayjs';

const { Title, Text, Paragraph } = Typography;
const { Search } = Input;
const { TabPane } = Tabs;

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
  { value: 'all', label: 'All Categories', icon: <BarChartOutlined /> },
  { value: 'benchmark', label: 'Benchmarking', icon: <RocketOutlined /> },
  { value: 'training', label: 'ML Training', icon: <ExperimentOutlined /> },
  { value: 'analysis', label: 'Analysis', icon: <BarChartOutlined /> },
  { value: 'report', label: 'Reporting', icon: <FileTextOutlined /> },
];

// Mock templates data
const mockTemplates: WorkflowTemplate[] = [
  {
    id: '1',
    name: 'GPU Benchmark Complete Loop',
    description: 'Complete GPU benchmarking workflow with AI analysis and PDF report generation',
    category: 'benchmark',
    tags: ['gpu', 'benchmark', 'ai-analysis', 'report'],
    author: 'CogniNexus Team',
    rating: 4.8,
    downloads: 1250,
    favorites: 342,
    version: '2.0.0',
    createdAt: '2024-01-15T10:00:00Z',
    updatedAt: '2024-04-20T15:30:00Z',
    parameters: [
      { name: 'test-type', type: 'string', default: 'gpu', description: 'Type of test: cpu, gpu, comprehensive' },
      { name: 'duration', type: 'number', default: 300, description: 'Test duration in seconds' },
      { name: 'gpu-count', type: 'number', default: 1, description: 'Number of GPUs to test' },
    ],
    dagData: {
      nodes: [
        { id: 'step1', name: 'Run Benchmark', type: 'benchmark', status: 'Succeeded', duration: '2m 30s' },
        { id: 'step2', name: 'Collect Results', type: 'collect', status: 'Succeeded', duration: '15s' },
        { id: 'step3', name: 'AI Analysis', type: 'analyze', status: 'Succeeded', duration: '45s' },
        { id: 'step4', name: 'Generate Report', type: 'report', status: 'Succeeded', duration: '30s' },
      ],
      edges: [
        { from: 'step1', to: 'step2' },
        { from: 'step2', to: 'step3' },
        { from: 'step3', to: 'step4' },
      ],
    },
  },
  {
    id: '2',
    name: 'PyTorch Distributed Training',
    description: 'Distributed PyTorch training with automatic checkpoint and tensorboard',
    category: 'training',
    tags: ['pytorch', 'distributed', 'training', 'ml'],
    author: 'ML Community',
    rating: 4.6,
    downloads: 890,
    favorites: 256,
    version: '1.5.0',
    createdAt: '2024-02-10T08:00:00Z',
    updatedAt: '2024-04-15T12:00:00Z',
    parameters: [
      { name: 'model-type', type: 'string', default: 'resnet50', description: 'Model architecture' },
      { name: 'epochs', type: 'number', default: 100, description: 'Number of training epochs' },
      { name: 'batch-size', type: 'number', default: 32, description: 'Batch size per GPU' },
    ],
    dagData: {
      nodes: [
        { id: 'step1', name: 'Prepare Data', type: 'default', status: 'Succeeded' },
        { id: 'step2', name: 'Train Model', type: 'default', status: 'Succeeded' },
        { id: 'step3', name: 'Evaluate', type: 'analyze', status: 'Succeeded' },
      ],
      edges: [
        { from: 'step1', to: 'step2' },
        { from: 'step2', to: 'step3' },
      ],
    },
  },
  {
    id: '3',
    name: 'LLM Fine-tuning Pipeline',
    description: 'End-to-end LLM fine-tuning with LoRA, evaluation and deployment',
    category: 'training',
    tags: ['llm', 'lora', 'fine-tuning', 'transformers'],
    author: 'AI Research Lab',
    rating: 4.9,
    downloads: 2100,
    favorites: 687,
    version: '3.0.0',
    createdAt: '2024-03-01T10:00:00Z',
    updatedAt: '2024-05-01T09:00:00Z',
    parameters: [
      { name: 'base-model', type: 'string', default: 'llama-2-7b', description: 'Base model name' },
      { name: 'dataset', type: 'string', default: 'alpaca', description: 'Training dataset' },
      { name: 'lora-rank', type: 'number', default: 8, description: 'LoRA rank' },
    ],
  },
  {
    id: '4',
    name: 'Performance Analysis Suite',
    description: 'Comprehensive performance analysis with AI-powered insights',
    category: 'analysis',
    tags: ['analysis', 'performance', 'ai', 'insights'],
    author: 'Performance Team',
    rating: 4.7,
    downloads: 650,
    favorites: 189,
    version: '1.8.0',
    createdAt: '2024-01-20T14:00:00Z',
    updatedAt: '2024-04-25T16:00:00Z',
  },
];

export default function TemplatesMarketPage() {
  const [templates, setTemplates] = useState<WorkflowTemplate[]>(mockTemplates);
  const [filteredTemplates, setFilteredTemplates] = useState<WorkflowTemplate[]>(mockTemplates);
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [searchQuery, setSearchQuery] = useState('');
  const [sortBy, setSortBy] = useState('popular');
  const [selectedTemplate, setSelectedTemplate] = useState<WorkflowTemplate | null>(null);
  const [detailsVisible, setDetailsVisible] = useState(false);
  const [favorites, setFavorites] = useState<Set<string>>(new Set());

  useEffect(() => {
    filterTemplates();
  }, [selectedCategory, searchQuery, sortBy]);

  const filterTemplates = () => {
    let filtered = templates;

    // Filter by category
    if (selectedCategory !== 'all') {
      filtered = filtered.filter((t) => t.category === selectedCategory);
    }

    // Filter by search query
    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      filtered = filtered.filter(
        (t) =>
          t.name.toLowerCase().includes(query) ||
          t.description.toLowerCase().includes(query) ||
          t.tags.some((tag) => tag.toLowerCase().includes(query))
      );
    }

    // Sort
    filtered = [...filtered].sort((a, b) => {
      switch (sortBy) {
        case 'popular':
          return b.downloads - a.downloads;
        case 'rating':
          return b.rating - a.rating;
        case 'recent':
          return new Date(b.updatedAt).getTime() - new Date(a.updatedAt).getTime();
        default:
          return 0;
      }
    });

    setFilteredTemplates(filtered);
  };

  const handleViewDetails = (template: WorkflowTemplate) => {
    setSelectedTemplate(template);
    setDetailsVisible(true);
  };

  const handleImport = async (template: WorkflowTemplate) => {
    try {
      // Simulate import API call
      await new Promise((resolve) => setTimeout(resolve, 1000));
      message.success(`Template "${template.name}" imported successfully!`);

      // Update downloads count
      setTemplates((prev) =>
        prev.map((t) =>
          t.id === template.id ? { ...t, downloads: t.downloads + 1 } : t
        )
      );
    } catch (error) {
      message.error('Failed to import template');
    }
  };

  const handleFavorite = (templateId: string) => {
    setFavorites((prev) => {
      const newFavorites = new Set(prev);
      if (newFavorites.has(templateId)) {
        newFavorites.delete(templateId);
        message.info('Removed from favorites');
      } else {
        newFavorites.add(templateId);
        message.success('Added to favorites');
      }
      return newFavorites;
    });

    // Update favorites count
    setTemplates((prev) =>
      prev.map((t) =>
        t.id === templateId
          ? { ...t, favorites: favorites.has(templateId) ? t.favorites - 1 : t.favorites + 1 }
          : t
      )
    );
  };

  return (
    <DashboardLayout>
      <div style={{ marginBottom: 24 }}>
        <Title level={2}>Workflow Template Market</Title>
        <Text type="secondary">
          Browse and import ready-to-use workflow templates
        </Text>
      </div>

      {/* Filters and Search */}
      <Card style={{ marginBottom: 24 }}>
        <Row gutter={[16, 16]}>
          <Col xs={24} sm={12} md={8}>
            <Search
              placeholder="Search templates..."
              prefix={<SearchOutlined />}
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              allowClear
            />
          </Col>

          <Col xs={24} sm={12} md={8}>
            <Select
              style={{ width: '100%' }}
              value={selectedCategory}
              onChange={setSelectedCategory}
              options={categories.map((cat) => ({
                value: cat.value,
                label: (
                  <Space>
                    {cat.icon}
                    {cat.label}
                  </Space>
                ),
              }))}
            />
          </Col>

          <Col xs={24} sm={12} md={8}>
            <Select
              style={{ width: '100%' }}
              value={sortBy}
              onChange={setSortBy}
              options={[
                { value: 'popular', label: 'Most Popular' },
                { value: 'rating', label: 'Highest Rated' },
                { value: 'recent', label: 'Recently Updated' },
              ]}
            />
          </Col>
        </Row>
      </Card>

      {/* Statistics */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={8}>
          <Card>
            <Statistic
              title="Total Templates"
              value={templates.length}
              prefix={<FileTextOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={8}>
          <Card>
            <Statistic
              title="Total Downloads"
              value={templates.reduce((sum, t) => sum + t.downloads, 0)}
              prefix={<DownloadOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={8}>
          <Card>
            <Statistic
              title="Your Favorites"
              value={favorites.size}
              prefix={<HeartFilled style={{ color: '#ff4d4f' }} />}
            />
          </Card>
        </Col>
      </Row>

      {/* Templates Grid */}
      {filteredTemplates.length === 0 ? (
        <Empty description="No templates found" />
      ) : (
        <Row gutter={[16, 16]}>
          {filteredTemplates.map((template) => (
            <Col key={template.id} xs={24} sm={12} lg={8} xl={6}>
              <Badge.Ribbon
                text={`v${template.version}`}
                color="blue"
              >
                <Card
                  hoverable
                  cover={
                    <div
                      style={{
                        height: 150,
                        background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        color: 'white',
                        fontSize: 48,
                      }}
                    >
                      {categories.find((c) => c.value === template.category)?.icon}
                    </div>
                  }
                  actions={[
                    <Button
                      key="favorite"
                      type="text"
                      icon={
                        favorites.has(template.id) ? (
                          <HeartFilled style={{ color: '#ff4d4f' }} />
                        ) : (
                          <HeartOutlined />
                        )
                      }
                      onClick={() => handleFavorite(template.id)}
                    >
                      {template.favorites}
                    </Button>,
                    <Button
                      key="view"
                      type="text"
                      icon={<EyeOutlined />}
                      onClick={() => handleViewDetails(template)}
                    >
                      View
                    </Button>,
                    <Button
                      key="import"
                      type="text"
                      icon={<DownloadOutlined />}
                      onClick={() => handleImport(template)}
                    >
                      Import
                    </Button>,
                  ]}
                >
                  <Card.Meta
                    title={template.name}
                    description={
                      <Paragraph
                        ellipsis={{ rows: 2 }}
                        style={{ marginBottom: 12, minHeight: 40 }}
                      >
                        {template.description}
                      </Paragraph>
                    }
                  />

                  <Space wrap style={{ marginBottom: 8 }}>
                    {template.tags.slice(0, 3).map((tag) => (
                      <Tag key={tag} color="blue">
                        {tag}
                      </Tag>
                    ))}
                  </Space>

                  <Divider style={{ margin: '12px 0' }} />

                  <Space split={<Divider type="vertical" />} style={{ width: '100%', justifyContent: 'space-around' }}>
                    <div>
                      <StarFilled style={{ color: '#faad14' }} />
                      <Text style={{ marginLeft: 4 }}>{template.rating}</Text>
                    </div>
                    <div>
                      <DownloadOutlined />
                      <Text style={{ marginLeft: 4 }}>{template.downloads}</Text>
                    </div>
                  </Space>

                  <Divider style={{ margin: '12px 0' }} />

                  <Text type="secondary" style={{ fontSize: 12 }}>
                    by {template.author}
                  </Text>
                </Card>
              </Badge.Ribbon>
            </Col>
          ))}
        </Row>
      )}

      {/* Template Details Drawer */}
      <Drawer
        title={selectedTemplate?.name}
        open={detailsVisible}
        onClose={() => setDetailsVisible(false)}
        width="80%"
      >
        {selectedTemplate && (
          <div>
            <Space style={{ marginBottom: 16 }}>
              <Rate disabled value={selectedTemplate.rating} allowHalf />
              <Text>({selectedTemplate.rating})</Text>
              <Divider type="vertical" />
              <Text type="secondary">
                <DownloadOutlined /> {selectedTemplate.downloads} downloads
              </Text>
              <Divider type="vertical" />
              <Text type="secondary">
                <HeartOutlined /> {selectedTemplate.favorites} favorites
              </Text>
            </Space>

            <Paragraph>{selectedTemplate.description}</Paragraph>

            <Space wrap style={{ marginBottom: 16 }}>
              {selectedTemplate.tags.map((tag) => (
                <Tag key={tag} color="blue">
                  {tag}
                </Tag>
              ))}
            </Space>

            <Tabs defaultActiveKey="overview">
              <TabPane tab="Overview" key="overview">
                <Card title="Template Information" style={{ marginBottom: 16 }}>
                  <Row gutter={[16, 16]}>
                    <Col span={12}>
                      <Text strong>Author:</Text> {selectedTemplate.author}
                    </Col>
                    <Col span={12}>
                      <Text strong>Version:</Text> {selectedTemplate.version}
                    </Col>
                    <Col span={12}>
                      <Text strong>Category:</Text>{' '}
                      <Tag>{selectedTemplate.category}</Tag>
                    </Col>
                    <Col span={12}>
                      <Text strong>Updated:</Text>{' '}
                      {dayjs(selectedTemplate.updatedAt).format('YYYY-MM-DD')}
                    </Col>
                  </Row>
                </Card>

                {selectedTemplate.parameters && selectedTemplate.parameters.length > 0 && (
                  <Card title="Parameters">
                    {selectedTemplate.parameters.map((param) => (
                      <div key={param.name} style={{ marginBottom: 12 }}>
                        <Text code>{param.name}</Text>
                        <br />
                        <Text type="secondary">{param.description}</Text>
                        <br />
                        <Text type="secondary">
                          Type: {param.type}, Default: {String(param.default)}
                        </Text>
                      </div>
                    ))}
                  </Card>
                )}
              </TabPane>

              <TabPane tab="Workflow DAG" key="dag">
                {selectedTemplate.dagData ? (
                  <div style={{ height: 500 }}>
                    <WorkflowDAG
                      workflowId={selectedTemplate.id}
                      dagData={selectedTemplate.dagData}
                      direction="TB"
                    />
                  </div>
                ) : (
                  <Empty description="DAG preview not available" />
                )}
              </TabPane>

              <TabPane tab="YAML" key="yaml">
                <Card
                  extra={
                    <Button
                      icon={<CopyOutlined />}
                      onClick={() => {
                        navigator.clipboard.writeText(selectedTemplate.yaml || '');
                        message.success('YAML copied to clipboard');
                      }}
                    >
                      Copy
                    </Button>
                  }
                >
                  <pre
                    style={{
                      background: '#f5f5f5',
                      padding: 16,
                      borderRadius: 4,
                      overflow: 'auto',
                    }}
                  >
                    {selectedTemplate.yaml || '# YAML not available'}
                  </pre>
                </Card>
              </TabPane>
            </Tabs>

            <Divider />

            <Space>
              <Button
                type="primary"
                size="large"
                icon={<DownloadOutlined />}
                onClick={() => handleImport(selectedTemplate)}
              >
                Import Template
              </Button>
              <Button
                size="large"
                icon={<PlayCircleOutlined />}
                onClick={() => {
                  message.info('Running template...');
                }}
              >
                Run Now
              </Button>
            </Space>
          </div>
        )}
      </Drawer>
    </DashboardLayout>
  );
}

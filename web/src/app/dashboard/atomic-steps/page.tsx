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
  Spin,
} from 'antd';
import {
  StarFilled,
  DownloadOutlined,
  RocketOutlined,
  ExperimentOutlined,
  BarChartOutlined,
  PlayCircleOutlined,
  DatabaseOutlined,
  FileTextOutlined,
  SafetyOutlined,
  ApiOutlined,
} from '@ant-design/icons';
import { atomicStepService } from '@/services/atomicStepService';
import type { AtomicStep, AtomicStepCategory } from '@/types/atomic-step';

const { Title, Text, Paragraph } = Typography;

// 分类配置 - 与模板库风格一致
const categories = [
  { value: 'all', label: '全部', icon: <ApiOutlined /> },
  { value: 'data', label: '数据处理', icon: <DatabaseOutlined /> },
  { value: 'training', label: '训练相关', icon: <ExperimentOutlined /> },
  { value: 'evaluation', label: '评估相关', icon: <BarChartOutlined /> },
  { value: 'benchmark', label: '基准测试', icon: <RocketOutlined /> },
  { value: 'analysis', label: '分析相关', icon: <FileTextOutlined /> },
  { value: 'stability', label: '稳定性', icon: <SafetyOutlined /> },
];

// 分类颜色和标签映射
const categoryColors: Record<string, string> = {
  data: '#1890ff',
  training: '#ff4d4f',
  evaluation: '#52c41a',
  benchmark: '#faad14',
  analysis: '#722ed1',
  stability: '#eb2f96',
};

const categoryLabels: Record<string, string> = {
  data: '数据处理',
  training: '训练相关',
  evaluation: '评估相关',
  benchmark: '基准测试',
  analysis: '分析相关',
  stability: '稳定性',
};

// Emoji图标映射 - 为每个步骤分配合适的emoji
const stepEmojis: Record<string, string> = {
  // 数据处理
  'data-download': '📥',
  'data-preprocess': '🔧',
  'data-augmentation': '🎨',
  'data-validation': '✅',
  'data-split': '✂️',

  // 训练相关
  'pytorch-train': '🔥',
  'tensorflow-train': '🧠',
  'checkpoint-save': '💾',
  'tensorboard-log': '📊',
  'distributed-train': '🌐',
  'model-export': '📦',

  // 评估相关
  'model-eval': '📈',
  'metrics-collect': '📏',
  'confusion-matrix': '🎯',
  'roc-auc-calc': '📉',

  // 基准测试
  'gpu-compute-benchmark': '🎮',
  'gpu-memory-benchmark': '💻',
  'gpu-comm-benchmark': '🔗',
  'cpu-benchmark': '⚙️',
  'memory-benchmark': '💾',
  'disk-io-benchmark': '💿',
  'network-benchmark': '🌐',

  // 分析相关
  'log-parser': '📋',
  'metric-analyzer': '📊',
  'ai-insight': '🤖',
  'report-generator': '📄',

  // 稳定性
  'chaos-pod-kill': '💥',
  'chaos-network-delay': '🐌',
  'chaos-cpu-stress': '🔥',
  'health-checker': '🏥',
};

export default function AtomicStepsPage() {
  const [steps, setSteps] = useState<AtomicStep[]>([]);
  const [filteredSteps, setFilteredSteps] = useState<AtomicStep[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [stats, setStats] = useState<{
    total: number;
    by_category: Record<string, number>;
  }>({ total: 0, by_category: {} });

  useEffect(() => {
    loadAtomicSteps();
  }, []);

  useEffect(() => {
    filterSteps();
  }, [selectedCategory, steps]);

  const loadAtomicSteps = async () => {
    try {
      setLoading(true);
      console.log('Loading atomic steps from API...');
      const data = await atomicStepService.listSteps();
      console.log('Loaded atomic steps:', data);
      setSteps(data);

      // 计算统计信息
      const categoryCounts: Record<string, number> = {};
      data.forEach((step) => {
        if (!categoryCounts[step.category]) {
          categoryCounts[step.category] = 0;
        }
        categoryCounts[step.category]++;
      });

      setStats({
        total: data.length,
        by_category: categoryCounts,
      });

      message.success(`成功加载 ${data.length} 个原子步骤`);
    } catch (error: any) {
      const errorMsg = error?.response?.data?.error || error?.message || '未知错误';
      message.error(`加载原子步骤失败: ${errorMsg}`);
      console.error('Failed to load atomic steps:', error);
    } finally {
      setLoading(false);
    }
  };

  const filterSteps = () => {
    let filtered = steps;

    // 按分类过滤
    if (selectedCategory !== 'all') {
      filtered = filtered.filter((s) => s.category === selectedCategory);
    }

    setFilteredSteps(filtered);
  };

  const handleUseStep = (step: AtomicStep) => {
    message.success(`准备使用步骤: ${step.display_name}`);
    // TODO: 跳转到工作流编辑器并添加此步骤
  };

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: '100px 0' }}>
        <Spin size="large" />
        <div style={{ marginTop: 16 }}>
          <Text type="secondary">加载原子步骤库...</Text>
        </div>
      </div>
    );
  }

  return (
    <>
      <div style={{ marginBottom: 12 }}>
        <Title level={2} style={{ marginBottom: 4, fontSize: 24 }}>🧩 原子步骤库</Title>
        <Text type="secondary" style={{ fontSize: 13 }}>
          {stats.total}个生产级原子步骤，点击"使用步骤"快速添加到工作流
        </Text>
      </div>

      {/* Category Filters - 与模板库完全一致 */}
      <div style={{ marginBottom: 20 }}>
        <Space size="small" wrap>
          {categories.map((cat) => (
            <Button
              key={cat.value}
              type={selectedCategory === cat.value ? 'primary' : 'default'}
              icon={cat.icon}
              onClick={() => setSelectedCategory(cat.value)}
            >
              {cat.label}
            </Button>
          ))}
        </Space>
      </div>

      {/* Steps Grid - 与模板库完全一致的布局 */}
      {filteredSteps.length === 0 ? (
        <Empty description="未找到相关步骤" />
      ) : (
        <Row gutter={[16, 16]}>
          {filteredSteps.map((step) => {
            // 模拟评分和下载次数（实际应该从后端获取）
            const mockRating = (4.5 + Math.random() * 0.4).toFixed(1);
            const mockDownloads = Math.floor(100 + Math.random() * 500);

            return (
              <Col key={step.id} xs={24} sm={12} md={8} lg={6}>
                <Badge.Ribbon
                  text={categoryLabels[step.category] || step.category}
                  color={categoryColors[step.category] || 'blue'}
                >
                  <Card
                    hoverable
                    style={{ height: '100%' }}
                  >
                    <div style={{ display: 'flex', alignItems: 'flex-start', marginBottom: 10 }}>
                      <div
                        style={{
                          fontSize: 36,
                          marginRight: 12,
                          flexShrink: 0,
                        }}
                      >
                        {stepEmojis[step.id] || '🔧'}
                      </div>
                      <div style={{ flex: 1, minWidth: 0 }}>
                        <Title level={5} style={{ marginBottom: 2, fontSize: 14 }}>
                          {step.display_name}
                        </Title>
                        <Paragraph
                          ellipsis={{ rows: 2 }}
                          type="secondary"
                          style={{ marginBottom: 6, fontSize: 12 }}
                        >
                          {step.description}
                        </Paragraph>
                      </div>
                    </div>

                    <Space split={<Divider type="vertical" />} style={{ marginBottom: 10 }}>
                      <Space size={4}>
                        <StarFilled style={{ color: '#faad14', fontSize: 12 }} />
                        <Text style={{ fontSize: 12 }}>{mockRating}</Text>
                      </Space>
                      <Space size={4}>
                        <DownloadOutlined style={{ fontSize: 12 }} />
                        <Text style={{ fontSize: 12 }}>{mockDownloads}次</Text>
                      </Space>
                    </Space>

                    <div style={{ marginBottom: 10 }}>
                      <Space wrap size={[4, 4]}>
                        {step.gpu_required && (
                          <Tag style={{ margin: 0, fontSize: 11 }} color="red">GPU</Tag>
                        )}
                        {step.estimated_duration_minutes && (
                          <Tag style={{ margin: 0, fontSize: 11 }}>~{step.estimated_duration_minutes}分钟</Tag>
                        )}
                      </Space>
                    </div>

                    <Button
                      type="primary"
                      block
                      size="small"
                      icon={<PlayCircleOutlined />}
                      onClick={() => handleUseStep(step)}
                    >
                      使用步骤
                    </Button>
                  </Card>
                </Badge.Ribbon>
              </Col>
            );
          })}
        </Row>
      )}
    </>
  );
}

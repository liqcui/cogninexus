'use client';

import { useEffect, useState } from 'react';
import { Card, Row, Col, Typography, Space, Tag, Table, Progress, Tabs, Button, List, Statistic } from 'antd';
import {
  RobotOutlined,
  ThunderboltOutlined,
  CheckCircleOutlined,
  ClockCircleOutlined,
  BarChartOutlined,
  LineChartOutlined,
  DollarOutlined,
  FireOutlined,
  ApiOutlined,
  WarningOutlined,
} from '@ant-design/icons';
import ReactEChartsCore from 'echarts-for-react/lib/core';
import * as echarts from 'echarts/core';
import { BarChart, PieChart, LineChart, ScatterChart } from 'echarts/charts';
import {
  GridComponent,
  TooltipComponent,
  TitleComponent,
  LegendComponent,
} from 'echarts/components';
import { CanvasRenderer } from 'echarts/renderers';
import type { ColumnsType } from 'antd/es/table';

// Register ECharts components
echarts.use([
  BarChart,
  PieChart,
  LineChart,
  ScatterChart,
  GridComponent,
  TooltipComponent,
  TitleComponent,
  LegendComponent,
  CanvasRenderer,
]);

const { Text } = Typography;
const { TabPane } = Tabs;

interface AIModel {
  key: string;
  name: string;
  provider: string;
  calls: number;
  avgLatency: number;
  availability: number;
  status: string;
}

export default function AIInsightsPage() {
  const [stats, setStats] = useState({
    supportedModels: 8,
    totalCalls: 15234,
    avgLatency: 245,
    availability: 99.8,
  });

  // 从后端API获取AI洞察数据
  useEffect(() => {
    const fetchAIInsights = async () => {
      try {
        const AI_SERVICE_BASE = process.env.NEXT_PUBLIC_AI_SERVICE_URL || 'http://localhost:8093';
        const token = localStorage.getItem('access_token');
        const headers: HeadersInit = {
          'Content-Type': 'application/json',
        };
        if (token) {
          headers['Authorization'] = `Bearer ${token}`;
        }

        const response = await fetch(`${AI_SERVICE_BASE}/api/v1/ai-insights/ai-insights/stats`, {
          headers,
        });
        if (response.ok) {
          const data = await response.json();
          setStats({
            supportedModels: data.supported_models || 8,
            totalCalls: data.total_calls || 15234,
            avgLatency: data.avg_latency || 245,
            availability: data.availability || 99.8,
          });
        }
      } catch (error) {
        console.error('Failed to fetch AI insights:', error);
      }
    };

    fetchAIInsights();
    const interval = setInterval(fetchAIInsights, 60000);
    return () => clearInterval(interval);
  }, []);

  // AI模型调用统计图
  const modelCallsOption = {
    title: {
      text: 'AI模型调用统计',
      left: 'center',
      textStyle: {
        fontSize: 14,
        fontWeight: 'normal',
      },
    },
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'shadow',
      },
      formatter: (params: any) => {
        const data = params[0];
        return `${data.name}<br/>${data.seriesName}: ${data.value} 次`;
      },
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '8%',
      top: '15%',
      containLabel: true,
    },
    xAxis: {
      type: 'category',
      data: ['GPT-4', 'Claude', 'Llama-3', 'DeepSeek', 'Qwen', 'Gemini'],
      axisLabel: {
        fontSize: 11,
        rotate: 0,
      },
    },
    yAxis: {
      type: 'value',
      name: '调用次数',
      nameTextStyle: {
        fontSize: 11,
      },
      axisLabel: {
        fontSize: 11,
      },
    },
    series: [
      {
        name: '调用次数',
        type: 'bar',
        data: [4523, 3856, 2134, 1876, 1654, 1191],
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#667eea' },
            { offset: 1, color: '#764ba2' },
          ]),
        },
        barWidth: '50%',
      },
    ],
  };

  // AI模型数据表格
  const modelData: AIModel[] = [
    {
      key: '1',
      name: 'GPT-4',
      provider: 'OpenAI',
      calls: 4523,
      avgLatency: 1850,
      availability: 99.9,
      status: 'active',
    },
    {
      key: '2',
      name: 'Claude-3',
      provider: 'Anthropic',
      calls: 3856,
      avgLatency: 1650,
      availability: 99.8,
      status: 'active',
    },
    {
      key: '3',
      name: 'Llama-3-70B',
      provider: 'Meta',
      calls: 2134,
      avgLatency: 890,
      availability: 99.5,
      status: 'active',
    },
    {
      key: '4',
      name: 'DeepSeek-V2',
      provider: 'DeepSeek',
      calls: 1876,
      avgLatency: 1120,
      availability: 99.7,
      status: 'active',
    },
    {
      key: '5',
      name: 'Qwen-Max',
      provider: 'Alibaba',
      calls: 1654,
      avgLatency: 945,
      availability: 99.6,
      status: 'active',
    },
  ];

  const columns: ColumnsType<AIModel> = [
    {
      title: '模型名称',
      dataIndex: 'name',
      key: 'name',
      width: 150,
      render: (name: string) => <Text strong>{name}</Text>,
    },
    {
      title: '提供商',
      dataIndex: 'provider',
      key: 'provider',
      width: 120,
      render: (provider: string) => {
        const colorMap: Record<string, string> = {
          'OpenAI': 'green',
          'Anthropic': 'blue',
          'Meta': 'purple',
          'DeepSeek': 'orange',
          'Alibaba': 'cyan',
        };
        return <Tag color={colorMap[provider]}>{provider}</Tag>;
      },
    },
    {
      title: '调用次数',
      dataIndex: 'calls',
      key: 'calls',
      width: 120,
      render: (calls: number) => (
        <Text strong style={{ color: '#1890ff' }}>
          {calls.toLocaleString()}
        </Text>
      ),
      sorter: (a, b) => a.calls - b.calls,
    },
    {
      title: '平均延迟',
      dataIndex: 'avgLatency',
      key: 'avgLatency',
      width: 120,
      render: (latency: number) => (
        <Text>{latency}ms</Text>
      ),
      sorter: (a, b) => a.avgLatency - b.avgLatency,
    },
    {
      title: '可用性',
      dataIndex: 'availability',
      key: 'availability',
      width: 150,
      render: (availability: number) => (
        <Space>
          <Progress
            percent={availability}
            size="small"
            style={{ width: 80 }}
            strokeColor={availability > 99 ? '#52c41a' : '#faad14'}
          />
          <Text style={{ fontSize: 12 }}>{availability}%</Text>
        </Space>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => (
        <Tag color="success" icon={<CheckCircleOutlined />}>
          运行中
        </Tag>
      ),
    },
  ];

  return (
    <div style={{ padding: 0 }}>
      {/* AI统计卡片 - 紧凑风格 */}
      <Row gutter={[12, 12]} style={{ marginBottom: 16 }}>
        <Col xs={24} sm={12} md={6}>
          <Card
            bordered={false}
            style={{
              borderLeft: '4px solid #667eea',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
            bodyStyle={{ padding: '16px' }}
          >
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                支持的AI模型
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#667eea',
                    lineHeight: 1,
                  }}
                >
                  {stats.supportedModels}
                </Text>
                <Text style={{ fontSize: 14, color: '#667eea' }}>个</Text>
                <RobotOutlined style={{ color: '#667eea', fontSize: 16 }} />
              </div>
              <div style={{ marginTop: 8 }}>
                <Text type="secondary" style={{ fontSize: 11 }}>
                  多提供商集成
                </Text>
              </div>
            </Space>
          </Card>
        </Col>

        <Col xs={24} sm={12} md={6}>
          <Card
            bordered={false}
            style={{
              borderLeft: '4px solid #1890ff',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
            bodyStyle={{ padding: '16px' }}
          >
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                总调用次数
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#1890ff',
                    lineHeight: 1,
                  }}
                >
                  {(stats.totalCalls / 1000).toFixed(1)}K
                </Text>
                <ThunderboltOutlined style={{ color: '#1890ff', fontSize: 16 }} />
              </div>
              <div style={{ marginTop: 8 }}>
                <Text type="secondary" style={{ fontSize: 11 }}>
                  本月累计调用
                </Text>
              </div>
            </Space>
          </Card>
        </Col>

        <Col xs={24} sm={12} md={6}>
          <Card
            bordered={false}
            style={{
              borderLeft: '4px solid #52c41a',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
            bodyStyle={{ padding: '16px' }}
          >
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                平均响应延迟
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#52c41a',
                    lineHeight: 1,
                  }}
                >
                  {stats.avgLatency}
                </Text>
                <Text style={{ fontSize: 14, color: '#52c41a' }}>ms</Text>
                <ClockCircleOutlined style={{ color: '#52c41a', fontSize: 16 }} />
              </div>
              <div style={{ marginTop: 8 }}>
                <Text type="secondary" style={{ fontSize: 11 }}>
                  性能优异
                </Text>
              </div>
            </Space>
          </Card>
        </Col>

        <Col xs={24} sm={12} md={6}>
          <Card
            bordered={false}
            style={{
              borderLeft: '4px solid #722ed1',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
            bodyStyle={{ padding: '16px' }}
          >
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                服务可用性
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#722ed1',
                    lineHeight: 1,
                  }}
                >
                  {stats.availability}%
                </Text>
                <CheckCircleOutlined style={{ color: '#722ed1', fontSize: 16 }} />
              </div>
              <div style={{ marginTop: 8 }}>
                <Progress
                  percent={stats.availability}
                  strokeColor="#722ed1"
                  showInfo={false}
                  size="small"
                />
              </div>
            </Space>
          </Card>
        </Col>
      </Row>

      {/* AI模型调用统计图表 */}
      <Card
        bordered={false}
        style={{
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
          marginBottom: 16,
        }}
        bodyStyle={{ padding: '16px' }}
      >
        <ReactEChartsCore
          echarts={echarts}
          option={modelCallsOption}
          notMerge={true}
          lazyUpdate={true}
          style={{ height: 300 }}
        />
      </Card>

      {/* AI洞察详细分析 Tabs */}
      <Card
        bordered={false}
        style={{
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
        }}
        bodyStyle={{ padding: '16px' }}
      >
        <Tabs defaultActiveKey="models">
          <TabPane
            tab={
              <span>
                <BarChartOutlined /> 模型详情
              </span>
            }
            key="models"
          >
            <Table
              columns={columns}
              dataSource={modelData}
              pagination={{
                pageSize: 10,
                showTotal: (total) => `共 ${total} 个模型`,
              }}
              size="small"
            />
          </TabPane>

          <TabPane
            tab={
              <span>
                <LineChartOutlined /> 性能分析
              </span>
            }
            key="performance"
          >
            <Row gutter={[16, 16]}>
              <Col span={24}>
                <ReactEChartsCore
                  echarts={echarts}
                  option={{
                    title: {
                      text: '响应时间分布',
                      left: 'center',
                      textStyle: { fontSize: 14, fontWeight: 'normal' },
                    },
                    tooltip: {
                      trigger: 'axis',
                      axisPointer: { type: 'cross' },
                    },
                    legend: {
                      data: ['P50', 'P95', 'P99'],
                      bottom: 0,
                      textStyle: { fontSize: 12 },
                    },
                    grid: {
                      left: '3%',
                      right: '4%',
                      bottom: '15%',
                      top: '15%',
                      containLabel: true,
                    },
                    xAxis: {
                      type: 'category',
                      data: ['00:00', '04:00', '08:00', '12:00', '16:00', '20:00', '24:00'],
                      axisLabel: { fontSize: 11 },
                    },
                    yAxis: {
                      type: 'value',
                      name: '延迟 (ms)',
                      nameTextStyle: { fontSize: 11 },
                      axisLabel: { fontSize: 11 },
                    },
                    series: [
                      {
                        name: 'P50',
                        type: 'line',
                        smooth: true,
                        data: [1200, 1150, 1180, 1250, 1220, 1190, 1210],
                        itemStyle: { color: '#52c41a' },
                      },
                      {
                        name: 'P95',
                        type: 'line',
                        smooth: true,
                        data: [2100, 2050, 2180, 2250, 2120, 2090, 2150],
                        itemStyle: { color: '#faad14' },
                      },
                      {
                        name: 'P99',
                        type: 'line',
                        smooth: true,
                        data: [3200, 3150, 3280, 3350, 3220, 3190, 3250],
                        itemStyle: { color: '#ff4d4f' },
                      },
                    ],
                  }}
                  notMerge={true}
                  lazyUpdate={true}
                  style={{ height: 300 }}
                />
              </Col>
              <Col span={24}>
                <ReactEChartsCore
                  echarts={echarts}
                  option={{
                    title: {
                      text: '模型吞吐量 vs 延迟',
                      left: 'center',
                      textStyle: { fontSize: 14, fontWeight: 'normal' },
                    },
                    tooltip: {
                      trigger: 'item',
                      formatter: (params: any) => {
                        return `${params.seriesName}<br/>吞吐量: ${params.value[0]} req/s<br/>延迟: ${params.value[1]}ms`;
                      },
                    },
                    grid: {
                      left: '3%',
                      right: '4%',
                      bottom: '10%',
                      top: '15%',
                      containLabel: true,
                    },
                    xAxis: {
                      type: 'value',
                      name: '吞吐量 (req/s)',
                      nameTextStyle: { fontSize: 11 },
                      axisLabel: { fontSize: 11 },
                    },
                    yAxis: {
                      type: 'value',
                      name: '延迟 (ms)',
                      nameTextStyle: { fontSize: 11 },
                      axisLabel: { fontSize: 11 },
                    },
                    series: [
                      {
                        name: 'GPT-4',
                        type: 'scatter',
                        data: [[25, 1850]],
                        symbolSize: 20,
                        itemStyle: { color: '#1890ff' },
                      },
                      {
                        name: 'Claude-3',
                        type: 'scatter',
                        data: [[28, 1650]],
                        symbolSize: 20,
                        itemStyle: { color: '#52c41a' },
                      },
                      {
                        name: 'Llama-3',
                        type: 'scatter',
                        data: [[45, 890]],
                        symbolSize: 20,
                        itemStyle: { color: '#722ed1' },
                      },
                      {
                        name: 'DeepSeek',
                        type: 'scatter',
                        data: [[38, 1120]],
                        symbolSize: 20,
                        itemStyle: { color: '#faad14' },
                      },
                    ],
                  }}
                  notMerge={true}
                  lazyUpdate={true}
                  style={{ height: 300 }}
                />
              </Col>
            </Row>
          </TabPane>

          <TabPane
            tab={
              <span>
                <DollarOutlined /> 成本分析
              </span>
            }
            key="cost"
          >
            <Row gutter={[16, 16]}>
              <Col xs={24} sm={8}>
                <Card size="small" bordered={false} style={{ background: '#fafafa' }}>
                  <Statistic
                    title="本月AI调用成本"
                    value={2845.60}
                    precision={2}
                    prefix="¥"
                    valueStyle={{ color: '#1890ff', fontSize: 24 }}
                  />
                  <Text type="secondary" style={{ fontSize: 11 }}>
                    较上月增长 8.5%
                  </Text>
                </Card>
              </Col>
              <Col xs={24} sm={8}>
                <Card size="small" bordered={false} style={{ background: '#fafafa' }}>
                  <Statistic
                    title="平均每次调用成本"
                    value={0.187}
                    precision={3}
                    prefix="¥"
                    valueStyle={{ color: '#52c41a', fontSize: 24 }}
                  />
                  <Text type="secondary" style={{ fontSize: 11 }}>
                    优化后降低 12%
                  </Text>
                </Card>
              </Col>
              <Col xs={24} sm={8}>
                <Card size="small" bordered={false} style={{ background: '#fafafa' }}>
                  <Statistic
                    title="Token消耗总量"
                    value={152.4}
                    precision={1}
                    suffix="M"
                    valueStyle={{ color: '#722ed1', fontSize: 24 }}
                  />
                  <Text type="secondary" style={{ fontSize: 11 }}>
                    本月累计消耗
                  </Text>
                </Card>
              </Col>
              <Col span={24}>
                <ReactEChartsCore
                  echarts={echarts}
                  option={{
                    title: {
                      text: '模型成本占比',
                      left: 'center',
                      textStyle: { fontSize: 14, fontWeight: 'normal' },
                    },
                    tooltip: {
                      trigger: 'item',
                      formatter: '{b}: ¥{c} ({d}%)',
                    },
                    legend: {
                      orient: 'vertical',
                      right: 10,
                      top: 'center',
                      textStyle: { fontSize: 12 },
                    },
                    series: [
                      {
                        type: 'pie',
                        radius: ['40%', '70%'],
                        center: ['40%', '50%'],
                        data: [
                          { value: 1284.50, name: 'GPT-4', itemStyle: { color: '#1890ff' } },
                          { value: 856.30, name: 'Claude-3', itemStyle: { color: '#52c41a' } },
                          { value: 425.20, name: 'Llama-3', itemStyle: { color: '#722ed1' } },
                          { value: 279.60, name: 'DeepSeek', itemStyle: { color: '#faad14' } },
                        ],
                        label: {
                          formatter: '{b}\n¥{c}',
                          fontSize: 11,
                        },
                      },
                    ],
                  }}
                  notMerge={true}
                  lazyUpdate={true}
                  style={{ height: 300 }}
                />
              </Col>
            </Row>
          </TabPane>

          <TabPane
            tab={
              <span>
                <FireOutlined /> 热门提示词
              </span>
            }
            key="prompts"
          >
            <List
              dataSource={[
                {
                  prompt: '根据以下文档总结要点...',
                  usage: 1245,
                  avgTokens: 850,
                  successRate: 98.5,
                  category: '文档处理',
                },
                {
                  prompt: '将下列代码转换为Python...',
                  usage: 892,
                  avgTokens: 620,
                  successRate: 96.2,
                  category: '代码生成',
                },
                {
                  prompt: '分析用户反馈情感倾向...',
                  usage: 756,
                  avgTokens: 430,
                  successRate: 99.1,
                  category: '情感分析',
                },
                {
                  prompt: '优化以下SQL查询性能...',
                  usage: 634,
                  avgTokens: 520,
                  successRate: 94.8,
                  category: 'SQL优化',
                },
                {
                  prompt: '生成产品描述和营销文案...',
                  usage: 512,
                  avgTokens: 380,
                  successRate: 97.3,
                  category: '内容创作',
                },
              ]}
              renderItem={(item, index) => (
                <List.Item>
                  <Card
                    size="small"
                    style={{
                      width: '100%',
                      borderLeft: `4px solid ${
                        index === 0 ? '#ff4d4f' :
                        index === 1 ? '#faad14' :
                        index === 2 ? '#1890ff' : '#52c41a'
                      }`,
                    }}
                  >
                    <Row gutter={16}>
                      <Col span={16}>
                        <Space direction="vertical" size={4} style={{ width: '100%' }}>
                          <Space>
                            <Tag color="blue">{item.category}</Tag>
                            <Text strong style={{ fontSize: 13 }}>
                              {item.prompt}
                            </Text>
                          </Space>
                          <Space size={16}>
                            <Text type="secondary" style={{ fontSize: 12 }}>
                              <ApiOutlined /> 调用次数: {item.usage.toLocaleString()}
                            </Text>
                            <Text type="secondary" style={{ fontSize: 12 }}>
                              平均Token: {item.avgTokens}
                            </Text>
                            <Text type="secondary" style={{ fontSize: 12 }}>
                              成功率: {item.successRate}%
                            </Text>
                          </Space>
                        </Space>
                      </Col>
                      <Col span={8} style={{ textAlign: 'right' }}>
                        <Progress
                          type="circle"
                          percent={item.successRate}
                          width={60}
                          strokeColor={item.successRate > 97 ? '#52c41a' : '#faad14'}
                        />
                      </Col>
                    </Row>
                  </Card>
                </List.Item>
              )}
            />
          </TabPane>

          <TabPane
            tab={
              <span>
                <WarningOutlined /> 错误分析
              </span>
            }
            key="errors"
          >
            <Row gutter={[16, 16]}>
              <Col span={24}>
                <ReactEChartsCore
                  echarts={echarts}
                  option={{
                    title: {
                      text: '错误率趋势',
                      left: 'center',
                      textStyle: { fontSize: 14, fontWeight: 'normal' },
                    },
                    tooltip: {
                      trigger: 'axis',
                      axisPointer: { type: 'cross' },
                    },
                    legend: {
                      data: ['超时错误', 'API限流', '模型错误', '参数错误'],
                      bottom: 0,
                      textStyle: { fontSize: 12 },
                    },
                    grid: {
                      left: '3%',
                      right: '4%',
                      bottom: '15%',
                      top: '15%',
                      containLabel: true,
                    },
                    xAxis: {
                      type: 'category',
                      data: ['00:00', '04:00', '08:00', '12:00', '16:00', '20:00', '24:00'],
                      axisLabel: { fontSize: 11 },
                    },
                    yAxis: {
                      type: 'value',
                      name: '错误次数',
                      nameTextStyle: { fontSize: 11 },
                      axisLabel: { fontSize: 11 },
                    },
                    series: [
                      {
                        name: '超时错误',
                        type: 'line',
                        smooth: true,
                        data: [12, 8, 15, 18, 14, 10, 12],
                        itemStyle: { color: '#ff4d4f' },
                      },
                      {
                        name: 'API限流',
                        type: 'line',
                        smooth: true,
                        data: [5, 8, 6, 12, 9, 7, 8],
                        itemStyle: { color: '#faad14' },
                      },
                      {
                        name: '模型错误',
                        type: 'line',
                        smooth: true,
                        data: [3, 2, 4, 5, 3, 2, 3],
                        itemStyle: { color: '#722ed1' },
                      },
                      {
                        name: '参数错误',
                        type: 'line',
                        smooth: true,
                        data: [8, 6, 9, 11, 7, 6, 7],
                        itemStyle: { color: '#1890ff' },
                      },
                    ],
                  }}
                  notMerge={true}
                  lazyUpdate={true}
                  style={{ height: 300 }}
                />
              </Col>
              <Col span={24}>
                <List
                  header={<Text strong>常见错误及解决方案</Text>}
                  dataSource={[
                    {
                      error: '请求超时 (Timeout)',
                      count: 89,
                      solution: '建议增加超时时间至30s，或优化提示词长度',
                    },
                    {
                      error: 'API速率限制 (Rate Limit)',
                      count: 67,
                      solution: '实施请求队列和重试机制，考虑升级API套餐',
                    },
                    {
                      error: '无效的参数格式',
                      count: 52,
                      solution: '增强输入验证，使用Schema校验请求参数',
                    },
                    {
                      error: '模型返回格式异常',
                      count: 23,
                      solution: '添加输出格式约束，使用structured output',
                    },
                  ]}
                  renderItem={(item) => (
                    <List.Item>
                      <div style={{ width: '100%' }}>
                        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
                          <Space>
                            <Tag color="error">{item.count}次</Tag>
                            <Text strong>{item.error}</Text>
                          </Space>
                        </Space>
                        <div style={{ marginTop: 8 }}>
                          <Text type="secondary" style={{ fontSize: 12 }}>
                            💡 {item.solution}
                          </Text>
                        </div>
                      </div>
                    </List.Item>
                  )}
                />
              </Col>
            </Row>
          </TabPane>
        </Tabs>
      </Card>
    </div>
  );
}

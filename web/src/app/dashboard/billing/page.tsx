'use client';

import { useEffect, useState } from 'react';
import { Card, Row, Col, Typography, Space, Tag, Table, Button, Tabs, Alert, List } from 'antd';
import {
  DollarOutlined,
  ThunderboltOutlined,
  DatabaseOutlined,
  CloudOutlined,
  DownloadOutlined,
  LineChartOutlined,
  BulbOutlined,
  BarChartOutlined,
  RiseOutlined,
  FallOutlined,
} from '@ant-design/icons';
import ReactEChartsCore from 'echarts-for-react/lib/core';
import * as echarts from 'echarts/core';
import { BarChart, LineChart } from 'echarts/charts';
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
  LineChart,
  GridComponent,
  TooltipComponent,
  TitleComponent,
  LegendComponent,
  CanvasRenderer,
]);

const { Text } = Typography;
const { TabPane } = Tabs;

interface BillingRecord {
  key: string;
  date: string;
  type: string;
  amount: number;
  status: string;
}

export default function BillingPage() {
  const [stats, setStats] = useState({
    totalCost: 1248.50,
    gpuCost: 856.30,
    storageCost: 245.80,
    networkCost: 146.40,
  });

  // 从后端API获取计费数据
  useEffect(() => {
    const fetchBillingData = async () => {
      try {
        // Billing service merged into observability-service (Phase 2)
        const OBSERVABILITY_BASE = process.env.NEXT_PUBLIC_OBSERVABILITY_SERVICE_URL || 'http://localhost:8086';
        const token = localStorage.getItem('access_token');
        const headers: HeadersInit = {
          'Content-Type': 'application/json',
        };
        if (token) {
          headers['Authorization'] = `Bearer ${token}`;
        }

        const response = await fetch(`${OBSERVABILITY_BASE}/api/v1/billing/stats`, {
          headers,
        });
        if (response.ok) {
          const data = await response.json();
          setStats({
            totalCost: data.total_cost || 1248.50,
            gpuCost: data.gpu_cost || 856.30,
            storageCost: data.storage_cost || 245.80,
            networkCost: data.network_cost || 146.40,
          });
        }
      } catch (error) {
        console.error('Failed to fetch billing stats:', error);
      }
    };

    fetchBillingData();
    const interval = setInterval(fetchBillingData, 60000);
    return () => clearInterval(interval);
  }, []);

  // 费用分布柱状图
  const costDistributionOption = {
    title: {
      text: '本月费用分布',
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
        return `${data.name}<br/>${data.seriesName}: ¥${data.value}`;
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
      data: ['GPU计算', '存储费用', '网络流量', '其他服务'],
      axisLabel: {
        fontSize: 11,
      },
    },
    yAxis: {
      type: 'value',
      name: '费用 (¥)',
      nameTextStyle: {
        fontSize: 11,
      },
      axisLabel: {
        fontSize: 11,
        formatter: '¥{value}',
      },
    },
    series: [
      {
        name: '费用',
        type: 'bar',
        data: [856.30, 245.80, 146.40, 68.20],
        itemStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: '#1890ff' },
            { offset: 1, color: '#096dd9' },
          ]),
        },
        barWidth: '50%',
      },
    ],
  };

  // 账单记录表格数据
  const billingData: BillingRecord[] = [
    {
      key: '1',
      date: '2026-05-01',
      type: 'GPU计算',
      amount: 856.30,
      status: '已支付',
    },
    {
      key: '2',
      date: '2026-05-01',
      type: '存储费用',
      amount: 245.80,
      status: '已支付',
    },
    {
      key: '3',
      date: '2026-05-01',
      type: '网络流量',
      amount: 146.40,
      status: '已支付',
    },
    {
      key: '4',
      date: '2026-04-01',
      type: 'GPU计算',
      amount: 1024.60,
      status: '已支付',
    },
    {
      key: '5',
      date: '2026-04-01',
      type: '存储费用',
      amount: 312.50,
      status: '已支付',
    },
  ];

  const columns: ColumnsType<BillingRecord> = [
    {
      title: '日期',
      dataIndex: 'date',
      key: 'date',
      width: 120,
    },
    {
      title: '费用类型',
      dataIndex: 'type',
      key: 'type',
      width: 150,
      render: (type: string) => {
        const colorMap: Record<string, string> = {
          'GPU计算': 'blue',
          '存储费用': 'green',
          '网络流量': 'orange',
        };
        return <Tag color={colorMap[type]}>{type}</Tag>;
      },
    },
    {
      title: '金额',
      dataIndex: 'amount',
      key: 'amount',
      width: 120,
      render: (amount: number) => (
        <Text strong style={{ color: '#1890ff' }}>
          ¥{amount.toFixed(2)}
        </Text>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => (
        <Tag color="success">{status}</Tag>
      ),
    },
    {
      title: '操作',
      key: 'action',
      width: 120,
      render: () => (
        <Button type="link" size="small" icon={<DownloadOutlined />}>
          下载发票
        </Button>
      ),
    },
  ];

  return (
    <div style={{ padding: 0 }}>
      {/* 费用统计卡片 - 紧凑风格 */}
      <Row gutter={[12, 12]} style={{ marginBottom: 16 }}>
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
                本月总费用
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text style={{ fontSize: 14, color: '#999' }}>¥</Text>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#1890ff',
                    lineHeight: 1,
                  }}
                >
                  {stats.totalCost.toFixed(2)}
                </Text>
                <DollarOutlined style={{ color: '#1890ff', fontSize: 16 }} />
              </div>
              <div style={{ marginTop: 8 }}>
                <Text type="secondary" style={{ fontSize: 11 }}>
                  较上月增长 12.5%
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
                GPU计算费用
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text style={{ fontSize: 14, color: '#999' }}>¥</Text>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#52c41a',
                    lineHeight: 1,
                  }}
                >
                  {stats.gpuCost.toFixed(2)}
                </Text>
                <ThunderboltOutlined style={{ color: '#52c41a', fontSize: 16 }} />
              </div>
              <div style={{ marginTop: 8 }}>
                <Space size={4}>
                  <Text type="secondary" style={{ fontSize: 11 }}>
                    占比
                  </Text>
                  <Text strong style={{ fontSize: 12, color: '#52c41a' }}>
                    {((stats.gpuCost / stats.totalCost) * 100).toFixed(1)}%
                  </Text>
                </Space>
              </div>
            </Space>
          </Card>
        </Col>

        <Col xs={24} sm={12} md={6}>
          <Card
            bordered={false}
            style={{
              borderLeft: '4px solid #faad14',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
            bodyStyle={{ padding: '16px' }}
          >
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                存储费用
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text style={{ fontSize: 14, color: '#999' }}>¥</Text>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#faad14',
                    lineHeight: 1,
                  }}
                >
                  {stats.storageCost.toFixed(2)}
                </Text>
                <DatabaseOutlined style={{ color: '#faad14', fontSize: 16 }} />
              </div>
              <div style={{ marginTop: 8 }}>
                <Space size={4}>
                  <Text type="secondary" style={{ fontSize: 11 }}>
                    占比
                  </Text>
                  <Text strong style={{ fontSize: 12, color: '#faad14' }}>
                    {((stats.storageCost / stats.totalCost) * 100).toFixed(1)}%
                  </Text>
                </Space>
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
                网络流量费用
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text style={{ fontSize: 14, color: '#999' }}>¥</Text>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#722ed1',
                    lineHeight: 1,
                  }}
                >
                  {stats.networkCost.toFixed(2)}
                </Text>
                <CloudOutlined style={{ color: '#722ed1', fontSize: 16 }} />
              </div>
              <div style={{ marginTop: 8 }}>
                <Space size={4}>
                  <Text type="secondary" style={{ fontSize: 11 }}>
                    占比
                  </Text>
                  <Text strong style={{ fontSize: 12, color: '#722ed1' }}>
                    {((stats.networkCost / stats.totalCost) * 100).toFixed(1)}%
                  </Text>
                </Space>
              </div>
            </Space>
          </Card>
        </Col>
      </Row>

      {/* 费用分布图表 */}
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
          option={costDistributionOption}
          notMerge={true}
          lazyUpdate={true}
          style={{ height: 300 }}
        />
      </Card>

      {/* 费用详细分析 Tabs */}
      <Card
        bordered={false}
        style={{
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
        }}
        bodyStyle={{ padding: '16px' }}
      >
        <Tabs defaultActiveKey="records">
          <TabPane
            tab={
              <span>
                <BarChartOutlined /> 账单记录
              </span>
            }
            key="records"
          >
            <div style={{ marginBottom: 12 }}>
              <Space>
                <Button size="small">本月</Button>
                <Button size="small">本季度</Button>
                <Button size="small" type="primary" icon={<DownloadOutlined />}>
                  导出账单
                </Button>
              </Space>
            </div>
            <Table
              columns={columns}
              dataSource={billingData}
              pagination={{
                pageSize: 10,
                showSizeChanger: true,
                showTotal: (total) => `共 ${total} 条记录`,
              }}
              size="small"
            />
          </TabPane>

          <TabPane
            tab={
              <span>
                <LineChartOutlined /> 费用趋势
              </span>
            }
            key="trend"
          >
            <ReactEChartsCore
              echarts={echarts}
              option={{
                title: {
                  text: '近6个月费用趋势',
                  left: 'center',
                  textStyle: { fontSize: 14, fontWeight: 'normal' },
                },
                tooltip: {
                  trigger: 'axis',
                  axisPointer: { type: 'cross' },
                },
                legend: {
                  data: ['GPU计算', '存储', '网络', '总费用'],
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
                  data: ['12月', '1月', '2月', '3月', '4月', '5月'],
                  axisLabel: { fontSize: 11 },
                },
                yAxis: {
                  type: 'value',
                  name: '费用 (¥)',
                  nameTextStyle: { fontSize: 11 },
                  axisLabel: { fontSize: 11, formatter: '¥{value}' },
                },
                series: [
                  {
                    name: 'GPU计算',
                    type: 'line',
                    smooth: true,
                    data: [742, 798, 823, 856, 891, 856],
                    itemStyle: { color: '#52c41a' },
                  },
                  {
                    name: '存储',
                    type: 'line',
                    smooth: true,
                    data: [198, 212, 225, 234, 241, 246],
                    itemStyle: { color: '#faad14' },
                  },
                  {
                    name: '网络',
                    type: 'line',
                    smooth: true,
                    data: [112, 124, 135, 142, 148, 146],
                    itemStyle: { color: '#722ed1' },
                  },
                  {
                    name: '总费用',
                    type: 'line',
                    smooth: true,
                    data: [1052, 1134, 1183, 1232, 1280, 1248],
                    itemStyle: { color: '#1890ff' },
                    lineStyle: { width: 3 },
                  },
                ],
              }}
              notMerge={true}
              lazyUpdate={true}
              style={{ height: 350 }}
            />
          </TabPane>

          <TabPane
            tab={
              <span>
                <DatabaseOutlined /> 资源详情
              </span>
            }
            key="resources"
          >
            <Row gutter={[16, 16]}>
              <Col span={24}>
                <Card size="small" title="GPU计算资源" bordered={false} style={{ background: '#fafafa' }}>
                  <Space direction="vertical" style={{ width: '100%' }} size={12}>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Text>A100 GPU (80GB)</Text>
                      <Space>
                        <Text type="secondary">使用时长: 328小时</Text>
                        <Text strong style={{ color: '#52c41a' }}>¥524.80</Text>
                      </Space>
                    </div>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Text>V100 GPU (32GB)</Text>
                      <Space>
                        <Text type="secondary">使用时长: 156小时</Text>
                        <Text strong style={{ color: '#52c41a' }}>¥218.40</Text>
                      </Space>
                    </div>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Text>T4 GPU (16GB)</Text>
                      <Space>
                        <Text type="secondary">使用时长: 89小时</Text>
                        <Text strong style={{ color: '#52c41a' }}>¥113.10</Text>
                      </Space>
                    </div>
                  </Space>
                </Card>
              </Col>
              <Col span={24}>
                <Card size="small" title="存储资源" bordered={false} style={{ background: '#fafafa' }}>
                  <Space direction="vertical" style={{ width: '100%' }} size={12}>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Text>SSD存储</Text>
                      <Space>
                        <Text type="secondary">2.5 TB</Text>
                        <Text strong style={{ color: '#faad14' }}>¥175.00</Text>
                      </Space>
                    </div>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Text>HDD存储</Text>
                      <Space>
                        <Text type="secondary">8.2 TB</Text>
                        <Text strong style={{ color: '#faad14' }}>¥70.80</Text>
                      </Space>
                    </div>
                  </Space>
                </Card>
              </Col>
              <Col span={24}>
                <Card size="small" title="网络流量" bordered={false} style={{ background: '#fafafa' }}>
                  <Space direction="vertical" style={{ width: '100%' }} size={12}>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Text>出站流量</Text>
                      <Space>
                        <Text type="secondary">1.8 TB</Text>
                        <Text strong style={{ color: '#722ed1' }}>¥108.00</Text>
                      </Space>
                    </div>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Text>跨区流量</Text>
                      <Space>
                        <Text type="secondary">320 GB</Text>
                        <Text strong style={{ color: '#722ed1' }}>¥38.40</Text>
                      </Space>
                    </div>
                  </Space>
                </Card>
              </Col>
            </Row>
          </TabPane>

          <TabPane
            tab={
              <span>
                <BulbOutlined /> 成本优化建议
              </span>
            }
            key="optimization"
          >
            <List
              dataSource={[
                {
                  type: 'saving',
                  title: '使用预留实例可节省 15%',
                  description: '您的A100 GPU使用稳定，建议购买6个月预留实例，预计每月节省 ¥78.72',
                  impact: 'high',
                  saving: 78.72,
                },
                {
                  type: 'saving',
                  title: '优化存储使用',
                  description: '检测到450GB冷数据，迁移至归档存储可节省 ¥27/月',
                  impact: 'medium',
                  saving: 27.00,
                },
                {
                  type: 'warning',
                  title: '空闲GPU资源',
                  description: 'GPU 2 在过去7天利用率低于20%，建议释放或调度其他任务',
                  impact: 'medium',
                  saving: 156.00,
                },
                {
                  type: 'info',
                  title: '网络流量优化',
                  description: '使用CDN加速可减少30%出站流量费用',
                  impact: 'low',
                  saving: 32.40,
                },
                {
                  type: 'saving',
                  title: '自动关机策略',
                  description: '为开发环境配置自动关机，预计每月节省 ¥45',
                  impact: 'medium',
                  saving: 45.00,
                },
              ]}
              renderItem={(item) => (
                <List.Item>
                  <Card
                    size="small"
                    style={{
                      width: '100%',
                      borderLeft: `4px solid ${
                        item.type === 'saving' ? '#52c41a' :
                        item.type === 'warning' ? '#faad14' : '#1890ff'
                      }`,
                    }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                      <div style={{ flex: 1 }}>
                        <Space>
                          <Text strong>{item.title}</Text>
                          <Tag color={item.impact === 'high' ? 'error' : item.impact === 'medium' ? 'warning' : 'default'}>
                            {item.impact === 'high' ? '高影响' : item.impact === 'medium' ? '中影响' : '低影响'}
                          </Tag>
                        </Space>
                        <div style={{ marginTop: 8 }}>
                          <Text type="secondary" style={{ fontSize: 12 }}>
                            {item.description}
                          </Text>
                        </div>
                      </div>
                      <div style={{ textAlign: 'right', marginLeft: 16 }}>
                        <Space direction="vertical" size={0} style={{ alignItems: 'flex-end' }}>
                          <Text type="secondary" style={{ fontSize: 11 }}>预计节省</Text>
                          <Text strong style={{ fontSize: 16, color: '#52c41a' }}>
                            ¥{item.saving.toFixed(2)}
                          </Text>
                          <Text type="secondary" style={{ fontSize: 11 }}>/月</Text>
                        </Space>
                      </div>
                    </div>
                  </Card>
                </List.Item>
              )}
            />
            <Card size="small" style={{ marginTop: 16, background: '#e6f7ff', borderColor: '#1890ff' }}>
              <Space>
                <RiseOutlined style={{ fontSize: 20, color: '#1890ff' }} />
                <div>
                  <Text strong style={{ color: '#1890ff' }}>总优化潜力</Text>
                  <div>
                    <Text style={{ fontSize: 18, fontWeight: 600, color: '#1890ff' }}>
                      ¥339.12/月
                    </Text>
                    <Text type="secondary" style={{ marginLeft: 8, fontSize: 12 }}>
                      约占当前费用的 27.2%
                    </Text>
                  </div>
                </div>
              </Space>
            </Card>
          </TabPane>
        </Tabs>
      </Card>
    </div>
  );
}

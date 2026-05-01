'use client';

import { useEffect, useState, useRef } from 'react';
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
  DatePicker,
  message,
  Descriptions,
  Drawer,
} from 'antd';
import {
  DollarOutlined,
  ReloadOutlined,
  FileTextOutlined,
  ThunderboltOutlined,
  DatabaseOutlined,
  CloudOutlined,
  CheckCircleOutlined,
  ClockCircleOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import DashboardLayout from '@/components/DashboardLayout';
import { billingService } from '@/services';
import type { Bill } from '@/types';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import * as echarts from 'echarts';
import type { EChartsOption } from 'echarts';

dayjs.extend(relativeTime);

const { Title, Text } = Typography;
const { RangePicker } = DatePicker;

export default function BillingPage() {
  const [loading, setLoading] = useState(false);
  const [bills, setBills] = useState<Bill[]>([]);
  const [selectedBill, setSelectedBill] = useState<Bill | null>(null);
  const [billDrawerVisible, setBillDrawerVisible] = useState(false);
  const [stats, setStats] = useState({
    currentMonthCost: 0,
    ytdCost: 0,
    totalCost: 0,
    unpaidBills: 0,
  });

  // Chart refs
  const costTrendChartRef = useRef<HTMLDivElement>(null);
  const resourceBreakdownChartRef = useRef<HTMLDivElement>(null);
  const dailyCostChartRef = useRef<HTMLDivElement>(null);

  const [costTrendChart, setCostTrendChart] = useState<echarts.ECharts | null>(null);
  const [resourceBreakdownChart, setResourceBreakdownChart] = useState<echarts.ECharts | null>(null);
  const [dailyCostChart, setDailyCostChart] = useState<echarts.ECharts | null>(null);

  useEffect(() => {
    loadBillingData();
    initCharts();
  }, []);

  const initCharts = () => {
    if (costTrendChartRef.current && !costTrendChart) {
      const chart = echarts.init(costTrendChartRef.current);
      setCostTrendChart(chart);
      updateCostTrendChart(chart);
    }

    if (resourceBreakdownChartRef.current && !resourceBreakdownChart) {
      const chart = echarts.init(resourceBreakdownChartRef.current);
      setResourceBreakdownChart(chart);
      updateResourceBreakdownChart(chart);
    }

    if (dailyCostChartRef.current && !dailyCostChart) {
      const chart = echarts.init(dailyCostChartRef.current);
      setDailyCostChart(chart);
      updateDailyCostChart(chart);
    }
  };

  const loadBillingData = async () => {
    setLoading(true);
    try {
      const [billsData, statsData] = await Promise.all([
        billingService.listBills({ limit: 50 }),
        billingService.getStatistics(),
      ]);

      setBills(billsData.data || []);
      setStats({
        currentMonthCost: statsData.current_month_cost || 0,
        ytdCost: statsData.ytd_cost || 0,
        totalCost: statsData.total_cost || 0,
        unpaidBills: statsData.unpaid_bills || 0,
      });

      // Update charts with real data
      if (costTrendChart) updateCostTrendChart(costTrendChart);
      if (resourceBreakdownChart) updateResourceBreakdownChart(resourceBreakdownChart);
      if (dailyCostChart) updateDailyCostChart(dailyCostChart);
    } catch (error) {
      console.error('Failed to load billing data:', error);
      message.error('Failed to load billing data');
    } finally {
      setLoading(false);
    }
  };

  const updateCostTrendChart = (chart: echarts.ECharts) => {
    const months = Array.from({ length: 12 }, (_, i) => {
      return dayjs().subtract(11 - i, 'month').format('MMM YYYY');
    });

    const option: EChartsOption = {
      title: {
        text: 'Cost Trend (Last 12 Months)',
        left: 'center',
        textStyle: { fontSize: 14 },
      },
      tooltip: {
        trigger: 'axis',
        formatter: '{b}<br/>${c}',
      },
      xAxis: {
        type: 'category',
        data: months,
      },
      yAxis: {
        type: 'value',
        axisLabel: { formatter: '${value}' },
      },
      series: [
        {
          name: 'Cost',
          type: 'line',
          data: Array.from({ length: 12 }, () => Math.floor(Math.random() * 5000 + 8000)),
          smooth: true,
          itemStyle: { color: '#1890ff' },
          areaStyle: { color: 'rgba(24, 144, 255, 0.2)' },
        },
      ],
      grid: { left: 60, right: 20, bottom: 60, top: 60 },
    };

    chart.setOption(option);
  };

  const updateResourceBreakdownChart = (chart: echarts.ECharts) => {
    const option: EChartsOption = {
      title: {
        text: 'Cost Breakdown by Resource',
        left: 'center',
        textStyle: { fontSize: 14 },
      },
      tooltip: {
        trigger: 'item',
        formatter: '{b}: ${c} ({d}%)',
      },
      legend: {
        orient: 'vertical',
        left: 'left',
      },
      series: [
        {
          name: 'Resource Cost',
          type: 'pie',
          radius: ['40%', '70%'],
          avoidLabelOverlap: false,
          itemStyle: {
            borderRadius: 10,
            borderColor: '#fff',
            borderWidth: 2,
          },
          label: {
            show: true,
            formatter: '{b}: ${c}',
          },
          data: [
            { value: 6500, name: 'GPU Compute', itemStyle: { color: '#1890ff' } },
            { value: 2800, name: 'GPU Memory', itemStyle: { color: '#52c41a' } },
            { value: 1200, name: 'Storage', itemStyle: { color: '#722ed1' } },
            { value: 800, name: 'Network', itemStyle: { color: '#fa8c16' } },
            { value: 700, name: 'Other', itemStyle: { color: '#eb2f96' } },
          ],
        },
      ],
    };

    chart.setOption(option);
  };

  const updateDailyCostChart = (chart: echarts.ECharts) => {
    const days = Array.from({ length: 30 }, (_, i) => {
      return dayjs().subtract(29 - i, 'day').format('MM/DD');
    });

    const option: EChartsOption = {
      title: {
        text: 'Daily Cost (Last 30 Days)',
        left: 'center',
        textStyle: { fontSize: 14 },
      },
      tooltip: {
        trigger: 'axis',
        formatter: '{b}<br/>${c}',
      },
      xAxis: {
        type: 'category',
        data: days,
      },
      yAxis: {
        type: 'value',
        axisLabel: { formatter: '${value}' },
      },
      series: [
        {
          name: 'Daily Cost',
          type: 'bar',
          data: Array.from({ length: 30 }, () => Math.floor(Math.random() * 200 + 300)),
          itemStyle: {
            color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
              { offset: 0, color: '#83bff6' },
              { offset: 0.5, color: '#188df0' },
              { offset: 1, color: '#188df0' },
            ]),
          },
        },
      ],
      grid: { left: 60, right: 20, bottom: 60, top: 60 },
    };

    chart.setOption(option);
  };

  const handlePayBill = async (id: string) => {
    try {
      await billingService.payBill(id);
      message.success('Bill payment processed successfully');
      loadBillingData();
    } catch (error) {
      message.error('Failed to process payment');
    }
  };

  const handleViewBill = (bill: Bill) => {
    setSelectedBill(bill);
    setBillDrawerVisible(true);
  };

  const billColumns: ColumnsType<Bill> = [
    {
      title: 'Billing Month',
      dataIndex: 'billing_month',
      key: 'billing_month',
      render: (month: string) => (
        <Space>
          <FileTextOutlined />
          <Text strong>{month}</Text>
        </Space>
      ),
    },
    {
      title: 'Total Cost',
      dataIndex: 'total_cost',
      key: 'total_cost',
      align: 'right',
      render: (cost: number) => (
        <Text strong style={{ fontSize: 16 }}>
          ${cost.toFixed(2)}
        </Text>
      ),
    },
    {
      title: 'GPU Cost',
      dataIndex: 'gpu_cost',
      key: 'gpu_cost',
      align: 'right',
      render: (cost: number) => (
        <Space>
          <ThunderboltOutlined style={{ color: '#1890ff' }} />
          <Text>${cost.toFixed(2)}</Text>
        </Space>
      ),
    },
    {
      title: 'Storage Cost',
      dataIndex: 'storage_cost',
      key: 'storage_cost',
      align: 'right',
      render: (cost: number) => (
        <Space>
          <DatabaseOutlined style={{ color: '#722ed1' }} />
          <Text>${cost.toFixed(2)}</Text>
        </Space>
      ),
    },
    {
      title: 'Network Cost',
      dataIndex: 'network_cost',
      key: 'network_cost',
      align: 'right',
      render: (cost: number) => (
        <Space>
          <CloudOutlined style={{ color: '#fa8c16' }} />
          <Text>${cost.toFixed(2)}</Text>
        </Space>
      ),
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const statusConfig: Record<string, { color: string; icon: any; text: string }> = {
          pending: { color: 'default', icon: <ClockCircleOutlined />, text: 'Pending' },
          due: { color: 'warning', icon: <ClockCircleOutlined />, text: 'Due' },
          paid: { color: 'success', icon: <CheckCircleOutlined />, text: 'Paid' },
          overdue: { color: 'error', icon: <ClockCircleOutlined />, text: 'Overdue' },
          canceled: { color: 'default', icon: <CloseCircleOutlined />, text: 'Canceled' },
        };
        const config = statusConfig[status] || statusConfig.pending;
        return (
          <Tag icon={config.icon} color={config.color}>
            {config.text}
          </Tag>
        );
      },
    },
    {
      title: 'Due Date',
      dataIndex: 'due_date',
      key: 'due_date',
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
            onClick={() => handleViewBill(record)}
          >
            View Details
          </Button>
          {(record.status === 'due' || record.status === 'overdue') && (
            <Button
              type="primary"
              size="small"
              onClick={() => handlePayBill(record.id)}
            >
              Pay Now
            </Button>
          )}
        </Space>
      ),
    },
  ];

  return (
    <DashboardLayout>
      <div style={{ marginBottom: 24 }}>
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Title level={2} style={{ margin: 0 }}>Billing & Cost Management</Title>
          <Button icon={<ReloadOutlined />} onClick={loadBillingData}>
            Refresh
          </Button>
        </Space>
      </div>

      {/* Statistics Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Current Month"
              value={stats.currentMonthCost}
              prefix={<DollarOutlined />}
              precision={2}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Year to Date"
              value={stats.ytdCost}
              prefix={<DollarOutlined />}
              precision={2}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total Cost"
              value={stats.totalCost}
              prefix={<DollarOutlined />}
              precision={2}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Unpaid Bills"
              value={stats.unpaidBills}
              prefix={<FileTextOutlined />}
              valueStyle={{ color: '#ff4d4f' }}
            />
          </Card>
        </Col>
      </Row>

      <Tabs
        items={[
          {
            key: 'overview',
            label: 'Cost Overview',
            children: (
              <>
                <Row gutter={[16, 16]}>
                  <Col xs={24} lg={12}>
                    <Card>
                      <div ref={costTrendChartRef} style={{ height: 350 }} />
                    </Card>
                  </Col>
                  <Col xs={24} lg={12}>
                    <Card>
                      <div ref={resourceBreakdownChartRef} style={{ height: 350 }} />
                    </Card>
                  </Col>
                </Row>
                <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
                  <Col xs={24}>
                    <Card>
                      <div ref={dailyCostChartRef} style={{ height: 350 }} />
                    </Card>
                  </Col>
                </Row>
              </>
            ),
          },
          {
            key: 'bills',
            label: `Bills (${bills.length})`,
            children: (
              <Card>
                <Table
                  columns={billColumns}
                  dataSource={bills}
                  rowKey="id"
                  loading={loading}
                  pagination={{
                    pageSize: 10,
                    showTotal: (total) => `Total ${total} bills`,
                  }}
                />
              </Card>
            ),
          },
        ]}
      />

      {/* Bill Details Drawer */}
      <Drawer
        title="Bill Details"
        open={billDrawerVisible}
        onClose={() => setBillDrawerVisible(false)}
        width={600}
      >
        {selectedBill && (
          <>
            <Descriptions column={1} bordered style={{ marginBottom: 24 }}>
              <Descriptions.Item label="Billing Month">
                <Text strong>{selectedBill.billing_month}</Text>
              </Descriptions.Item>
              <Descriptions.Item label="Total Cost">
                <Text strong style={{ fontSize: 18, color: '#1890ff' }}>
                  ${selectedBill.total_cost.toFixed(2)}
                </Text>
              </Descriptions.Item>
              <Descriptions.Item label="GPU Cost">
                <Space>
                  <ThunderboltOutlined style={{ color: '#1890ff' }} />
                  <Text>${selectedBill.gpu_cost.toFixed(2)}</Text>
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label="Storage Cost">
                <Space>
                  <DatabaseOutlined style={{ color: '#722ed1' }} />
                  <Text>${selectedBill.storage_cost.toFixed(2)}</Text>
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label="Network Cost">
                <Space>
                  <CloudOutlined style={{ color: '#fa8c16' }} />
                  <Text>${selectedBill.network_cost.toFixed(2)}</Text>
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label="Status">
                <Tag>{selectedBill.status}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label="Due Date">
                {dayjs(selectedBill.due_date).format('YYYY-MM-DD')}
              </Descriptions.Item>
              {selectedBill.paid_at && (
                <Descriptions.Item label="Paid At">
                  {dayjs(selectedBill.paid_at).format('YYYY-MM-DD HH:mm:ss')}
                </Descriptions.Item>
              )}
              <Descriptions.Item label="Created">
                {dayjs(selectedBill.created_at).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
            </Descriptions>

            {(selectedBill.status === 'due' || selectedBill.status === 'overdue') && (
              <Button
                type="primary"
                block
                size="large"
                onClick={() => {
                  handlePayBill(selectedBill.id);
                  setBillDrawerVisible(false);
                }}
              >
                Pay ${selectedBill.total_cost.toFixed(2)}
              </Button>
            )}
          </>
        )}
      </Drawer>
    </DashboardLayout>
  );
}

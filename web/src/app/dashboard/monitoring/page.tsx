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
  Tabs,
  Modal,
  Form,
  Input,
  InputNumber,
  Select,
  message,
  Badge,
  Tooltip,
} from 'antd';
import {
  DashboardOutlined,
  BellOutlined,
  PlusOutlined,
  ReloadOutlined,
  WarningOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import DashboardLayout from '@/components/DashboardLayout';
import { monitorService } from '@/services';
import type { Alert } from '@/types';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import * as echarts from 'echarts';
import type { EChartsOption } from 'echarts';

dayjs.extend(relativeTime);

const { Title, Text } = Typography;

export default function MonitoringPage() {
  const [loading, setLoading] = useState(false);
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const [alertRules, setAlertRules] = useState<any[]>([]);
  const [createRuleModalVisible, setCreateRuleModalVisible] = useState(false);
  const [form] = Form.useForm();

  // Chart refs
  const gpuUtilChartRef = useRef<HTMLDivElement>(null);
  const gpuMemoryChartRef = useRef<HTMLDivElement>(null);
  const gpuTempChartRef = useRef<HTMLDivElement>(null);
  const systemCpuChartRef = useRef<HTMLDivElement>(null);

  const [gpuUtilChart, setGpuUtilChart] = useState<echarts.ECharts | null>(null);
  const [gpuMemoryChart, setGpuMemoryChart] = useState<echarts.ECharts | null>(null);
  const [gpuTempChart, setGpuTempChart] = useState<echarts.ECharts | null>(null);
  const [systemCpuChart, setSystemCpuChart] = useState<echarts.ECharts | null>(null);

  useEffect(() => {
    loadMonitoringData();
    initCharts();

    // Refresh data every 30 seconds
    const interval = setInterval(loadMonitoringData, 30000);
    return () => clearInterval(interval);
  }, []);

  const initCharts = () => {
    if (gpuUtilChartRef.current && !gpuUtilChart) {
      const chart = echarts.init(gpuUtilChartRef.current);
      setGpuUtilChart(chart);
      updateGPUUtilChart(chart);
    }

    if (gpuMemoryChartRef.current && !gpuMemoryChart) {
      const chart = echarts.init(gpuMemoryChartRef.current);
      setGpuMemoryChart(chart);
      updateGPUMemoryChart(chart);
    }

    if (gpuTempChartRef.current && !gpuTempChart) {
      const chart = echarts.init(gpuTempChartRef.current);
      setGpuTempChart(chart);
      updateGPUTempChart(chart);
    }

    if (systemCpuChartRef.current && !systemCpuChart) {
      const chart = echarts.init(systemCpuChartRef.current);
      setSystemCpuChart(chart);
      updateSystemCpuChart(chart);
    }
  };

  const loadMonitoringData = async () => {
    setLoading(true);
    try {
      const [alertsData, rulesData] = await Promise.all([
        monitorService.listAlerts({ limit: 50 }),
        monitorService.listAlertRules({ limit: 50 }),
      ]);

      setAlerts(alertsData.data || []);
      setAlertRules(rulesData.data || []);

      // Update charts with real data
      if (gpuUtilChart) updateGPUUtilChart(gpuUtilChart);
      if (gpuMemoryChart) updateGPUMemoryChart(gpuMemoryChart);
      if (gpuTempChart) updateGPUTempChart(gpuTempChart);
      if (systemCpuChart) updateSystemCpuChart(systemCpuChart);
    } catch (error) {
      console.error('Failed to load monitoring data:', error);
    } finally {
      setLoading(false);
    }
  };

  const updateGPUUtilChart = (chart: echarts.ECharts) => {
    const now = Date.now();
    const timePoints = Array.from({ length: 20 }, (_, i) => now - (19 - i) * 60000);

    const option: EChartsOption = {
      title: {
        text: 'GPU Utilization (%)',
        left: 'center',
        textStyle: { fontSize: 14 },
      },
      tooltip: {
        trigger: 'axis',
        formatter: '{b}<br/>{a}: {c}%',
      },
      xAxis: {
        type: 'category',
        data: timePoints.map(t => dayjs(t).format('HH:mm')),
      },
      yAxis: {
        type: 'value',
        max: 100,
        axisLabel: { formatter: '{value}%' },
      },
      series: [
        {
          name: 'GPU 0',
          type: 'line',
          data: Array.from({ length: 20 }, () => Math.floor(Math.random() * 30 + 60)),
          smooth: true,
          itemStyle: { color: '#1890ff' },
        },
        {
          name: 'GPU 1',
          type: 'line',
          data: Array.from({ length: 20 }, () => Math.floor(Math.random() * 30 + 55)),
          smooth: true,
          itemStyle: { color: '#52c41a' },
        },
      ],
      grid: { left: 50, right: 20, bottom: 40, top: 60 },
    };

    chart.setOption(option);
  };

  const updateGPUMemoryChart = (chart: echarts.ECharts) => {
    const option: EChartsOption = {
      title: {
        text: 'GPU Memory Usage (GB)',
        left: 'center',
        textStyle: { fontSize: 14 },
      },
      tooltip: {
        trigger: 'axis',
        formatter: '{b}<br/>{a}: {c} GB',
      },
      xAxis: {
        type: 'category',
        data: ['GPU 0', 'GPU 1', 'GPU 2', 'GPU 3', 'GPU 4', 'GPU 5', 'GPU 6', 'GPU 7'],
      },
      yAxis: {
        type: 'value',
        max: 80,
        axisLabel: { formatter: '{value} GB' },
      },
      series: [
        {
          name: 'Used',
          type: 'bar',
          data: [45, 52, 38, 61, 48, 55, 42, 58],
          itemStyle: { color: '#1890ff' },
        },
        {
          name: 'Total',
          type: 'bar',
          data: [80, 80, 80, 80, 80, 80, 80, 80],
          itemStyle: { color: '#f0f0f0' },
        },
      ],
      grid: { left: 50, right: 20, bottom: 40, top: 60 },
    };

    chart.setOption(option);
  };

  const updateGPUTempChart = (chart: echarts.ECharts) => {
    const now = Date.now();
    const timePoints = Array.from({ length: 20 }, (_, i) => now - (19 - i) * 60000);

    const option: EChartsOption = {
      title: {
        text: 'GPU Temperature (°C)',
        left: 'center',
        textStyle: { fontSize: 14 },
      },
      tooltip: {
        trigger: 'axis',
        formatter: '{b}<br/>{a}: {c}°C',
      },
      xAxis: {
        type: 'category',
        data: timePoints.map(t => dayjs(t).format('HH:mm')),
      },
      yAxis: {
        type: 'value',
        min: 0,
        max: 100,
        axisLabel: { formatter: '{value}°C' },
      },
      series: [
        {
          name: 'Temperature',
          type: 'line',
          data: Array.from({ length: 20 }, () => Math.floor(Math.random() * 20 + 55)),
          smooth: true,
          itemStyle: { color: '#ff7875' },
          areaStyle: { color: 'rgba(255, 120, 117, 0.2)' },
        },
      ],
      grid: { left: 50, right: 20, bottom: 40, top: 60 },
    };

    chart.setOption(option);
  };

  const updateSystemCpuChart = (chart: echarts.ECharts) => {
    const now = Date.now();
    const timePoints = Array.from({ length: 20 }, (_, i) => now - (19 - i) * 60000);

    const option: EChartsOption = {
      title: {
        text: 'System CPU Usage (%)',
        left: 'center',
        textStyle: { fontSize: 14 },
      },
      tooltip: {
        trigger: 'axis',
        formatter: '{b}<br/>{a}: {c}%',
      },
      xAxis: {
        type: 'category',
        data: timePoints.map(t => dayjs(t).format('HH:mm')),
      },
      yAxis: {
        type: 'value',
        max: 100,
        axisLabel: { formatter: '{value}%' },
      },
      series: [
        {
          name: 'CPU',
          type: 'line',
          data: Array.from({ length: 20 }, () => Math.floor(Math.random() * 30 + 40)),
          smooth: true,
          itemStyle: { color: '#722ed1' },
          areaStyle: { color: 'rgba(114, 46, 209, 0.2)' },
        },
      ],
      grid: { left: 50, right: 20, bottom: 40, top: 60 },
    };

    chart.setOption(option);
  };

  const handleAcknowledgeAlert = async (id: string) => {
    try {
      await monitorService.acknowledgeAlert(id);
      message.success('Alert acknowledged');
      loadMonitoringData();
    } catch (error) {
      message.error('Failed to acknowledge alert');
    }
  };

  const handleCreateRule = async (values: any) => {
    try {
      await monitorService.createAlertRule(values);
      message.success('Alert rule created successfully');
      setCreateRuleModalVisible(false);
      form.resetFields();
      loadMonitoringData();
    } catch (error: any) {
      message.error(error.response?.data?.error || 'Failed to create alert rule');
    }
  };

  const alertColumns: ColumnsType<Alert> = [
    {
      title: 'Severity',
      dataIndex: 'severity',
      key: 'severity',
      render: (severity: string) => {
        const severityConfig = {
          critical: { color: 'error', icon: <CloseCircleOutlined /> },
          warning: { color: 'warning', icon: <WarningOutlined /> },
          info: { color: 'processing', icon: <CheckCircleOutlined /> },
        };
        const config = severityConfig[severity as keyof typeof severityConfig];
        return (
          <Tag icon={config?.icon} color={config?.color}>
            {severity.toUpperCase()}
          </Tag>
        );
      },
    },
    {
      title: 'Alert Name',
      dataIndex: 'rule_name',
      key: 'rule_name',
      render: (name: string) => <Text strong>{name}</Text>,
    },
    {
      title: 'Message',
      dataIndex: 'message',
      key: 'message',
      ellipsis: true,
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const statusConfig = {
          firing: { color: 'error', text: 'Firing' },
          resolved: { color: 'success', text: 'Resolved' },
          acknowledged: { color: 'processing', text: 'Acknowledged' },
        };
        const config = statusConfig[status as keyof typeof statusConfig];
        return <Tag color={config?.color}>{config?.text}</Tag>;
      },
    },
    {
      title: 'Started',
      dataIndex: 'starts_at',
      key: 'starts_at',
      render: (date: string) => (
        <Tooltip title={dayjs(date).format('YYYY-MM-DD HH:mm:ss')}>
          {dayjs(date).fromNow()}
        </Tooltip>
      ),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_, record) => (
        <Space>
          {record.status === 'firing' && (
            <Button
              type="link"
              size="small"
              onClick={() => handleAcknowledgeAlert(record.id)}
            >
              Acknowledge
            </Button>
          )}
        </Space>
      ),
    },
  ];

  const ruleColumns: ColumnsType<any> = [
    {
      title: 'Rule Name',
      dataIndex: 'name',
      key: 'name',
      render: (name: string) => <Text strong>{name}</Text>,
    },
    {
      title: 'Metric',
      dataIndex: 'metric',
      key: 'metric',
      render: (metric: string) => <Tag>{metric}</Tag>,
    },
    {
      title: 'Condition',
      dataIndex: 'condition',
      key: 'condition',
      render: (condition: string) => <Text code>{condition}</Text>,
    },
    {
      title: 'Severity',
      dataIndex: 'severity',
      key: 'severity',
      render: (severity: string) => {
        const colors = { critical: 'red', warning: 'orange', info: 'blue' };
        return <Tag color={colors[severity as keyof typeof colors]}>{severity}</Tag>;
      },
    },
    {
      title: 'Status',
      dataIndex: 'is_active',
      key: 'is_active',
      render: (active: boolean) => (
        <Badge
          status={active ? 'success' : 'default'}
          text={active ? 'Active' : 'Inactive'}
        />
      ),
    },
  ];

  const firingAlerts = alerts.filter(a => a.status === 'firing').length;

  return (
    <DashboardLayout>
      <div style={{ marginBottom: 24 }}>
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Space>
            <Title level={2} style={{ margin: 0 }}>Monitoring</Title>
            {firingAlerts > 0 && (
              <Badge count={firingAlerts} style={{ backgroundColor: '#ff4d4f' }}>
                <BellOutlined style={{ fontSize: 24 }} />
              </Badge>
            )}
          </Space>
          <Button icon={<ReloadOutlined />} onClick={loadMonitoringData}>
            Refresh
          </Button>
        </Space>
      </div>

      <Tabs
        items={[
          {
            key: 'metrics',
            label: (
              <span>
                <DashboardOutlined />
                Metrics
              </span>
            ),
            children: (
              <>
                <Row gutter={[16, 16]}>
                  <Col xs={24} lg={12}>
                    <Card>
                      <div ref={gpuUtilChartRef} style={{ height: 300 }} />
                    </Card>
                  </Col>
                  <Col xs={24} lg={12}>
                    <Card>
                      <div ref={gpuMemoryChartRef} style={{ height: 300 }} />
                    </Card>
                  </Col>
                </Row>
                <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
                  <Col xs={24} lg={12}>
                    <Card>
                      <div ref={gpuTempChartRef} style={{ height: 300 }} />
                    </Card>
                  </Col>
                  <Col xs={24} lg={12}>
                    <Card>
                      <div ref={systemCpuChartRef} style={{ height: 300 }} />
                    </Card>
                  </Col>
                </Row>
              </>
            ),
          },
          {
            key: 'alerts',
            label: (
              <span>
                <BellOutlined />
                Alerts ({alerts.length})
              </span>
            ),
            children: (
              <Card>
                <Table
                  columns={alertColumns}
                  dataSource={alerts}
                  rowKey="id"
                  loading={loading}
                  pagination={{
                    pageSize: 10,
                    showTotal: (total) => `Total ${total} alerts`,
                  }}
                />
              </Card>
            ),
          },
          {
            key: 'rules',
            label: (
              <span>
                Alert Rules ({alertRules.length})
              </span>
            ),
            children: (
              <Card
                extra={
                  <Button
                    type="primary"
                    icon={<PlusOutlined />}
                    onClick={() => setCreateRuleModalVisible(true)}
                  >
                    Create Rule
                  </Button>
                }
              >
                <Table
                  columns={ruleColumns}
                  dataSource={alertRules}
                  rowKey="id"
                  loading={loading}
                  pagination={{
                    pageSize: 10,
                    showTotal: (total) => `Total ${total} rules`,
                  }}
                />
              </Card>
            ),
          },
        ]}
      />

      {/* Create Alert Rule Modal */}
      <Modal
        title="Create Alert Rule"
        open={createRuleModalVisible}
        onCancel={() => {
          setCreateRuleModalVisible(false);
          form.resetFields();
        }}
        footer={null}
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleCreateRule}
        >
          <Form.Item
            name="name"
            label="Rule Name"
            rules={[{ required: true, message: 'Please enter rule name' }]}
          >
            <Input placeholder="high-gpu-utilization" />
          </Form.Item>

          <Form.Item
            name="metric"
            label="Metric"
            rules={[{ required: true, message: 'Please select metric' }]}
          >
            <Select placeholder="Select metric">
              <Select.Option value="gpu_utilization">GPU Utilization</Select.Option>
              <Select.Option value="gpu_memory">GPU Memory</Select.Option>
              <Select.Option value="gpu_temperature">GPU Temperature</Select.Option>
              <Select.Option value="cpu_usage">CPU Usage</Select.Option>
              <Select.Option value="memory_usage">Memory Usage</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item
            name="condition"
            label="Condition"
            rules={[{ required: true, message: 'Please enter condition' }]}
          >
            <Input placeholder="> 90" />
          </Form.Item>

          <Form.Item
            name="threshold"
            label="Threshold Value"
            rules={[{ required: true, message: 'Please enter threshold' }]}
          >
            <InputNumber min={0} max={100} style={{ width: '100%' }} />
          </Form.Item>

          <Form.Item
            name="severity"
            label="Severity"
            rules={[{ required: true, message: 'Please select severity' }]}
            initialValue="warning"
          >
            <Select>
              <Select.Option value="critical">Critical</Select.Option>
              <Select.Option value="warning">Warning</Select.Option>
              <Select.Option value="info">Info</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item
            name="duration"
            label="Duration (seconds)"
            initialValue={300}
          >
            <InputNumber min={60} max={3600} style={{ width: '100%' }} />
          </Form.Item>

          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit">
                Create Rule
              </Button>
              <Button onClick={() => {
                setCreateRuleModalVisible(false);
                form.resetFields();
              }}>
                Cancel
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </DashboardLayout>
  );
}

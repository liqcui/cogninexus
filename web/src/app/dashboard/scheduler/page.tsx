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
  Form,
  InputNumber,
  Select,
  message,
  Modal,
  Descriptions,
} from 'antd';
import {
  ScheduleOutlined,
  ReloadOutlined,
  SettingOutlined,
  RocketOutlined,
  ClockCircleOutlined,
  ThunderboltOutlined,
  SaveOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import DashboardLayout from '@/components/DashboardLayout';
import dayjs from 'dayjs';

const { Title, Text } = Typography;

// Mock data types
interface QueuedJob {
  id: string;
  name: string;
  priority: number;
  gpuCount: number;
  status: string;
  queuedAt: string;
}

interface SchedulerConfig {
  algorithm: string;
  maxConcurrentJobs: number;
  schedulingInterval: number;
  enablePreemption: boolean;
}

export default function SchedulerPage() {
  const [loading, setLoading] = useState(false);
  const [queue, setQueue] = useState<QueuedJob[]>([]);
  const [config, setConfig] = useState<SchedulerConfig>({
    algorithm: 'BestFit',
    maxConcurrentJobs: 10,
    schedulingInterval: 5,
    enablePreemption: false,
  });
  const [configModalVisible, setConfigModalVisible] = useState(false);
  const [form] = Form.useForm();
  const [stats, setStats] = useState({
    queueLength: 0,
    totalScheduled: 0,
    avgWaitTime: 0,
    successRate: 95,
  });

  useEffect(() => {
    loadSchedulerData();
    // Auto-refresh every 5 seconds
    const interval = setInterval(loadSchedulerData, 5000);
    return () => clearInterval(interval);
  }, []);

  const loadSchedulerData = async () => {
    setLoading(true);
    try {
      // Simulate loading queue data
      const mockQueue: QueuedJob[] = [
        {
          id: '1',
          name: 'training-job-1',
          priority: 90,
          gpuCount: 4,
          status: 'queued',
          queuedAt: dayjs().subtract(5, 'minutes').toISOString(),
        },
        {
          id: '2',
          name: 'inference-job-2',
          priority: 70,
          gpuCount: 2,
          status: 'queued',
          queuedAt: dayjs().subtract(3, 'minutes').toISOString(),
        },
        {
          id: '3',
          name: 'training-job-3',
          priority: 50,
          gpuCount: 8,
          status: 'queued',
          queuedAt: dayjs().subtract(10, 'minutes').toISOString(),
        },
      ];

      setQueue(mockQueue);
      setStats({
        queueLength: mockQueue.length,
        totalScheduled: 147,
        avgWaitTime: 2.5,
        successRate: 95,
      });
    } catch (error) {
      console.error('Failed to load scheduler data:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleUpdateConfig = async (values: SchedulerConfig) => {
    try {
      setConfig(values);
      message.success('Scheduler configuration updated successfully');
      setConfigModalVisible(false);
    } catch (error) {
      message.error('Failed to update configuration');
    }
  };

  const handleTriggerScheduling = async () => {
    try {
      message.success('Scheduling triggered manually');
      loadSchedulerData();
    } catch (error) {
      message.error('Failed to trigger scheduling');
    }
  };

  const queueColumns: ColumnsType<QueuedJob> = [
    {
      title: 'Position',
      key: 'position',
      width: 80,
      render: (_, __, index) => (
        <Tag color="blue" style={{ fontSize: 14 }}>
          #{index + 1}
        </Tag>
      ),
    },
    {
      title: 'Job Name',
      dataIndex: 'name',
      key: 'name',
      render: (name: string) => (
        <Space>
          <RocketOutlined />
          <Text strong>{name}</Text>
        </Space>
      ),
    },
    {
      title: 'Priority',
      dataIndex: 'priority',
      key: 'priority',
      align: 'center',
      render: (priority: number) => {
        let color = 'default';
        if (priority >= 80) color = 'red';
        else if (priority >= 60) color = 'orange';
        else if (priority >= 40) color = 'blue';

        return (
          <Tag color={color} style={{ fontSize: 14, fontWeight: 'bold' }}>
            {priority}
          </Tag>
        );
      },
    },
    {
      title: 'GPU Count',
      dataIndex: 'gpuCount',
      key: 'gpuCount',
      align: 'center',
      render: (count: number) => (
        <Space>
          <ThunderboltOutlined style={{ color: '#1890ff' }} />
          <Text>{count}</Text>
        </Space>
      ),
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color="processing">Queued</Tag>
      ),
    },
    {
      title: 'Queued At',
      dataIndex: 'queuedAt',
      key: 'queuedAt',
      render: (date: string) => {
        const duration = dayjs().diff(dayjs(date), 'minute');
        return (
          <Space>
            <ClockCircleOutlined />
            <Text>{duration} min ago</Text>
          </Space>
        );
      },
    },
  ];

  return (
    <DashboardLayout>
      <div style={{ marginBottom: 24 }}>
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Title level={2} style={{ margin: 0 }}>Scheduler</Title>
          <Space>
            <Button icon={<ReloadOutlined />} onClick={loadSchedulerData}>
              Refresh
            </Button>
            <Button
              icon={<ScheduleOutlined />}
              onClick={handleTriggerScheduling}
            >
              Trigger Scheduling
            </Button>
            <Button
              type="primary"
              icon={<SettingOutlined />}
              onClick={() => {
                form.setFieldsValue(config);
                setConfigModalVisible(true);
              }}
            >
              Configuration
            </Button>
          </Space>
        </Space>
      </div>

      {/* Statistics Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Queue Length"
              value={stats.queueLength}
              prefix={<ScheduleOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total Scheduled"
              value={stats.totalScheduled}
              prefix={<RocketOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Avg Wait Time"
              value={stats.avgWaitTime}
              suffix="min"
              prefix={<ClockCircleOutlined />}
              precision={1}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Success Rate"
              value={stats.successRate}
              suffix="%"
              prefix={<ThunderboltOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
      </Row>

      {/* Current Configuration */}
      <Card title="Current Configuration" style={{ marginBottom: 24 }}>
        <Descriptions column={2}>
          <Descriptions.Item label="Algorithm">
            <Tag color="blue">{config.algorithm}</Tag>
          </Descriptions.Item>
          <Descriptions.Item label="Max Concurrent Jobs">
            {config.maxConcurrentJobs}
          </Descriptions.Item>
          <Descriptions.Item label="Scheduling Interval">
            {config.schedulingInterval} seconds
          </Descriptions.Item>
          <Descriptions.Item label="Preemption">
            <Tag color={config.enablePreemption ? 'green' : 'default'}>
              {config.enablePreemption ? 'Enabled' : 'Disabled'}
            </Tag>
          </Descriptions.Item>
        </Descriptions>
      </Card>

      {/* Job Queue */}
      <Card title={`Job Queue (${stats.queueLength} jobs)`}>
        <Table
          columns={queueColumns}
          dataSource={queue}
          rowKey="id"
          loading={loading}
          pagination={false}
        />
      </Card>

      {/* Configuration Modal */}
      <Modal
        title="Scheduler Configuration"
        open={configModalVisible}
        onCancel={() => setConfigModalVisible(false)}
        footer={null}
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleUpdateConfig}
          initialValues={config}
        >
          <Form.Item
            name="algorithm"
            label="Scheduling Algorithm"
            rules={[{ required: true, message: 'Please select an algorithm' }]}
          >
            <Select>
              <Select.Option value="BestFit">Best Fit</Select.Option>
              <Select.Option value="FirstFit">First Fit</Select.Option>
              <Select.Option value="Consolidate">Consolidate</Select.Option>
              <Select.Option value="Spread">Spread</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item
            name="maxConcurrentJobs"
            label="Max Concurrent Jobs"
            rules={[{ required: true, message: 'Please enter max concurrent jobs' }]}
          >
            <InputNumber min={1} max={100} style={{ width: '100%' }} />
          </Form.Item>

          <Form.Item
            name="schedulingInterval"
            label="Scheduling Interval (seconds)"
            rules={[{ required: true, message: 'Please enter scheduling interval' }]}
          >
            <InputNumber min={1} max={60} style={{ width: '100%' }} />
          </Form.Item>

          <Form.Item
            name="enablePreemption"
            label="Enable Preemption"
            valuePropName="checked"
          >
            <Select>
              <Select.Option value={true}>Enabled</Select.Option>
              <Select.Option value={false}>Disabled</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit" icon={<SaveOutlined />}>
                Save Configuration
              </Button>
              <Button onClick={() => setConfigModalVisible(false)}>
                Cancel
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </DashboardLayout>
  );
}

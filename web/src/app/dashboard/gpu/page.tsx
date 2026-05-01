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
  Statistic,
  Progress,
  Tabs,
  Typography,
  Badge,
  Tooltip,
  message,
} from 'antd';
import {
  CloudServerOutlined,
  ThunderboltOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  SyncOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import DashboardLayout from '@/components/DashboardLayout';
import { gpuService } from '@/services';
import type { GPUNode, GPU } from '@/types';

const { Title, Text } = Typography;

export default function GPUResourcesPage() {
  const [loading, setLoading] = useState(false);
  const [nodes, setNodes] = useState<GPUNode[]>([]);
  const [devices, setDevices] = useState<GPU[]>([]);
  const [selectedNode, setSelectedNode] = useState<string | null>(null);
  const [stats, setStats] = useState({
    totalNodes: 0,
    totalGPUs: 0,
    availableGPUs: 0,
    allocatedGPUs: 0,
  });

  useEffect(() => {
    loadGPUData();
  }, []);

  const loadGPUData = async () => {
    setLoading(true);
    try {
      const [nodesData, devicesData] = await Promise.all([
        gpuService.getNodes(),
        gpuService.getDevices(),
      ]);

      setNodes(nodesData.data || []);
      setDevices(devicesData.data || []);

      // Calculate statistics
      const totalGPUs = devicesData.data?.length || 0;
      const availableGPUs = devicesData.data?.filter((gpu: GPU) => gpu.status === 'available').length || 0;
      const allocatedGPUs = devicesData.data?.filter((gpu: GPU) => gpu.status === 'allocated').length || 0;

      setStats({
        totalNodes: nodesData.total || 0,
        totalGPUs,
        availableGPUs,
        allocatedGPUs,
      });
    } catch (error) {
      console.error('Failed to load GPU data:', error);
      message.error('Failed to load GPU resources');
    } finally {
      setLoading(false);
    }
  };

  const handleSync = async () => {
    try {
      message.loading('Syncing GPU nodes...', 0);
      await gpuService.syncNodes();
      message.destroy();
      message.success('GPU nodes synced successfully');
      loadGPUData();
    } catch (error) {
      message.destroy();
      message.error('Failed to sync GPU nodes');
    }
  };

  const nodeColumns: ColumnsType<GPUNode> = [
    {
      title: 'Node Name',
      dataIndex: 'name',
      key: 'name',
      render: (name: string) => (
        <Space>
          <CloudServerOutlined />
          <Text strong>{name}</Text>
        </Space>
      ),
    },
    {
      title: 'GPU Model',
      dataIndex: 'gpu_model',
      key: 'gpu_model',
      render: (model: string) => <Tag color="blue">{model}</Tag>,
    },
    {
      title: 'GPU Count',
      dataIndex: 'gpu_count',
      key: 'gpu_count',
      align: 'center',
      render: (count: number) => (
        <Badge count={count} showZero color="green" />
      ),
    },
    {
      title: 'Total Memory',
      dataIndex: 'total_memory_gb',
      key: 'total_memory_gb',
      align: 'right',
      render: (memory: number) => `${memory} GB`,
    },
    {
      title: 'CUDA Version',
      dataIndex: 'cuda_version',
      key: 'cuda_version',
      render: (version: string) => <Tag>{version}</Tag>,
    },
    {
      title: 'Driver Version',
      dataIndex: 'driver_version',
      key: 'driver_version',
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const statusConfig = {
          ready: { color: 'success', icon: <CheckCircleOutlined />, text: 'Ready' },
          not_ready: { color: 'error', icon: <CloseCircleOutlined />, text: 'Not Ready' },
          unknown: { color: 'default', icon: <SyncOutlined />, text: 'Unknown' },
        };
        const config = statusConfig[status as keyof typeof statusConfig] || statusConfig.unknown;
        return (
          <Tag icon={config.icon} color={config.color}>
            {config.text}
          </Tag>
        );
      },
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_, record) => (
        <Button
          type="link"
          size="small"
          onClick={() => setSelectedNode(record.id)}
        >
          View GPUs
        </Button>
      ),
    },
  ];

  const deviceColumns: ColumnsType<GPU> = [
    {
      title: 'GPU Index',
      dataIndex: 'gpu_index',
      key: 'gpu_index',
      render: (index: number) => (
        <Space>
          <ThunderboltOutlined />
          <Text>GPU {index}</Text>
        </Space>
      ),
    },
    {
      title: 'UUID',
      dataIndex: 'uuid',
      key: 'uuid',
      render: (uuid: string) => (
        <Tooltip title={uuid}>
          <Text code>{uuid.substring(0, 16)}...</Text>
        </Tooltip>
      ),
    },
    {
      title: 'Model',
      dataIndex: 'model',
      key: 'model',
      render: (model: string) => <Tag color="purple">{model}</Tag>,
    },
    {
      title: 'Memory',
      dataIndex: 'memory_gb',
      key: 'memory_gb',
      align: 'right',
      render: (memory: number) => `${memory} GB`,
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const statusConfig = {
          available: { color: 'success', text: 'Available' },
          allocated: { color: 'processing', text: 'Allocated' },
          error: { color: 'error', text: 'Error' },
        };
        const config = statusConfig[status as keyof typeof statusConfig] || { color: 'default', text: status };
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: 'MIG Enabled',
      dataIndex: 'mig_enabled',
      key: 'mig_enabled',
      render: (enabled: boolean) => (
        enabled ? <Tag color="blue">Yes</Tag> : <Tag>No</Tag>
      ),
    },
    {
      title: 'Allocated To',
      dataIndex: 'allocated_to_pod',
      key: 'allocated_to_pod',
      render: (pod?: string) => (
        pod ? <Text code>{pod}</Text> : <Text type="secondary">-</Text>
      ),
    },
  ];

  const filteredDevices = selectedNode
    ? devices.filter((gpu) => gpu.node_id === selectedNode)
    : devices;

  const utilizationPercent = stats.totalGPUs > 0
    ? Math.round((stats.allocatedGPUs / stats.totalGPUs) * 100)
    : 0;

  return (
    <DashboardLayout>
      <div style={{ marginBottom: 24 }}>
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Title level={2} style={{ margin: 0 }}>GPU Resources</Title>
          <Space>
            <Button icon={<ReloadOutlined />} onClick={loadGPUData}>
              Refresh
            </Button>
            <Button
              type="primary"
              icon={<SyncOutlined />}
              onClick={handleSync}
            >
              Sync Nodes
            </Button>
          </Space>
        </Space>
      </div>

      {/* Statistics Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total GPU Nodes"
              value={stats.totalNodes}
              prefix={<CloudServerOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total GPUs"
              value={stats.totalGPUs}
              prefix={<ThunderboltOutlined />}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Available GPUs"
              value={stats.availableGPUs}
              prefix={<CheckCircleOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Allocated GPUs"
              value={stats.allocatedGPUs}
              prefix={<SyncOutlined spin />}
              valueStyle={{ color: '#fa8c16' }}
            />
          </Card>
        </Col>
      </Row>

      {/* GPU Utilization */}
      <Card style={{ marginBottom: 24 }}>
        <Title level={4}>GPU Utilization</Title>
        <Progress
          percent={utilizationPercent}
          strokeColor={{
            '0%': '#108ee9',
            '100%': '#87d068',
          }}
          status={utilizationPercent > 90 ? 'exception' : 'active'}
        />
        <div style={{ marginTop: 8, fontSize: 14, color: '#666' }}>
          {stats.allocatedGPUs} of {stats.totalGPUs} GPUs allocated ({utilizationPercent}%)
        </div>
      </Card>

      {/* Tabs for Nodes and Devices */}
      <Card>
        <Tabs
          items={[
            {
              key: 'nodes',
              label: (
                <span>
                  <CloudServerOutlined />
                  GPU Nodes ({stats.totalNodes})
                </span>
              ),
              children: (
                <Table
                  columns={nodeColumns}
                  dataSource={nodes}
                  rowKey="id"
                  loading={loading}
                  pagination={{
                    pageSize: 10,
                    showSizeChanger: true,
                    showTotal: (total) => `Total ${total} nodes`,
                  }}
                />
              ),
            },
            {
              key: 'devices',
              label: (
                <span>
                  <ThunderboltOutlined />
                  GPU Devices ({stats.totalGPUs})
                </span>
              ),
              children: (
                <div>
                  {selectedNode && (
                    <div style={{ marginBottom: 16 }}>
                      <Space>
                        <Text>Filtered by node:</Text>
                        <Tag
                          closable
                          onClose={() => setSelectedNode(null)}
                        >
                          {nodes.find((n) => n.id === selectedNode)?.name}
                        </Tag>
                      </Space>
                    </div>
                  )}
                  <Table
                    columns={deviceColumns}
                    dataSource={filteredDevices}
                    rowKey="id"
                    loading={loading}
                    pagination={{
                      pageSize: 20,
                      showSizeChanger: true,
                      showTotal: (total) => `Total ${total} devices`,
                    }}
                  />
                </div>
              ),
            },
          ]}
        />
      </Card>
    </DashboardLayout>
  );
}

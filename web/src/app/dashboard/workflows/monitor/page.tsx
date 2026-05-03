'use client';

import React, { useState, useEffect } from 'react';
import {
  Card,
  Table,
  Tag,
  Space,
  Button,
  Input,
  message,
  Typography,
  Modal,
  Spin,
  Empty,
  Row,
  Col,
  Statistic,
  Progress,
  Alert,
  Pagination,
} from 'antd';
import {
  EyeOutlined,
  ReloadOutlined,
  SearchOutlined,
  PlayCircleOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  SyncOutlined,
  ClockCircleOutlined,
  DeleteOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { workflowService } from '@/services';
import type { Workflow } from '@/types';
import { WorkflowDAGViewer } from '@/components/WorkflowDAGViewer';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import { useEnhancedWorkflows } from '@/hooks/useEnhancedWorkflows';
import { EnhancedStatus, AutoRefresh } from '@/components/WorkflowEnhancements';

dayjs.extend(relativeTime);

const { Title, Text } = Typography;
const { Search } = Input;

export default function WorkflowMonitorPage() {
  const [selectedWorkflow, setSelectedWorkflow] = useState<Workflow | null>(null);
  const [viewerVisible, setViewerVisible] = useState(false);
  const [searchText, setSearchText] = useState('');
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);

  // Enhanced hook with v2 auto-detection and auto-refresh
  const {
    workflows,
    total,
    loading,
    error,
    isV2Available,
    usingV2,
    refresh,
    deleteWorkflow,
  } = useEnhancedWorkflows({
    page,
    perPage: pageSize,
    search: searchText,
    autoRefresh: true,
    refreshInterval: 5000, // 5 seconds (same as original)
  });

  // Calculate statistics from workflows
  const stats = {
    total: total || workflows.length,
    running: workflows.filter((w: any) => w.status === 'Running').length,
    succeeded: workflows.filter((w: any) => w.status === 'Succeeded' || w.status === 'completed').length,
    failed: workflows.filter((w: any) => w.status === 'Failed' || w.status === 'Error' || w.status === 'failed').length,
    pending: workflows.filter((w: any) => w.status === 'Pending' || w.status === 'pending').length,
  };

  // Compatibility: Keep loadWorkflows for manual refresh
  const loadWorkflows = async () => {
    await refresh();
  };

  const handleView = (workflow: Workflow) => {
    setSelectedWorkflow(workflow);
    setViewerVisible(true);
  };

  const getStatusColor = (status: string) => {
    const statusColors: Record<string, string> = {
      Pending: 'default',
      Running: 'processing',
      Succeeded: 'success',
      Failed: 'error',
      Error: 'error',
    };
    return statusColors[status] || 'default';
  };

  const getStatusIcon = (status: string) => {
    const statusIcons: Record<string, React.ReactNode> = {
      Pending: <ClockCircleOutlined />,
      Running: <SyncOutlined spin />,
      Succeeded: <CheckCircleOutlined />,
      Failed: <CloseCircleOutlined />,
      Error: <CloseCircleOutlined />,
    };
    return statusIcons[status] || <PlayCircleOutlined />;
  };

  const columns: ColumnsType<any> = [
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
      filteredValue: searchText ? [searchText] : null,
      onFilter: (value, record) =>
        record.name.toLowerCase().includes((value as string).toLowerCase()),
      render: (text, record) => (
        <Space direction="vertical" size={0}>
          <Text strong>{text}</Text>
          <Text type="secondary" style={{ fontSize: 11 }}>
            ID: {record.id.substring(0, 8)}...
          </Text>
        </Space>
      ),
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      width: 140,
      render: (status: string, record: any) => {
        // Use enhanced status component if available
        if (usingV2 && record.phase) {
          return <EnhancedStatus status={status} phase={record.phase} showPulse={true} />;
        }
        // Fallback to original status display
        return (
          <Tag icon={getStatusIcon(status)} color={getStatusColor(status)}>
            {status.toUpperCase()}
          </Tag>
        );
      },
      filters: [
        { text: 'Running', value: 'Running' },
        { text: 'running', value: 'running' },
        { text: 'Succeeded', value: 'Succeeded' },
        { text: 'completed', value: 'completed' },
        { text: 'Failed', value: 'Failed' },
        { text: 'failed', value: 'failed' },
        { text: 'Pending', value: 'Pending' },
        { text: 'pending', value: 'pending' },
      ],
      onFilter: (value, record) => record.status === value,
    },
    {
      title: 'Created',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (date: string) => (
        <Space direction="vertical" size={0}>
          <Text>{dayjs(date).format('YYYY-MM-DD HH:mm:ss')}</Text>
          <Text type="secondary" style={{ fontSize: 11 }}>
            {dayjs(date).fromNow()}
          </Text>
        </Space>
      ),
      sorter: (a, b) =>
        new Date(a.created_at).getTime() - new Date(b.created_at).getTime(),
      defaultSortOrder: 'descend',
    },
    {
      title: 'Actions',
      key: 'actions',
      width: 180,
      render: (_, record) => (
        <Space>
          <Button
            type="primary"
            size="small"
            icon={<EyeOutlined />}
            onClick={() => handleView(record)}
          >
            View DAG
          </Button>
          {usingV2 && (
            <Button
              danger
              size="small"
              icon={<DeleteOutlined />}
              onClick={async () => {
                try {
                  await deleteWorkflow(record.id);
                  message.success('Workflow deleted successfully');
                } catch (error: any) {
                  message.error(`Failed to delete workflow: ${error.message}`);
                }
              }}
            >
              Delete
            </Button>
          )}
        </Space>
      ),
    },
  ];

  // Filter workflows by search text (client-side filtering for v1, server-side for v2)
  const filteredWorkflows = !usingV2 && searchText
    ? workflows.filter((w: any) =>
        w.name.toLowerCase().includes(searchText.toLowerCase())
      )
    : workflows;

  return (
    <div>
      {/* Page Header */}
      <div style={{ marginBottom: 24 }}>
        <Space direction="vertical" size={4} style={{ width: '100%' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <div>
              <Title level={5} style={{ margin: 0, fontSize: '16px' }}>
                工作流列表
              </Title>
              <Text type="secondary" style={{ fontSize: '12px' }}>
                实时监控工作流执行状态
              </Text>
            </div>
            {/* v2 API status indicator */}
            {isV2Available && (
              <Alert
                message={
                  <Space size={4}>
                    <ThunderboltOutlined />
                    <span>{usingV2 ? 'v2 API 已启用' : 'v2 API 可用但未使用'}</span>
                  </Space>
                }
                type={usingV2 ? 'success' : 'info'}
                showIcon={false}
                style={{ padding: '4px 12px', fontSize: 12 }}
              />
            )}
          </div>
          {/* Show error if any */}
          {error && (
            <Alert
              message="加载失败"
              description={error}
              type="error"
              closable
              onClose={() => {}}
            />
          )}
        </Space>
      </div>

      {/* Statistics Cards */}
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} md={6} lg={4}>
          <Card>
            <Statistic
              title="Total Workflows"
              value={stats.total}
              prefix={<PlayCircleOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6} lg={4}>
          <Card>
            <Statistic
              title="Running"
              value={stats.running}
              prefix={<SyncOutlined spin />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6} lg={4}>
          <Card>
            <Statistic
              title="Succeeded"
              value={stats.succeeded}
              prefix={<CheckCircleOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6} lg={4}>
          <Card>
            <Statistic
              title="Failed"
              value={stats.failed}
              prefix={<CloseCircleOutlined />}
              valueStyle={{ color: '#ff4d4f' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6} lg={4}>
          <Card>
            <Statistic
              title="Pending"
              value={stats.pending}
              prefix={<ClockCircleOutlined />}
              valueStyle={{ color: '#8c8c8c' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6} lg={4}>
          <Card>
            <Statistic
              title="Success Rate"
              value={
                stats.total > 0
                  ? ((stats.succeeded / stats.total) * 100).toFixed(1)
                  : 0
              }
              suffix="%"
              valueStyle={{
                color:
                  stats.total > 0 && stats.succeeded / stats.total > 0.8
                    ? '#52c41a'
                    : '#faad14',
              }}
            />
            <Progress
              percent={
                stats.total > 0 ? (stats.succeeded / stats.total) * 100 : 0
              }
              showInfo={false}
              strokeColor="#52c41a"
              size="small"
            />
          </Card>
        </Col>
      </Row>

      {/* Workflows Table */}
      <Card
        title={
          <Space>
            <span>Workflows</span>
            {usingV2 && (
              <Tag color="blue" icon={<ThunderboltOutlined />}>
                Enhanced (v2)
              </Tag>
            )}
          </Space>
        }
        extra={
          <Space>
            <Search
              placeholder="Search workflows..."
              allowClear
              onChange={(e) => {
                setSearchText(e.target.value);
                // Reset to page 1 on search for v2
                if (usingV2) {
                  setPage(1);
                }
              }}
              onSearch={(value) => {
                setSearchText(value);
                if (usingV2) {
                  setPage(1);
                }
              }}
              style={{ width: 250 }}
            />
            <Button
              icon={<ReloadOutlined />}
              onClick={loadWorkflows}
              loading={loading}
            >
              Refresh
            </Button>
          </Space>
        }
      >
        <Table
          columns={columns}
          dataSource={filteredWorkflows}
          rowKey="id"
          loading={loading}
          pagination={
            usingV2
              ? {
                  current: page,
                  pageSize: pageSize,
                  total: total,
                  showSizeChanger: true,
                  showTotal: (total) => `Total ${total} workflows`,
                  onChange: (newPage, newPageSize) => {
                    setPage(newPage);
                    if (newPageSize !== pageSize) {
                      setPageSize(newPageSize);
                      setPage(1); // Reset to first page on page size change
                    }
                  },
                }
              : {
                  pageSize: 10,
                  showSizeChanger: true,
                  showTotal: (total) => `Total ${total} workflows`,
                }
          }
          locale={{
            emptyText: (
              <Empty
                description="No workflows found"
                image={Empty.PRESENTED_IMAGE_SIMPLE}
              />
            ),
          }}
        />
      </Card>

      {/* DAG Viewer Modal */}
      <Modal
        title={
          <Space>
            <EyeOutlined />
            <span>Workflow Visualization: {selectedWorkflow?.name}</span>
          </Space>
        }
        open={viewerVisible}
        onCancel={() => {
          setViewerVisible(false);
          setSelectedWorkflow(null);
        }}
        footer={null}
        width="90%"
        style={{ top: 20 }}
        bodyStyle={{ height: 'calc(100vh - 200px)' }}
      >
        {selectedWorkflow && (
          <WorkflowDAGViewer
            workflowId={selectedWorkflow.id}
            autoRefresh={true}
            refreshInterval={5}
          />
        )}
      </Modal>
    </div>
  );
}

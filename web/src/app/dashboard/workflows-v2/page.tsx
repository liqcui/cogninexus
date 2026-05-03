'use client';

import React, { useEffect, useState } from 'react';
import {
  Card,
  Table,
  Tag,
  Space,
  Button,
  Input,
  message,
  Typography,
  Badge,
  Tooltip,
  Row,
  Col,
} from 'antd';
import {
  RocketOutlined,
  DeleteOutlined,
  EyeOutlined,
  ReloadOutlined,
  SyncOutlined,
  PlayCircleOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  ClockCircleOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { useRouter } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(relativeTime);

const { Title, Text } = Typography;
const { Search } = Input;

// API base URL
const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8081';

interface Workflow {
  id: string;
  name: string;
  status: string;
  phase: string;
  workflow_type: string;
  source_type: string;
  namespace: string;
  created_at: string;
  updated_at: string;
  argo_workflow_name?: string;
}

interface WorkflowsResponse {
  workflows: Workflow[];
  total: number;
  page: number;
  per_page: number;
}

export default function WorkflowsV2Page() {
  const router = useRouter();
  const { token, isAuthenticated } = useAuth();
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [loading, setLoading] = useState(false);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(20);
  const [searchText, setSearchText] = useState('');

  // Fetch workflows from v2 API
  const fetchWorkflows = async () => {
    if (!token) return;

    setLoading(true);
    try {
      const params = new URLSearchParams({
        page: page.toString(),
        per_page: perPage.toString(),
      });

      if (searchText) {
        params.append('search', searchText);
      }

      const response = await fetch(`${API_BASE_URL}/api/v2/workflows?${params}`, {
        headers: {
          'Authorization': `Bearer ${token}`,
        },
      });

      if (!response.ok) {
        throw new Error('Failed to fetch workflows');
      }

      const data: WorkflowsResponse = await response.json();
      setWorkflows(data.workflows || []);
      setTotal(data.total || 0);
    } catch (error: any) {
      message.error(error.message || 'Failed to load workflows');
    } finally {
      setLoading(false);
    }
  };

  // Load workflows on mount and when dependencies change
  useEffect(() => {
    if (isAuthenticated) {
      fetchWorkflows();
    }
  }, [isAuthenticated, page, perPage, searchText]);

  // Delete workflow
  const handleDelete = async (id: string) => {
    if (!token) return;

    try {
      const response = await fetch(`${API_BASE_URL}/api/v2/workflows/${id}`, {
        method: 'DELETE',
        headers: {
          'Authorization': `Bearer ${token}`,
        },
      });

      if (!response.ok) {
        throw new Error('Failed to delete workflow');
      }

      message.success('Workflow deleted successfully');
      fetchWorkflows();
    } catch (error: any) {
      message.error(error.message || 'Failed to delete workflow');
    }
  };

  // Status tag color mapping
  const getStatusColor = (status: string) => {
    const colorMap: Record<string, string> = {
      pending: 'default',
      running: 'processing',
      completed: 'success',
      failed: 'error',
      error: 'error',
    };
    return colorMap[status.toLowerCase()] || 'default';
  };

  // Status icon mapping
  const getStatusIcon = (status: string) => {
    const iconMap: Record<string, React.ReactNode> = {
      pending: <ClockCircleOutlined />,
      running: <SyncOutlined spin />,
      completed: <CheckCircleOutlined />,
      failed: <CloseCircleOutlined />,
      error: <CloseCircleOutlined />,
    };
    return iconMap[status.toLowerCase()] || null;
  };

  // Table columns
  const columns: ColumnsType<Workflow> = [
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
      width: 250,
      ellipsis: true,
      render: (name, record) => (
        <Space>
          <RocketOutlined style={{ color: '#1890ff' }} />
          <a onClick={() => router.push(`/dashboard/workflows/${record.id}`)}>
            {name}
          </a>
        </Space>
      ),
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      width: 120,
      render: (status) => (
        <Tag icon={getStatusIcon(status)} color={getStatusColor(status)}>
          {status.toUpperCase()}
        </Tag>
      ),
    },
    {
      title: 'Phase',
      dataIndex: 'phase',
      key: 'phase',
      width: 120,
      render: (phase) => phase || '-',
    },
    {
      title: 'Type',
      dataIndex: 'workflow_type',
      key: 'workflow_type',
      width: 100,
      render: (type) => (
        <Tag color="blue">{type || 'standard'}</Tag>
      ),
    },
    {
      title: 'Source',
      dataIndex: 'source_type',
      key: 'source_type',
      width: 120,
      render: (source) => (
        <Tag>{source || 'template'}</Tag>
      ),
    },
    {
      title: 'Namespace',
      dataIndex: 'namespace',
      key: 'namespace',
      width: 120,
      render: (namespace) => namespace || 'default',
    },
    {
      title: 'Created',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 150,
      render: (date) => (
        <Tooltip title={dayjs(date).format('YYYY-MM-DD HH:mm:ss')}>
          {dayjs(date).fromNow()}
        </Tooltip>
      ),
    },
    {
      title: 'Actions',
      key: 'actions',
      width: 150,
      render: (_, record) => (
        <Space>
          <Tooltip title="View Details">
            <Button
              type="link"
              icon={<EyeOutlined />}
              onClick={() => router.push(`/dashboard/workflows/${record.id}`)}
            />
          </Tooltip>
          <Tooltip title="Delete">
            <Button
              type="link"
              danger
              icon={<DeleteOutlined />}
              onClick={() => {
                if (confirm('Are you sure you want to delete this workflow?')) {
                  handleDelete(record.id);
                }
              }}
            />
          </Tooltip>
        </Space>
      ),
    },
  ];

  return (
    <div style={{ padding: 24 }}>
      <Card>
        <Row justify="space-between" align="middle" style={{ marginBottom: 16 }}>
          <Col>
            <Title level={3} style={{ margin: 0 }}>
              <RocketOutlined /> Workflows (v2 API)
            </Title>
            <Text type="secondary">
              Manage your AI/ML workflow executions with real-time updates
            </Text>
          </Col>
          <Col>
            <Space>
              <Badge count={total} showZero overflowCount={999}>
                <Button icon={<ReloadOutlined />} onClick={fetchWorkflows}>
                  Refresh
                </Button>
              </Badge>
              <Button
                type="primary"
                icon={<PlayCircleOutlined />}
                onClick={() => router.push('/dashboard/workflows/new')}
              >
                Create Workflow
              </Button>
            </Space>
          </Col>
        </Row>

        <Row gutter={16} style={{ marginBottom: 16 }}>
          <Col flex="auto">
            <Search
              placeholder="Search workflows..."
              allowClear
              enterButton
              onSearch={(value) => {
                setSearchText(value);
                setPage(1);
              }}
            />
          </Col>
        </Row>

        <Table
          columns={columns}
          dataSource={workflows}
          rowKey="id"
          loading={loading}
          pagination={{
            current: page,
            pageSize: perPage,
            total: total,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `Total ${total} workflows`,
            onChange: (newPage, newPageSize) => {
              setPage(newPage);
              setPerPage(newPageSize || 20);
            },
          }}
        />
      </Card>

      <Card style={{ marginTop: 16 }}>
        <Title level={5}>Using v2 API Features:</Title>
        <ul>
          <li>✅ JWT Authentication with automatic token refresh</li>
          <li>✅ Paginated API responses (page/per_page)</li>
          <li>✅ Protected routes with auth context</li>
          <li>⏳ WebSocket real-time updates (integrate on detail page)</li>
        </ul>
      </Card>
    </div>
  );
}

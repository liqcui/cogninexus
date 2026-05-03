'use client';

import React, { useEffect, useState } from 'react';
import {
  Card,
  Descriptions,
  Tag,
  Space,
  Button,
  Typography,
  Timeline,
  Badge,
  Alert,
  Row,
  Col,
  Statistic,
  Spin,
  Divider,
} from 'antd';
import {
  RocketOutlined,
  ClockCircleOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  SyncOutlined,
  WifiOutlined,
  DisconnectOutlined,
  ReloadOutlined,
  ArrowLeftOutlined,
} from '@ant-design/icons';
import { useRouter, useParams } from 'next/navigation';
import { useAuth } from '@/contexts/AuthContext';
import { useWorkflowWebSocket } from '@/hooks/useWebSocket';
import dayjs from 'dayjs';
import duration from 'dayjs/plugin/duration';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(duration);
dayjs.extend(relativeTime);

const { Title, Text } = Typography;

// API base URL
const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8081';

export default function WorkflowDetailV2Page() {
  const router = useRouter();
  const params = useParams();
  const { token } = useAuth();
  const workflowId = params.id as string;

  const [loading, setLoading] = useState(true);
  const [workflow, setWorkflow] = useState<any>(null);

  // WebSocket connection for real-time updates
  const {
    workflowState,
    events,
    isConnected,
    reconnect,
  } = useWorkflowWebSocket(workflowId);

  // Fetch initial workflow data
  useEffect(() => {
    const fetchWorkflow = async () => {
      if (!token || !workflowId) return;

      setLoading(true);
      try {
        const response = await fetch(`${API_BASE_URL}/api/v2/workflows/${workflowId}`, {
          headers: {
            'Authorization': `Bearer ${token}`,
          },
        });

        if (!response.ok) {
          throw new Error('Failed to fetch workflow');
        }

        const data = await response.json();
        setWorkflow(data.workflow);
      } catch (error: any) {
        console.error('Failed to load workflow:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchWorkflow();
  }, [token, workflowId]);

  // Update workflow with WebSocket state
  useEffect(() => {
    if (workflowState?.workflow) {
      setWorkflow((prev: any) => ({
        ...prev,
        ...workflowState.workflow,
      }));
    }
  }, [workflowState]);

  // Status icon and color
  const getStatusIcon = (status: string) => {
    const iconMap: Record<string, React.ReactNode> = {
      pending: <ClockCircleOutlined style={{ color: '#faad14' }} />,
      running: <SyncOutlined spin style={{ color: '#1890ff' }} />,
      completed: <CheckCircleOutlined style={{ color: '#52c41a' }} />,
      failed: <CloseCircleOutlined style={{ color: '#ff4d4f' }} />,
    };
    return iconMap[status?.toLowerCase()] || <ClockCircleOutlined />;
  };

  const getStatusColor = (status: string) => {
    const colorMap: Record<string, string> = {
      pending: 'warning',
      running: 'processing',
      completed: 'success',
      failed: 'error',
    };
    return colorMap[status?.toLowerCase()] || 'default';
  };

  if (loading) {
    return (
      <div style={{ padding: 24, textAlign: 'center' }}>
        <Spin size="large" />
      </div>
    );
  }

  if (!workflow) {
    return (
      <div style={{ padding: 24 }}>
        <Alert
          message="Workflow Not Found"
          description="The requested workflow could not be found."
          type="error"
          showIcon
        />
      </div>
    );
  }

  return (
    <div style={{ padding: 24 }}>
      <Space direction="vertical" size="large" style={{ width: '100%' }}>
        {/* Header */}
        <Card>
          <Row justify="space-between" align="middle">
            <Col>
              <Space>
                <Button
                  icon={<ArrowLeftOutlined />}
                  onClick={() => router.push('/dashboard/workflows-v2')}
                >
                  Back
                </Button>
                <Title level={3} style={{ margin: 0 }}>
                  <RocketOutlined /> {workflow.name}
                </Title>
              </Space>
            </Col>
            <Col>
              <Space>
                <Badge
                  status={isConnected ? 'success' : 'error'}
                  text={isConnected ? 'WebSocket Connected' : 'Disconnected'}
                />
                {!isConnected && (
                  <Button
                    size="small"
                    icon={<ReloadOutlined />}
                    onClick={reconnect}
                  >
                    Reconnect
                  </Button>
                )}
              </Space>
            </Col>
          </Row>
        </Card>

        {/* WebSocket Connection Status */}
        <Alert
          message={
            isConnected ? (
              <Space>
                <WifiOutlined />
                Real-time updates enabled
              </Space>
            ) : (
              <Space>
                <DisconnectOutlined />
                Real-time updates disconnected
              </Space>
            )
          }
          type={isConnected ? 'success' : 'warning'}
          showIcon
        />

        {/* Workflow Details */}
        <Card title="Workflow Details">
          <Descriptions column={2} bordered>
            <Descriptions.Item label="ID">{workflow.id}</Descriptions.Item>
            <Descriptions.Item label="Status">
              <Tag icon={getStatusIcon(workflow.status)} color={getStatusColor(workflow.status)}>
                {workflow.status?.toUpperCase()}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Phase">
              {workflow.phase || '-'}
            </Descriptions.Item>
            <Descriptions.Item label="Type">
              <Tag color="blue">{workflow.workflow_type || 'standard'}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Source">
              {workflow.source_type || 'template'}
            </Descriptions.Item>
            <Descriptions.Item label="Namespace">
              {workflow.namespace || 'default'}
            </Descriptions.Item>
            <Descriptions.Item label="Argo Workflow">
              {workflow.argo_workflow_name || '-'}
            </Descriptions.Item>
            <Descriptions.Item label="Created">
              {dayjs(workflow.created_at).format('YYYY-MM-DD HH:mm:ss')}
            </Descriptions.Item>
            <Descriptions.Item label="Updated" span={2}>
              {dayjs(workflow.updated_at).format('YYYY-MM-DD HH:mm:ss')} ({dayjs(workflow.updated_at).fromNow()})
            </Descriptions.Item>
          </Descriptions>
        </Card>

        {/* Steps (if available from WebSocket) */}
        {workflowState?.steps && workflowState.steps.length > 0 && (
          <Card title="Workflow Steps">
            <Timeline>
              {workflowState.steps.map((step: any) => (
                <Timeline.Item
                  key={step.id}
                  dot={getStatusIcon(step.status)}
                  color={getStatusColor(step.status)}
                >
                  <Space direction="vertical">
                    <Text strong>{step.step_name}</Text>
                    <Text type="secondary">
                      Status: <Tag color={getStatusColor(step.status)}>{step.status}</Tag>
                    </Text>
                    {step.phase && (
                      <Text type="secondary">Phase: {step.phase}</Text>
                    )}
                  </Space>
                </Timeline.Item>
              ))}
            </Timeline>
          </Card>
        )}

        {/* Real-time Events */}
        <Card title={`Real-time Events (${events.length})`}>
          {events.length === 0 ? (
            <Text type="secondary">No events received yet. Events will appear here in real-time.</Text>
          ) : (
            <Timeline mode="left">
              {events.slice().reverse().map((event, index) => (
                <Timeline.Item
                  key={index}
                  label={dayjs(event.timestamp).format('HH:mm:ss')}
                  color={
                    event.type.includes('success') || event.type.includes('completed')
                      ? 'green'
                      : event.type.includes('failed') || event.type.includes('error')
                      ? 'red'
                      : event.type.includes('running') || event.type.includes('started')
                      ? 'blue'
                      : 'gray'
                  }
                >
                  <Space direction="vertical" size="small">
                    <Tag>{event.type}</Tag>
                    <Text type="secondary" style={{ fontSize: 12 }}>
                      {JSON.stringify(event.data, null, 2)}
                    </Text>
                  </Space>
                </Timeline.Item>
              ))}
            </Timeline>
          )}
        </Card>

        {/* Debug Info */}
        <Card title="WebSocket Debug Info">
          <Row gutter={16}>
            <Col span={6}>
              <Statistic
                title="Connection Status"
                value={isConnected ? 'Connected' : 'Disconnected'}
                prefix={isConnected ? <WifiOutlined /> : <DisconnectOutlined />}
                valueStyle={{ color: isConnected ? '#3f8600' : '#cf1322' }}
              />
            </Col>
            <Col span={6}>
              <Statistic
                title="Events Received"
                value={events.length}
                prefix={<SyncOutlined />}
              />
            </Col>
            <Col span={6}>
              <Statistic
                title="Workflow ID"
                value={workflowId.substring(0, 8)}
                suffix="..."
              />
            </Col>
          </Row>
        </Card>
      </Space>
    </div>
  );
}

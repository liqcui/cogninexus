'use client';

import { useEffect, useState } from 'react';
import { useParams, useRouter } from 'next/navigation';
import {
  Card,
  Spin,
  Typography,
  Tag,
  Space,
  Button,
  message,
  Descriptions,
  Alert,
  Empty,
  Badge,
} from 'antd';
import {
  ArrowLeftOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  SyncOutlined,
  ClockCircleOutlined,
  ApartmentOutlined,
  ThunderboltOutlined,
  WifiOutlined,
  DisconnectOutlined,
} from '@ant-design/icons';
import dayjs from 'dayjs';
import duration from 'dayjs/plugin/duration';
import relativeTime from 'dayjs/plugin/relativeTime';
import { WorkflowDAGViewer } from '@/components/WorkflowDAGViewer';
import { useEnhancedWorkflowDetail } from '@/hooks/useEnhancedWorkflows';
import { WorkflowEnhancements, EnhancedStatus } from '@/components/WorkflowEnhancements';

dayjs.extend(duration);
dayjs.extend(relativeTime);

const { Title, Text, Paragraph } = Typography;

interface WorkflowNode {
  id: string;
  name: string;
  display_name?: string;
  type: string;
  phase: string;
  started_at?: string;
  finished_at?: string;
  message?: string;
}

interface WorkflowDAG {
  workflow_id: string;
  workflow_name: string;
  status: string;
  nodes: WorkflowNode[];
  edges: Array<{ from: string; to: string }>;
  started_at?: string;
  finished_at?: string;
}

export default function WorkflowDAGPage() {
  const params = useParams();
  const router = useRouter();
  const workflowId = params?.id as string;

  // Enhanced hook with v2 API and WebSocket support
  const {
    workflow,
    steps,
    loading: enhancedLoading,
    error: enhancedError,
    usingV2,
    refresh,
    isWebSocketConnected,
  } = useEnhancedWorkflowDetail({
    workflowId,
    enableWebSocket: true,
    autoRefresh: !isWebSocketConnected, // Auto-refresh if WebSocket disconnected
    refreshInterval: 5000,
  });

  // Fallback: manual DAG loading for v1
  const [dag, setDAG] = useState<WorkflowDAG | null>(null);
  const [manualLoading, setManualLoading] = useState(false);
  const [manualError, setManualError] = useState<string>('');

  const loadDAG = async () => {
    setManualLoading(true);
    setManualError('');
    try {
      const WORKFLOW_API_URL = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
      const response = await fetch(`${WORKFLOW_API_URL}/api/v1/workflows/${workflowId}/dag`);

      if (response.ok) {
        const data = await response.json();
        setDAG(data.dag || data);
      } else {
        const errorText = await response.text();
        setManualError(`加载DAG失败: ${errorText}`);
      }
    } catch (err: any) {
      console.error('Failed to load DAG:', err);
      setManualError(err.message || '网络错误');
    } finally {
      setManualLoading(false);
    }
  };

  // Load DAG manually for v1 or when enhanced hook fails
  useEffect(() => {
    if (workflowId && !usingV2) {
      loadDAG();
    }
  }, [workflowId, usingV2]);

  // Determine which data source to use
  const loading = usingV2 ? enhancedLoading : manualLoading;
  const error = usingV2 ? enhancedError : manualError;
  const workflowData = usingV2 && workflow ? {
    workflow_id: workflow.id,
    workflow_name: workflow.name,
    status: workflow.status,
    nodes: steps.map((step: any) => ({
      id: step.id,
      name: step.step_name,
      display_name: step.display_name,
      type: step.step_type,
      phase: step.phase || step.status,
      started_at: step.started_at,
      finished_at: step.finished_at,
      message: step.message,
    })),
    edges: [], // Will be filled by DAG viewer
    started_at: workflow.created_at,
    finished_at: workflow.updated_at,
  } : dag;

  const getStatusIcon = (status: string) => {
    const statusConfig: Record<string, { icon: any; color: string }> = {
      pending: { icon: <ClockCircleOutlined />, color: 'default' },
      running: { icon: <SyncOutlined spin />, color: 'processing' },
      succeeded: { icon: <CheckCircleOutlined />, color: 'success' },
      failed: { icon: <CloseCircleOutlined />, color: 'error' },
      error: { icon: <CloseCircleOutlined />, color: 'error' },
    };
    return statusConfig[status] || statusConfig.pending;
  };

  const getStatusTag = (status: string) => {
    const config = getStatusIcon(status);
    const text = {
      pending: '等待中',
      running: '运行中',
      succeeded: '成功',
      failed: '失败',
      error: '错误',
    }[status] || status;

    return (
      <Tag icon={config.icon} color={config.color}>
        {text}
      </Tag>
    );
  };

  const calculateDuration = (startedAt?: string, finishedAt?: string) => {
    if (!startedAt) return '-';
    const start = dayjs(startedAt);
    const end = finishedAt ? dayjs(finishedAt) : dayjs();
    const diff = end.diff(start);
    return dayjs.duration(diff).format('HH:mm:ss');
  };

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: '100px 0' }}>
        <Spin size="large" />
        <div style={{ marginTop: 16 }}>
          <Text type="secondary">加载工作流DAG...</Text>
        </div>
      </div>
    );
  }

  if (error || !workflowData) {
    return (
      <Card>
        <Alert
          message="加载失败"
          description={error || '无法获取工作流DAG信息'}
          type="error"
          showIcon
          action={
            <Space>
              <Button size="small" onClick={usingV2 ? refresh : loadDAG}>
                重试
              </Button>
              <Button size="small" onClick={() => router.back()}>
                返回
              </Button>
            </Space>
          }
        />
      </Card>
    );
  }

  return (
    <div>
      {/* Header */}
      <Card
        style={{
          marginBottom: 24,
          background: '#fff',
          borderRadius: '8px',
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
        }}
      >
        <Space direction="vertical" size="middle" style={{ width: '100%' }}>
          <Space style={{ width: '100%', justifyContent: 'space-between' }}>
            <Space>
              <Button
                icon={<ArrowLeftOutlined />}
                onClick={() => router.back()}
              >
                返回
              </Button>
              <Title level={5} style={{ margin: 0, fontSize: '16px' }}>
                <ApartmentOutlined /> 工作流 DAG
              </Title>
              {usingV2 && (
                <Tag color="blue" icon={<ThunderboltOutlined />}>
                  Enhanced (v2)
                </Tag>
              )}
            </Space>
            <Space>
              {/* WebSocket connection status */}
              {usingV2 && (
                <Badge
                  status={isWebSocketConnected ? 'success' : 'default'}
                  text={
                    <Space size={4}>
                      {isWebSocketConnected ? (
                        <>
                          <WifiOutlined /> 实时更新
                        </>
                      ) : (
                        <>
                          <DisconnectOutlined /> 轮询模式
                        </>
                      )}
                    </Space>
                  }
                />
              )}
              <Button
                icon={<SyncOutlined />}
                onClick={usingV2 ? refresh : loadDAG}
                loading={loading}
              >
                刷新
              </Button>
            </Space>
          </Space>

          {/* Real-time enhancements component */}
          {usingV2 && (
            <WorkflowEnhancements
              workflowId={workflowId}
              enableWebSocket={true}
              showConnectionStatus={false} // Already shown above
              onStatusChange={(status, phase) => {
                // Refresh on status change
                refresh();
              }}
            />
          )}

          <Descriptions column={2} size="small">
            <Descriptions.Item label="工作流名称">
              {workflowData.workflow_name}
            </Descriptions.Item>
            <Descriptions.Item label="工作流ID">
              <Text code>{workflowData.workflow_id}</Text>
            </Descriptions.Item>
            <Descriptions.Item label="状态">
              {usingV2 && workflow ? (
                <EnhancedStatus
                  status={workflowData.status}
                  phase={(workflow as any).phase}
                  showPulse={true}
                />
              ) : (
                getStatusTag(workflowData.status)
              )}
            </Descriptions.Item>
            <Descriptions.Item label="执行时长">
              {calculateDuration(workflowData.started_at, workflowData.finished_at)}
            </Descriptions.Item>
            {workflowData.started_at && (
              <Descriptions.Item label="开始时间">
                {dayjs(workflowData.started_at).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
            )}
            {workflowData.finished_at && (
              <Descriptions.Item label="完成时间">
                {dayjs(workflowData.finished_at).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
            )}
          </Descriptions>
        </Space>
      </Card>

      {/* DAG Visualization */}
      <Card
        title={
          <Space>
            <ApartmentOutlined />
            <span>工作流DAG可视化 (紧凑布局)</span>
          </Space>
        }
        style={{
          background: '#fff',
          borderRadius: '8px',
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
        }}
        bodyStyle={{ height: '600px', padding: 0 }}
      >
        {!workflowData.nodes || workflowData.nodes.length === 0 ? (
          <Empty description="暂无执行节点" style={{ paddingTop: '200px' }} />
        ) : (
          <WorkflowDAGViewer
            workflowId={workflowId}
            autoRefresh={workflowData.status === 'running' && !isWebSocketConnected}
            refreshInterval={5}
          />
        )}
      </Card>

      {/* Node Details List */}
      {workflowData.nodes && workflowData.nodes.length > 0 && (
        <Card
          title={
            <Space>
              <ApartmentOutlined />
              <span>执行节点详情 ({workflowData.nodes.length})</span>
            </Space>
          }
          style={{
            marginTop: 24,
            background: '#fff',
            borderRadius: '8px',
            boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
          }}
        >
          <Space direction="vertical" size="large" style={{ width: '100%' }}>
            {workflowData.nodes.map((node, index) => (
              <Card
                key={node.id || index}
                size="small"
                style={{
                  background: '#fafafa',
                  border: '1px solid #e8e8e8',
                }}
              >
                <Space direction="vertical" size="small" style={{ width: '100%' }}>
                  <Space style={{ width: '100%', justifyContent: 'space-between' }}>
                    <Space>
                      <Text strong style={{ fontSize: 16 }}>
                        {index + 1}. {node.display_name || node.name || node.id}
                      </Text>
                      {node.type && (
                        <Tag color="blue">{node.type}</Tag>
                      )}
                    </Space>
                    {getStatusTag(node.phase.toLowerCase())}
                  </Space>

                  <Descriptions size="small" column={2}>
                    <Descriptions.Item label="节点ID">
                      <Text code>{node.id}</Text>
                    </Descriptions.Item>
                    <Descriptions.Item label="执行时长">
                      {calculateDuration(node.started_at, node.finished_at)}
                    </Descriptions.Item>
                    {node.started_at && (
                      <Descriptions.Item label="开始时间">
                        {dayjs(node.started_at).format('HH:mm:ss')}
                      </Descriptions.Item>
                    )}
                    {node.finished_at && (
                      <Descriptions.Item label="完成时间">
                        {dayjs(node.finished_at).format('HH:mm:ss')}
                      </Descriptions.Item>
                    )}
                  </Descriptions>

                  {node.message && (
                    <Alert
                      message={node.message}
                      type={node.phase.toLowerCase() === 'failed' || node.phase.toLowerCase() === 'error' ? 'error' : 'info'}
                      showIcon
                      style={{ marginTop: 8 }}
                    />
                  )}
                </Space>
              </Card>
            ))}
          </Space>
        </Card>
      )}

      {/* DAG Edges (if available) */}
      {workflowData.edges && workflowData.edges.length > 0 && (
        <Card
          title="节点依赖关系"
          style={{
            marginTop: 24,
            background: '#fff',
            borderRadius: '8px',
            boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
          }}
        >
          <Space direction="vertical" size="small" style={{ width: '100%' }}>
            {workflowData.edges.map((edge, index) => (
              <div key={index} style={{ padding: '8px 0', borderBottom: '1px dashed #e8e8e8' }}>
                <Text code>{edge.from}</Text>
                <Text style={{ margin: '0 8px' }}>→</Text>
                <Text code>{edge.to}</Text>
              </div>
            ))}
          </Space>
        </Card>
      )}
    </div>
  );
}

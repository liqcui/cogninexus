'use client';

import { useEffect, useState } from 'react';
import {
  Card,
  Table,
  Tag,
  Space,
  Button,
  Modal,
  Form,
  Input,
  Select,
  InputNumber,
  message,
  Typography,
  Drawer,
  Descriptions,
  Tooltip,
  Popconfirm,
  Row,
  Col,
} from 'antd';
import {
  PlusOutlined,
  RocketOutlined,
  DeleteOutlined,
  StopOutlined,
  EyeOutlined,
  ReloadOutlined,
  FileTextOutlined,
  UnorderedListOutlined,
  ApartmentOutlined,
  PlayCircleOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  SyncOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { jobService, workflowService } from '@/services';
import type { Job, CreateJobForm, Workflow } from '@/types';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(relativeTime);

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

export default function JobsPage() {
  // Tab state
  const [activeTab, setActiveTab] = useState('jobs');

  // Jobs state
  const [loading, setLoading] = useState(false);
  const [jobs, setJobs] = useState<Job[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [createModalVisible, setCreateModalVisible] = useState(false);
  const [detailDrawerVisible, setDetailDrawerVisible] = useState(false);
  const [logsDrawerVisible, setLogsDrawerVisible] = useState(false);
  const [selectedJob, setSelectedJob] = useState<Job | null>(null);
  const [logs, setLogs] = useState<string>('');
  const [form] = Form.useForm();

  // Workflows state
  const [workflowsLoading, setWorkflowsLoading] = useState(false);
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [workflowsTotal, setWorkflowsTotal] = useState(0);
  const [workflowsPage, setWorkflowsPage] = useState(1);
  const [workflowsPageSize, setWorkflowsPageSize] = useState(10);
  const [workflowStats, setWorkflowStats] = useState({
    total: 0,
    running: 0,
    succeeded: 0,
    failed: 0,
  });

  useEffect(() => {
    if (activeTab === 'jobs') {
      loadJobs();
    } else if (activeTab === 'workflows') {
      loadWorkflows();
      loadWorkflowStats();
    }
  }, [activeTab, page, pageSize, workflowsPage, workflowsPageSize]);

  const loadJobs = async () => {
    setLoading(true);
    try {
      const response = await jobService.list({
        limit: pageSize,
        offset: (page - 1) * pageSize,
      });
      setJobs(response.data || []);
      setTotal(response.total || 0);
    } catch (error) {
      console.error('Failed to load jobs:', error);
      message.error('Failed to load jobs');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateJob = async (values: CreateJobForm) => {
    try {
      // 处理 image（因为 mode="tags" 返回数组）
      if (values.image && Array.isArray(values.image)) {
        values.image = values.image[0] || '';
      }

      await jobService.create(values);
      message.success('Job created successfully');
      setCreateModalVisible(false);
      form.resetFields();
      loadJobs();
    } catch (error: any) {
      message.error(error.response?.data?.error || 'Failed to create job');
    }
  };

  const handleCancelJob = async (id: string) => {
    try {
      await jobService.cancel(id);
      message.success('Job cancelled successfully');
      loadJobs();
    } catch (error) {
      message.error('Failed to cancel job');
    }
  };

  const loadWorkflows = async () => {
    setWorkflowsLoading(true);
    try {
      const WORKFLOW_API_URL = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
      const response = await fetch(`${WORKFLOW_API_URL}/api/v1/workflows?limit=${workflowsPageSize}&offset=${(workflowsPage - 1) * workflowsPageSize}`);
      if (response.ok) {
        const data = await response.json();
        setWorkflows(data.workflows || []);
        setWorkflowsTotal(data.total || 0);
      }
    } catch (error) {
      console.error('Failed to load workflows:', error);
      setWorkflows([]);
    } finally {
      setWorkflowsLoading(false);
    }
  };

  const loadWorkflowStats = async () => {
    try {
      const WORKFLOW_API_URL = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
      const response = await fetch(`${WORKFLOW_API_URL}/api/v1/workflows/statistics`);
      if (response.ok) {
        const data = await response.json();
        setWorkflowStats({
          total: data.total_workflows || 0,
          running: data.running_workflows || 0,
          succeeded: data.succeeded_workflows || 0,
          failed: data.failed_workflows || 0,
        });
      }
    } catch (error) {
      console.error('Failed to load workflow stats:', error);
    }
  };

  const handleStopWorkflow = async (id: string) => {
    try {
      await workflowService.stop(id);
      message.success('工作流已停止');
      loadWorkflows();
      loadWorkflowStats();
    } catch (error) {
      message.error('停止工作流失败');
    }
  };

  const handleRetryWorkflow = async (id: string) => {
    try {
      await workflowService.retry(id);
      message.success('工作流重试已启动');
      loadWorkflows();
      loadWorkflowStats();
    } catch (error) {
      message.error('重试工作流失败');
    }
  };

  const handleDeleteWorkflow = async (id: string) => {
    try {
      await workflowService.delete(id);
      message.success('工作流已删除');
      loadWorkflows();
      loadWorkflowStats();
    } catch (error) {
      message.error('删除工作流失败');
    }
  };

  const handleDeleteJob = async (id: string) => {
    try {
      await jobService.delete(id);
      message.success('Job deleted successfully');
      loadJobs();
    } catch (error) {
      message.error('Failed to delete job');
    }
  };

  const handleViewDetails = (job: Job) => {
    setSelectedJob(job);
    setDetailDrawerVisible(true);
  };

  const handleViewLogs = async (job: Job) => {
    setSelectedJob(job);
    setLogsDrawerVisible(true);
    try {
      const response = await jobService.getLogs(job.id);
      setLogs(response.logs || 'No logs available');
    } catch (error) {
      setLogs('Failed to load logs');
    }
  };

  const columns: ColumnsType<Job> = [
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
      title: 'Type',
      dataIndex: 'type',
      key: 'type',
      render: (type: string) => {
        const typeColors: Record<string, string> = {
          training: 'blue',
          inference: 'green',
          notebook: 'purple',
          batch: 'orange',
        };
        return <Tag color={typeColors[type] || 'default'}>{type}</Tag>;
      },
    },
    {
      title: 'Image',
      dataIndex: 'image',
      key: 'image',
      render: (image: string) => (
        <Tooltip title={image}>
          <Text code>{image.split('/').pop()?.substring(0, 20)}...</Text>
        </Tooltip>
      ),
    },
    {
      title: 'GPUs',
      dataIndex: 'gpu_count',
      key: 'gpu_count',
      align: 'center',
    },
    {
      title: 'Priority',
      dataIndex: 'priority',
      key: 'priority',
      align: 'center',
      render: (priority: number) => {
        const color = priority >= 80 ? 'red' : priority >= 50 ? 'orange' : 'default';
        return <Tag color={color}>{priority}</Tag>;
      },
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const statusConfig: Record<string, { color: string; text: string }> = {
          pending: { color: 'default', text: 'Pending' },
          queued: { color: 'processing', text: 'Queued' },
          running: { color: 'processing', text: 'Running' },
          succeeded: { color: 'success', text: 'Succeeded' },
          failed: { color: 'error', text: 'Failed' },
          cancelled: { color: 'warning', text: 'Cancelled' },
        };
        const config = statusConfig[status] || { color: 'default', text: status };
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: 'Created',
      dataIndex: 'created_at',
      key: 'created_at',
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
          <Tooltip title="View Details">
            <Button
              type="link"
              size="small"
              icon={<EyeOutlined />}
              onClick={() => handleViewDetails(record)}
            />
          </Tooltip>
          <Tooltip title="View Logs">
            <Button
              type="link"
              size="small"
              icon={<FileTextOutlined />}
              onClick={() => handleViewLogs(record)}
              disabled={!record.pod_name}
            />
          </Tooltip>
          {(record.status === 'running' || record.status === 'queued') && (
            <Tooltip title="Cancel Job">
              <Popconfirm
                title="Are you sure you want to cancel this job?"
                onConfirm={() => handleCancelJob(record.id)}
              >
                <Button
                  type="link"
                  size="small"
                  icon={<StopOutlined />}
                  danger
                />
              </Popconfirm>
            </Tooltip>
          )}
          {(record.status === 'succeeded' || record.status === 'failed' || record.status === 'cancelled') && (
            <Tooltip title="Delete Job">
              <Popconfirm
                title="Are you sure you want to delete this job?"
                onConfirm={() => handleDeleteJob(record.id)}
              >
                <Button
                  type="link"
                  size="small"
                  icon={<DeleteOutlined />}
                  danger
                />
              </Popconfirm>
            </Tooltip>
          )}
        </Space>
      ),
    },
  ];

  const workflowColumns: ColumnsType<Workflow> = [
    {
      title: '工作流名称',
      dataIndex: 'name',
      key: 'name',
      render: (name: string) => (
        <Space>
          <ApartmentOutlined />
          <Text strong>{name}</Text>
        </Space>
      ),
    },
    {
      title: 'Argo工作流',
      dataIndex: 'argo_workflow_name',
      key: 'argo_workflow_name',
      render: (name: string) => <Text code>{name}</Text>,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const statusConfig: Record<string, { color: string; icon: any; text: string }> = {
          pending: { color: 'default', icon: <SyncOutlined />, text: '等待中' },
          running: { color: 'processing', icon: <PlayCircleOutlined spin />, text: '运行中' },
          succeeded: { color: 'success', icon: <CheckCircleOutlined />, text: '成功' },
          failed: { color: 'error', icon: <CloseCircleOutlined />, text: '失败' },
          error: { color: 'error', icon: <CloseCircleOutlined />, text: '错误' },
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
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => (
        <Tooltip title={dayjs(date).format('YYYY-MM-DD HH:mm:ss')}>
          {dayjs(date).fromNow()}
        </Tooltip>
      ),
    },
    {
      title: '操作',
      key: 'actions',
      width: 200,
      render: (_, record) => {
        const isRunning = record.status === 'running';
        const isPending = record.status === 'pending';
        const isFailed = record.status === 'failed' || record.status === 'error';
        const isCompleted = record.status === 'succeeded' || isFailed;

        return (
          <Space size="small" wrap>
            {/* 查看DAG - 所有状态都可查看 */}
            <Tooltip title="查看工作流DAG">
              <Button
                type="default"
                size="small"
                icon={<ApartmentOutlined />}
                onClick={() => {
                  window.open(`/dashboard/workflows/${record.id}/dag`, '_blank');
                }}
              />
            </Tooltip>

            {/* 查看详情 - 所有状态都可查看 */}
            <Tooltip title="查看工作流详情">
              <Button
                type="default"
                size="small"
                icon={<EyeOutlined />}
                onClick={() => {
                  // TODO: 实现详情查看功能
                  message.info('详情查看功能开发中');
                }}
              />
            </Tooltip>

            {/* 停止 - 只有运行中或等待中可以停止 */}
            {(isRunning || isPending) && (
              <Popconfirm
                title="确定要停止这个工作流吗？"
                description="停止后可以重新运行"
                onConfirm={() => handleStopWorkflow(record.id)}
                okText="确定"
                cancelText="取消"
              >
                <Tooltip title="停止工作流">
                  <Button
                    type="default"
                    size="small"
                    icon={<StopOutlined />}
                    danger
                  />
                </Tooltip>
              </Popconfirm>
            )}

            {/* 重试 - 只有失败的可以重试 */}
            {isFailed && (
              <Tooltip title="重新运行工作流">
                <Button
                  type="primary"
                  size="small"
                  icon={<SyncOutlined />}
                  onClick={() => handleRetryWorkflow(record.id)}
                />
              </Tooltip>
            )}

            {/* 删除 - 只有完成（成功或失败）的可以删除 */}
            {isCompleted && (
              <Popconfirm
                title="确定要删除这个工作流吗？"
                description="删除后无法恢复"
                onConfirm={() => handleDeleteWorkflow(record.id)}
                okText="确定"
                cancelText="取消"
              >
                <Tooltip title="删除工作流">
                  <Button
                    type="default"
                    size="small"
                    icon={<DeleteOutlined />}
                    danger
                  />
                </Tooltip>
              </Popconfirm>
            )}
          </Space>
        );
      },
    },
  ];

  return (
    <>
      {/* Tab Navigation */}
      <Card
        style={{
          background: '#fff',
          borderRadius: '8px',
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
          marginBottom: '24px',
        }}
        bodyStyle={{ padding: '24px' }}
      >
        <div style={{ marginBottom: '24px', borderBottom: '2px solid #f0f0f0', paddingBottom: '16px' }}>
          <Space size={12} wrap>
            <Button
              type={activeTab === 'jobs' ? 'primary' : 'default'}
              size="large"
              icon={<UnorderedListOutlined />}
              onClick={() => setActiveTab('jobs')}
              style={{
                borderRadius: '6px',
                height: '40px',
                paddingLeft: '20px',
                paddingRight: '20px',
                fontSize: '14px',
                fontWeight: activeTab === 'jobs' ? 500 : 400,
              }}
            >
              任务列表
            </Button>
            <Button
              type={activeTab === 'workflows' ? 'primary' : 'default'}
              size="large"
              icon={<ApartmentOutlined />}
              onClick={() => setActiveTab('workflows')}
              style={{
                borderRadius: '6px',
                height: '40px',
                paddingLeft: '20px',
                paddingRight: '20px',
                fontSize: '14px',
                fontWeight: activeTab === 'workflows' ? 500 : 400,
              }}
            >
              工作流状态
            </Button>
          </Space>
        </div>

        {/* Tab Content */}
        <div>
          {/* Jobs Tab */}
          {activeTab === 'jobs' && (
            <div>
              <div style={{ marginBottom: 24 }}>
                <Space style={{ width: '100%', justifyContent: 'space-between' }}>
                  <Title level={3} style={{ margin: 0 }}>任务管理</Title>
                  <Space>
                    <Button icon={<ReloadOutlined />} onClick={loadJobs}>
                      刷新
                    </Button>
                    <Button
                      type="primary"
                      icon={<PlusOutlined />}
                      onClick={() => setCreateModalVisible(true)}
                    >
                      创建任务
                    </Button>
                  </Space>
                </Space>
              </div>

              <Table
                columns={columns}
                dataSource={jobs}
                rowKey="id"
                loading={loading}
                pagination={{
                  current: page,
                  pageSize,
                  total,
                  onChange: (newPage, newPageSize) => {
                    setPage(newPage);
                    setPageSize(newPageSize || 10);
                  },
                  showSizeChanger: true,
                  showTotal: (total) => `共 ${total} 个任务`,
                }}
              />
            </div>
          )}

          {/* Workflows Tab */}
          {activeTab === 'workflows' && (
            <div>
              {/* Workflow Stats Cards */}
              <Row gutter={[16, 16]} style={{ marginBottom: '24px' }}>
                <Col xs={24} sm={12} lg={6}>
                  <Card
                    style={{
                      background: '#fff',
                      borderRadius: '8px',
                      boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
                      border: '1px solid #f0f0f0',
                    }}
                    bodyStyle={{ padding: '16px' }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                      <div>
                        <Text type="secondary" style={{ fontSize: 12 }}>总工作流</Text>
                        <div style={{ fontSize: 24, fontWeight: 600, marginTop: 8 }}>{workflowStats.total}</div>
                      </div>
                      <ApartmentOutlined style={{ fontSize: 24, color: '#1890ff' }} />
                    </div>
                  </Card>
                </Col>

                <Col xs={24} sm={12} lg={6}>
                  <Card
                    style={{
                      background: '#fff',
                      borderRadius: '8px',
                      boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
                      border: '1px solid #f0f0f0',
                    }}
                    bodyStyle={{ padding: '16px' }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                      <div>
                        <Text type="secondary" style={{ fontSize: 12 }}>运行中</Text>
                        <div style={{ fontSize: 24, fontWeight: 600, marginTop: 8, color: '#722ed1' }}>{workflowStats.running}</div>
                      </div>
                      <PlayCircleOutlined style={{ fontSize: 24, color: '#722ed1' }} />
                    </div>
                  </Card>
                </Col>

                <Col xs={24} sm={12} lg={6}>
                  <Card
                    style={{
                      background: '#fff',
                      borderRadius: '8px',
                      boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
                      border: '1px solid #f0f0f0',
                    }}
                    bodyStyle={{ padding: '16px' }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                      <div>
                        <Text type="secondary" style={{ fontSize: 12 }}>成功</Text>
                        <div style={{ fontSize: 24, fontWeight: 600, marginTop: 8, color: '#52c41a' }}>{workflowStats.succeeded}</div>
                      </div>
                      <CheckCircleOutlined style={{ fontSize: 24, color: '#52c41a' }} />
                    </div>
                  </Card>
                </Col>

                <Col xs={24} sm={12} lg={6}>
                  <Card
                    style={{
                      background: '#fff',
                      borderRadius: '8px',
                      boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
                      border: '1px solid #f0f0f0',
                    }}
                    bodyStyle={{ padding: '16px' }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                      <div>
                        <Text type="secondary" style={{ fontSize: 12 }}>失败</Text>
                        <div style={{ fontSize: 24, fontWeight: 600, marginTop: 8, color: '#ff4d4f' }}>{workflowStats.failed}</div>
                      </div>
                      <CloseCircleOutlined style={{ fontSize: 24, color: '#ff4d4f' }} />
                    </div>
                  </Card>
                </Col>
              </Row>

              {/* Workflows Table */}
              <div style={{ marginBottom: 16 }}>
                <Space style={{ width: '100%', justifyContent: 'space-between' }}>
                  <Title level={3} style={{ margin: 0 }}>工作流列表</Title>
                  <Button icon={<ReloadOutlined />} onClick={loadWorkflows}>
                    刷新
                  </Button>
                </Space>
              </div>

              <Table
                columns={workflowColumns}
                dataSource={workflows}
                rowKey="id"
                loading={workflowsLoading}
                pagination={{
                  current: workflowsPage,
                  pageSize: workflowsPageSize,
                  total: workflowsTotal,
                  onChange: (newPage, newPageSize) => {
                    setWorkflowsPage(newPage);
                    setWorkflowsPageSize(newPageSize || 10);
                  },
                  showSizeChanger: true,
                  showTotal: (total) => `共 ${total} 个工作流`,
                }}
              />
            </div>
          )}
        </div>
      </Card>

      {/* Create Job Modal */}
      <Modal
        title="Create Job"
        open={createModalVisible}
        onCancel={() => {
          setCreateModalVisible(false);
          form.resetFields();
        }}
        footer={null}
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleCreateJob}
        >
          <Form.Item
            name="name"
            label="Job Name"
            rules={[{ required: true, message: 'Please enter job name' }]}
          >
            <Input placeholder="my-training-job" />
          </Form.Item>

          <Form.Item
            name="type"
            label="Job Type"
            rules={[{ required: true, message: 'Please select job type' }]}
          >
            <Select placeholder="Select job type">
              <Select.Option value="training">Training</Select.Option>
              <Select.Option value="inference">Inference</Select.Option>
              <Select.Option value="notebook">Notebook</Select.Option>
              <Select.Option value="batch">Batch</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item
            name="image"
            label="Docker Image"
            rules={[{ required: true, message: 'Please enter docker image' }]}
          >
            <Select
              mode="tags"
              maxCount={1}
              placeholder="Select preset image or enter custom image address"
              showSearch
              filterOption={false}
              options={[
                { label: 'PyTorch 2.0 CUDA', value: 'pytorch/pytorch:2.0.0-cuda11.7-cudnn8-runtime' },
                { label: 'PyTorch 2.1 CUDA', value: 'pytorch/pytorch:2.1.0-cuda11.8-cudnn8-runtime' },
                { label: 'TensorFlow 2.13 GPU', value: 'tensorflow/tensorflow:2.13.0-gpu' },
                { label: 'TensorFlow 2.15 GPU', value: 'tensorflow/tensorflow:2.15.0-gpu' },
                { label: 'Python 3.10', value: 'python:3.10' },
                { label: 'Python 3.11', value: 'python:3.11' },
                { label: 'NVIDIA CUDA 11.8', value: 'nvidia/cuda:11.8.0-devel-ubuntu22.04' },
                { label: 'NVIDIA CUDA 12.2', value: 'nvidia/cuda:12.2.0-devel-ubuntu22.04' },
              ]}
              style={{ width: '100%' }}
            />
          </Form.Item>

          <Form.Item
            name="command"
            label="Command (optional)"
          >
            <Input placeholder="python train.py --epochs 100" />
          </Form.Item>

          <Form.Item
            name="gpu_count"
            label="GPU Count"
            rules={[{ required: true, message: 'Please enter GPU count' }]}
            initialValue={1}
          >
            <InputNumber min={1} max={8} style={{ width: '100%' }} />
          </Form.Item>

          <Form.Item
            name="priority"
            label="Priority (0-100)"
            initialValue={50}
          >
            <InputNumber min={0} max={100} style={{ width: '100%' }} />
          </Form.Item>

          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit">
                Create Job
              </Button>
              <Button onClick={() => {
                setCreateModalVisible(false);
                form.resetFields();
              }}>
                Cancel
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      {/* Job Details Drawer */}
      <Drawer
        title="Job Details"
        open={detailDrawerVisible}
        onClose={() => setDetailDrawerVisible(false)}
        width={600}
      >
        {selectedJob && (
          <Descriptions column={1} bordered>
            <Descriptions.Item label="Name">{selectedJob.name}</Descriptions.Item>
            <Descriptions.Item label="Type">
              <Tag>{selectedJob.type}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Image">
              <Text code>{selectedJob.image}</Text>
            </Descriptions.Item>
            {selectedJob.command && (
              <Descriptions.Item label="Command">
                <Paragraph code copyable>{selectedJob.command.join(' ')}</Paragraph>
              </Descriptions.Item>
            )}
            <Descriptions.Item label="GPU Count">{selectedJob.gpu_count}</Descriptions.Item>
            <Descriptions.Item label="Priority">{selectedJob.priority}</Descriptions.Item>
            <Descriptions.Item label="Status">
              <Tag>{selectedJob.status}</Tag>
            </Descriptions.Item>
            {selectedJob.pod_name && (
              <Descriptions.Item label="Pod Name">
                <Text code>{selectedJob.pod_name}</Text>
              </Descriptions.Item>
            )}
            <Descriptions.Item label="Created">
              {dayjs(selectedJob.created_at).format('YYYY-MM-DD HH:mm:ss')}
            </Descriptions.Item>
            {selectedJob.started_at && (
              <Descriptions.Item label="Started">
                {dayjs(selectedJob.started_at).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
            )}
            {selectedJob.completed_at && (
              <Descriptions.Item label="Completed">
                {dayjs(selectedJob.completed_at).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
            )}
          </Descriptions>
        )}
      </Drawer>

      {/* Job Logs Drawer */}
      <Drawer
        title={`Logs: ${selectedJob?.name}`}
        open={logsDrawerVisible}
        onClose={() => setLogsDrawerVisible(false)}
        width={800}
      >
        <div style={{
          backgroundColor: '#1e1e1e',
          color: '#d4d4d4',
          padding: 16,
          borderRadius: 4,
          fontFamily: 'monospace',
          fontSize: 12,
          height: 'calc(100vh - 120px)',
          overflow: 'auto',
        }}>
          <pre style={{ margin: 0, whiteSpace: 'pre-wrap' }}>{logs}</pre>
        </div>
      </Drawer>
    </>
  );
}

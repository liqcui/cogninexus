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
} from 'antd';
import {
  PlusOutlined,
  RocketOutlined,
  DeleteOutlined,
  StopOutlined,
  EyeOutlined,
  ReloadOutlined,
  FileTextOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import DashboardLayout from '@/components/DashboardLayout';
import { jobService } from '@/services';
import type { Job, CreateJobForm } from '@/types';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(relativeTime);

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

export default function JobsPage() {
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

  useEffect(() => {
    loadJobs();
  }, [page, pageSize]);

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

  return (
    <DashboardLayout>
      <div style={{ marginBottom: 24 }}>
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Title level={2} style={{ margin: 0 }}>Jobs</Title>
          <Space>
            <Button icon={<ReloadOutlined />} onClick={loadJobs}>
              Refresh
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setCreateModalVisible(true)}
            >
              Create Job
            </Button>
          </Space>
        </Space>
      </div>

      <Card>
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
            showTotal: (total) => `Total ${total} jobs`,
          }}
        />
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
            <Input placeholder="pytorch/pytorch:2.0.0-cuda11.7-cudnn8-runtime" />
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
    </DashboardLayout>
  );
}

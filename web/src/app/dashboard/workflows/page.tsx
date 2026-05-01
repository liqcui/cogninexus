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
  message,
  Typography,
  Drawer,
  Descriptions,
  Tooltip,
  Popconfirm,
  Row,
  Col,
  Statistic,
} from 'antd';
import {
  PlusOutlined,
  ApartmentOutlined,
  DeleteOutlined,
  StopOutlined,
  EyeOutlined,
  ReloadOutlined,
  SyncOutlined,
  PlayCircleOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import DashboardLayout from '@/components/DashboardLayout';
import WorkflowDAG from '@/components/WorkflowDAG';
import { workflowService } from '@/services';
import type { Workflow } from '@/types';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(relativeTime);

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

export default function WorkflowsPage() {
  const [loading, setLoading] = useState(false);
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [templates, setTemplates] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [createModalVisible, setCreateModalVisible] = useState(false);
  const [detailDrawerVisible, setDetailDrawerVisible] = useState(false);
  const [dagDrawerVisible, setDagDrawerVisible] = useState(false);
  const [selectedWorkflow, setSelectedWorkflow] = useState<Workflow | null>(null);
  const [dagData, setDagData] = useState<any>(null);
  const [dagLoading, setDagLoading] = useState(false);
  const [stats, setStats] = useState({
    total: 0,
    running: 0,
    succeeded: 0,
    failed: 0,
  });
  const [form] = Form.useForm();

  useEffect(() => {
    loadWorkflows();
    loadTemplates();
    loadStats();
  }, [page, pageSize]);

  const loadWorkflows = async () => {
    setLoading(true);
    try {
      const response = await workflowService.list({
        limit: pageSize,
        offset: (page - 1) * pageSize,
      });
      setWorkflows(response.data || []);
      setTotal(response.total || 0);
    } catch (error) {
      console.error('Failed to load workflows:', error);
      message.error('Failed to load workflows');
    } finally {
      setLoading(false);
    }
  };

  const loadTemplates = async () => {
    try {
      const response = await workflowService.listTemplates({ limit: 100 });
      setTemplates(response.data || []);
    } catch (error) {
      console.error('Failed to load templates:', error);
    }
  };

  const loadStats = async () => {
    try {
      const response = await workflowService.getStatistics();
      setStats({
        total: response.total_workflows || 0,
        running: response.running_workflows || 0,
        succeeded: response.succeeded_workflows || 0,
        failed: response.failed_workflows || 0,
      });
    } catch (error) {
      console.error('Failed to load stats:', error);
    }
  };

  const handleCreateWorkflow = async (values: any) => {
    try {
      await workflowService.create(values);
      message.success('Workflow created successfully');
      setCreateModalVisible(false);
      form.resetFields();
      loadWorkflows();
      loadStats();
    } catch (error: any) {
      message.error(error.response?.data?.error || 'Failed to create workflow');
    }
  };

  const handleStopWorkflow = async (id: string) => {
    try {
      await workflowService.stop(id);
      message.success('Workflow stopped successfully');
      loadWorkflows();
      loadStats();
    } catch (error) {
      message.error('Failed to stop workflow');
    }
  };

  const handleRetryWorkflow = async (id: string) => {
    try {
      await workflowService.retry(id);
      message.success('Workflow retry initiated');
      loadWorkflows();
      loadStats();
    } catch (error) {
      message.error('Failed to retry workflow');
    }
  };

  const handleDeleteWorkflow = async (id: string) => {
    try {
      await workflowService.delete(id);
      message.success('Workflow deleted successfully');
      loadWorkflows();
      loadStats();
    } catch (error) {
      message.error('Failed to delete workflow');
    }
  };

  const handleViewDetails = (workflow: Workflow) => {
    setSelectedWorkflow(workflow);
    setDetailDrawerVisible(true);
  };

  const handleViewDAG = async (workflow: Workflow) => {
    setSelectedWorkflow(workflow);
    setDagDrawerVisible(true);
    setDagLoading(true);
    setDagData(null);
    try {
      const response = await workflowService.getDAG(workflow.id);
      setDagData(response);
    } catch (error) {
      message.error('Failed to load workflow DAG');
    } finally {
      setDagLoading(false);
    }
  };

  const columns: ColumnsType<Workflow> = [
    {
      title: 'Workflow Name',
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
      title: 'Argo Workflow',
      dataIndex: 'argo_workflow_name',
      key: 'argo_workflow_name',
      render: (name: string) => <Text code>{name}</Text>,
    },
    {
      title: 'Namespace',
      dataIndex: 'argo_namespace',
      key: 'argo_namespace',
      render: (ns: string) => <Tag>{ns}</Tag>,
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => {
        const statusConfig: Record<string, { color: string; icon: any; text: string }> = {
          pending: { color: 'default', icon: <SyncOutlined />, text: 'Pending' },
          running: { color: 'processing', icon: <PlayCircleOutlined spin />, text: 'Running' },
          succeeded: { color: 'success', icon: <CheckCircleOutlined />, text: 'Succeeded' },
          failed: { color: 'error', icon: <CloseCircleOutlined />, text: 'Failed' },
          error: { color: 'error', icon: <CloseCircleOutlined />, text: 'Error' },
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
          <Tooltip title="View DAG">
            <Button
              type="link"
              size="small"
              icon={<ApartmentOutlined />}
              onClick={() => handleViewDAG(record)}
            />
          </Tooltip>
          {record.status === 'running' && (
            <Tooltip title="Stop Workflow">
              <Popconfirm
                title="Are you sure you want to stop this workflow?"
                onConfirm={() => handleStopWorkflow(record.id)}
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
          {record.status === 'failed' && (
            <Tooltip title="Retry Workflow">
              <Button
                type="link"
                size="small"
                icon={<SyncOutlined />}
                onClick={() => handleRetryWorkflow(record.id)}
              />
            </Tooltip>
          )}
          {(record.status === 'succeeded' || record.status === 'failed') && (
            <Tooltip title="Delete Workflow">
              <Popconfirm
                title="Are you sure you want to delete this workflow?"
                onConfirm={() => handleDeleteWorkflow(record.id)}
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
          <Title level={2} style={{ margin: 0 }}>Workflows</Title>
          <Space>
            <Button icon={<ReloadOutlined />} onClick={loadWorkflows}>
              Refresh
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setCreateModalVisible(true)}
            >
              Create Workflow
            </Button>
          </Space>
        </Space>
      </div>

      {/* Statistics Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total Workflows"
              value={stats.total}
              prefix={<ApartmentOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Running"
              value={stats.running}
              prefix={<PlayCircleOutlined />}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Succeeded"
              value={stats.succeeded}
              prefix={<CheckCircleOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Failed"
              value={stats.failed}
              prefix={<CloseCircleOutlined />}
              valueStyle={{ color: '#ff4d4f' }}
            />
          </Card>
        </Col>
      </Row>

      <Card>
        <Table
          columns={columns}
          dataSource={workflows}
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
            showTotal: (total) => `Total ${total} workflows`,
          }}
        />
      </Card>

      {/* Create Workflow Modal */}
      <Modal
        title="Create Workflow"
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
          onFinish={handleCreateWorkflow}
        >
          <Form.Item
            name="name"
            label="Workflow Name"
            rules={[{ required: true, message: 'Please enter workflow name' }]}
          >
            <Input placeholder="my-ml-pipeline" />
          </Form.Item>

          <Form.Item
            name="template_id"
            label="Template (Optional)"
          >
            <Select
              placeholder="Select a template"
              allowClear
              showSearch
              optionFilterProp="children"
            >
              {templates.map((template) => (
                <Select.Option key={template.id} value={template.id}>
                  {template.name}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>

          <Form.Item
            name="parameters"
            label="Parameters (JSON)"
          >
            <TextArea
              rows={6}
              placeholder='{"epochs": 100, "batch_size": 32}'
            />
          </Form.Item>

          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit">
                Create Workflow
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

      {/* Workflow Details Drawer */}
      <Drawer
        title="Workflow Details"
        open={detailDrawerVisible}
        onClose={() => setDetailDrawerVisible(false)}
        width={600}
      >
        {selectedWorkflow && (
          <Descriptions column={1} bordered>
            <Descriptions.Item label="Name">{selectedWorkflow.name}</Descriptions.Item>
            <Descriptions.Item label="Argo Workflow">
              <Text code>{selectedWorkflow.argo_workflow_name}</Text>
            </Descriptions.Item>
            <Descriptions.Item label="Namespace">
              <Tag>{selectedWorkflow.argo_namespace}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Status">
              <Tag>{selectedWorkflow.status}</Tag>
            </Descriptions.Item>
            <Descriptions.Item label="Created">
              {dayjs(selectedWorkflow.created_at).format('YYYY-MM-DD HH:mm:ss')}
            </Descriptions.Item>
            <Descriptions.Item label="Updated">
              {dayjs(selectedWorkflow.updated_at).format('YYYY-MM-DD HH:mm:ss')}
            </Descriptions.Item>
            {selectedWorkflow.spec && (
              <Descriptions.Item label="Specification">
                <Paragraph>
                  <pre style={{ maxHeight: 400, overflow: 'auto' }}>
                    {JSON.stringify(selectedWorkflow.spec, null, 2)}
                  </pre>
                </Paragraph>
              </Descriptions.Item>
            )}
          </Descriptions>
        )}
      </Drawer>

      {/* DAG Visualization Drawer */}
      <Drawer
        title={`Workflow DAG: ${selectedWorkflow?.name}`}
        open={dagDrawerVisible}
        onClose={() => setDagDrawerVisible(false)}
        width="90%"
        styles={{ body: { padding: 0 } }}
      >
        <WorkflowDAG
          workflowId={selectedWorkflow?.id || ''}
          dagData={dagData}
          loading={dagLoading}
          direction="TB"
        />
      </Drawer>
    </DashboardLayout>
  );
}

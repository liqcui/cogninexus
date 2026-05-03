'use client';

import { useEffect, useState } from 'react';
import { Card, Table, Button, Space, Tag, Typography, message, Modal, Empty, Tabs, Form, Input, Select, DatePicker, Row, Col } from 'antd';
import {
  FileTextOutlined,
  DownloadOutlined,
  EyeOutlined,
  ReloadOutlined,
  FilePdfOutlined,
  FileMarkdownOutlined,
  FileOutlined,
  PlusOutlined,
  SettingOutlined,
  SearchOutlined,
  ClockCircleOutlined,
  FilterOutlined,
  SwapOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import dayjs from 'dayjs';

const { Text, Paragraph } = Typography;
const { TabPane } = Tabs;
const { RangePicker } = DatePicker;

interface Report {
  key: string;
  id: string;
  workflowId: string;
  workflowName: string;
  type: string;
  status: string;
  createdAt: string;
  size: string;
  formats: string[];
}

interface ReportTemplate {
  key: string;
  name: string;
  description: string;
  type: string;
  sections: string[];
}

export default function ReportsPage() {
  const [loading, setLoading] = useState(false);
  const [reports, setReports] = useState<Report[]>([]);
  const [previewModalVisible, setPreviewModalVisible] = useState(false);
  const [selectedReport, setSelectedReport] = useState<Report | null>(null);
  const [generatorModalVisible, setGeneratorModalVisible] = useState(false);
  const [compareModalVisible, setCompareModalVisible] = useState(false);
  const [selectedReports, setSelectedReports] = useState<string[]>([]);
  const [form] = Form.useForm();

  const [templates, setTemplates] = useState<ReportTemplate[]>([
    {
      key: '1',
      name: 'GPU性能测试报告',
      description: '包含GPU基准测试、吞吐量、延迟等关键指标',
      type: '性能测试',
      sections: ['执行概览', '性能指标', '资源使用', '优化建议'],
    },
    {
      key: '2',
      name: 'AI训练任务报告',
      description: '训练过程监控、损失曲线、准确率变化等',
      type: 'ML训练',
      sections: ['训练概览', '损失分析', '模型评估', '资源消耗'],
    },
    {
      key: '3',
      name: '成本分析报告',
      description: '资源成本、优化建议、预算对比',
      type: '成本分析',
      sections: ['费用概览', '成本分布', '趋势分析', '优化建议'],
    },
  ]);

  useEffect(() => {
    loadReports();
  }, []);

  const loadReports = async () => {
    setLoading(true);
    try {
      const AI_SERVICE_BASE = process.env.NEXT_PUBLIC_AI_SERVICE_URL || 'http://localhost:8093';
      const token = localStorage.getItem('access_token');
      const headers: HeadersInit = {
        'Content-Type': 'application/json',
      };
      if (token) {
        headers['Authorization'] = `Bearer ${token}`;
      }

      const response = await fetch(`${AI_SERVICE_BASE}/api/v1/reports/reports/history`, {
        headers,
      });

      if (response.ok) {
        const data = await response.json();
        setReports(data.reports || []);
      } else {
        // 使用示例数据
        setReports([
          {
            key: '1',
            id: 'report-001',
            workflowId: 'wf-001',
            workflowName: 'GPU基准测试-A100',
            type: '性能测试',
            status: '已生成',
            createdAt: '2026-05-07 14:30:25',
            size: '2.3 MB',
            formats: ['HTML', 'PDF', 'JSON'],
          },
          {
            key: '2',
            id: 'report-002',
            workflowId: 'wf-002',
            workflowName: 'PyTorch训练测试',
            type: 'ML训练',
            status: '已生成',
            createdAt: '2026-05-07 12:15:10',
            size: '4.5 MB',
            formats: ['HTML', 'PDF'],
          },
          {
            key: '3',
            id: 'report-003',
            workflowId: 'wf-003',
            workflowName: '内存带宽测试',
            type: '性能测试',
            status: '已生成',
            createdAt: '2026-05-07 10:45:33',
            size: '1.8 MB',
            formats: ['HTML', 'JSON'],
          },
          {
            key: '4',
            id: 'report-004',
            workflowId: 'wf-004',
            workflowName: '网络IO测试',
            type: '性能测试',
            status: '已生成',
            createdAt: '2026-05-06 16:20:18',
            size: '3.1 MB',
            formats: ['HTML', 'PDF', 'JSON'],
          },
          {
            key: '5',
            id: 'report-005',
            workflowId: 'wf-005',
            workflowName: 'LLM推理性能测试',
            type: 'AI推理',
            status: '已生成',
            createdAt: '2026-05-06 14:05:42',
            size: '5.2 MB',
            formats: ['HTML', 'PDF'],
          },
        ]);
      }
    } catch (error) {
      console.error('Failed to load reports:', error);
      message.error('加载报告列表失败');
    } finally {
      setLoading(false);
    }
  };

  const handleDownload = async (report: Report, format: string) => {
    try {
      const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
      const response = await fetch(
        `${WORKFLOW_API_BASE}/api/v1/workflows/${report.workflowId}/report?format=${format.toLowerCase()}`
      );

      if (response.ok) {
        const blob = await response.blob();
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `${report.workflowName}-report.${format.toLowerCase()}`;
        document.body.appendChild(a);
        a.click();
        window.URL.revokeObjectURL(url);
        document.body.removeChild(a);
        message.success(`${format} 报告下载成功`);
      } else {
        message.warning('报告下载失败，请稍后重试');
      }
    } catch (error) {
      console.error('Failed to download report:', error);
      message.error(`下载失败: ${error}`);
    }
  };

  const handlePreview = (report: Report) => {
    setSelectedReport(report);
    setPreviewModalVisible(true);
  };

  const handleViewReport = (report: Report) => {
    const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
    const reportUrl = `${WORKFLOW_API_BASE}/api/v1/workflows/${report.workflowId}/report?format=html`;
    window.open(reportUrl, '_blank');
  };

  const columns: ColumnsType<Report> = [
    {
      title: '工作流名称',
      dataIndex: 'workflowName',
      key: 'workflowName',
      width: 250,
      render: (name: string, record: Report) => (
        <Space direction="vertical" size={0}>
          <Text strong>{name}</Text>
          <Text type="secondary" style={{ fontSize: 11 }}>
            ID: {record.workflowId}
          </Text>
        </Space>
      ),
    },
    {
      title: '报告类型',
      dataIndex: 'type',
      key: 'type',
      width: 120,
      render: (type: string) => {
        const colorMap: Record<string, string> = {
          '性能测试': 'blue',
          'ML训练': 'green',
          'AI推理': 'purple',
          '稳定性测试': 'orange',
        };
        return <Tag color={colorMap[type] || 'default'}>{type}</Tag>;
      },
    },
    {
      title: '生成时间',
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: 180,
      render: (time: string) => (
        <Space direction="vertical" size={0}>
          <Text>{dayjs(time).format('YYYY-MM-DD')}</Text>
          <Text type="secondary" style={{ fontSize: 11 }}>
            {dayjs(time).format('HH:mm:ss')}
          </Text>
        </Space>
      ),
      sorter: (a, b) => dayjs(a.createdAt).unix() - dayjs(b.createdAt).unix(),
    },
    {
      title: '文件大小',
      dataIndex: 'size',
      key: 'size',
      width: 100,
      render: (size: string) => <Text>{size}</Text>,
    },
    {
      title: '可用格式',
      dataIndex: 'formats',
      key: 'formats',
      width: 180,
      render: (formats: string[]) => (
        <Space size={4} wrap>
          {formats.map((format) => {
            const iconMap: Record<string, any> = {
              'HTML': <FileMarkdownOutlined />,
              'PDF': <FilePdfOutlined />,
              'JSON': <FileOutlined />,
            };
            const colorMap: Record<string, string> = {
              'HTML': 'blue',
              'PDF': 'red',
              'JSON': 'green',
            };
            return (
              <Tag
                key={format}
                icon={iconMap[format]}
                color={colorMap[format]}
                style={{ margin: 0, fontSize: 11 }}
              >
                {format}
              </Tag>
            );
          })}
        </Space>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => (
        <Tag color="success">{status}</Tag>
      ),
    },
    {
      title: '操作',
      key: 'actions',
      width: 200,
      fixed: 'right',
      render: (_, record: Report) => (
        <Space size="small">
          <Button
            type="link"
            size="small"
            icon={<EyeOutlined />}
            onClick={() => handleViewReport(record)}
          >
            查看
          </Button>
          <Button
            type="link"
            size="small"
            icon={<DownloadOutlined />}
            onClick={() => handlePreview(record)}
          >
            下载
          </Button>
        </Space>
      ),
    },
  ];

  return (
    <div style={{ padding: 0 }}>
      <Card
        title={
          <Space>
            <FileTextOutlined style={{ fontSize: 16 }} />
            <Text strong style={{ fontSize: 14 }}>
              测试报告中心
            </Text>
          </Space>
        }
        extra={
          <Space>
            <Text type="secondary" style={{ fontSize: 12 }}>
              共 {reports.length} 份报告
            </Text>
            <Button
              icon={<PlusOutlined />}
              onClick={() => setGeneratorModalVisible(true)}
              size="small"
              type="primary"
            >
              生成报告
            </Button>
            <Button
              icon={<ReloadOutlined />}
              onClick={loadReports}
              loading={loading}
              size="small"
            >
              刷新
            </Button>
          </Space>
        }
        bordered={false}
        style={{
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
        }}
        bodyStyle={{ padding: '16px' }}
      >
        <Tabs defaultActiveKey="all">
          <TabPane
            tab={
              <span>
                <FileTextOutlined /> 所有报告
              </span>
            }
            key="all"
          >
            <div style={{ marginBottom: 12 }}>
              <Space>
                <Input
                  placeholder="搜索报告名称或ID"
                  prefix={<SearchOutlined />}
                  style={{ width: 250 }}
                  size="small"
                />
                <Select
                  placeholder="报告类型"
                  style={{ width: 150 }}
                  size="small"
                  allowClear
                >
                  <Select.Option value="performance">性能测试</Select.Option>
                  <Select.Option value="training">ML训练</Select.Option>
                  <Select.Option value="inference">AI推理</Select.Option>
                  <Select.Option value="stability">稳定性测试</Select.Option>
                </Select>
                <RangePicker size="small" />
                <Button
                  size="small"
                  icon={<SwapOutlined />}
                  disabled={selectedReports.length < 2}
                  onClick={() => setCompareModalVisible(true)}
                >
                  对比报告 ({selectedReports.length})
                </Button>
              </Space>
            </div>
            <Table
              columns={columns}
              dataSource={reports}
              loading={loading}
              rowSelection={{
                selectedRowKeys: selectedReports,
                onChange: (keys) => setSelectedReports(keys as string[]),
              }}
              pagination={{
                pageSize: 10,
                showSizeChanger: true,
                showTotal: (total) => `共 ${total} 份报告`,
              }}
              size="small"
              scroll={{ x: 1200 }}
            />
          </TabPane>

          <TabPane
            tab={
              <span>
                <SettingOutlined /> 报告模板
              </span>
            }
            key="templates"
          >
            <div style={{ marginBottom: 12 }}>
              <Button
                type="primary"
                icon={<PlusOutlined />}
                size="small"
                onClick={() => {
                  message.info('自定义模板功能开发中...');
                }}
              >
                创建模板
              </Button>
            </div>
            <Table
              columns={[
                {
                  title: '模板名称',
                  dataIndex: 'name',
                  key: 'name',
                  width: 200,
                  render: (name: string) => <Text strong>{name}</Text>,
                },
                {
                  title: '描述',
                  dataIndex: 'description',
                  key: 'description',
                  ellipsis: true,
                },
                {
                  title: '类型',
                  dataIndex: 'type',
                  key: 'type',
                  width: 120,
                  render: (type: string) => {
                    const colorMap: Record<string, string> = {
                      '性能测试': 'blue',
                      'ML训练': 'green',
                      '成本分析': 'orange',
                    };
                    return <Tag color={colorMap[type]}>{type}</Tag>;
                  },
                },
                {
                  title: '包含章节',
                  dataIndex: 'sections',
                  key: 'sections',
                  width: 300,
                  render: (sections: string[]) => (
                    <Space size={4} wrap>
                      {sections.map((sec) => (
                        <Tag key={sec} style={{ fontSize: 11 }}>
                          {sec}
                        </Tag>
                      ))}
                    </Space>
                  ),
                },
                {
                  title: '操作',
                  key: 'action',
                  width: 150,
                  render: (_, record: ReportTemplate) => (
                    <Space size="small">
                      <Button
                        type="link"
                        size="small"
                        onClick={() => {
                          form.setFieldsValue({ template: record.key });
                          setGeneratorModalVisible(true);
                        }}
                      >
                        使用模板
                      </Button>
                      <Button type="link" size="small">
                        编辑
                      </Button>
                    </Space>
                  ),
                },
              ]}
              dataSource={templates}
              pagination={false}
              size="small"
            />
          </TabPane>

          <TabPane
            tab={
              <span>
                <ClockCircleOutlined /> 定时报告
              </span>
            }
            key="scheduled"
          >
            <div style={{ marginBottom: 12 }}>
              <Button
                type="primary"
                icon={<PlusOutlined />}
                size="small"
                onClick={() => {
                  message.info('定时报告功能开发中...');
                }}
              >
                添加定时任务
              </Button>
            </div>
            <Table
              columns={[
                {
                  title: '任务名称',
                  dataIndex: 'name',
                  key: 'name',
                  render: (name: string) => <Text strong>{name}</Text>,
                },
                {
                  title: '报告类型',
                  dataIndex: 'type',
                  key: 'type',
                  render: (type: string) => <Tag color="blue">{type}</Tag>,
                },
                {
                  title: '生成频率',
                  dataIndex: 'frequency',
                  key: 'frequency',
                },
                {
                  title: '下次生成时间',
                  dataIndex: 'nextRun',
                  key: 'nextRun',
                },
                {
                  title: '接收人',
                  dataIndex: 'recipients',
                  key: 'recipients',
                  render: (recipients: string[]) => (
                    <Space size={4}>
                      {recipients.map((r) => (
                        <Tag key={r} style={{ fontSize: 11 }}>
                          {r}
                        </Tag>
                      ))}
                    </Space>
                  ),
                },
                {
                  title: '状态',
                  dataIndex: 'status',
                  key: 'status',
                  render: (status: string) => (
                    <Tag color={status === 'active' ? 'success' : 'default'}>
                      {status === 'active' ? '运行中' : '已暂停'}
                    </Tag>
                  ),
                },
                {
                  title: '操作',
                  key: 'action',
                  render: () => (
                    <Space size="small">
                      <Button type="link" size="small">
                        暂停
                      </Button>
                      <Button type="link" size="small">
                        编辑
                      </Button>
                      <Button type="link" size="small" danger>
                        删除
                      </Button>
                    </Space>
                  ),
                },
              ]}
              dataSource={[
                {
                  key: '1',
                  name: '每周GPU性能报告',
                  type: '性能测试',
                  frequency: '每周一 09:00',
                  nextRun: '2026-05-12 09:00',
                  recipients: ['admin@example.com', 'ops@example.com'],
                  status: 'active',
                },
                {
                  key: '2',
                  name: '月度成本分析',
                  type: '成本分析',
                  frequency: '每月1日 10:00',
                  nextRun: '2026-06-01 10:00',
                  recipients: ['finance@example.com'],
                  status: 'active',
                },
              ]}
              pagination={false}
              size="small"
            />
          </TabPane>
        </Tabs>
      </Card>

      {/* 报告生成器Modal */}
      <Modal
        title={
          <Space>
            <PlusOutlined />
            生成新报告
          </Space>
        }
        open={generatorModalVisible}
        onOk={() => {
          form.validateFields().then((values) => {
            console.log('Generate report with:', values);
            message.success('报告生成任务已提交，请稍后查看');
            setGeneratorModalVisible(false);
            form.resetFields();
          });
        }}
        onCancel={() => {
          setGeneratorModalVisible(false);
          form.resetFields();
        }}
        width={600}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="template"
            label="选择模板"
            rules={[{ required: true, message: '请选择报告模板' }]}
          >
            <Select placeholder="选择报告模板">
              {templates.map((t) => (
                <Select.Option key={t.key} value={t.key}>
                  {t.name} - {t.description}
                </Select.Option>
              ))}
            </Select>
          </Form.Item>
          <Form.Item
            name="workflowId"
            label="关联工作流"
            rules={[{ required: true, message: '请选择工作流' }]}
          >
            <Select placeholder="选择要生成报告的工作流">
              <Select.Option value="wf-001">GPU基准测试-A100</Select.Option>
              <Select.Option value="wf-002">PyTorch训练测试</Select.Option>
              <Select.Option value="wf-003">内存带宽测试</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item
            name="name"
            label="报告名称"
            rules={[{ required: true, message: '请输入报告名称' }]}
          >
            <Input placeholder="例如：Q2 GPU性能评估报告" />
          </Form.Item>
          <Form.Item
            name="formats"
            label="生成格式"
            initialValue={['HTML', 'PDF']}
            rules={[{ required: true, message: '请选择至少一种格式' }]}
          >
            <Select mode="multiple">
              <Select.Option value="HTML">HTML</Select.Option>
              <Select.Option value="PDF">PDF</Select.Option>
              <Select.Option value="JSON">JSON</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item name="sections" label="包含章节" initialValue={[]}>
            <Select mode="multiple" placeholder="默认包含所有章节">
              <Select.Option value="overview">执行概览</Select.Option>
              <Select.Option value="metrics">性能指标</Select.Option>
              <Select.Option value="resources">资源使用</Select.Option>
              <Select.Option value="optimization">优化建议</Select.Option>
              <Select.Option value="comparison">历史对比</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      {/* 报告对比Modal */}
      <Modal
        title={
          <Space>
            <SwapOutlined />
            报告对比
          </Space>
        }
        open={compareModalVisible}
        onCancel={() => setCompareModalVisible(false)}
        footer={null}
        width={900}
      >
        <Row gutter={16}>
          {selectedReports.slice(0, 2).map((reportId) => {
            const report = reports.find((r) => r.key === reportId);
            return (
              <Col key={reportId} span={12}>
                <Card size="small" title={report?.workflowName} bordered={false} style={{ background: '#fafafa' }}>
                  <Space direction="vertical" size={12} style={{ width: '100%' }}>
                    <div>
                      <Text type="secondary" style={{ fontSize: 12 }}>报告类型</Text>
                      <div><Tag color="blue">{report?.type}</Tag></div>
                    </div>
                    <div>
                      <Text type="secondary" style={{ fontSize: 12 }}>生成时间</Text>
                      <div><Text>{report?.createdAt}</Text></div>
                    </div>
                    <div>
                      <Text type="secondary" style={{ fontSize: 12 }}>文件大小</Text>
                      <div><Text>{report?.size}</Text></div>
                    </div>
                    <div>
                      <Text type="secondary" style={{ fontSize: 12 }}>关键指标</Text>
                      <div>
                        <Space direction="vertical" size={4} style={{ width: '100%' }}>
                          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                            <Text>吞吐量</Text>
                            <Text strong>1,234 ops/s</Text>
                          </div>
                          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                            <Text>延迟</Text>
                            <Text strong>25.6 ms</Text>
                          </div>
                          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                            <Text>GPU利用率</Text>
                            <Text strong>78.5%</Text>
                          </div>
                        </Space>
                      </div>
                    </div>
                  </Space>
                </Card>
              </Col>
            );
          })}
        </Row>
        {selectedReports.length >= 2 && (
          <div style={{ marginTop: 16, textAlign: 'center' }}>
            <Button type="primary">
              生成对比报告
            </Button>
          </div>
        )}
      </Modal>

      {/* 下载格式选择模态框 */}
      <Modal
        title={
          <Space>
            <DownloadOutlined />
            下载报告
          </Space>
        }
        open={previewModalVisible}
        onCancel={() => {
          setPreviewModalVisible(false);
          setSelectedReport(null);
        }}
        footer={null}
        width={500}
      >
        {selectedReport && (
          <div>
            <Paragraph>
              <Text strong>工作流：</Text>
              {selectedReport.workflowName}
            </Paragraph>
            <Paragraph>
              <Text strong>生成时间：</Text>
              {selectedReport.createdAt}
            </Paragraph>
            <Paragraph>
              <Text strong>文件大小：</Text>
              {selectedReport.size}
            </Paragraph>

            <div style={{ marginTop: 24 }}>
              <Text strong style={{ marginBottom: 12, display: 'block' }}>
                选择下载格式：
              </Text>
              <Space direction="vertical" style={{ width: '100%' }} size={12}>
                {selectedReport.formats.map((format) => {
                  const descriptions: Record<string, string> = {
                    'HTML': '在浏览器中查看，支持交互式图表',
                    'PDF': '适合打印和分享，固定格式',
                    'JSON': '原始数据，适合程序处理',
                  };
                  const icons: Record<string, any> = {
                    'HTML': <FileMarkdownOutlined style={{ fontSize: 20 }} />,
                    'PDF': <FilePdfOutlined style={{ fontSize: 20 }} />,
                    'JSON': <FileOutlined style={{ fontSize: 20 }} />,
                  };

                  return (
                    <Card
                      key={format}
                      hoverable
                      size="small"
                      style={{ cursor: 'pointer' }}
                      onClick={() => {
                        handleDownload(selectedReport, format);
                        setPreviewModalVisible(false);
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
                        <div style={{ color: '#1890ff' }}>
                          {icons[format]}
                        </div>
                        <div style={{ flex: 1 }}>
                          <div>
                            <Text strong>{format}</Text>
                          </div>
                          <div>
                            <Text type="secondary" style={{ fontSize: 12 }}>
                              {descriptions[format]}
                            </Text>
                          </div>
                        </div>
                        <DownloadOutlined style={{ color: '#1890ff' }} />
                      </div>
                    </Card>
                  );
                })}
              </Space>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}

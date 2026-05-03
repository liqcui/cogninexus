'use client';

import { useEffect, useState, useRef } from 'react';
import { Card, Row, Col, Typography, Statistic, Progress, Tag, Space, Table, Button, Modal, Form, Input, Select, InputNumber, message, Tabs, Badge } from 'antd';
import {
  CheckCircleOutlined,
  WarningOutlined,
  ClockCircleOutlined,
  ThunderboltOutlined,
  BellOutlined,
  SettingOutlined,
  HistoryOutlined,
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  ExportOutlined,
} from '@ant-design/icons';
import ReactEChartsCore from 'echarts-for-react/lib/core';
import * as echarts from 'echarts/core';
import { LineChart } from 'echarts/charts';
import {
  GridComponent,
  TooltipComponent,
  TitleComponent,
  LegendComponent,
} from 'echarts/components';
import { CanvasRenderer } from 'echarts/renderers';

// Register ECharts components
echarts.use([
  LineChart,
  GridComponent,
  TooltipComponent,
  TitleComponent,
  LegendComponent,
  CanvasRenderer,
]);

const { Text } = Typography;
const { TabPane } = Tabs;

interface AlertRule {
  key: string;
  name: string;
  metric: string;
  condition: string;
  threshold: number;
  severity: string;
  enabled: boolean;
  notifyChannels: string[];
}

interface AlertHistory {
  key: string;
  timestamp: string;
  rule: string;
  severity: string;
  message: string;
  status: string;
  acknowledgedBy?: string;
}

export default function MonitoringPage() {
  const [stats, setStats] = useState({
    systemAvailability: 99.9,
    gpuUtilization: 78.5,
    alertsCount: 3,
    avgResponseTime: 245,
  });

  const [alertRules, setAlertRules] = useState<AlertRule[]>([
    {
      key: '1',
      name: 'GPU温度过高',
      metric: 'gpu_temperature',
      condition: '>',
      threshold: 80,
      severity: 'critical',
      enabled: true,
      notifyChannels: ['email', 'webhook'],
    },
    {
      key: '2',
      name: 'GPU内存使用率',
      metric: 'gpu_memory_utilization',
      condition: '>',
      threshold: 90,
      severity: 'warning',
      enabled: true,
      notifyChannels: ['email'],
    },
    {
      key: '3',
      name: '磁盘空间不足',
      metric: 'disk_usage',
      condition: '>',
      threshold: 85,
      severity: 'warning',
      enabled: true,
      notifyChannels: ['email', 'slack'],
    },
  ]);

  const [alertHistory, setAlertHistory] = useState<AlertHistory[]>([
    {
      key: '1',
      timestamp: '2026-05-07 14:32:15',
      rule: 'GPU温度过高',
      severity: 'critical',
      message: 'GPU 0 温度 85°C 超过阈值 80°C',
      status: 'acknowledged',
      acknowledgedBy: 'admin',
    },
    {
      key: '2',
      timestamp: '2026-05-07 14:15:23',
      rule: 'GPU内存使用率',
      severity: 'warning',
      message: 'GPU 1 内存使用率 92% 超过阈值 90%',
      status: 'resolved',
    },
    {
      key: '3',
      timestamp: '2026-05-07 13:45:10',
      rule: '磁盘空间不足',
      severity: 'warning',
      message: '/data 分区使用率 87% 超过阈值 85%',
      status: 'active',
    },
  ]);

  const [ruleModalVisible, setRuleModalVisible] = useState(false);
  const [editingRule, setEditingRule] = useState<AlertRule | null>(null);
  const [form] = Form.useForm();

  // 从后端API获取监控数据
  useEffect(() => {
    const fetchMonitoringData = async () => {
      try {
        const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8000';
        const response = await fetch(`${API_BASE}/api/v1/monitoring/stats`);
        if (response.ok) {
          const data = await response.json();
          setStats({
            systemAvailability: data.system_availability || 99.9,
            gpuUtilization: data.gpu_utilization || 78.5,
            alertsCount: data.alerts_count || 0,
            avgResponseTime: data.avg_response_time || 245,
          });
        }
      } catch (error) {
        console.error('Failed to fetch monitoring stats:', error);
      }
    };

    fetchMonitoringData();
    const interval = setInterval(fetchMonitoringData, 30000);
    return () => clearInterval(interval);
  }, []);

  // GPU利用率趋势图数据
  const gpuUtilizationOption = {
    title: {
      text: 'GPU利用率趋势',
      left: 'center',
      textStyle: {
        fontSize: 14,
        fontWeight: 'normal',
      },
    },
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'cross',
      },
    },
    legend: {
      data: ['GPU 0', 'GPU 1', 'GPU 2', 'GPU 3'],
      bottom: 0,
      textStyle: {
        fontSize: 12,
      },
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '15%',
      top: '15%',
      containLabel: true,
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: ['00:00', '04:00', '08:00', '12:00', '16:00', '20:00', '24:00'],
      axisLabel: {
        fontSize: 11,
      },
    },
    yAxis: {
      type: 'value',
      name: '利用率 (%)',
      nameTextStyle: {
        fontSize: 11,
      },
      axisLabel: {
        fontSize: 11,
        formatter: '{value}%',
      },
    },
    series: [
      {
        name: 'GPU 0',
        type: 'line',
        smooth: true,
        data: [45, 52, 61, 78, 85, 72, 68],
        itemStyle: { color: '#1890ff' },
        lineStyle: { width: 2 },
      },
      {
        name: 'GPU 1',
        type: 'line',
        smooth: true,
        data: [38, 48, 55, 72, 80, 68, 65],
        itemStyle: { color: '#52c41a' },
        lineStyle: { width: 2 },
      },
      {
        name: 'GPU 2',
        type: 'line',
        smooth: true,
        data: [42, 50, 58, 75, 82, 70, 66],
        itemStyle: { color: '#faad14' },
        lineStyle: { width: 2 },
      },
      {
        name: 'GPU 3',
        type: 'line',
        smooth: true,
        data: [40, 46, 52, 70, 78, 67, 63],
        itemStyle: { color: '#722ed1' },
        lineStyle: { width: 2 },
      },
    ],
  };

  return (
    <div style={{ padding: 0 }}>
      {/* 监控指标卡片 - 紧凑风格 */}
      <Row gutter={[12, 12]} style={{ marginBottom: 16 }}>
        <Col xs={24} sm={12} md={6}>
          <Card
            bordered={false}
            style={{
              borderLeft: '4px solid #52c41a',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
            bodyStyle={{ padding: '16px' }}
          >
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                系统可用性
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#52c41a',
                    lineHeight: 1,
                  }}
                >
                  {stats.systemAvailability}%
                </Text>
                <CheckCircleOutlined style={{ color: '#52c41a', fontSize: 16 }} />
              </div>
              <Progress
                percent={stats.systemAvailability}
                strokeColor="#52c41a"
                showInfo={false}
                size="small"
              />
              <Text type="secondary" style={{ fontSize: 11 }}>
                正常运行
              </Text>
            </Space>
          </Card>
        </Col>

        <Col xs={24} sm={12} md={6}>
          <Card
            bordered={false}
            style={{
              borderLeft: '4px solid #1890ff',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
            bodyStyle={{ padding: '16px' }}
          >
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                GPU平均利用率
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#1890ff',
                    lineHeight: 1,
                  }}
                >
                  {stats.gpuUtilization}%
                </Text>
                <ThunderboltOutlined style={{ color: '#1890ff', fontSize: 16 }} />
              </div>
              <Progress
                percent={stats.gpuUtilization}
                strokeColor="#1890ff"
                showInfo={false}
                size="small"
              />
              <Text type="secondary" style={{ fontSize: 11 }}>
                4个GPU在线
              </Text>
            </Space>
          </Card>
        </Col>

        <Col xs={24} sm={12} md={6}>
          <Card
            bordered={false}
            style={{
              borderLeft: '4px solid #faad14',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
            bodyStyle={{ padding: '16px' }}
          >
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                活跃告警
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#faad14',
                    lineHeight: 1,
                  }}
                >
                  {stats.alertsCount}
                </Text>
                <WarningOutlined style={{ color: '#faad14', fontSize: 16 }} />
              </div>
              <div style={{ marginTop: 8 }}>
                <Space size={4}>
                  <Tag color="error" style={{ margin: 0, fontSize: 11 }}>
                    严重 1
                  </Tag>
                  <Tag color="warning" style={{ margin: 0, fontSize: 11 }}>
                    警告 2
                  </Tag>
                </Space>
              </div>
              <Text type="secondary" style={{ fontSize: 11 }}>
                需要处理
              </Text>
            </Space>
          </Card>
        </Col>

        <Col xs={24} sm={12} md={6}>
          <Card
            bordered={false}
            style={{
              borderLeft: '4px solid #722ed1',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
            bodyStyle={{ padding: '16px' }}
          >
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              <Text type="secondary" style={{ fontSize: 12 }}>
                平均响应时间
              </Text>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
                <Text
                  style={{
                    fontSize: 28,
                    fontWeight: 600,
                    color: '#722ed1',
                    lineHeight: 1,
                  }}
                >
                  {stats.avgResponseTime}
                </Text>
                <Text style={{ fontSize: 14, color: '#722ed1' }}>ms</Text>
                <ClockCircleOutlined style={{ color: '#722ed1', fontSize: 16 }} />
              </div>
              <Progress
                percent={75}
                strokeColor="#722ed1"
                showInfo={false}
                size="small"
              />
              <Text type="secondary" style={{ fontSize: 11 }}>
                性能良好
              </Text>
            </Space>
          </Card>
        </Col>
      </Row>

      {/* GPU利用率趋势图 */}
      <Card
        bordered={false}
        style={{
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
        }}
        bodyStyle={{ padding: '16px' }}
      >
        <ReactEChartsCore
          echarts={echarts}
          option={gpuUtilizationOption}
          notMerge={true}
          lazyUpdate={true}
          style={{ height: 350 }}
        />
      </Card>

      {/* 告警管理Tabs */}
      <Card
        bordered={false}
        style={{
          marginTop: 16,
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
        }}
        bodyStyle={{ padding: '16px' }}
      >
        <Tabs defaultActiveKey="recent">
          <TabPane
            tab={
              <span>
                <BellOutlined /> 最近告警
                <Badge count={stats.alertsCount} offset={[10, 0]} />
              </span>
            }
            key="recent"
          >
            <Space direction="vertical" size={12} style={{ width: '100%' }}>
              {[
                {
                  level: 'error',
                  title: 'GPU 0 温度过高',
                  description: '当前温度 85°C，超过阈值 80°C',
                  time: '2分钟前',
                },
                {
                  level: 'warning',
                  title: 'GPU内存使用率高',
                  description: 'GPU 1 内存使用率达到 92%',
                  time: '15分钟前',
                },
                {
                  level: 'warning',
                  title: '磁盘空间不足',
                  description: '/data 分区剩余空间低于 10%',
                  time: '1小时前',
                },
              ].map((alert, index) => (
                <div
                  key={index}
                  style={{
                    padding: 12,
                    background: '#fafafa',
                    borderRadius: 6,
                    borderLeft: `3px solid ${
                      alert.level === 'error' ? '#ff4d4f' : '#faad14'
                    }`,
                  }}
                >
                  <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                    <Space>
                      <Tag color={alert.level === 'error' ? 'error' : 'warning'} style={{ margin: 0 }}>
                        {alert.level === 'error' ? '严重' : '警告'}
                      </Tag>
                      <Text strong style={{ fontSize: 13 }}>
                        {alert.title}
                      </Text>
                    </Space>
                    <Text type="secondary" style={{ fontSize: 12 }}>
                      {alert.time}
                    </Text>
                  </div>
                  <Text type="secondary" style={{ fontSize: 12 }}>
                    {alert.description}
                  </Text>
                </div>
              ))}
            </Space>
          </TabPane>

          <TabPane
            tab={
              <span>
                <SettingOutlined /> 告警规则
              </span>
            }
            key="rules"
          >
            <div style={{ marginBottom: 12 }}>
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setEditingRule(null);
                  form.resetFields();
                  setRuleModalVisible(true);
                }}
                size="small"
              >
                添加规则
              </Button>
            </div>
            <Table
              columns={[
                {
                  title: '规则名称',
                  dataIndex: 'name',
                  key: 'name',
                  width: 150,
                  render: (name: string) => <Text strong>{name}</Text>,
                },
                {
                  title: '监控指标',
                  dataIndex: 'metric',
                  key: 'metric',
                  width: 120,
                  render: (metric: string) => {
                    const metricMap: Record<string, string> = {
                      gpu_temperature: 'GPU温度',
                      gpu_memory_utilization: 'GPU内存',
                      disk_usage: '磁盘使用',
                    };
                    return <Tag>{metricMap[metric] || metric}</Tag>;
                  },
                },
                {
                  title: '条件',
                  key: 'condition',
                  width: 150,
                  render: (_, record: AlertRule) => (
                    <Text>
                      {record.condition} {record.threshold}
                      {record.metric.includes('temperature') ? '°C' : '%'}
                    </Text>
                  ),
                },
                {
                  title: '严重程度',
                  dataIndex: 'severity',
                  key: 'severity',
                  width: 100,
                  render: (severity: string) => (
                    <Tag color={severity === 'critical' ? 'error' : 'warning'}>
                      {severity === 'critical' ? '严重' : '警告'}
                    </Tag>
                  ),
                },
                {
                  title: '通知渠道',
                  dataIndex: 'notifyChannels',
                  key: 'notifyChannels',
                  width: 150,
                  render: (channels: string[]) => (
                    <Space size={4}>
                      {channels.map((ch) => (
                        <Tag key={ch} style={{ fontSize: 11 }}>
                          {ch}
                        </Tag>
                      ))}
                    </Space>
                  ),
                },
                {
                  title: '状态',
                  dataIndex: 'enabled',
                  key: 'enabled',
                  width: 80,
                  render: (enabled: boolean) => (
                    <Tag color={enabled ? 'success' : 'default'}>
                      {enabled ? '启用' : '禁用'}
                    </Tag>
                  ),
                },
                {
                  title: '操作',
                  key: 'action',
                  width: 120,
                  render: (_, record: AlertRule) => (
                    <Space size="small">
                      <Button
                        type="link"
                        size="small"
                        icon={<EditOutlined />}
                        onClick={() => {
                          setEditingRule(record);
                          form.setFieldsValue(record);
                          setRuleModalVisible(true);
                        }}
                      >
                        编辑
                      </Button>
                      <Button
                        type="link"
                        size="small"
                        danger
                        icon={<DeleteOutlined />}
                        onClick={() => {
                          setAlertRules(alertRules.filter((r) => r.key !== record.key));
                          message.success('规则已删除');
                        }}
                      >
                        删除
                      </Button>
                    </Space>
                  ),
                },
              ]}
              dataSource={alertRules}
              pagination={{ pageSize: 10 }}
              size="small"
            />
          </TabPane>

          <TabPane
            tab={
              <span>
                <HistoryOutlined /> 告警历史
              </span>
            }
            key="history"
          >
            <div style={{ marginBottom: 12 }}>
              <Space>
                <Button size="small" icon={<ExportOutlined />}>
                  导出历史
                </Button>
              </Space>
            </div>
            <Table
              columns={[
                {
                  title: '时间',
                  dataIndex: 'timestamp',
                  key: 'timestamp',
                  width: 150,
                },
                {
                  title: '告警规则',
                  dataIndex: 'rule',
                  key: 'rule',
                  width: 120,
                },
                {
                  title: '严重程度',
                  dataIndex: 'severity',
                  key: 'severity',
                  width: 100,
                  render: (severity: string) => (
                    <Tag color={severity === 'critical' ? 'error' : 'warning'}>
                      {severity === 'critical' ? '严重' : '警告'}
                    </Tag>
                  ),
                },
                {
                  title: '告警信息',
                  dataIndex: 'message',
                  key: 'message',
                  ellipsis: true,
                },
                {
                  title: '状态',
                  dataIndex: 'status',
                  key: 'status',
                  width: 100,
                  render: (status: string) => {
                    const statusMap: Record<string, { color: string; text: string }> = {
                      active: { color: 'error', text: '活跃' },
                      acknowledged: { color: 'warning', text: '已确认' },
                      resolved: { color: 'success', text: '已解决' },
                    };
                    const s = statusMap[status] || statusMap.active;
                    return <Tag color={s.color}>{s.text}</Tag>;
                  },
                },
                {
                  title: '处理人',
                  dataIndex: 'acknowledgedBy',
                  key: 'acknowledgedBy',
                  width: 100,
                  render: (name?: string) => name || '-',
                },
              ]}
              dataSource={alertHistory}
              pagination={{ pageSize: 10 }}
              size="small"
            />
          </TabPane>
        </Tabs>
      </Card>

      {/* 告警规则编辑Modal */}
      <Modal
        title={editingRule ? '编辑告警规则' : '添加告警规则'}
        open={ruleModalVisible}
        onOk={() => {
          form.validateFields().then((values) => {
            if (editingRule) {
              setAlertRules(
                alertRules.map((r) =>
                  r.key === editingRule.key ? { ...r, ...values } : r
                )
              );
              message.success('规则已更新');
            } else {
              const newRule: AlertRule = {
                key: `${Date.now()}`,
                ...values,
              };
              setAlertRules([...alertRules, newRule]);
              message.success('规则已添加');
            }
            setRuleModalVisible(false);
            form.resetFields();
          });
        }}
        onCancel={() => {
          setRuleModalVisible(false);
          form.resetFields();
        }}
        width={600}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="规则名称"
            rules={[{ required: true, message: '请输入规则名称' }]}
          >
            <Input placeholder="例如：GPU温度过高" />
          </Form.Item>
          <Form.Item
            name="metric"
            label="监控指标"
            rules={[{ required: true, message: '请选择监控指标' }]}
          >
            <Select>
              <Select.Option value="gpu_temperature">GPU温度</Select.Option>
              <Select.Option value="gpu_memory_utilization">GPU内存使用率</Select.Option>
              <Select.Option value="disk_usage">磁盘使用率</Select.Option>
              <Select.Option value="cpu_usage">CPU使用率</Select.Option>
              <Select.Option value="network_latency">网络延迟</Select.Option>
            </Select>
          </Form.Item>
          <Row gutter={16}>
            <Col span={8}>
              <Form.Item
                name="condition"
                label="条件"
                rules={[{ required: true, message: '请选择条件' }]}
              >
                <Select>
                  <Select.Option value=">">大于</Select.Option>
                  <Select.Option value="<">小于</Select.Option>
                  <Select.Option value=">=">大于等于</Select.Option>
                  <Select.Option value="<=">小于等于</Select.Option>
                </Select>
              </Form.Item>
            </Col>
            <Col span={16}>
              <Form.Item
                name="threshold"
                label="阈值"
                rules={[{ required: true, message: '请输入阈值' }]}
              >
                <InputNumber
                  style={{ width: '100%' }}
                  placeholder="例如：80"
                  min={0}
                  max={100}
                />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item
            name="severity"
            label="严重程度"
            rules={[{ required: true, message: '请选择严重程度' }]}
          >
            <Select>
              <Select.Option value="critical">严重</Select.Option>
              <Select.Option value="warning">警告</Select.Option>
              <Select.Option value="info">信息</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item
            name="notifyChannels"
            label="通知渠道"
            rules={[{ required: true, message: '请选择通知渠道' }]}
          >
            <Select mode="multiple">
              <Select.Option value="email">Email</Select.Option>
              <Select.Option value="webhook">Webhook</Select.Option>
              <Select.Option value="slack">Slack</Select.Option>
              <Select.Option value="wechat">企业微信</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item
            name="enabled"
            label="状态"
            initialValue={true}
            rules={[{ required: true }]}
          >
            <Select>
              <Select.Option value={true}>启用</Select.Option>
              <Select.Option value={false}>禁用</Select.Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

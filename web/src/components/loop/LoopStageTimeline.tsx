'use client';

import { Card, Timeline, Space, Typography, Tag, Statistic, Row, Col } from 'antd';
import {
  CheckCircleOutlined,
  ClockCircleOutlined,
  LoadingOutlined,
  CloseCircleOutlined,
  BarChartOutlined,
} from '@ant-design/icons';

const { Text, Paragraph } = Typography;

interface StageInfo {
  name: string;
  displayName: string;
  status: 'pending' | 'running' | 'completed' | 'failed';
  startTime?: string;
  endTime?: string;
  duration?: number; // in seconds
  description?: string;
  metrics?: Record<string, any>;
}

interface LoopStageTimelineProps {
  stages: StageInfo[];
  currentStage?: string;
  title?: string;
  showMetrics?: boolean;
}

/**
 * Loop Stage Timeline - Enhanced stage timeline
 * 阶段时间线 - 增强版阶段时间轴
 */
export default function LoopStageTimeline({
  stages,
  currentStage,
  title = '执行阶段',
  showMetrics = true,
}: LoopStageTimelineProps) {
  const getStageIcon = (status: string, isCurrent: boolean) => {
    if (status === 'completed') {
      return <CheckCircleOutlined style={{ color: '#52c41a', fontSize: 16 }} />;
    }
    if (status === 'failed') {
      return <CloseCircleOutlined style={{ color: '#ff4d4f', fontSize: 16 }} />;
    }
    if (status === 'running' || isCurrent) {
      return <LoadingOutlined style={{ color: '#1890ff', fontSize: 16 }} />;
    }
    return <ClockCircleOutlined style={{ color: '#d9d9d9', fontSize: 16 }} />;
  };

  const getStageColor = (status: string, isCurrent: boolean) => {
    if (status === 'completed') return 'green';
    if (status === 'failed') return 'red';
    if (status === 'running' || isCurrent) return 'blue';
    return 'gray';
  };

  const formatDuration = (seconds?: number) => {
    if (!seconds) return '-';

    if (seconds < 60) {
      return `${seconds.toFixed(1)}秒`;
    }
    if (seconds < 3600) {
      return `${(seconds / 60).toFixed(1)}分钟`;
    }
    return `${(seconds / 3600).toFixed(1)}小时`;
  };

  const totalDuration = stages
    .filter((s) => s.duration)
    .reduce((sum, s) => sum + (s.duration || 0), 0);

  const completedStages = stages.filter((s) => s.status === 'completed').length;
  const failedStages = stages.filter((s) => s.status === 'failed').length;

  return (
    <Card
      title={
        <Space>
          <BarChartOutlined />
          {title}
        </Space>
      }
    >
      {/* Summary Statistics */}
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={6}>
          <Statistic
            title="总阶段数"
            value={stages.length}
            suffix="个"
          />
        </Col>
        <Col span={6}>
          <Statistic
            title="已完成"
            value={completedStages}
            valueStyle={{ color: '#52c41a' }}
          />
        </Col>
        <Col span={6}>
          <Statistic
            title="失败"
            value={failedStages}
            valueStyle={{ color: failedStages > 0 ? '#ff4d4f' : undefined }}
          />
        </Col>
        <Col span={6}>
          <Statistic
            title="总耗时"
            value={formatDuration(totalDuration)}
          />
        </Col>
      </Row>

      {/* Timeline */}
      <Timeline>
        {stages.map((stage, index) => {
          const isCurrent = currentStage === stage.name;
          const color = getStageColor(stage.status, isCurrent);

          return (
            <Timeline.Item
              key={stage.name}
              dot={getStageIcon(stage.status, isCurrent)}
              color={color}
            >
              <Space direction="vertical" size={8} style={{ width: '100%' }}>
                {/* Stage Header */}
                <Space>
                  <Text
                    strong
                    style={{
                      fontSize: 16,
                      color: isCurrent ? '#1890ff' : undefined,
                    }}
                  >
                    {stage.displayName}
                  </Text>
                  {stage.status === 'running' && (
                    <Tag color="blue">进行中</Tag>
                  )}
                  {stage.status === 'completed' && (
                    <Tag color="green">已完成</Tag>
                  )}
                  {stage.status === 'failed' && (
                    <Tag color="red">失败</Tag>
                  )}
                  {stage.status === 'pending' && (
                    <Tag>等待中</Tag>
                  )}
                </Space>

                {/* Stage Description */}
                {stage.description && (
                  <Paragraph
                    type="secondary"
                    style={{ marginBottom: 8, fontSize: 13 }}
                  >
                    {stage.description}
                  </Paragraph>
                )}

                {/* Stage Timing */}
                {(stage.startTime || stage.duration) && (
                  <Space size={16} style={{ fontSize: 12 }}>
                    {stage.startTime && (
                      <Text type="secondary">
                        开始: {new Date(stage.startTime).toLocaleTimeString()}
                      </Text>
                    )}
                    {stage.endTime && (
                      <Text type="secondary">
                        结束: {new Date(stage.endTime).toLocaleTimeString()}
                      </Text>
                    )}
                    {stage.duration && (
                      <Text type="secondary">
                        耗时: {formatDuration(stage.duration)}
                      </Text>
                    )}
                  </Space>
                )}

                {/* Stage Metrics */}
                {showMetrics && stage.metrics && Object.keys(stage.metrics).length > 0 && (
                  <div
                    style={{
                      background: '#f5f5f5',
                      padding: 12,
                      borderRadius: 4,
                      marginTop: 8,
                    }}
                  >
                    <Text strong style={{ fontSize: 12 }}>
                      阶段指标:
                    </Text>
                    <Row gutter={[8, 8]} style={{ marginTop: 8 }}>
                      {Object.entries(stage.metrics).map(([key, value]) => (
                        <Col span={12} key={key}>
                          <Text style={{ fontSize: 12 }}>
                            <span style={{ color: '#999' }}>{key}:</span>{' '}
                            <span style={{ fontWeight: 500 }}>
                              {typeof value === 'number'
                                ? value.toFixed(2)
                                : String(value)}
                            </span>
                          </Text>
                        </Col>
                      ))}
                    </Row>
                  </div>
                )}
              </Space>
            </Timeline.Item>
          );
        })}
      </Timeline>
    </Card>
  );
}

'use client';

import { Card, Row, Col, Statistic, Progress, Typography, Space, Tooltip } from 'antd';
import {
  DashboardOutlined,
  RiseOutlined,
  FallOutlined,
  TrophyOutlined,
  InfoCircleOutlined,
} from '@ant-design/icons';

const { Text } = Typography;

interface MetricItem {
  name: string;
  value: number;
  unit?: string;
  baseline?: number;
  target?: number;
  description?: string;
  trend?: 'up' | 'down' | 'stable';
  trendValue?: number;
}

interface LoopMetricsCardProps {
  metrics: MetricItem[];
  title?: string;
  showTrends?: boolean;
  showTargets?: boolean;
}

/**
 * Loop Metrics Card - Performance metrics display
 * 性能指标卡片 - 性能指标展示
 */
export default function LoopMetricsCard({
  metrics,
  title = '性能指标',
  showTrends = true,
  showTargets = true,
}: LoopMetricsCardProps) {
  const calculateProgress = (value: number, baseline?: number, target?: number) => {
    if (!baseline && !target) return undefined;

    if (target !== undefined) {
      // Calculate progress towards target
      const progress = (value / target) * 100;
      return Math.min(progress, 100);
    }

    if (baseline !== undefined && baseline !== 0) {
      // Calculate improvement from baseline
      const improvement = ((value - baseline) / baseline) * 100;
      return Math.max(0, Math.min(improvement + 50, 100)); // Center at 50%
    }

    return undefined;
  };

  const getProgressStatus = (value: number, target?: number) => {
    if (!target) return 'normal';

    const ratio = value / target;
    if (ratio >= 0.95) return 'success';
    if (ratio >= 0.7) return 'normal';
    return 'exception';
  };

  const getTrendIcon = (trend?: 'up' | 'down' | 'stable') => {
    if (trend === 'up') {
      return <RiseOutlined style={{ color: '#52c41a' }} />;
    }
    if (trend === 'down') {
      return <FallOutlined style={{ color: '#ff4d4f' }} />;
    }
    return null;
  };

  const formatValue = (value: number, unit?: string) => {
    const formatted = value >= 1000 ? (value / 1000).toFixed(2) + 'K' : value.toFixed(2);
    return unit ? `${formatted} ${unit}` : formatted;
  };

  return (
    <Card
      title={
        <Space>
          <DashboardOutlined />
          {title}
        </Space>
      }
    >
      <Row gutter={[16, 24]}>
        {metrics.map((metric, index) => {
          const progress = calculateProgress(metric.value, metric.baseline, metric.target);
          const progressStatus = getProgressStatus(metric.value, metric.target);

          return (
            <Col xs={24} sm={12} md={8} lg={6} key={index}>
              <Card
                size="small"
                bordered={false}
                style={{
                  background: '#fafafa',
                  borderRadius: 8,
                }}
              >
                <Space direction="vertical" style={{ width: '100%' }} size={4}>
                  {/* Metric Name */}
                  <Space>
                    <Text strong style={{ fontSize: 13 }}>
                      {metric.name}
                    </Text>
                    {metric.description && (
                      <Tooltip title={metric.description}>
                        <InfoCircleOutlined style={{ color: '#999', fontSize: 12 }} />
                      </Tooltip>
                    )}
                  </Space>

                  {/* Metric Value */}
                  <div>
                    <Space align="end" size={4}>
                      <Text
                        style={{
                          fontSize: 24,
                          fontWeight: 'bold',
                          color: '#1890ff',
                        }}
                      >
                        {metric.value.toFixed(2)}
                      </Text>
                      {metric.unit && (
                        <Text type="secondary" style={{ fontSize: 12 }}>
                          {metric.unit}
                        </Text>
                      )}
                    </Space>
                  </div>

                  {/* Trend */}
                  {showTrends && metric.trend && (
                    <Space size={4}>
                      {getTrendIcon(metric.trend)}
                      {metric.trendValue !== undefined && (
                        <Text
                          type="secondary"
                          style={{
                            fontSize: 12,
                            color:
                              metric.trend === 'up'
                                ? '#52c41a'
                                : metric.trend === 'down'
                                ? '#ff4d4f'
                                : undefined,
                          }}
                        >
                          {metric.trendValue > 0 ? '+' : ''}
                          {metric.trendValue.toFixed(1)}%
                        </Text>
                      )}
                    </Space>
                  )}

                  {/* Baseline Comparison */}
                  {metric.baseline !== undefined && (
                    <div style={{ marginTop: 4 }}>
                      <Text type="secondary" style={{ fontSize: 11 }}>
                        基线: {formatValue(metric.baseline, metric.unit)}
                      </Text>
                    </div>
                  )}

                  {/* Target Progress */}
                  {showTargets && metric.target !== undefined && (
                    <div style={{ marginTop: 8 }}>
                      <Space
                        style={{
                          width: '100%',
                          justifyContent: 'space-between',
                          marginBottom: 4,
                        }}
                      >
                        <Text type="secondary" style={{ fontSize: 11 }}>
                          目标进度
                        </Text>
                        <Space size={4}>
                          {metric.value >= metric.target && (
                            <TrophyOutlined style={{ color: '#faad14', fontSize: 12 }} />
                          )}
                          <Text type="secondary" style={{ fontSize: 11 }}>
                            {formatValue(metric.target, metric.unit)}
                          </Text>
                        </Space>
                      </Space>
                      <Progress
                        percent={progress}
                        status={progressStatus as any}
                        size="small"
                        showInfo={false}
                        strokeColor={
                          progressStatus === 'success'
                            ? '#52c41a'
                            : progressStatus === 'exception'
                            ? '#ff4d4f'
                            : '#1890ff'
                        }
                      />
                    </div>
                  )}
                </Space>
              </Card>
            </Col>
          );
        })}
      </Row>
    </Card>
  );
}

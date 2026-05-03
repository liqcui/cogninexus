'use client';

import { Card, Progress, Tag, Space, Typography, Statistic, Row, Col } from 'antd';
import {
  SyncOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  ClockCircleOutlined,
} from '@ant-design/icons';
import { LoopExecutionStatus } from '@/services/loopService';

const { Text } = Typography;

interface LoopProgressWidgetProps {
  loopStatus: LoopExecutionStatus;
  compact?: boolean;
}

/**
 * Loop Progress Widget - Real-time progress display
 * 闭环进度展示组件 - 实时进度显示
 */
export default function LoopProgressWidget({ loopStatus, compact = false }: LoopProgressWidgetProps) {
  const getStatusConfig = () => {
    switch (loopStatus.status) {
      case 'running':
        return {
          icon: <SyncOutlined spin />,
          color: 'blue',
          text: '运行中',
          progressStatus: 'active' as const,
        };
      case 'completed':
        return {
          icon: <CheckCircleOutlined />,
          color: 'green',
          text: '已完成',
          progressStatus: 'success' as const,
        };
      case 'failed':
        return {
          icon: <CloseCircleOutlined />,
          color: 'red',
          text: '失败',
          progressStatus: 'exception' as const,
        };
      case 'partial':
        return {
          icon: <ClockCircleOutlined />,
          color: 'orange',
          text: '部分完成',
          progressStatus: 'active' as const,
        };
      default:
        return {
          icon: <ClockCircleOutlined />,
          color: 'default',
          text: '未知',
          progressStatus: 'normal' as const,
        };
    }
  };

  const statusConfig = getStatusConfig();

  const stageLabels: Record<string, string> = {
    test_execution: '测试执行',
    result_collection: '结果收集',
    result_analysis: '结果分析',
    standards_comparison: '业界标准对比',
    defaults_comparison: '系统默认参数对比',
    ai_optimization: 'AI优化建议',
    report_generation: '报告生成',
  };

  if (compact) {
    return (
      <Card size="small" bordered={false}>
        <Space direction="vertical" style={{ width: '100%' }} size="small">
          <Space>
            <Tag color={statusConfig.color} icon={statusConfig.icon}>
              {statusConfig.text}
            </Tag>
            <Text type="secondary">
              {loopStatus.completed_stages.length} / {loopStatus.total_stages} 阶段完成
            </Text>
          </Space>
          <Progress
            percent={loopStatus.progress}
            status={statusConfig.progressStatus}
            size="small"
            strokeColor={{
              '0%': '#108ee9',
              '100%': '#87d068',
            }}
          />
          {loopStatus.status === 'running' && (
            <Text type="secondary" style={{ fontSize: 12 }}>
              当前: {stageLabels[loopStatus.current_stage] || loopStatus.current_stage}
            </Text>
          )}
        </Space>
      </Card>
    );
  }

  return (
    <Card
      title={
        <Space>
          <Text strong>闭环执行进度</Text>
          <Tag color={statusConfig.color} icon={statusConfig.icon}>
            {statusConfig.text}
          </Tag>
        </Space>
      }
    >
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} md={6}>
          <Statistic
            title="总体进度"
            value={loopStatus.progress}
            suffix="%"
            valueStyle={{
              color: loopStatus.progress === 100 ? '#52c41a' : '#1890ff',
            }}
          />
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Statistic
            title="已完成阶段"
            value={loopStatus.completed_stages.length}
            suffix={`/ ${loopStatus.total_stages}`}
          />
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Statistic
            title="当前阶段"
            value={stageLabels[loopStatus.current_stage] || loopStatus.current_stage}
            valueStyle={{ fontSize: 16 }}
          />
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Statistic
            title="开始时间"
            value={new Date(loopStatus.started_at).toLocaleTimeString()}
            valueStyle={{ fontSize: 16 }}
          />
        </Col>
      </Row>

      <div style={{ marginTop: 24 }}>
        <Progress
          percent={loopStatus.progress}
          status={statusConfig.progressStatus}
          strokeColor={{
            '0%': '#108ee9',
            '100%': '#87d068',
          }}
          strokeWidth={12}
        />
      </div>

      {loopStatus.error && (
        <div style={{ marginTop: 16 }}>
          <Text type="danger">{loopStatus.error}</Text>
        </div>
      )}

      {loopStatus.completed_at && (
        <div style={{ marginTop: 16, textAlign: 'right' }}>
          <Text type="secondary" style={{ fontSize: 12 }}>
            完成时间: {new Date(loopStatus.completed_at).toLocaleString()}
          </Text>
        </div>
      )}
    </Card>
  );
}

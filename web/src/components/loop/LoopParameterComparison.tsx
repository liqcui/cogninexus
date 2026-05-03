'use client';

import { Card, Table, Tag, Typography, Space, Tooltip } from 'antd';
import {
  SwapOutlined,
  ArrowUpOutlined,
  ArrowDownOutlined,
  MinusOutlined,
  QuestionCircleOutlined,
} from '@ant-design/icons';

const { Text } = Typography;

interface ParameterComparisonData {
  parameter: string;
  description?: string;
  baseline: any;
  current: any;
  optimal?: any;
  unit?: string;
  type?: 'number' | 'string' | 'boolean' | 'object';
}

interface LoopParameterComparisonProps {
  data: ParameterComparisonData[];
  title?: string;
  showOptimal?: boolean;
}

/**
 * Loop Parameter Comparison - Side-by-side parameter comparison
 * 参数对比视图 - 并排参数对比
 */
export default function LoopParameterComparison({
  data,
  title = '参数对比分析',
  showOptimal = true,
}: LoopParameterComparisonProps) {
  const formatValue = (value: any, type?: string, unit?: string) => {
    if (value === null || value === undefined) {
      return '-';
    }

    if (type === 'number' && typeof value === 'number') {
      return `${value.toFixed(2)}${unit ? ` ${unit}` : ''}`;
    }

    if (type === 'boolean') {
      return value ? '是' : '否';
    }

    if (type === 'object') {
      return JSON.stringify(value);
    }

    return String(value);
  };

  const getChangeIndicator = (baseline: any, current: any, type?: string) => {
    if (type !== 'number' || baseline === null || current === null) {
      return null;
    }

    const baseNum = Number(baseline);
    const currNum = Number(current);

    if (isNaN(baseNum) || isNaN(currNum)) {
      return null;
    }

    const change = ((currNum - baseNum) / baseNum) * 100;

    if (Math.abs(change) < 0.01) {
      return <MinusOutlined style={{ color: '#999' }} />;
    }

    if (change > 0) {
      return (
        <Tooltip title={`增加 ${change.toFixed(1)}%`}>
          <ArrowUpOutlined style={{ color: '#52c41a' }} />
        </Tooltip>
      );
    }

    return (
      <Tooltip title={`减少 ${Math.abs(change).toFixed(1)}%`}>
        <ArrowDownOutlined style={{ color: '#ff4d4f' }} />
      </Tooltip>
    );
  };

  const getOptimalTag = (current: any, optimal: any, type?: string) => {
    if (optimal === undefined || optimal === null) {
      return null;
    }

    if (type === 'number') {
      const currNum = Number(current);
      const optNum = Number(optimal);

      if (isNaN(currNum) || isNaN(optNum)) {
        return null;
      }

      const diff = Math.abs(currNum - optNum);
      const threshold = optNum * 0.05; // 5% threshold

      if (diff <= threshold) {
        return <Tag color="green">已优化</Tag>;
      }

      return (
        <Tag color="orange">
          可优化至 {formatValue(optimal, type)}
        </Tag>
      );
    }

    if (String(current) === String(optimal)) {
      return <Tag color="green">已优化</Tag>;
    }

    return <Tag color="orange">建议: {formatValue(optimal, type)}</Tag>;
  };

  const columns: any[] = [
    {
      title: '参数名称',
      dataIndex: 'parameter',
      key: 'parameter',
      width: 200,
      fixed: 'left',
      render: (text: string, record: ParameterComparisonData) => (
        <Space>
          <Text strong>{text}</Text>
          {record.description && (
            <Tooltip title={record.description}>
              <QuestionCircleOutlined style={{ color: '#999' }} />
            </Tooltip>
          )}
        </Space>
      ),
    },
    {
      title: '基线值',
      dataIndex: 'baseline',
      key: 'baseline',
      width: 150,
      render: (value: any, record: ParameterComparisonData) => (
        <Text>{formatValue(value, record.type, record.unit)}</Text>
      ),
    },
    {
      title: '变化',
      key: 'change',
      width: 60,
      align: 'center' as const,
      render: (_: any, record: ParameterComparisonData) =>
        getChangeIndicator(record.baseline, record.current, record.type),
    },
    {
      title: '当前值',
      dataIndex: 'current',
      key: 'current',
      width: 150,
      render: (value: any, record: ParameterComparisonData) => (
        <Text strong>{formatValue(value, record.type, record.unit)}</Text>
      ),
    },
  ];

  if (showOptimal) {
    columns.push({
      title: '优化状态',
      key: 'optimal',
      width: 200,
      render: (_: any, record: ParameterComparisonData) =>
        getOptimalTag(record.current, record.optimal, record.type),
    });
  }

  return (
    <Card
      title={
        <Space>
          <SwapOutlined />
          {title}
        </Space>
      }
    >
      <Table
        columns={columns}
        dataSource={data}
        rowKey="parameter"
        pagination={false}
        scroll={{ x: 800 }}
        size="small"
        bordered
      />
    </Card>
  );
}

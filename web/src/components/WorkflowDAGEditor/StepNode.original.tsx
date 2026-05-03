'use client';

import React, { memo } from 'react';
import { Handle, Position, NodeProps } from '@xyflow/react';
import { Card, Tag, Tooltip, Space } from 'antd';
import {
  CheckCircleOutlined,
  ClockCircleOutlined,
  CloseCircleOutlined,
  SyncOutlined,
} from '@ant-design/icons';
import { getStepIcon } from './StepIcon';

export interface StepNodeData {
  label: string;
  stepDefId: string;
  type: string;
  icon?: string;
  category?: string;
  status?: 'pending' | 'running' | 'succeeded' | 'failed' | 'error';
  parameters?: Record<string, any>;
  gpu?: number;
}

const statusConfig = {
  pending: {
    color: 'default',
    icon: <ClockCircleOutlined />,
    text: 'Pending',
  },
  running: {
    color: 'processing',
    icon: <SyncOutlined spin />,
    text: 'Running',
  },
  succeeded: {
    color: 'success',
    icon: <CheckCircleOutlined />,
    text: 'Succeeded',
  },
  failed: {
    color: 'error',
    icon: <CloseCircleOutlined />,
    text: 'Failed',
  },
  error: {
    color: 'error',
    icon: <CloseCircleOutlined />,
    text: 'Error',
  },
};

export const StepNode = memo(({ data, selected }: NodeProps<StepNodeData>) => {
  const status = data.status || 'pending';
  const statusInfo = statusConfig[status];

  return (
    <>
      <Handle
        type="target"
        position={Position.Top}
        style={{ background: '#555' }}
      />

      <Card
        size="small"
        style={{
          minWidth: 200,
          border: selected ? '2px solid #1890ff' : '1px solid #d9d9d9',
          borderRadius: 8,
          boxShadow: selected ? '0 4px 12px rgba(24, 144, 255, 0.3)' : '0 2px 8px rgba(0,0,0,0.1)',
        }}
        bodyStyle={{ padding: '12px' }}
      >
        <Space direction="vertical" size={4} style={{ width: '100%' }}>
          {/* Header with icon and name */}
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <span style={{ fontSize: 20, color: '#1890ff' }}>
              {getStepIcon(data.icon)}
            </span>
            <div style={{ flex: 1 }}>
              <div
                style={{
                  fontWeight: 500,
                  fontSize: 14,
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
              >
                {data.label}
              </div>
              <div style={{ fontSize: 12, color: '#999' }}>
                {data.category || data.type}
              </div>
            </div>
          </div>

          {/* Status and GPU tags */}
          <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
            <Tag
              icon={statusInfo.icon}
              color={statusInfo.color}
              style={{ margin: 0, fontSize: 11 }}
            >
              {statusInfo.text}
            </Tag>

            {data.gpu && data.gpu > 0 && (
              <Tooltip title={`Requires ${data.gpu} GPU(s)`}>
                <Tag color="purple" style={{ margin: 0, fontSize: 11 }}>
                  GPU×{data.gpu}
                </Tag>
              </Tooltip>
            )}
          </div>

          {/* Parameters count */}
          {data.parameters && Object.keys(data.parameters).length > 0 && (
            <div style={{ fontSize: 11, color: '#999' }}>
              {Object.keys(data.parameters).length} parameter(s) configured
            </div>
          )}
        </Space>
      </Card>

      <Handle
        type="source"
        position={Position.Bottom}
        style={{ background: '#555' }}
      />
    </>
  );
});

StepNode.displayName = 'StepNode';

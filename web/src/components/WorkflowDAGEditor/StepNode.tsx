'use client';

import React, { memo } from 'react';
import { Handle, Position, NodeProps } from '@xyflow/react';
import { Tooltip } from 'antd';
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
  duration?: string;
}

const statusConfig = {
  pending: {
    borderColor: '#d9d9d9',
    bgColor: '#ffffff',
    text: 'PENDING',
    textColor: '#8c8c8c',
  },
  running: {
    borderColor: '#40a9ff',
    bgColor: '#ffffff',
    text: 'RUNNING',
    textColor: '#1890ff',
  },
  succeeded: {
    borderColor: '#73d13d',
    bgColor: '#ffffff',
    text: 'SUCCEEDED',
    textColor: '#52c41a',
  },
  failed: {
    borderColor: '#ff7875',
    bgColor: '#ffffff',
    text: 'FAILED',
    textColor: '#ff4d4f',
  },
  error: {
    borderColor: '#ff7875',
    bgColor: '#ffffff',
    text: 'ERROR',
    textColor: '#ff4d4f',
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
        style={{
          background: statusInfo.borderColor,
          width: 8,
          height: 8,
          border: '2px solid #fff',
        }}
      />

      <div
        style={{
          minWidth: 180,
          maxWidth: 220,
          padding: '14px 18px',
          borderRadius: 8,
          border: `2px solid ${statusInfo.borderColor}`,
          background: statusInfo.bgColor,
          boxShadow: selected
            ? `0 4px 12px ${statusInfo.borderColor}40`
            : '0 2px 6px rgba(0,0,0,0.08)',
          transition: 'all 0.2s ease',
          cursor: 'pointer',
        }}
      >
        {/* Icon and Name */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 10 }}>
          <div style={{ fontSize: 18, flexShrink: 0 }}>
            {getStepIcon(data.icon)}
          </div>
          <Tooltip title={data.label}>
            <div
              style={{
                fontWeight: 500,
                fontSize: 14,
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap',
                color: '#262626',
                flex: 1,
              }}
            >
              {data.label}
            </div>
          </Tooltip>
        </div>

        {/* Status */}
        <div
          style={{
            textAlign: 'center',
            fontSize: 11,
            fontWeight: 600,
            color: statusInfo.textColor,
            letterSpacing: '0.5px',
            paddingTop: 8,
            borderTop: `1px solid ${statusInfo.borderColor}30`,
          }}
        >
          {statusInfo.text}
        </div>

        {/* Additional Info */}
        {(data.gpu || data.duration || data.parameters) && (
          <div
            style={{
              marginTop: 8,
              fontSize: 11,
              color: '#8c8c8c',
              lineHeight: '16px',
            }}
          >
            {data.gpu && data.gpu > 0 && (
              <div>GPU: {data.gpu}x{data.parameters?.gpu_model || 'A100'}</div>
            )}
            {data.duration && <div>时长: {data.duration}</div>}
          </div>
        )}
      </div>

      <Handle
        type="source"
        position={Position.Bottom}
        style={{
          background: statusInfo.borderColor,
          width: 8,
          height: 8,
          border: '2px solid #fff',
        }}
      />
    </>
  );
});

StepNode.displayName = 'StepNode';

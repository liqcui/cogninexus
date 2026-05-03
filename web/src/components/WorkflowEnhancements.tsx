/**
 * Workflow Enhancements Component
 *
 * This component provides v2 API enhancements to existing workflow pages
 * without breaking existing functionality. It adds:
 * - Real-time WebSocket updates
 * - Auto-refresh on status changes
 * - Better status indicators
 * - Optional v2 API integration
 */

'use client';

import React, { useEffect, useState, useCallback } from 'react';
import { Badge, Tooltip, Button, Space, Tag } from 'antd';
import {
  SyncOutlined,
  WifiOutlined,
  DisconnectOutlined,
  ReloadOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { useWorkflowWebSocket } from '@/hooks/useWebSocket';

interface WorkflowEnhancementsProps {
  workflowId: string;
  onStatusChange?: (status: string, phase?: string) => void;
  onStepUpdate?: (stepId: string, status: string) => void;
  enableWebSocket?: boolean;
  showConnectionStatus?: boolean;
}

export const WorkflowEnhancements: React.FC<WorkflowEnhancementsProps> = ({
  workflowId,
  onStatusChange,
  onStepUpdate,
  enableWebSocket = true,
  showConnectionStatus = true,
}) => {
  const [lastUpdate, setLastUpdate] = useState<Date | null>(null);
  const [updateCount, setUpdateCount] = useState(0);

  // WebSocket connection for real-time updates
  const {
    workflowState,
    events,
    isConnected,
    reconnect,
  } = useWorkflowWebSocket(enableWebSocket ? workflowId : undefined);

  // Handle workflow status changes
  useEffect(() => {
    if (!workflowState?.workflow) return;

    const { status, phase } = workflowState.workflow;

    if (onStatusChange) {
      onStatusChange(status, phase);
    }

    setLastUpdate(new Date());
    setUpdateCount((prev) => prev + 1);
  }, [workflowState?.workflow, onStatusChange]);

  // Handle step updates
  useEffect(() => {
    if (!workflowState?.steps || !onStepUpdate) return;

    // Find steps that changed (compare with previous state)
    workflowState.steps.forEach((step: any) => {
      onStepUpdate(step.id, step.status);
    });
  }, [workflowState?.steps, onStepUpdate]);

  if (!enableWebSocket) {
    return null;
  }

  return (
    <Space size="small">
      {showConnectionStatus && (
        <Tooltip
          title={
            isConnected
              ? `Real-time updates enabled (${events.length} events received)`
              : 'Real-time updates disconnected'
          }
        >
          <Badge
            status={isConnected ? 'success' : 'error'}
            text={
              <span style={{ fontSize: 12 }}>
                {isConnected ? (
                  <>
                    <WifiOutlined /> Live
                  </>
                ) : (
                  <>
                    <DisconnectOutlined /> Offline
                  </>
                )}
              </span>
            }
          />
        </Tooltip>
      )}

      {!isConnected && (
        <Button
          size="small"
          type="text"
          icon={<ReloadOutlined />}
          onClick={reconnect}
        >
          Reconnect
        </Button>
      )}

      {lastUpdate && updateCount > 0 && (
        <Tooltip title={`Last update: ${lastUpdate.toLocaleTimeString()}`}>
          <Tag icon={<ThunderboltOutlined />} color="success">
            {updateCount} updates
          </Tag>
        </Tooltip>
      )}
    </Space>
  );
};

/**
 * Enhanced Status Indicator with real-time updates
 */
interface EnhancedStatusProps {
  status: string;
  phase?: string;
  showPulse?: boolean;
}

export const EnhancedStatus: React.FC<EnhancedStatusProps> = ({
  status,
  phase,
  showPulse = false,
}) => {
  const getStatusConfig = (status: string) => {
    const configs: Record<string, { color: string; text: string; icon?: React.ReactNode }> = {
      pending: { color: 'default', text: 'Pending' },
      running: { color: 'processing', text: 'Running', icon: <SyncOutlined spin /> },
      completed: { color: 'success', text: 'Completed' },
      failed: { color: 'error', text: 'Failed' },
      error: { color: 'error', text: 'Error' },
    };

    return configs[status.toLowerCase()] || { color: 'default', text: status };
  };

  const config = getStatusConfig(status);

  return (
    <Space size="small">
      <Badge
        status={config.color as any}
        text={
          <span>
            {config.icon} {config.text}
          </span>
        }
      />
      {phase && <Tag>{phase}</Tag>}
      {showPulse && status.toLowerCase() === 'running' && (
        <div
          style={{
            width: 8,
            height: 8,
            borderRadius: '50%',
            background: '#1890ff',
            animation: 'pulse 1.5s ease-in-out infinite',
          }}
        />
      )}
    </Space>
  );
};

/**
 * Auto-refresh wrapper for workflow data
 */
interface AutoRefreshProps {
  onRefresh: () => Promise<void>;
  interval?: number; // in milliseconds
  enabled?: boolean;
  children?: React.ReactNode;
}

export const AutoRefresh: React.FC<AutoRefreshProps> = ({
  onRefresh,
  interval = 30000, // 30 seconds default
  enabled = true,
  children,
}) => {
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [lastRefresh, setLastRefresh] = useState<Date>(new Date());

  const handleRefresh = useCallback(async () => {
    if (isRefreshing) return;

    setIsRefreshing(true);
    try {
      await onRefresh();
      setLastRefresh(new Date());
    } catch (error) {
      console.error('Auto-refresh failed:', error);
    } finally {
      setIsRefreshing(false);
    }
  }, [onRefresh, isRefreshing]);

  useEffect(() => {
    if (!enabled) return;

    const timer = setInterval(() => {
      handleRefresh();
    }, interval);

    return () => clearInterval(timer);
  }, [enabled, interval, handleRefresh]);

  return (
    <>
      {children}
      <Tooltip title={`Auto-refresh every ${interval / 1000}s`}>
        <Tag color={enabled ? 'blue' : 'default'} style={{ fontSize: 11 }}>
          <SyncOutlined spin={isRefreshing} /> Last: {lastRefresh.toLocaleTimeString()}
        </Tag>
      </Tooltip>
    </>
  );
};

// CSS for pulse animation
const styles = `
  @keyframes pulse {
    0%, 100% {
      opacity: 1;
      transform: scale(1);
    }
    50% {
      opacity: 0.5;
      transform: scale(1.2);
    }
  }
`;

// Inject styles
if (typeof document !== 'undefined') {
  const styleSheet = document.createElement('style');
  styleSheet.textContent = styles;
  document.head.appendChild(styleSheet);
}

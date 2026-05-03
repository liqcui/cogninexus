'use client';

import React, { useState, useEffect, useRef } from 'react';
import { Drawer, Button, Space, Input, Typography, Tag, Spin, Alert, Empty } from 'antd';
import {
  CloseOutlined,
  ReloadOutlined,
  SearchOutlined,
  DownloadOutlined,
  SyncOutlined,
} from '@ant-design/icons';
import axios from 'axios';

const { Text } = Typography;

interface LogViewerProps {
  visible: boolean;
  workflowId: string;
  nodeId: string;
  nodeName: string;
  onClose: () => void;
}

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8081';

export function LogViewer({
  visible,
  workflowId,
  nodeId,
  nodeName,
  onClose,
}: LogViewerProps) {
  const [logs, setLogs] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const [searchText, setSearchText] = useState('');
  const [autoScroll, setAutoScroll] = useState(true);
  const [streaming, setStreaming] = useState(false);
  const logContainerRef = useRef<HTMLDivElement>(null);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    if (visible && workflowId && nodeId) {
      loadLogs();
    }

    return () => {
      // Close WebSocket connection when component unmounts
      if (wsRef.current) {
        wsRef.current.close();
        wsRef.current = null;
      }
    };
  }, [visible, workflowId, nodeId]);

  useEffect(() => {
    if (autoScroll && logContainerRef.current) {
      logContainerRef.current.scrollTop = logContainerRef.current.scrollHeight;
    }
  }, [logs, autoScroll]);

  const loadLogs = async () => {
    setLoading(true);
    try {
      const response = await axios.get(
        `${API_BASE_URL}/api/v1/workflows/${workflowId}/logs/${nodeId}`
      );

      if (response.data && response.data.logs) {
        setLogs(response.data.logs);
      } else {
        setLogs('No logs available');
      }
    } catch (error: any) {
      console.error('Failed to load logs:', error);
      setLogs(`Error loading logs: ${error.message}`);
    } finally {
      setLoading(false);
    }
  };

  const startLogStreaming = () => {
    if (wsRef.current) {
      wsRef.current.close();
    }

    setStreaming(true);
    setLogs('');

    // Construct WebSocket URL
    const wsUrl = `${API_BASE_URL.replace('http', 'ws')}/api/v1/workflows/${workflowId}/logs/${nodeId}/stream`;

    try {
      const ws = new WebSocket(wsUrl);
      wsRef.current = ws;

      ws.onopen = () => {
        console.log('WebSocket connection established');
      };

      ws.onmessage = (event) => {
        setLogs((prevLogs) => prevLogs + event.data);
      };

      ws.onerror = (error) => {
        console.error('WebSocket error:', error);
        setLogs((prevLogs) => prevLogs + '\n[WebSocket connection error]');
      };

      ws.onclose = () => {
        console.log('WebSocket connection closed');
        setStreaming(false);
      };
    } catch (error) {
      console.error('Failed to start log streaming:', error);
      setStreaming(false);
    }
  };

  const stopLogStreaming = () => {
    if (wsRef.current) {
      wsRef.current.close();
      wsRef.current = null;
    }
    setStreaming(false);
  };

  const handleDownload = () => {
    const blob = new Blob([logs], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${workflowId}-${nodeId}-logs.txt`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  const highlightedLogs = () => {
    if (!searchText) return logs;

    const lines = logs.split('\n');
    return lines
      .filter((line) => line.toLowerCase().includes(searchText.toLowerCase()))
      .join('\n');
  };

  return (
    <Drawer
      title={
        <Space direction="vertical" size={0}>
          <Text strong style={{ fontSize: 16 }}>
            Node Logs
          </Text>
          <Text type="secondary" style={{ fontSize: 12 }}>
            {nodeName}
          </Text>
        </Space>
      }
      placement="right"
      width={800}
      open={visible}
      onClose={onClose}
      extra={
        <Space>
          <Button
            icon={<ReloadOutlined />}
            onClick={loadLogs}
            disabled={streaming}
          >
            Refresh
          </Button>
          {!streaming ? (
            <Button
              type="primary"
              icon={<SyncOutlined />}
              onClick={startLogStreaming}
            >
              Stream Logs
            </Button>
          ) : (
            <Button danger onClick={stopLogStreaming}>
              Stop Streaming
            </Button>
          )}
          <Button icon={<DownloadOutlined />} onClick={handleDownload}>
            Download
          </Button>
          <Button icon={<CloseOutlined />} onClick={onClose}>
            Close
          </Button>
        </Space>
      }
    >
      <Space direction="vertical" size={16} style={{ width: '100%' }}>
        {/* Search and Controls */}
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Input
            placeholder="Search in logs..."
            prefix={<SearchOutlined />}
            value={searchText}
            onChange={(e) => setSearchText(e.target.value)}
            style={{ width: 300 }}
            allowClear
          />
          <Space>
            <Tag color={streaming ? 'processing' : 'default'}>
              {streaming ? 'Streaming' : 'Static'}
            </Tag>
            <Button
              type="text"
              size="small"
              onClick={() => setAutoScroll(!autoScroll)}
            >
              Auto-scroll: {autoScroll ? 'ON' : 'OFF'}
            </Button>
          </Space>
        </Space>

        {/* Log Display */}
        {loading ? (
          <div style={{ textAlign: 'center', padding: 40 }}>
            <Spin size="large" tip="Loading logs..." />
          </div>
        ) : logs ? (
          <div
            ref={logContainerRef}
            style={{
              backgroundColor: '#1e1e1e',
              color: '#d4d4d4',
              padding: 16,
              borderRadius: 4,
              fontFamily: 'Consolas, Monaco, monospace',
              fontSize: 12,
              lineHeight: '1.6',
              height: 'calc(100vh - 250px)',
              overflowY: 'auto',
              whiteSpace: 'pre-wrap',
              wordBreak: 'break-all',
            }}
          >
            {searchText ? highlightedLogs() : logs}
          </div>
        ) : (
          <Empty description="No logs available" />
        )}

        {/* Info */}
        <Alert
          message="Log Viewing Tips"
          description={
            <ul style={{ paddingLeft: 20, margin: 0 }}>
              <li>Click "Stream Logs" for real-time log updates</li>
              <li>Use the search box to filter log lines</li>
              <li>Toggle auto-scroll to control scrolling behavior</li>
              <li>Download logs for offline analysis</li>
            </ul>
          }
          type="info"
          closable
        />
      </Space>
    </Drawer>
  );
}

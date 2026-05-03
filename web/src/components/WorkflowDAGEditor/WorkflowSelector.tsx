'use client';

import React, { useState, useEffect } from 'react';
import { Modal, List, Card, Tag, Empty, Spin, message, Input, Space } from 'antd';
import {
  SearchOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  SyncOutlined,
  ClockCircleOutlined,
} from '@ant-design/icons';
import { workflowService, Workflow } from '@/services/workflowService';

interface WorkflowSelectorProps {
  visible: boolean;
  onClose: () => void;
  onSelect: (workflow: Workflow) => void;
}

const statusConfig = {
  pending: {
    icon: <ClockCircleOutlined />,
    color: 'default',
    text: 'Pending',
  },
  running: {
    icon: <SyncOutlined spin />,
    color: 'processing',
    text: 'Running',
  },
  succeeded: {
    icon: <CheckCircleOutlined />,
    color: 'success',
    text: 'Succeeded',
  },
  failed: {
    icon: <CloseCircleOutlined />,
    color: 'error',
    text: 'Failed',
  },
};

export function WorkflowSelector({ visible, onClose, onSelect }: WorkflowSelectorProps) {
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [filteredWorkflows, setFilteredWorkflows] = useState<Workflow[]>([]);
  const [loading, setLoading] = useState(false);
  const [searchText, setSearchText] = useState('');

  useEffect(() => {
    if (visible) {
      loadWorkflows();
    }
  }, [visible]);

  useEffect(() => {
    filterWorkflows();
  }, [workflows, searchText]);

  const loadWorkflows = async () => {
    setLoading(true);
    try {
      const data = await workflowService.listWorkflows();
      // Only show workflows with DAG data
      const workflowsWithDAG = data.filter((w) => w.dag && w.dag.nodes && w.dag.nodes.length > 0);
      setWorkflows(workflowsWithDAG);
      if (workflowsWithDAG.length > 0) {
        message.success(`已加载 ${workflowsWithDAG.length} 个工作流`);
      }
    } catch (error) {
      console.error('Failed to load workflows:', error);
      message.error('加载工作流失败');
    } finally {
      setLoading(false);
    }
  };

  const filterWorkflows = () => {
    if (!searchText) {
      setFilteredWorkflows(workflows);
      return;
    }

    const search = searchText.toLowerCase();
    const filtered = workflows.filter(
      (w) =>
        w.name.toLowerCase().includes(search) ||
        w.status?.toLowerCase().includes(search)
    );
    setFilteredWorkflows(filtered);
  };

  const handleSelect = (workflow: Workflow) => {
    onSelect(workflow);
    onClose();
    setSearchText('');
  };

  const formatDate = (dateStr?: string) => {
    if (!dateStr) return 'N/A';
    const date = new Date(dateStr);
    return date.toLocaleString();
  };

  return (
    <Modal
      title="加载现有工作流"
      open={visible}
      onCancel={onClose}
      footer={null}
      width={800}
    >
      <Space direction="vertical" style={{ width: '100%' }} size={16}>
        <Input
          placeholder="搜索工作流..."
          prefix={<SearchOutlined />}
          value={searchText}
          onChange={(e) => setSearchText(e.target.value)}
          allowClear
        />

        {loading ? (
          <div style={{ textAlign: 'center', padding: '60px 0' }}>
            <Spin size="large" tip="加载工作流中..." />
          </div>
        ) : filteredWorkflows.length === 0 ? (
          <Empty
            description={
              searchText
                ? '未找到工作流'
                : '暂无包含DAG数据的工作流。请先使用DAG编辑器创建工作流。'
            }
            style={{ padding: '60px 0' }}
          />
        ) : (
          <List
            dataSource={filteredWorkflows}
            renderItem={(workflow) => {
              const status = workflow.status || 'pending';
              const statusInfo = statusConfig[status as keyof typeof statusConfig] || statusConfig.pending;

              return (
                <List.Item style={{ padding: 0 }}>
                  <Card
                    hoverable
                    onClick={() => handleSelect(workflow)}
                    style={{ width: '100%', marginBottom: 8 }}
                    bodyStyle={{ padding: 16 }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'start' }}>
                      <div style={{ flex: 1, minWidth: 0 }}>
                        <div
                          style={{
                            fontSize: 16,
                            fontWeight: 500,
                            marginBottom: 8,
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                            whiteSpace: 'nowrap',
                          }}
                        >
                          {workflow.name}
                        </div>
                        <Space size={8} wrap>
                          <Tag icon={statusInfo.icon} color={statusInfo.color}>
                            {statusInfo.text}
                          </Tag>
                          {workflow.dag?.nodes && (
                            <Tag>{workflow.dag.nodes.length} nodes</Tag>
                          )}
                          {workflow.dag?.edges && (
                            <Tag>{workflow.dag.edges.length} edges</Tag>
                          )}
                        </Space>
                        <div
                          style={{
                            fontSize: 12,
                            color: '#999',
                            marginTop: 8,
                          }}
                        >
                          Created: {formatDate(workflow.created_at)}
                        </div>
                      </div>
                    </div>
                  </Card>
                </List.Item>
              );
            }}
          />
        )}
      </Space>
    </Modal>
  );
}

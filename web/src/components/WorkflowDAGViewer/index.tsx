'use client';

import React, { useState, useEffect, useCallback, useRef } from 'react';
import {
  ReactFlow,
  Node,
  Edge,
  Controls,
  Background,
  MiniMap,
  useNodesState,
  useEdgesState,
  BackgroundVariant,
  NodeTypes,
  MarkerType,
} from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import { Card, Button, Space, message, Spin, Empty, Tag, Modal, Descriptions } from 'antd';
import {
  ReloadOutlined,
  FullscreenOutlined,
  FileTextOutlined,
  SyncOutlined,
} from '@ant-design/icons';
import dagre from 'dagre';
import { StepNode, StepNodeData } from '../WorkflowDAGEditor/StepNode';
import { workflowService, WorkflowDAG, WorkflowNode } from '@/services/workflowService';
import { LogViewer } from './LogViewer';

const nodeTypes: NodeTypes = {
  stepNode: StepNode,
};

interface WorkflowDAGViewerProps {
  workflowId: string;
  autoRefresh?: boolean;
  refreshInterval?: number; // in seconds
}

const dagreGraph = new dagre.graphlib.Graph();
dagreGraph.setDefaultEdgeLabel(() => ({}));

const nodeWidth = 220;
const nodeHeight = 120;

const getLayoutedElements = (
  nodes: Node[],
  edges: Edge[],
  direction = 'TB'
) => {
  const isHorizontal = direction === 'LR';
  dagreGraph.setGraph({ rankdir: direction });

  nodes.forEach((node) => {
    dagreGraph.setNode(node.id, { width: nodeWidth, height: nodeHeight });
  });

  edges.forEach((edge) => {
    dagreGraph.setEdge(edge.source, edge.target);
  });

  dagre.layout(dagreGraph);

  const layoutedNodes = nodes.map((node) => {
    const nodeWithPosition = dagreGraph.node(node.id);
    return {
      ...node,
      position: {
        x: nodeWithPosition.x - nodeWidth / 2,
        y: nodeWithPosition.y - nodeHeight / 2,
      },
    };
  });

  return { nodes: layoutedNodes, edges };
};

const mapPhaseToStatus = (
  phase: string
): 'pending' | 'running' | 'succeeded' | 'failed' | 'error' => {
  const lowerPhase = phase.toLowerCase();
  if (lowerPhase.includes('running')) return 'running';
  if (lowerPhase.includes('succeed')) return 'succeeded';
  if (lowerPhase.includes('fail') || lowerPhase.includes('error')) return 'failed';
  return 'pending';
};

export function WorkflowDAGViewer({
  workflowId,
  autoRefresh = true,
  refreshInterval = 5,
}: WorkflowDAGViewerProps) {
  const [nodes, setNodes, onNodesChange] = useNodesState<StepNodeData>([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState([]);
  const [loading, setLoading] = useState(true);
  const [selectedNode, setSelectedNode] = useState<WorkflowNode | null>(null);
  const [logViewerVisible, setLogViewerVisible] = useState(false);
  const [nodeDetailsVisible, setNodeDetailsVisible] = useState(false);
  const refreshTimerRef = useRef<NodeJS.Timeout | null>(null);

  const loadWorkflowDAG = useCallback(async () => {
    try {
      const dag = await workflowService.getWorkflowDAG(workflowId);

      // Convert WorkflowNode to React Flow Node
      const reactFlowNodes: Node<StepNodeData>[] = dag.nodes.map((node) => {
        // Determine icon based on node name/type
        let icon = '🔧';
        if (node.name.includes('gpu') || node.name.includes('GPU')) icon = '🎮';
        if (node.name.includes('train') || node.name.includes('training')) icon = '🔥';
        if (node.name.includes('data') || node.name.includes('load')) icon = '📊';
        if (node.name.includes('test') || node.name.includes('eval')) icon = '✅';
        if (node.name.includes('log') || node.name.includes('tensorboard')) icon = '📈';

        return {
          id: node.id,
          type: 'stepNode',
          position: { x: 0, y: 0 }, // Will be set by auto-layout
          data: {
            label: node.display_name || node.name,
            stepDefId: node.id,
            type: node.type,
            icon: icon,
            category: node.type,
            status: mapPhaseToStatus(node.phase),
            parameters: {},
          },
        };
      });

      // Convert edges
      const reactFlowEdges: Edge[] = dag.edges.map((edge, idx) => ({
        id: `edge-${idx}`,
        source: edge.source,
        target: edge.target,
        type: 'smoothstep',
        animated: false,
        style: {
          stroke: '#91d5ff',
          strokeWidth: 2,
          strokeDasharray: '5,5',
        },
        markerEnd: {
          type: MarkerType.ArrowClosed,
          color: '#91d5ff',
          width: 20,
          height: 20,
        },
      }));

      // Apply auto-layout
      const { nodes: layoutedNodes, edges: layoutedEdges } = getLayoutedElements(
        reactFlowNodes,
        reactFlowEdges,
        'TB'
      );

      setNodes(layoutedNodes);
      setEdges(layoutedEdges);
      setLoading(false);
    } catch (error) {
      console.error('Failed to load workflow DAG:', error);
      message.error('Failed to load workflow visualization');
      setLoading(false);
    }
  }, [workflowId, setNodes, setEdges]);

  useEffect(() => {
    loadWorkflowDAG();

    if (autoRefresh) {
      refreshTimerRef.current = setInterval(() => {
        loadWorkflowDAG();
      }, refreshInterval * 1000);
    }

    return () => {
      if (refreshTimerRef.current) {
        clearInterval(refreshTimerRef.current);
      }
    };
  }, [loadWorkflowDAG, autoRefresh, refreshInterval]);

  const handleNodeClick = useCallback(
    async (event: React.MouseEvent, node: Node<StepNodeData>) => {
      try {
        const dag = await workflowService.getWorkflowDAG(workflowId);
        const workflowNode = dag.nodes.find((n) => n.id === node.id);
        if (workflowNode) {
          setSelectedNode(workflowNode);
          setNodeDetailsVisible(true);
        }
      } catch (error) {
        console.error('Failed to load node details:', error);
        message.error('Failed to load node details');
      }
    },
    [workflowId]
  );

  const handleShowLogs = () => {
    if (selectedNode) {
      setNodeDetailsVisible(false);
      setLogViewerVisible(true);
    }
  };

  const handleRefresh = () => {
    setLoading(true);
    loadWorkflowDAG();
  };

  const getStatusColor = (status: string) => {
    const statusColors: Record<string, string> = {
      pending: 'default',
      running: 'processing',
      succeeded: 'success',
      failed: 'error',
      error: 'error',
    };
    return statusColors[status] || 'default';
  };

  if (loading) {
    return (
      <div
        style={{
          height: '100%',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        <Spin size="large" tip="Loading workflow visualization..." />
      </div>
    );
  }

  if (nodes.length === 0) {
    return (
      <div
        style={{
          height: '100%',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        <Empty description="No workflow nodes available" />
      </div>
    );
  }

  return (
    <div style={{ height: '100%', display: 'flex', flexDirection: 'column' }}>
      {/* Toolbar */}
      <div
        style={{
          padding: '12px 16px',
          borderBottom: '1px solid #f0f0f0',
          backgroundColor: '#fff',
        }}
      >
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Space>
            <Tag color="blue">Workflow ID: {workflowId}</Tag>
            {autoRefresh && (
              <Tag icon={<SyncOutlined spin />} color="processing">
                Auto-refreshing every {refreshInterval}s
              </Tag>
            )}
          </Space>

          <Space>
            <Button icon={<ReloadOutlined />} onClick={handleRefresh}>
              Refresh
            </Button>
          </Space>
        </Space>
      </div>

      {/* Canvas */}
      <div style={{ flex: 1, backgroundColor: '#f5f5f5' }}>
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          onNodeClick={handleNodeClick}
          nodeTypes={nodeTypes}
          fitView
          attributionPosition="bottom-left"
          nodesDraggable={false}
          nodesConnectable={false}
          elementsSelectable={true}
        >
          <Background variant={BackgroundVariant.Dots} gap={16} size={1} />
          <Controls />
          <MiniMap
            nodeColor={(node) => {
              switch (node.data.status) {
                case 'succeeded':
                  return '#52c41a';
                case 'failed':
                case 'error':
                  return '#ff4d4f';
                case 'running':
                  return '#1890ff';
                default:
                  return '#d9d9d9';
              }
            }}
          />
        </ReactFlow>
      </div>

      {/* Node Details Modal */}
      <Modal
        title={`Node Details: ${selectedNode?.display_name || selectedNode?.name}`}
        open={nodeDetailsVisible}
        onCancel={() => setNodeDetailsVisible(false)}
        footer={[
          <Button key="logs" icon={<FileTextOutlined />} onClick={handleShowLogs}>
            View Logs
          </Button>,
          <Button key="close" onClick={() => setNodeDetailsVisible(false)}>
            Close
          </Button>,
        ]}
        width={600}
      >
        {selectedNode && (
          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label="Node ID">{selectedNode.id}</Descriptions.Item>
            <Descriptions.Item label="Name">{selectedNode.name}</Descriptions.Item>
            <Descriptions.Item label="Display Name">
              {selectedNode.display_name}
            </Descriptions.Item>
            <Descriptions.Item label="Type">{selectedNode.type}</Descriptions.Item>
            <Descriptions.Item label="Status">
              <Tag color={getStatusColor(selectedNode.phase)}>
                {selectedNode.phase.toUpperCase()}
              </Tag>
            </Descriptions.Item>
            {selectedNode.message && (
              <Descriptions.Item label="Message">{selectedNode.message}</Descriptions.Item>
            )}
            {selectedNode.started_at && (
              <Descriptions.Item label="Started At">
                {new Date(selectedNode.started_at).toLocaleString()}
              </Descriptions.Item>
            )}
            {selectedNode.finished_at && (
              <Descriptions.Item label="Finished At">
                {new Date(selectedNode.finished_at).toLocaleString()}
              </Descriptions.Item>
            )}
            {selectedNode.started_at && selectedNode.finished_at && (
              <Descriptions.Item label="Duration">
                {(
                  (new Date(selectedNode.finished_at).getTime() -
                    new Date(selectedNode.started_at).getTime()) /
                  1000
                ).toFixed(2)}{' '}
                seconds
              </Descriptions.Item>
            )}
          </Descriptions>
        )}
      </Modal>

      {/* Log Viewer */}
      <LogViewer
        visible={logViewerVisible}
        workflowId={workflowId}
        nodeId={selectedNode?.id || ''}
        nodeName={selectedNode?.display_name || selectedNode?.name || ''}
        onClose={() => {
          setLogViewerVisible(false);
          setSelectedNode(null);
        }}
      />
    </div>
  );
}

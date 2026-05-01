'use client';

import React, { useCallback, useEffect, useState } from 'react';
import ReactFlow, {
  Node,
  Edge,
  Controls,
  Background,
  MiniMap,
  useNodesState,
  useEdgesState,
  MarkerType,
  Position,
  NodeProps,
  Handle,
} from 'reactflow';
import 'reactflow/dist/style.css';
import { Card, Tag, Spin, Empty, Typography, Space, Tooltip } from 'antd';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  SyncOutlined,
  ClockCircleOutlined,
  PlayCircleOutlined,
  RocketOutlined,
  BarChartOutlined,
  FileTextOutlined,
  ExperimentOutlined,
} from '@ant-design/icons';
import dagre from 'dagre';
import { parseArgoWorkflowToDAG, validateDAGData, createSampleDAG } from '@/utils/dagParser';

const { Text } = Typography;

// 节点类型图标映射
const nodeIcons: Record<string, React.ReactNode> = {
  benchmark: <RocketOutlined style={{ fontSize: 20 }} />,
  collect: <BarChartOutlined style={{ fontSize: 20 }} />,
  analyze: <ExperimentOutlined style={{ fontSize: 20 }} />,
  report: <FileTextOutlined style={{ fontSize: 20 }} />,
  default: <PlayCircleOutlined style={{ fontSize: 20 }} />,
};

// 状态颜色映射
const statusColors: Record<string, { bg: string; border: string; text: string }> = {
  Pending: { bg: '#f0f0f0', border: '#d9d9d9', text: '#595959' },
  Running: { bg: '#e6f7ff', border: '#1890ff', text: '#1890ff' },
  Succeeded: { bg: '#f6ffed', border: '#52c41a', text: '#52c41a' },
  Failed: { bg: '#fff1f0', border: '#ff4d4f', text: '#ff4d4f' },
  Error: { bg: '#fff1f0', border: '#ff4d4f', text: '#ff4d4f' },
  Skipped: { bg: '#fafafa', border: '#8c8c8c', text: '#8c8c8c' },
};

// 状态图标映射
const statusIcons: Record<string, React.ReactNode> = {
  Pending: <ClockCircleOutlined />,
  Running: <SyncOutlined spin />,
  Succeeded: <CheckCircleOutlined />,
  Failed: <CloseCircleOutlined />,
  Error: <CloseCircleOutlined />,
  Skipped: <ClockCircleOutlined />,
};

// 自定义节点组件
const CustomNode = ({ data }: NodeProps) => {
  const status = data.status || 'Pending';
  const colors = statusColors[status] || statusColors.Pending;
  const icon = nodeIcons[data.type] || nodeIcons.default;
  const statusIcon = statusIcons[status];

  return (
    <div
      style={{
        padding: '12px 16px',
        borderRadius: 8,
        background: colors.bg,
        border: `2px solid ${colors.border}`,
        minWidth: 180,
        boxShadow: '0 2px 8px rgba(0,0,0,0.1)',
      }}
    >
      <Handle type="target" position={Position.Top} />

      <Space direction="vertical" size={4} style={{ width: '100%' }}>
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Space>
            {icon}
            <Text strong style={{ fontSize: 14 }}>
              {data.label}
            </Text>
          </Space>
        </Space>

        <Tag
          icon={statusIcon}
          color={status === 'Succeeded' ? 'success' :
                 status === 'Failed' || status === 'Error' ? 'error' :
                 status === 'Running' ? 'processing' : 'default'}
          style={{ marginRight: 0 }}
        >
          {status}
        </Tag>

        {data.duration && (
          <Text type="secondary" style={{ fontSize: 12 }}>
            Duration: {data.duration}
          </Text>
        )}
      </Space>

      <Handle type="source" position={Position.Bottom} />
    </div>
  );
};

const nodeTypes = {
  custom: CustomNode,
};

// Dagre布局配置
const dagreGraph = new dagre.graphlib.Graph();
dagreGraph.setDefaultEdgeLabel(() => ({}));

const nodeWidth = 200;
const nodeHeight = 100;

const getLayoutedElements = (nodes: Node[], edges: Edge[], direction = 'TB') => {
  const isHorizontal = direction === 'LR';
  dagreGraph.setGraph({ rankdir: direction, ranksep: 80, nodesep: 50 });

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
      targetPosition: isHorizontal ? Position.Left : Position.Top,
      sourcePosition: isHorizontal ? Position.Right : Position.Bottom,
      position: {
        x: nodeWithPosition.x - nodeWidth / 2,
        y: nodeWithPosition.y - nodeHeight / 2,
      },
    };
  });

  return { nodes: layoutedNodes, edges };
};

interface WorkflowDAGProps {
  workflowId: string;
  dagData?: any;
  loading?: boolean;
  direction?: 'TB' | 'LR'; // TB: top-bottom, LR: left-right
}

const WorkflowDAG: React.FC<WorkflowDAGProps> = ({
  workflowId,
  dagData,
  loading = false,
  direction = 'TB',
}) => {
  const [nodes, setNodes, onNodesChange] = useNodesState([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState([]);

  useEffect(() => {
    if (!dagData) return;

    // 解析DAG数据
    let parsedData = dagData;

    // 如果是Argo Workflows格式，先解析
    if (dagData.nodes && typeof dagData.nodes === 'object' && !Array.isArray(dagData.nodes)) {
      parsedData = parseArgoWorkflowToDAG(dagData);
    }

    // 验证数据格式
    if (!validateDAGData(parsedData)) {
      console.error('Invalid DAG data format');
      return;
    }

    // 转换为ReactFlow格式
    const flowNodes: Node[] = [];
    const flowEdges: Edge[] = [];

    parsedData.nodes.forEach((node: any) => {
      flowNodes.push({
        id: node.id,
        type: 'custom',
        data: {
          label: node.name || node.id,
          type: node.type || 'default',
          status: node.status || 'Pending',
          duration: node.duration,
        },
        position: { x: 0, y: 0 }, // Will be set by layout
      });
    });

    parsedData.edges.forEach((edge: any, index: number) => {
      flowEdges.push({
        id: `e${index}-${edge.from}-${edge.to}`,
        source: edge.from,
        target: edge.to,
        type: 'smoothstep',
        animated: true,
        markerEnd: {
          type: MarkerType.ArrowClosed,
        },
        style: { stroke: '#1890ff', strokeWidth: 2 },
      });
    });

    // 应用自动布局
    const { nodes: layoutedNodes, edges: layoutedEdges } = getLayoutedElements(
      flowNodes,
      flowEdges,
      direction
    );

    setNodes(layoutedNodes);
    setEdges(layoutedEdges);
  }, [dagData, direction, setNodes, setEdges]);

  if (loading) {
    return (
      <div style={{
        height: 500,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center'
      }}>
        <Spin size="large" tip="Loading workflow DAG..." />
      </div>
    );
  }

  if (!dagData || !dagData.nodes || dagData.nodes.length === 0) {
    return (
      <div style={{
        height: 500,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center'
      }}>
        <Empty description="No workflow DAG data available" />
      </div>
    );
  }

  return (
    <div style={{ height: 500, width: '100%' }}>
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        nodeTypes={nodeTypes}
        fitView
        attributionPosition="bottom-left"
      >
        <Background />
        <Controls />
        <MiniMap
          nodeColor={(node) => {
            const status = node.data.status || 'Pending';
            const colors = statusColors[status];
            return colors.border;
          }}
          maskColor="rgba(0, 0, 0, 0.1)"
        />
      </ReactFlow>
    </div>
  );
};

export default WorkflowDAG;

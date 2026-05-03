'use client';

import React, { useState, useCallback, useRef, useEffect } from 'react';
import {
  ReactFlow,
  Node,
  Edge,
  Controls,
  Background,
  MiniMap,
  useNodesState,
  useEdgesState,
  addEdge,
  Connection,
  BackgroundVariant,
  NodeTypes,
  MarkerType,
} from '@xyflow/react';
import '@xyflow/react/dist/style.css';
import { Button, Space, Input, message, Modal, Form, Dropdown } from 'antd';
import {
  SaveOutlined,
  PlayCircleOutlined,
  ClearOutlined,
  LayoutOutlined,
  PlusOutlined,
  FolderOpenOutlined,
  AppstoreAddOutlined,
  DownOutlined,
} from '@ant-design/icons';
import dagre from 'dagre';
import { StepNode, StepNodeData } from './StepNode';
import { StepLibrary } from './StepLibrary';
import { NodeConfigPanel } from './NodeConfigPanel';
import { CreateCustomStepModal } from './CreateCustomStepModal';
import { TemplateSelector } from './TemplateSelector';
import { WorkflowSelector } from './WorkflowSelector';
import { StepDefinition, stepService } from '@/services/stepService';
import { workflowService, DAGNode, DAGEdge, WorkflowTemplate, Workflow } from '@/services/workflowService';

const nodeTypes: NodeTypes = {
  stepNode: StepNode,
};

interface WorkflowDAGEditorProps {
  initialNodes?: Node<StepNodeData>[];
  initialEdges?: Edge[];
  workflowId?: string;
  readOnly?: boolean;
  onSave?: (nodes: Node<StepNodeData>[], edges: Edge[]) => void;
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

export function WorkflowDAGEditor({
  initialNodes = [],
  initialEdges = [],
  workflowId,
  readOnly = false,
  onSave,
}: WorkflowDAGEditorProps) {
  const [nodes, setNodes, onNodesChange] = useNodesState<StepNodeData>(initialNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(initialEdges);
  const [workflowName, setWorkflowName] = useState('');
  const [saving, setSaving] = useState(false);
  const reactFlowWrapper = useRef<HTMLDivElement>(null);
  const [reactFlowInstance, setReactFlowInstance] = useState<any>(null);
  const nodeIdCounter = useRef(0);
  const [selectedNode, setSelectedNode] = useState<Node<StepNodeData> | null>(null);
  const [selectedStepDef, setSelectedStepDef] = useState<StepDefinition | null>(null);
  const [configPanelVisible, setConfigPanelVisible] = useState(false);
  const [createStepModalVisible, setCreateStepModalVisible] = useState(false);
  const [templateSelectorVisible, setTemplateSelectorVisible] = useState(false);
  const [workflowSelectorVisible, setWorkflowSelectorVisible] = useState(false);
  const [stepLibraryKey, setStepLibraryKey] = useState(0);

  const onConnect = useCallback(
    (connection: Connection) => {
      setEdges((eds) =>
        addEdge(
          {
            ...connection,
            type: 'smoothstep',
            animated: true,
            markerEnd: { type: MarkerType.ArrowClosed },
          },
          eds
        )
      );
    },
    [setEdges]
  );

  const onDragOver = useCallback((event: React.DragEvent) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = 'move';
  }, []);

  const onDrop = useCallback(
    (event: React.DragEvent) => {
      event.preventDefault();

      const stepData = event.dataTransfer.getData('application/reactflow');
      if (!stepData || !reactFlowWrapper.current || !reactFlowInstance) {
        return;
      }

      const step: StepDefinition = JSON.parse(stepData);
      const reactFlowBounds = reactFlowWrapper.current.getBoundingClientRect();
      const position = reactFlowInstance.screenToFlowPosition({
        x: event.clientX - reactFlowBounds.left,
        y: event.clientY - reactFlowBounds.top,
      });

      const newNode: Node<StepNodeData> = {
        id: `node-${++nodeIdCounter.current}`,
        type: 'stepNode',
        position,
        data: {
          label: step.name,
          stepDefId: step.id,
          type: step.type,
          icon: step.icon,
          category: step.category,
          status: 'pending',
          gpu: step.resources?.gpu,
          parameters: {},
        },
      };

      setNodes((nds) => nds.concat(newNode));
    },
    [reactFlowInstance, setNodes]
  );

  const onStepDragStart = (step: StepDefinition) => {
    // Visual feedback when dragging starts
  };

  const handleNodeClick = useCallback(
    async (event: React.MouseEvent, node: Node<StepNodeData>) => {
      setSelectedNode(node);

      // Fetch step definition
      try {
        const stepDef = await stepService.getStep(node.data.stepDefId);
        setSelectedStepDef(stepDef);
        setConfigPanelVisible(true);
      } catch (error) {
        console.error('Failed to load step definition:', error);
        message.error('加载步骤配置失败');
      }
    },
    []
  );

  const handleConfigSave = useCallback(
    (nodeId: string, parameters: Record<string, any>) => {
      setNodes((nds) =>
        nds.map((node) => {
          if (node.id === nodeId) {
            return {
              ...node,
              data: {
                ...node.data,
                parameters,
              },
            };
          }
          return node;
        })
      );
      message.success('节点配置已保存');
      setConfigPanelVisible(false);
    },
    [setNodes]
  );

  const handleConfigClose = useCallback(() => {
    setConfigPanelVisible(false);
    setSelectedNode(null);
    setSelectedStepDef(null);
  }, []);

  const handleAutoLayout = () => {
    const { nodes: layoutedNodes, edges: layoutedEdges } = getLayoutedElements(
      nodes,
      edges,
      'TB'
    );
    setNodes(layoutedNodes);
    setEdges(layoutedEdges);
  };

  const handleClear = () => {
    Modal.confirm({
      title: '清空工作流',
      content: 'Are you sure you want to clear all nodes and edges?',
      okText: 'Yes',
      okType: 'danger',
      cancelText: 'No',
      onOk: () => {
        setNodes([]);
        setEdges([]);
        message.success('工作流已清空');
      },
    });
  };

  const handleCreateStepSuccess = () => {
    // Refresh step library
    setStepLibraryKey((prev) => prev + 1);
    message.success('步骤库已刷新');
  };

  const loadDAGFromTemplate = async (template: WorkflowTemplate) => {
    try {
      // Check if template has DAG structure
      if (!template.dag || !template.dag.nodes || template.dag.nodes.length === 0) {
        message.warning('此模板暂不支持直接加载，请使用向导创建工作流');
        return;
      }

      // Clear existing workflow
      setNodes([]);
      setEdges([]);

      // Load step definitions for each node
      const stepDefMap = new Map<string, StepDefinition>();
      for (const node of template.dag.nodes) {
        const stepDef = await stepService.getStep(node.step_def_id);
        stepDefMap.set(node.id, stepDef);
      }

      // Create React Flow nodes
      const newNodes: Node<StepNodeData>[] = template.dag.nodes.map((node) => {
        const stepDef = stepDefMap.get(node.id)!;
        return {
          id: node.id,
          type: 'stepNode',
          position: { x: 0, y: 0 }, // Will be laid out
          data: {
            label: node.display_name || stepDef.name,
            stepDefId: node.step_def_id,
            type: stepDef.type,
            icon: stepDef.icon,
            category: stepDef.category,
            status: 'pending',
            gpu: stepDef.resources?.gpu,
            parameters: node.parameters || {},
          },
        };
      });

      // Create React Flow edges
      const newEdges: Edge[] = template.dag.edges.map((edge) => ({
        id: `${edge.source}-${edge.target}`,
        source: edge.source,
        target: edge.target,
        type: 'smoothstep',
        animated: true,
        markerEnd: { type: MarkerType.ArrowClosed },
      }));

      setNodes(newNodes);
      setEdges(newEdges);

      // Auto layout
      setTimeout(() => {
        const { nodes: layoutedNodes, edges: layoutedEdges } = getLayoutedElements(
          newNodes,
          newEdges,
          'TB'
        );
        setNodes(layoutedNodes);
        setEdges(layoutedEdges);
      }, 100);

      setWorkflowName(template.name + ' (副本)');
      message.success(`已加载模板: ${template.name}`);
    } catch (error) {
      console.error('Failed to load template:', error);
      message.error('加载模板失败');
    }
  };

  const loadDAGFromWorkflow = async (workflow: Workflow) => {
    try {
      if (!workflow.dag || !workflow.dag.nodes) {
        message.error('该工作流没有DAG数据');
        return;
      }

      // Clear existing workflow
      setNodes([]);
      setEdges([]);

      // Load step definitions for each node
      const stepDefMap = new Map<string, StepDefinition>();
      for (const node of workflow.dag.nodes) {
        const stepDef = await stepService.getStep(node.step_def_id);
        stepDefMap.set(node.id, stepDef);
      }

      // Create React Flow nodes
      const newNodes: Node<StepNodeData>[] = workflow.dag.nodes.map((node) => {
        const stepDef = stepDefMap.get(node.id)!;
        return {
          id: node.id,
          type: 'stepNode',
          position: { x: 0, y: 0 }, // Will be laid out
          data: {
            label: node.display_name || stepDef.name,
            stepDefId: node.step_def_id,
            type: stepDef.type,
            icon: stepDef.icon,
            category: stepDef.category,
            status: 'pending',
            gpu: stepDef.resources?.gpu,
            parameters: node.parameters || {},
          },
        };
      });

      // Create React Flow edges
      const newEdges: Edge[] = workflow.dag.edges.map((edge) => ({
        id: `${edge.source}-${edge.target}`,
        source: edge.source,
        target: edge.target,
        type: 'smoothstep',
        animated: true,
        markerEnd: { type: MarkerType.ArrowClosed },
      }));

      setNodes(newNodes);
      setEdges(newEdges);

      // Auto layout
      setTimeout(() => {
        const { nodes: layoutedNodes, edges: layoutedEdges } = getLayoutedElements(
          newNodes,
          newEdges,
          'TB'
        );
        setNodes(layoutedNodes);
        setEdges(layoutedEdges);
      }, 100);

      setWorkflowName(workflow.name + ' (copy)');
      message.success(`已加载工作流: ${workflow.name}`);
    } catch (error) {
      console.error('Failed to load workflow:', error);
      message.error('加载工作流失败');
    }
  };

  const handleSave = async () => {
    if (!workflowName) {
      message.error('请输入工作流名称');
      return;
    }

    if (nodes.length === 0) {
      message.error('请至少添加一个步骤到工作流');
      return;
    }

    setSaving(true);
    try {
      // Convert React Flow nodes/edges to DAG format
      const dagNodes: DAGNode[] = nodes.map((node) => ({
        id: node.id,
        step_def_id: node.data.stepDefId,
        name: node.id,
        display_name: node.data.label,
        parameters: node.data.parameters || {},
        dependencies: edges
          .filter((edge) => edge.target === node.id)
          .map((edge) => edge.source),
      }));

      const dagEdges: DAGEdge[] = edges.map((edge) => ({
        source: edge.source,
        target: edge.target,
      }));

      const workflow = await workflowService.createFromDAG({
        name: workflowName,
        nodes: dagNodes,
        edges: dagEdges,
      });

      message.success(`工作流 "${workflowName}" 创建成功!`);

      if (onSave) {
        onSave(nodes, edges);
      }

      // Reset after successful save
      setWorkflowName('');
      setNodes([]);
      setEdges([]);
    } catch (error) {
      console.error('Error saving workflow:', error);
      message.error('创建工作流失败');
    } finally {
      setSaving(false);
    }
  };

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
            <Input
              placeholder="输入工作流名称..."
              value={workflowName}
              onChange={(e) => setWorkflowName(e.target.value)}
              style={{ width: 300 }}
              disabled={readOnly}
            />
            <Dropdown
              menu={{
                items: [
                  {
                    key: 'template',
                    icon: <AppstoreAddOutlined />,
                    label: '从模板加载',
                    onClick: () => setTemplateSelectorVisible(true),
                  },
                  {
                    key: 'workflow',
                    icon: <FolderOpenOutlined />,
                    label: '从工作流加载',
                    onClick: () => setWorkflowSelectorVisible(true),
                  },
                ],
              }}
              disabled={readOnly}
            >
              <Button icon={<FolderOpenOutlined />}>
                加载 <DownOutlined />
              </Button>
            </Dropdown>
          </Space>

          <Space>
            <Button
              icon={<LayoutOutlined />}
              onClick={handleAutoLayout}
              disabled={nodes.length === 0}
            >
              自动布局
            </Button>
            <Button
              icon={<ClearOutlined />}
              onClick={handleClear}
              disabled={readOnly || nodes.length === 0}
            >
              清空
            </Button>
            <Button
              type="primary"
              icon={<SaveOutlined />}
              onClick={handleSave}
              loading={saving}
              disabled={readOnly || nodes.length === 0 || !workflowName}
            >
              保存并提交
            </Button>
          </Space>
        </Space>
      </div>

      {/* Main Canvas */}
      <div style={{ flex: 1, display: 'flex', gap: 0, backgroundColor: '#f5f5f5' }}>
        {/* Step Library Sidebar */}
        <div style={{ width: 320, borderRight: '1px solid #f0f0f0', backgroundColor: '#fff', overflow: 'auto' }}>
          <StepLibrary
            onStepDragStart={onStepDragStart}
            onCreateCustomStep={() => setCreateStepModalVisible(true)}
            refreshKey={stepLibraryKey}
          />
        </div>

        {/* DAG Canvas */}
        <div
          ref={reactFlowWrapper}
          style={{ flex: 1 }}
        >
          <ReactFlow
            nodes={nodes}
            edges={edges}
            onNodesChange={onNodesChange}
            onEdgesChange={onEdgesChange}
            onConnect={onConnect}
            onDrop={onDrop}
            onDragOver={onDragOver}
            onNodeClick={handleNodeClick}
            onInit={setReactFlowInstance}
            nodeTypes={nodeTypes}
            fitView
            attributionPosition="bottom-left"
            defaultEdgeOptions={{
              type: 'smoothstep',
              animated: true,
              style: { strokeWidth: 2 },
            }}
          >
            <Background
              variant={BackgroundVariant.Dots}
              gap={20}
              size={1.5}
              color="#e0e0e0"
            />
            <Controls
              showInteractive={false}
              style={{
                bottom: 20,
                left: 'auto',
                right: 20,
              }}
            />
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
              style={{
                bottom: 20,
                right: 20,
                top: 'auto',
                left: 'auto',
              }}
              maskColor="rgba(0,0,0,0.05)"
            />
          </ReactFlow>
        </div>
      </div>

      {/* Node Configuration Panel */}
      <NodeConfigPanel
        visible={configPanelVisible}
        node={selectedNode}
        stepDefinition={selectedStepDef}
        onClose={handleConfigClose}
        onSave={handleConfigSave}
      />

      {/* Create Custom Step Modal */}
      <CreateCustomStepModal
        visible={createStepModalVisible}
        onClose={() => setCreateStepModalVisible(false)}
        onSuccess={handleCreateStepSuccess}
      />

      {/* Template Selector */}
      <TemplateSelector
        visible={templateSelectorVisible}
        onClose={() => setTemplateSelectorVisible(false)}
        onSelect={loadDAGFromTemplate}
      />

      {/* Workflow Selector */}
      <WorkflowSelector
        visible={workflowSelectorVisible}
        onClose={() => setWorkflowSelectorVisible(false)}
        onSelect={loadDAGFromWorkflow}
      />
    </div>
  );
}

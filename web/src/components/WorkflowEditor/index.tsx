'use client';

import React, { useCallback, useState, useRef } from 'react';
import ReactFlow, {
  Node,
  Edge,
  Controls,
  Background,
  MiniMap,
  useNodesState,
  useEdgesState,
  addEdge,
  Connection,
  NodeTypes,
  MarkerType,
  Position,
  Panel,
  ReactFlowProvider,
  useReactFlow,
} from 'reactflow';
import 'reactflow/dist/style.css';
import {
  Card,
  Button,
  Space,
  Drawer,
  Form,
  Input,
  Select,
  InputNumber,
  message,
  Tabs,
  Typography,
  Divider,
  Switch,
  Tag,
  Collapse,
} from 'antd';
import {
  PlusOutlined,
  SaveOutlined,
  PlayCircleOutlined,
  CodeOutlined,
  DeleteOutlined,
  CopyOutlined,
  DownloadOutlined,
  RocketOutlined,
  BarChartOutlined,
  ExperimentOutlined,
  FileTextOutlined,
  SettingOutlined,
} from '@ant-design/icons';
import { CustomNode } from '../WorkflowDAG';
import yaml from 'js-yaml';

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;
const { TabPane } = Tabs;
const { Panel: CollapsePanel } = Collapse;

// 节点模板定义
const nodeTemplates = {
  benchmark: {
    type: 'benchmark',
    label: 'GPU Benchmark',
    icon: <RocketOutlined />,
    description: 'Run GPU benchmark tests',
    defaultParams: {
      testType: 'gpu',
      duration: 300,
      gpuCount: 1,
    },
  },
  collect: {
    type: 'collect',
    label: 'Collect Results',
    icon: <BarChartOutlined />,
    description: 'Collect benchmark results',
    defaultParams: {},
  },
  analyze: {
    type: 'analyze',
    label: 'AI Analysis',
    icon: <ExperimentOutlined />,
    description: 'Analyze results with AI',
    defaultParams: {
      enableLLM: true,
      model: 'gpt-4',
    },
  },
  report: {
    type: 'report',
    label: 'Generate Report',
    icon: <FileTextOutlined />,
    description: 'Generate PDF/HTML reports',
    defaultParams: {
      format: 'both',
    },
  },
};

interface WorkflowEditorProps {
  initialWorkflow?: {
    nodes: Node[];
    edges: Edge[];
  };
  onSave?: (workflow: any) => void;
  onRun?: (workflow: any) => void;
}

const WorkflowEditorInner: React.FC<WorkflowEditorProps> = ({
  initialWorkflow,
  onSave,
  onRun,
}) => {
  const reactFlowWrapper = useRef<HTMLDivElement>(null);
  const [nodes, setNodes, onNodesChange] = useNodesState(initialWorkflow?.nodes || []);
  const [edges, setEdges, onEdgesChange] = useEdgesState(initialWorkflow?.edges || []);
  const [selectedNode, setSelectedNode] = useState<Node | null>(null);
  const [configDrawerVisible, setConfigDrawerVisible] = useState(false);
  const [yamlDrawerVisible, setYamlDrawerVisible] = useState(false);
  const [form] = Form.useForm();
  const { project } = useReactFlow();

  const nodeTypes: NodeTypes = {
    custom: CustomNode,
  };

  // 连接节点
  const onConnect = useCallback(
    (params: Connection) => {
      const newEdge = {
        ...params,
        type: 'smoothstep',
        animated: true,
        markerEnd: {
          type: MarkerType.ArrowClosed,
        },
      };
      setEdges((eds) => addEdge(newEdge, eds));
    },
    [setEdges]
  );

  // 拖拽添加节点
  const onDragOver = useCallback((event: React.DragEvent) => {
    event.preventDefault();
    event.dataTransfer.dropEffect = 'move';
  }, []);

  const onDrop = useCallback(
    (event: React.DragEvent) => {
      event.preventDefault();

      const type = event.dataTransfer.getData('application/reactflow');
      if (!type) return;

      const template = nodeTemplates[type as keyof typeof nodeTemplates];
      if (!template || !reactFlowWrapper.current) return;

      const reactFlowBounds = reactFlowWrapper.current.getBoundingClientRect();
      const position = project({
        x: event.clientX - reactFlowBounds.left,
        y: event.clientY - reactFlowBounds.top,
      });

      const newNode: Node = {
        id: `${type}-${Date.now()}`,
        type: 'custom',
        position,
        data: {
          label: template.label,
          type: template.type,
          status: 'Pending',
          params: template.defaultParams,
        },
      };

      setNodes((nds) => nds.concat(newNode));
    },
    [project, setNodes]
  );

  // 节点点击
  const onNodeClick = useCallback((_: React.MouseEvent, node: Node) => {
    setSelectedNode(node);
    form.setFieldsValue({
      label: node.data.label,
      ...node.data.params,
    });
    setConfigDrawerVisible(true);
  }, [form]);

  // 删除节点
  const onDeleteNode = useCallback(() => {
    if (!selectedNode) return;
    setNodes((nds) => nds.filter((n) => n.id !== selectedNode.id));
    setEdges((eds) => eds.filter((e) => e.source !== selectedNode.id && e.target !== selectedNode.id));
    setConfigDrawerVisible(false);
    setSelectedNode(null);
    message.success('Node deleted');
  }, [selectedNode, setNodes, setEdges]);

  // 更新节点配置
  const onUpdateNodeConfig = useCallback(() => {
    if (!selectedNode) return;

    form.validateFields().then((values) => {
      setNodes((nds) =>
        nds.map((node) => {
          if (node.id === selectedNode.id) {
            return {
              ...node,
              data: {
                ...node.data,
                label: values.label,
                params: {
                  ...node.data.params,
                  ...values,
                },
              },
            };
          }
          return node;
        })
      );
      setConfigDrawerVisible(false);
      message.success('Node configuration updated');
    });
  }, [selectedNode, form, setNodes]);

  // 生成YAML
  const generateYAML = useCallback(() => {
    const workflowDef = {
      apiVersion: 'argoproj.io/v1alpha1',
      kind: 'Workflow',
      metadata: {
        generateName: 'custom-workflow-',
        namespace: 'cogninexus',
      },
      spec: {
        entrypoint: 'main',
        templates: [
          {
            name: 'main',
            dag: {
              tasks: nodes.map((node, index) => {
                const dependencies = edges
                  .filter((e) => e.target === node.id)
                  .map((e) => {
                    const sourceNode = nodes.find((n) => n.id === e.source);
                    return `${sourceNode?.data.type}-${nodes.indexOf(sourceNode!)}`;
                  });

                return {
                  name: `${node.data.type}-${index}`,
                  template: node.data.type,
                  dependencies: dependencies.length > 0 ? dependencies : undefined,
                  arguments: {
                    parameters: Object.entries(node.data.params || {}).map(([name, value]) => ({
                      name,
                      value: String(value),
                    })),
                  },
                };
              }),
            },
          },
          // Add template definitions for each node type
          ...Object.values(nodeTemplates).map((template) => ({
            name: template.type,
            container: {
              image: `cogninexus/${template.type}:latest`,
              command: ['sh', '-c'],
              args: ['echo "Running {{template.name}}"'],
            },
          })),
        ],
      },
    };

    return yaml.dump(workflowDef);
  }, [nodes, edges]);

  // 保存工作流
  const handleSave = useCallback(() => {
    const workflow = {
      nodes,
      edges,
      yaml: generateYAML(),
    };
    onSave?.(workflow);
    message.success('Workflow saved');
  }, [nodes, edges, generateYAML, onSave]);

  // 运行工作流
  const handleRun = useCallback(() => {
    const workflow = {
      nodes,
      edges,
      yaml: generateYAML(),
    };
    onRun?.(workflow);
    message.success('Workflow submitted');
  }, [nodes, edges, generateYAML, onRun]);

  // 查看YAML
  const handleViewYAML = useCallback(() => {
    setYamlDrawerVisible(true);
  }, []);

  return (
    <div style={{ width: '100%', height: '100%', display: 'flex' }}>
      {/* Node Library Sidebar */}
      <Card
        style={{ width: 250, marginRight: 16, height: '100%', overflow: 'auto' }}
        title={
          <Space>
            <SettingOutlined />
            <Text strong>Node Library</Text>
          </Space>
        }
      >
        <Space direction="vertical" style={{ width: '100%' }}>
          {Object.entries(nodeTemplates).map(([key, template]) => (
            <Card
              key={key}
              size="small"
              hoverable
              draggable
              onDragStart={(e) => {
                e.dataTransfer.setData('application/reactflow', key);
                e.dataTransfer.effectAllowed = 'move';
              }}
              style={{ cursor: 'grab' }}
            >
              <Space>
                {template.icon}
                <div>
                  <Text strong>{template.label}</Text>
                  <br />
                  <Text type="secondary" style={{ fontSize: 12 }}>
                    {template.description}
                  </Text>
                </div>
              </Space>
            </Card>
          ))}
        </Space>

        <Divider />

        <Text type="secondary" style={{ fontSize: 12 }}>
          Drag nodes to the canvas to build your workflow
        </Text>
      </Card>

      {/* Main Canvas */}
      <div
        ref={reactFlowWrapper}
        style={{ flexGrow: 1, height: '100%', border: '1px solid #d9d9d9', borderRadius: 4 }}
      >
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          onConnect={onConnect}
          onDrop={onDrop}
          onDragOver={onDragOver}
          onNodeClick={onNodeClick}
          nodeTypes={nodeTypes}
          fitView
        >
          <Background />
          <Controls />
          <MiniMap />

          <Panel position="top-right">
            <Space>
              <Button icon={<SaveOutlined />} onClick={handleSave}>
                Save
              </Button>
              <Button icon={<CodeOutlined />} onClick={handleViewYAML}>
                View YAML
              </Button>
              <Button type="primary" icon={<PlayCircleOutlined />} onClick={handleRun}>
                Run
              </Button>
            </Space>
          </Panel>
        </ReactFlow>
      </div>

      {/* Node Configuration Drawer */}
      <Drawer
        title={`Configure: ${selectedNode?.data.label}`}
        open={configDrawerVisible}
        onClose={() => setConfigDrawerVisible(false)}
        width={400}
        footer={
          <Space>
            <Button onClick={() => setConfigDrawerVisible(false)}>Cancel</Button>
            <Button danger icon={<DeleteOutlined />} onClick={onDeleteNode}>
              Delete
            </Button>
            <Button type="primary" onClick={onUpdateNodeConfig}>
              Update
            </Button>
          </Space>
        }
      >
        {selectedNode && (
          <Form form={form} layout="vertical">
            <Form.Item name="label" label="Node Label" rules={[{ required: true }]}>
              <Input />
            </Form.Item>

            <Divider />

            {selectedNode.data.type === 'benchmark' && (
              <>
                <Form.Item name="testType" label="Test Type">
                  <Select>
                    <Select.Option value="cpu">CPU</Select.Option>
                    <Select.Option value="gpu">GPU</Select.Option>
                    <Select.Option value="comprehensive">Comprehensive</Select.Option>
                  </Select>
                </Form.Item>
                <Form.Item name="duration" label="Duration (seconds)">
                  <InputNumber min={10} max={3600} style={{ width: '100%' }} />
                </Form.Item>
                <Form.Item name="gpuCount" label="GPU Count">
                  <InputNumber min={1} max={8} style={{ width: '100%' }} />
                </Form.Item>
              </>
            )}

            {selectedNode.data.type === 'analyze' && (
              <>
                <Form.Item name="enableLLM" label="Enable LLM" valuePropName="checked">
                  <Switch />
                </Form.Item>
                <Form.Item name="model" label="LLM Model">
                  <Select>
                    <Select.Option value="gpt-4">GPT-4</Select.Option>
                    <Select.Option value="gpt-3.5-turbo">GPT-3.5 Turbo</Select.Option>
                    <Select.Option value="claude-3">Claude 3</Select.Option>
                  </Select>
                </Form.Item>
              </>
            )}

            {selectedNode.data.type === 'report' && (
              <Form.Item name="format" label="Report Format">
                <Select>
                  <Select.Option value="pdf">PDF Only</Select.Option>
                  <Select.Option value="html">HTML Only</Select.Option>
                  <Select.Option value="both">Both</Select.Option>
                </Select>
              </Form.Item>
            )}
          </Form>
        )}
      </Drawer>

      {/* YAML Preview Drawer */}
      <Drawer
        title="Workflow YAML"
        open={yamlDrawerVisible}
        onClose={() => setYamlDrawerVisible(false)}
        width={600}
        footer={
          <Space>
            <Button
              icon={<CopyOutlined />}
              onClick={() => {
                navigator.clipboard.writeText(generateYAML());
                message.success('YAML copied to clipboard');
              }}
            >
              Copy
            </Button>
            <Button
              icon={<DownloadOutlined />}
              onClick={() => {
                const blob = new Blob([generateYAML()], { type: 'text/yaml' });
                const url = URL.createObjectURL(blob);
                const a = document.createElement('a');
                a.href = url;
                a.download = 'workflow.yaml';
                a.click();
                message.success('YAML downloaded');
              }}
            >
              Download
            </Button>
          </Space>
        }
      >
        <pre style={{ background: '#f5f5f5', padding: 16, borderRadius: 4, overflow: 'auto' }}>
          {generateYAML()}
        </pre>
      </Drawer>
    </div>
  );
};

const WorkflowEditor: React.FC<WorkflowEditorProps> = (props) => {
  return (
    <ReactFlowProvider>
      <WorkflowEditorInner {...props} />
    </ReactFlowProvider>
  );
};

export default WorkflowEditor;

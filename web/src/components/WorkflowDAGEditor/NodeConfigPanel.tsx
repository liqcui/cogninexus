'use client';

import React, { useState, useEffect } from 'react';
import {
  Drawer,
  Form,
  Input,
  InputNumber,
  Switch,
  Button,
  Space,
  Typography,
  Divider,
  Tag,
  Card,
  Alert,
  Select,
} from 'antd';
import {
  SaveOutlined,
  CloseOutlined,
  InfoCircleOutlined,
  CheckCircleOutlined,
} from '@ant-design/icons';
import { Node } from '@xyflow/react';
import { StepNodeData } from './StepNode';
import { StepDefinition, ParameterDefinition } from '@/services/stepService';

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

interface NodeConfigPanelProps {
  visible: boolean;
  node: Node<StepNodeData> | null;
  stepDefinition: StepDefinition | null;
  onClose: () => void;
  onSave: (nodeId: string, parameters: Record<string, any>) => void;
}

export function NodeConfigPanel({
  visible,
  node,
  stepDefinition,
  onClose,
  onSave,
}: NodeConfigPanelProps) {
  const [form] = Form.useForm();
  const [hasChanges, setHasChanges] = useState(false);

  useEffect(() => {
    if (node && stepDefinition) {
      // Initialize form with current parameters or defaults
      const initialValues: Record<string, any> = {};

      stepDefinition.parameters.forEach((param) => {
        if (node.data.parameters?.[param.name] !== undefined) {
          initialValues[param.name] = node.data.parameters[param.name];
        } else if (param.default !== undefined) {
          initialValues[param.name] = param.default;
        }
      });

      form.setFieldsValue(initialValues);
      setHasChanges(false);
    }
  }, [node, stepDefinition, form]);

  const handleSave = async () => {
    try {
      const values = await form.validateFields();
      if (node) {
        onSave(node.id, values);
        setHasChanges(false);
      }
    } catch (error) {
      console.error('Validation failed:', error);
    }
  };

  const handleValuesChange = () => {
    setHasChanges(true);
  };

  const renderParameterField = (param: ParameterDefinition) => {
    const commonProps = {
      name: param.name,
      label: (
        <Space>
          <span>{param.name}</span>
          {param.required && <Tag color="red">Required</Tag>}
        </Space>
      ),
      rules: [
        {
          required: param.required,
          message: `${param.name} is required`,
        },
      ],
      tooltip: param.description,
    };

    switch (param.type) {
      case 'int':
        return (
          <Form.Item {...commonProps}>
            <InputNumber
              style={{ width: '100%' }}
              placeholder={`Enter ${param.name}`}
            />
          </Form.Item>
        );

      case 'float':
        return (
          <Form.Item {...commonProps}>
            <InputNumber
              style={{ width: '100%' }}
              step={0.1}
              placeholder={`Enter ${param.name}`}
            />
          </Form.Item>
        );

      case 'bool':
        return (
          <Form.Item {...commonProps} valuePropName="checked">
            <Switch checkedChildren="Yes" unCheckedChildren="No" />
          </Form.Item>
        );

      case 'json':
        return (
          <Form.Item
            {...commonProps}
            rules={[
              ...commonProps.rules,
              {
                validator: async (_, value) => {
                  if (value && value.trim()) {
                    try {
                      JSON.parse(value);
                    } catch (e) {
                      throw new Error('Invalid JSON format');
                    }
                  }
                },
              },
            ]}
          >
            <TextArea
              rows={4}
              placeholder={`Enter JSON for ${param.name}`}
              style={{ fontFamily: 'monospace', fontSize: 12 }}
            />
          </Form.Item>
        );

      case 'select':
        // If parameter has options (for future enhancement)
        return (
          <Form.Item {...commonProps}>
            <Select placeholder={`Select ${param.name}`}>
              {/* Options would be defined in parameter definition */}
            </Select>
          </Form.Item>
        );

      case 'string':
      default:
        return (
          <Form.Item {...commonProps}>
            <Input placeholder={`Enter ${param.name}`} />
          </Form.Item>
        );
    }
  };

  if (!node || !stepDefinition) {
    return null;
  }

  return (
    <Drawer
      title={
        <Space direction="vertical" size={0}>
          <Title level={4} style={{ margin: 0 }}>
            Configure Node
          </Title>
          <Text type="secondary" style={{ fontSize: 12 }}>
            {node.data.label}
          </Text>
        </Space>
      }
      placement="right"
      width={480}
      open={visible}
      onClose={onClose}
      extra={
        <Space>
          <Button icon={<CloseOutlined />} onClick={onClose}>
            Cancel
          </Button>
          <Button
            type="primary"
            icon={<SaveOutlined />}
            onClick={handleSave}
            disabled={!hasChanges}
          >
            Save
          </Button>
        </Space>
      }
    >
      {/* Node Info */}
      <Card size="small" style={{ marginBottom: 16, backgroundColor: '#f5f5f5' }}>
        <Space direction="vertical" size={8} style={{ width: '100%' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <Text strong>Node ID:</Text>
            <Text code>{node.id}</Text>
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <Text strong>Step Type:</Text>
            <Tag color="blue">{stepDefinition.type}</Tag>
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <Text strong>Category:</Text>
            <Tag color="green">{stepDefinition.category}</Tag>
          </div>
          {stepDefinition.resources?.gpu && (
            <div style={{ display: 'flex', justifyContent: 'space-between' }}>
              <Text strong>GPU Required:</Text>
              <Tag color="purple">
                {stepDefinition.resources.gpu} GPU(s)
              </Tag>
            </div>
          )}
        </Space>
      </Card>

      {/* Step Description */}
      {stepDefinition.image && (
        <Alert
          message="Container Image"
          description={
            <Text code style={{ fontSize: 11 }}>
              {stepDefinition.image}
            </Text>
          }
          type="info"
          icon={<InfoCircleOutlined />}
          style={{ marginBottom: 16 }}
        />
      )}

      <Divider orientation="left">Parameters</Divider>

      {stepDefinition.parameters.length === 0 ? (
        <Alert
          message="No Parameters"
          description="This step does not require any parameters to be configured."
          type="info"
          icon={<CheckCircleOutlined />}
          showIcon
        />
      ) : (
        <Form
          form={form}
          layout="vertical"
          onValuesChange={handleValuesChange}
        >
          {stepDefinition.parameters.map((param) => (
            <div key={param.name}>
              {renderParameterField(param)}
            </div>
          ))}
        </Form>
      )}

      {/* Outputs Info */}
      {stepDefinition.outputs && stepDefinition.outputs.length > 0 && (
        <>
          <Divider orientation="left">Expected Outputs</Divider>
          <Space direction="vertical" size={8} style={{ width: '100%' }}>
            {stepDefinition.outputs.map((output, idx) => (
              <Card key={idx} size="small" style={{ backgroundColor: '#f9f9f9' }}>
                <Space direction="vertical" size={4}>
                  <div>
                    <Tag color="cyan">{output.type}</Tag>
                    <Text strong style={{ marginLeft: 8 }}>
                      {output.name}
                    </Text>
                  </div>
                  {output.description && (
                    <Text type="secondary" style={{ fontSize: 12 }}>
                      {output.description}
                    </Text>
                  )}
                  {output.path && (
                    <Text code style={{ fontSize: 11 }}>
                      Path: {output.path}
                    </Text>
                  )}
                </Space>
              </Card>
            ))}
          </Space>
        </>
      )}

      {/* Resource Requirements */}
      {stepDefinition.resources && (
        <>
          <Divider orientation="left">Resource Requirements</Divider>
          <Card size="small" style={{ backgroundColor: '#f5f5f5' }}>
            <Space direction="vertical" size={4} style={{ width: '100%' }}>
              {stepDefinition.resources.cpu && (
                <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                  <Text>CPU:</Text>
                  <Text strong>{stepDefinition.resources.cpu}</Text>
                </div>
              )}
              {stepDefinition.resources.memory && (
                <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                  <Text>Memory:</Text>
                  <Text strong>{stepDefinition.resources.memory}</Text>
                </div>
              )}
              {stepDefinition.resources.gpu && (
                <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                  <Text>GPU:</Text>
                  <Text strong>{stepDefinition.resources.gpu}</Text>
                </div>
              )}
            </Space>
          </Card>
        </>
      )}
    </Drawer>
  );
}

'use client';

import React, { useState } from 'react';
import { Modal, Form, Input, Select, InputNumber, Button, Space, message } from 'antd';
import { PlusOutlined, MinusCircleOutlined } from '@ant-design/icons';
import { stepService } from '@/services/stepService';

interface CreateCustomStepModalProps {
  visible: boolean;
  onClose: () => void;
  onSuccess: () => void;
}

const { TextArea } = Input;
const { Option } = Select;

const iconOptions = [
  { value: 'fire', label: '🔥 火焰 (训练)' },
  { value: 'thunderbolt', label: '⚡ 闪电 (快速)' },
  { value: 'dashboard', label: '📊 仪表板 (监控)' },
  { value: 'experiment', label: '🧪 实验 (测试)' },
  { value: 'database', label: '💾 数据库 (数据)' },
  { value: 'bar-chart', label: '📈 柱状图 (分析)' },
  { value: 'check-circle', label: '✅ 勾选 (完成)' },
  { value: 'cloud', label: '☁️ 云 (云服务)' },
  { value: 'rocket', label: '🚀 火箭 (发布)' },
  { value: 'tool', label: '🔧 工具 (构建)' },
  { value: 'api', label: '🔌 API (集成)' },
  { value: 'code', label: '💻 代码 (开发)' },
];

export function CreateCustomStepModal({ visible, onClose, onSuccess }: CreateCustomStepModalProps) {
  const [form] = Form.useForm();
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      setSubmitting(true);

      // 处理 image（因为 mode="tags" 返回数组）
      if (values.image && Array.isArray(values.image)) {
        values.image = values.image[0] || '';
      }

      // Build parameters array
      const parameters = values.parameters?.map((param: any) => ({
        name: param.name,
        type: param.type,
        description: param.description || '',
        default: param.default,
        required: param.required !== false,
      })) || [];

      // Build resources object
      const resources: any = {};
      if (values.gpu) resources.gpu = values.gpu;
      if (values.memory) resources.memory = values.memory;
      if (values.cpu) resources.cpu = values.cpu;

      const stepData = {
        name: values.name,
        type: values.type || 'container',
        icon: values.icon,
        category: values.category || 'custom',
        image: values.image,
        command: values.command ? JSON.parse(`[${values.command}]`) : [],
        args: values.args ? JSON.parse(`[${values.args}]`) : [],
        parameters,
        outputs: values.outputs ? JSON.parse(values.outputs) : [],
        env: values.env ? JSON.parse(values.env) : {},
        resources,
        is_custom: true,
      };

      await stepService.createStep(stepData);
      message.success(`自定义步骤 "${values.name}" 创建成功!`);
      form.resetFields();
      onSuccess();
      onClose();
    } catch (error: any) {
      console.error('Failed to create custom step:', error);
      if (error.errorFields) {
        message.error('请填写所有必填字段');
      } else {
        message.error(error.response?.data?.error || '创建自定义步骤失败');
      }
    } finally {
      setSubmitting(false);
    }
  };

  const handleCancel = () => {
    form.resetFields();
    onClose();
  };

  return (
    <Modal
      title="创建自定义步骤"
      open={visible}
      onOk={handleSubmit}
      onCancel={handleCancel}
      confirmLoading={submitting}
      width={700}
      okText="创建步骤"
      cancelText="取消"
    >
      <Form
        form={form}
        layout="vertical"
        initialValues={{
          type: 'container',
          category: 'custom',
          icon: 'tool',
        }}
      >
        {/* Basic Info */}
        <Form.Item
          label="步骤名称"
          name="name"
          rules={[{ required: true, message: "请输入步骤名称" }]}
        >
          <Input placeholder="例如: 我的自定义训练" />
        </Form.Item>

        <Form.Item
          label="图标"
          name="icon"
          rules={[{ required: true, message: "请选择图标" }]}
        >
          <Select placeholder="选择图标">
            {iconOptions.map((opt) => (
              <Option key={opt.value} value={opt.value}>
                {opt.label}
              </Option>
            ))}
          </Select>
        </Form.Item>

        <Form.Item
          label="分类"
          name="category"
        >
          <Select placeholder="选择分类">
            <Option value="training">训练</Option>
            <Option value="testing">测试</Option>
            <Option value="analysis">分析</Option>
            <Option value="preprocessing">预处理</Option>
            <Option value="custom">自定义</Option>
          </Select>
        </Form.Item>

        {/* Container Info */}
        <Form.Item
          label="Docker镜像"
          name="image"
          rules={[{ required: true, message: "请输入Docker镜像" }]}
          tooltip="可以选择预设镜像或输入自定义镜像地址，例如: python:3.10 或 docker.io/library/python:3.10"
        >
          <Select
            mode="tags"
            maxCount={1}
            placeholder="选择预设镜像或输入自定义镜像地址"
            showSearch
            filterOption={false}
            options={[
              { label: 'Python 3.10', value: 'python:3.10' },
              { label: 'Python 3.11', value: 'python:3.11' },
              { label: 'PyTorch 2.1 CUDA', value: 'pytorch/pytorch:2.1.0-cuda11.8-cudnn8-runtime' },
              { label: 'TensorFlow 2.15 GPU', value: 'tensorflow/tensorflow:2.15.0-gpu' },
              { label: 'PostgreSQL Alpine', value: 'docker.io/library/postgres:18-alpine' },
              { label: 'Alpine Linux', value: 'docker.io/library/alpine:latest' },
              { label: 'Ubuntu 22.04', value: 'ubuntu:22.04' },
              { label: 'BusyBox', value: 'docker.io/library/busybox:latest' },
            ]}
            style={{ width: '100%' }}
          />
        </Form.Item>

        <Form.Item
          label="命令"
          name="command"
          tooltip='逗号分隔的命令数组，例如: "python", "train.py"'
        >
          <Input placeholder='"python", "script.py"' />
        </Form.Item>

        <Form.Item
          label="参数"
          name="args"
          tooltip='Comma-separated args array, e.g., "--batch-size", "32"'
        >
          <Input placeholder='"--epochs", "10"' />
        </Form.Item>

        {/* Resources */}
        <div style={{ marginBottom: 16 }}>
          <div style={{ fontWeight: 500, marginBottom: 8 }}>Resource Requirements</div>
          <Space style={{ width: '100%' }}>
            <Form.Item label="GPU数量" name="gpu" style={{ marginBottom: 0 }}>
              <InputNumber min={0} max={8} placeholder="0" style={{ width: 100 }} />
            </Form.Item>
            <Form.Item label="CPU数量" name="cpu" style={{ marginBottom: 0 }}>
              <Input placeholder="例如: 4" style={{ width: 100 }} />
            </Form.Item>
            <Form.Item label="内存大小" name="memory" style={{ marginBottom: 0 }}>
              <Input placeholder="例如: 8Gi" style={{ width: 120 }} />
            </Form.Item>
          </Space>
        </div>

        {/* Parameters */}
        <Form.Item label="Parameters">
          <Form.List name="parameters">
            {(fields, { add, remove }) => (
              <>
                {fields.map(({ key, name, ...restField }) => (
                  <Space key={key} style={{ display: 'flex', marginBottom: 8 }} align="baseline">
                    <Form.Item
                      {...restField}
                      name={[name, 'name']}
                      rules={[{ required: true, message: 'Name required' }]}
                      style={{ marginBottom: 0 }}
                    >
                      <Input placeholder="Param name" style={{ width: 120 }} />
                    </Form.Item>
                    <Form.Item
                      {...restField}
                      name={[name, 'type']}
                      rules={[{ required: true, message: 'Type required' }]}
                      style={{ marginBottom: 0 }}
                    >
                      <Select placeholder="Type" style={{ width: 100 }}>
                        <Option value="string">String</Option>
                        <Option value="int">Int</Option>
                        <Option value="float">Float</Option>
                        <Option value="bool">Bool</Option>
                      </Select>
                    </Form.Item>
                    <Form.Item
                      {...restField}
                      name={[name, 'description']}
                      style={{ marginBottom: 0 }}
                    >
                      <Input placeholder="描述" style={{ width: 150 }} />
                    </Form.Item>
                    <Form.Item
                      {...restField}
                      name={[name, 'default']}
                      style={{ marginBottom: 0 }}
                    >
                      <Input placeholder="Default" style={{ width: 80 }} />
                    </Form.Item>
                    <MinusCircleOutlined onClick={() => remove(name)} />
                  </Space>
                ))}
                <Button type="dashed" onClick={() => add()} block icon={<PlusOutlined />}>
                  Add Parameter
                </Button>
              </>
            )}
          </Form.List>
        </Form.Item>

        {/* Advanced */}
        <Form.Item
          label="Environment Variables (JSON)"
          name="env"
          tooltip='JSON object, e.g., {"KEY": "value"}'
        >
          <TextArea rows={2} placeholder='{"ENV_VAR": "value"}' />
        </Form.Item>

        <Form.Item
          label="Outputs (JSON Array)"
          name="outputs"
          tooltip='Array of output definitions, e.g., [{"name": "model", "type": "artifact"}]'
        >
          <TextArea rows={2} placeholder='[{"name": "output", "type": "artifact", "path": "/output"}]' />
        </Form.Item>
      </Form>
    </Modal>
  );
}

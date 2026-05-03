'use client';

import { useState } from 'react';
import {
  Form,
  Input,
  InputNumber,
  Select,
  Button,
  Space,
  Typography,
  Row,
  Col,
  Divider,
  message,
  Alert,
  Tag,
  Card,
  Steps,
  Checkbox,
} from 'antd';
import {
  RocketOutlined,
  InfoCircleOutlined,
  LeftOutlined,
  RightOutlined,
  CheckOutlined,
} from '@ant-design/icons';
import type { AtomicStep } from '@/types/atomic-step';

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

interface AtomicStepWizardProps {
  step: AtomicStep;
  onSubmit: (workflowName: string, parameters: Record<string, any>, loopConfig?: any) => void;
  onCancel: () => void;
}

export const AtomicStepWizard: React.FC<AtomicStepWizardProps> = ({
  step,
  onSubmit,
  onCancel,
}) => {
  const [currentStep, setCurrentStep] = useState(0);
  const [submitting, setSubmitting] = useState(false);
  const [formData, setFormData] = useState<Record<string, any>>({});
  const [form] = Form.useForm();

  // 设置默认工作流名称
  const defaultWorkflowName = `${step.display_name}-${new Date().getTime()}`;

  // 步骤定义
  const wizardSteps = [
    {
      title: '基本信息',
      description: '配置工作流名称和描述',
    },
    {
      title: '步骤参数',
      description: '配置原子步骤参数',
    },
    {
      title: '测试闭环',
      description: '选择是否启用4步测试闭环',
    },
    {
      title: '确认提交',
      description: '检查配置并提交',
    },
  ];

  const handleNext = async () => {
    try {
      await form.validateFields();
      const values = form.getFieldsValue();

      // 处理 container_image（因为 mode="tags" 返回数组）
      if (values.container_image && Array.isArray(values.container_image)) {
        values.container_image = values.container_image[0] || '';
      }

      setFormData({ ...formData, ...values });
      setCurrentStep(currentStep + 1);
    } catch (error) {
      message.error('请填写必填项');
    }
  };

  const handlePrev = () => {
    const values = form.getFieldsValue();

    // 处理 container_image（因为 mode="tags" 返回数组）
    if (values.container_image && Array.isArray(values.container_image)) {
      values.container_image = values.container_image[0] || '';
    }

    setFormData({ ...formData, ...values });
    setCurrentStep(currentStep - 1);
  };

  const handleSubmit = async () => {
    try {
      const values = form.getFieldsValue();
      const allData = { ...formData, ...values };
      setSubmitting(true);

      // 处理 container_image（因为 mode="tags" 返回数组）
      if (allData.container_image && Array.isArray(allData.container_image)) {
        allData.container_image = allData.container_image[0] || '';
      }

      // 准备步骤参数
      const parameters: Record<string, any> = {};
      if (step.inputs?.parameters) {
        step.inputs.parameters.forEach((param) => {
          if (allData[param.name] !== undefined) {
            parameters[param.name] = allData[param.name];
          }
        });
      }

      // 添加 container_image 到参数中
      if (allData.container_image) {
        parameters.container_image = allData.container_image;
      }

      // 准备闭环配置
      const loopConfig = allData.enable_loop ? {
        enable_result_analysis: allData.enable_result_analysis ?? true,
        enable_standards_compare: allData.enable_standards_compare ?? false,
        enable_defaults_compare: allData.enable_defaults_compare ?? false,
        enable_ai_optimization: allData.enable_ai_optimization ?? true,
        enable_report_generation: allData.enable_report_generation ?? true,
        report_formats: allData.report_formats || ['html'],
      } : undefined;

      onSubmit(allData.workflow_name, parameters, loopConfig);
    } catch (error: any) {
      message.error('提交失败: ' + error.message);
    } finally {
      setSubmitting(false);
    }
  };

  // 渲染步骤内容
  const renderStepContent = () => {
    switch (currentStep) {
      case 0:
        return (
          <>
            {/* 步骤信息卡片 */}
            <div style={{ marginBottom: 10, padding: '10px 14px', background: '#f6f8fa', borderRadius: 6, border: '1px solid #e8e8e8' }}>
              <div style={{ display: 'flex', alignItems: 'flex-start', gap: 8 }}>
                <div style={{ fontSize: 20, lineHeight: 1 }}>{getCategoryEmoji(step.category)}</div>
                <div style={{ flex: 1 }}>
                  <span style={{ fontSize: 14, fontWeight: 600 }}>{step.display_name}</span>
                  <Paragraph type="secondary" style={{ marginBottom: 6, fontSize: 12 }}>{step.description}</Paragraph>
                  <Space wrap size={4}>
                    <Tag color="blue" style={{ fontSize: 11, margin: 0 }}>{getCategoryLabel(step.category)}</Tag>
                    {step.gpu_required && <Tag color="red" style={{ fontSize: 11, margin: 0 }}>需要GPU</Tag>}
                    {step.estimated_duration_minutes && (
                      <Tag style={{ fontSize: 11, margin: 0 }}>预计 {step.estimated_duration_minutes} 分钟</Tag>
                    )}
                  </Space>
                </div>
              </div>
            </div>

            <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>基本配置</span>
            <Divider style={{ margin: '6px 0 12px' }} />

            <Form.Item name="workflow_name" label={<span style={{ fontSize: 13 }}>工作流名称</span>}
              rules={[{ required: true, message: '请输入工作流名称' }, { min: 3, message: '名称至少3个字符' }, { max: 64, message: '名称最多64个字符' }]}
              initialValue={defaultWorkflowName} style={{ marginBottom: 12 }}>
              <Input size="small" placeholder="输入工作流名称" />
            </Form.Item>

            <Form.Item name="container_image" label={<span style={{ fontSize: 13 }}>容器镜像</span>}
              tooltip="可选：覆盖默认的 Docker 镜像。可以选择预设镜像或输入自定义镜像地址"
              help={<span style={{ fontSize: 11 }}>留空则使用步骤默认镜像，或输入/粘贴自定义镜像地址</span>}
              style={{ marginBottom: 12 }}>
              <Select mode="tags" maxCount={1} placeholder="选择预设镜像或输入自定义镜像地址" allowClear size="small" showSearch filterOption={false}
                options={[
                  { label: '默认镜像（推荐）', value: '' },
                  { label: 'PostgreSQL Alpine - 轻量测试', value: 'docker.io/library/postgres:18-alpine' },
                  { label: 'Alpine Linux - 最小化', value: 'docker.io/library/alpine:latest' },
                  { label: 'BusyBox - 超轻量', value: 'docker.io/library/busybox:latest' },
                ]} style={{ width: '100%' }} />
            </Form.Item>

            <Form.Item name="description" label={<span style={{ fontSize: 13 }}>描述（可选）</span>} style={{ marginBottom: 0 }}>
              <TextArea size="small" placeholder="描述此工作流的用途..." rows={2} />
            </Form.Item>
          </>
        );

      case 1:
        return (
          <>
            <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>步骤参数</span>
            <Divider style={{ margin: '6px 0 12px' }} />

            {step.inputs?.parameters && step.inputs.parameters.length > 0 ? (
              step.inputs.parameters.map((param) => {
                const isRequired = param.required !== false;
                return (
                  <Form.Item key={param.name} name={param.name}
                    label={<span style={{ fontSize: 13 }}>{param.display_name || param.name}</span>}
                    rules={[{ required: isRequired, message: `请输入${param.display_name || param.name}` }]}
                    tooltip={param.description} initialValue={param.default} style={{ marginBottom: 12 }}>
                    {renderParameterInput(param)}
                  </Form.Item>
                );
              })
            ) : (
              <Alert type="info" message={<span style={{ fontSize: 12 }}>此步骤无需额外参数配置</span>}
                description={<span style={{ fontSize: 11 }}>您可以直接进入下一步</span>}
                style={{ fontSize: 12, padding: '6px 12px' }} showIcon
                icon={<InfoCircleOutlined style={{ fontSize: 12 }} />} />
            )}

            {(step.resources || step.gpu_required) && (
              <Alert type="info" icon={<InfoCircleOutlined style={{ fontSize: 12 }} />}
                message={<span style={{ fontSize: 12 }}>资源需求</span>}
                description={<div style={{ fontSize: 11 }}>
                  {step.gpu_required && <div>· 需要GPU资源</div>}
                  {step.resources?.limits?.cpu && <div>· CPU: {step.resources.limits.cpu}</div>}
                  {step.resources?.limits?.memory && <div>· 内存: {step.resources.limits.memory}</div>}
                  {step.resources?.limits?.['nvidia.com/gpu'] && <div>· GPU数量: {step.resources.limits['nvidia.com/gpu']}</div>}
                </div>}
                style={{ marginTop: 12, padding: '6px 12px' }} />
            )}
          </>
        );

      case 2:
        return (
          <>
            <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>测试闭环配置</span>
            <Divider style={{ margin: '6px 0 12px' }} />

            <Alert type="info" showIcon icon={<InfoCircleOutlined style={{ fontSize: 12 }} />}
              message={<span style={{ fontSize: 12 }}>测试闭环可包含最多4个独立步骤节点</span>}
              description={<div style={{ fontSize: 11, lineHeight: 1.6 }}>
                <div>1️⃣ AI结果分析 - 使用LLM分析执行结果（可选）</div>
                <div>2️⃣ 行业标准对比 - 与业界标准进行对比（可选）</div>
                <div>3️⃣ AI优化建议 - 生成参数优化建议（可选）</div>
                <div>4️⃣ 自动生成报告 - 生成可视化报告（可选）</div>
                <div style={{ marginTop: 4, color: '#1890ff' }}>✨ 勾选需要的步骤，将自动创建对应的DAG节点</div>
              </div>}
              style={{ marginBottom: 10, padding: '6px 12px' }} />

            <Form.Item name="enable_loop" valuePropName="checked" initialValue={false} style={{ marginBottom: 8 }}>
              <Checkbox>
                <Text strong style={{ fontSize: 13 }}>启用完整测试闭环（创建包含4个步骤的DAG）</Text>
                <Paragraph type="secondary" style={{ marginLeft: 24, marginTop: 2, marginBottom: 0, fontSize: 12 }}>
                  选中后将创建包含执行→分析→对比→优化→报告的完整工作流DAG
                </Paragraph>
              </Checkbox>
            </Form.Item>

            <Form.Item noStyle shouldUpdate={(prev, curr) => prev.enable_loop !== curr.enable_loop}>
              {({ getFieldValue }) =>
                getFieldValue('enable_loop') ? (
                  <Card size="small" style={{ background: '#f6f8fa', marginTop: 6 }}>
                    <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 8 }}>配置各步骤选项</span>
                    <Space direction="vertical" style={{ width: '100%' }} size={4}>
                      {[{ name: 'enable_result_analysis', init: true, num: '1', label: 'AI结果分析', desc: '使用LLM分析工作流执行结果和性能指标（独立DAG节点）' },
                        { name: 'enable_standards_compare', init: false, num: '2', label: '行业标准对比', desc: '与行业标准和基准测试结果进行对比（独立DAG节点）' },
                        { name: 'enable_ai_optimization', init: true, num: '3', label: 'AI优化建议', desc: '基于分析结果生成参数优化和改进建议（独立DAG节点）' },
                        { name: 'enable_report_generation', init: true, num: '4', label: '自动生成报告', desc: '生成可下载的测试报告（HTML/PDF格式，独立DAG节点）' },
                      ].map((item) => (
                        <Form.Item key={item.name} name={item.name} valuePropName="checked" initialValue={item.init} style={{ marginBottom: 4 }}>
                          <Checkbox>
                            <span style={{ fontSize: 12 }}>步骤{item.num}: {item.label}</span>
                            <Paragraph type="secondary" style={{ marginLeft: 20, marginBottom: 0, fontSize: 11 }}>{item.desc}</Paragraph>
                          </Checkbox>
                        </Form.Item>
                      ))}
                      <Form.Item name="report_formats" label={<span style={{ fontSize: 12 }}>报告格式</span>} initialValue={['html']} style={{ marginBottom: 0 }}>
                        <Checkbox.Group>
                          <Space size={4}>
                            <Checkbox value="html" style={{ fontSize: 12 }}>HTML</Checkbox>
                            <Checkbox value="pdf" style={{ fontSize: 12 }}>PDF</Checkbox>
                            <Checkbox value="json" style={{ fontSize: 12 }}>JSON</Checkbox>
                          </Space>
                        </Checkbox.Group>
                      </Form.Item>
                    </Space>
                  </Card>
                ) : (
                  <Alert type="info" message={<span style={{ fontSize: 12 }}>未启用测试闭环</span>}
                    description={<span style={{ fontSize: 11 }}>工作流将执行单次任务，不会进行自动分析和优化</span>}
                    style={{ fontSize: 12, padding: '6px 12px' }} showIcon
                    icon={<InfoCircleOutlined style={{ fontSize: 12 }} />} />
                )
              }
            </Form.Item>
          </>
        );

      case 3:
        return (
          <>
            <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>确认配置</span>
            <Divider style={{ margin: '6px 0 12px' }} />

            <Card size="small" style={{ marginBottom: 8 }}>
              <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>基本信息</span>
              <Space direction="vertical" style={{ width: '100%' }} size={2}>
                <div><Text type="secondary" style={{ fontSize: 12 }}>工作流名称：</Text><Text strong style={{ fontSize: 12 }}>{formData.workflow_name || defaultWorkflowName}</Text></div>
                {formData.description && <div><Text type="secondary" style={{ fontSize: 12 }}>描述：</Text><Text style={{ fontSize: 12 }}>{formData.description}</Text></div>}
                <div><Text type="secondary" style={{ fontSize: 12 }}>原子步骤：</Text><Text strong style={{ fontSize: 12 }}>{step.display_name}</Text><Tag color="blue" style={{ marginLeft: 8, fontSize: 11 }}>{getCategoryLabel(step.category)}</Tag></div>
                {formData.container_image && <div><Text type="secondary" style={{ fontSize: 12 }}>容器镜像：</Text><Text style={{ fontSize: 12 }}>{formData.container_image}</Text></div>}
              </Space>
            </Card>

            {step.inputs?.parameters && step.inputs.parameters.length > 0 && (
              <Card size="small" style={{ marginBottom: 8 }}>
                <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>步骤参数</span>
                <Space direction="vertical" style={{ width: '100%' }} size={2}>
                  {step.inputs.parameters.map((param) => (
                    <div key={param.name}><Text type="secondary" style={{ fontSize: 12 }}>{param.display_name || param.name}：</Text><Text style={{ fontSize: 12 }}>{formData[param.name] || param.default || '（默认值）'}</Text></div>
                  ))}
                </Space>
              </Card>
            )}

            <Card size="small">
              <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>工作流结构</span>
              {formData.enable_loop ? (
                (() => {
                  // 动态计算启用的步骤数量
                  const enabledSteps = [
                    formData.enable_result_analysis,
                    formData.enable_standards_compare,
                    formData.enable_ai_optimization,
                    formData.enable_report_generation,
                  ].filter(Boolean).length;
                  const totalNodes = 1 + enabledSteps; // 执行步骤 + 启用的闭环步骤

                  let stepCounter = 1;
                  const numberEmojis = ['1️⃣', '2️⃣', '3️⃣', '4️⃣', '5️⃣'];

                  return (
                    <Space direction="vertical" style={{ width: '100%' }} size={4}>
                      <Tag color="green" icon={<CheckOutlined />} style={{ fontSize: 11 }}>
                        已启用测试闭环 - 将创建包含{totalNodes}个节点的DAG
                      </Tag>
                      <div style={{ fontSize: 12, marginTop: 4 }}>
                        <Text type="secondary" style={{ fontSize: 11 }}>DAG 步骤 ({totalNodes}个节点):</Text>
                      </div>
                      <div style={{ fontSize: 12, paddingLeft: 8 }}>
                        <div>{numberEmojis[0]} <Text strong>执行步骤</Text> - {step.display_name}</div>
                        {formData.enable_result_analysis && (
                          <div>{numberEmojis[stepCounter++]} <Text strong>AI结果分析</Text> - LLM分析执行结果</div>
                        )}
                        {formData.enable_standards_compare && (
                          <div>{numberEmojis[stepCounter++]} <Text strong>行业标准对比</Text> - 与业界标准对比</div>
                        )}
                        {formData.enable_ai_optimization && (
                          <div>{numberEmojis[stepCounter++]} <Text strong>AI优化建议</Text> - 生成优化建议</div>
                        )}
                        {formData.enable_report_generation && (
                          <div>{numberEmojis[stepCounter++]} <Text strong>自动生成报告</Text> - 格式: {formData.report_formats?.join(', ')}</div>
                        )}
                      </div>
                    </Space>
                  );
                })()
              ) : (
                <Space direction="vertical" style={{ width: '100%' }} size={4}>
                  <Tag color="blue" style={{ fontSize: 11 }}>单步骤工作流</Tag>
                  <div style={{ fontSize: 12, paddingLeft: 8 }}>
                    仅执行: {step.display_name}
                  </div>
                </Space>
              )}
            </Card>
          </>
        );

      default:
        return null;
    }
  };

  return (
    <div style={{ padding: 0 }}>
      {/* 顶部标题区域 */}
      <div style={{
        background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
        borderRadius: '12px 12px 0 0',
        padding: '14px 20px',
        color: 'white',
      }}>
        <Title level={5} style={{ color: 'white', margin: 0, fontSize: 16 }}>
          {step.display_name} - 创建向导
        </Title>
        <Text style={{ color: 'rgba(255,255,255,0.85)', fontSize: 12 }}>
          步骤 {currentStep + 1} / {wizardSteps.length}
        </Text>
      </div>

      {/* 步骤指示器 */}
      <div style={{
        background: 'white',
        padding: '12px 20px',
        borderBottom: '1px solid #f0f0f0',
      }}>
        <Steps current={currentStep} size="small" labelPlacement="vertical">
          {wizardSteps.map((item) => (
            <Steps.Step
              key={item.title}
              title={item.title}
              description={item.description}
            />
          ))}
        </Steps>
      </div>

      {/* 表单内容 */}
      <div style={{ background: '#fafbfc', padding: '16px', borderRadius: '0 0 12px 12px', minHeight: 240 }}>
        <Form
          form={form}
          layout="vertical"
          initialValues={formData}
          size="small"
          style={{ marginBottom: 0 }}
        >
          {renderStepContent()}
        </Form>
      </div>

      {/* 操作按钮 */}
      <Divider style={{ margin: '12px 0' }} />
      <Row justify="space-between">
        <Col>
          <Button size="small" onClick={onCancel}>
            取消
          </Button>
        </Col>
        <Col>
          <Space size="small">
            {currentStep > 0 && (
              <Button size="small" icon={<LeftOutlined />} onClick={handlePrev}>
                上一步
              </Button>
            )}
            {currentStep < wizardSteps.length - 1 && (
              <Button type="primary" size="small" onClick={handleNext}>
                下一步 <RightOutlined />
              </Button>
            )}
            {currentStep === wizardSteps.length - 1 && (
              <Button
                type="primary"
                size="small"
                icon={<RocketOutlined />}
                loading={submitting}
                onClick={handleSubmit}
              >
                创建工作流
              </Button>
            )}
          </Space>
        </Col>
      </Row>
    </div>
  );
};

// 辅助函数：渲染参数输入控件
function renderParameterInput(param: any) {
  const type = param.type || 'string';

  switch (type) {
    case 'int':
    case 'integer':
      return (
        <InputNumber
          style={{ width: '100%' }}
          placeholder={param.description}
          min={param.min}
          max={param.max}
          size="small"
        />
      );

    case 'float':
    case 'number':
      return (
        <InputNumber
          style={{ width: '100%' }}
          placeholder={param.description}
          step={0.1}
          min={param.min}
          max={param.max}
          size="small"
        />
      );

    case 'bool':
    case 'boolean':
      return (
        <Select placeholder="选择" size="small">
          <Select.Option value={true}>是</Select.Option>
          <Select.Option value={false}>否</Select.Option>
        </Select>
      );

    case 'enum':
      if (param.enum && Array.isArray(param.enum)) {
        return (
          <Select placeholder={param.description || '请选择'} size="small">
            {param.enum.map((option: string) => (
              <Select.Option key={option} value={option}>
                {option}
              </Select.Option>
            ))}
          </Select>
        );
      }
      return <Input size="small" placeholder={param.description} />;

    default:
      return <Input size="small" placeholder={param.description} />;
  }
}

// 辅助函数：获取分类标签
function getCategoryLabel(category: string): string {
  const labels: Record<string, string> = {
    data: '数据处理',
    training: '训练相关',
    evaluation: '评估相关',
    benchmark: '基准测试',
    analysis: '分析相关',
    stability: '稳定性',
  };
  return labels[category] || category;
}

// 辅助函数：获取分类emoji
function getCategoryEmoji(category: string): string {
  const emojis: Record<string, string> = {
    data: '📊',
    training: '🔥',
    evaluation: '📈',
    benchmark: '🎮',
    analysis: '🤖',
    stability: '🏥',
  };
  return emojis[category] || '🔧';
}

export default AtomicStepWizard;

'use client';

import { useState, useEffect } from 'react';
import {
  Steps,
  Form,
  Input,
  InputNumber,
  Select,
  Switch,
  Button,
  Card,
  Space,
  Typography,
  Row,
  Col,
  Divider,
  message,
  Alert,
  Descriptions,
  Tag,
  Spin,
  Checkbox,
} from 'antd';
import {
  RightOutlined,
  LeftOutlined,
  CheckOutlined,
  RocketOutlined,
  CloseOutlined,
  InfoCircleOutlined,
  ExperimentOutlined,
  BarChartOutlined,
  BulbOutlined,
  FileTextOutlined,
} from '@ant-design/icons';
import { wizardService, WizardConfig, ParameterDefinition } from '@/services/wizardService';
import { loopService, LoopConfiguration } from '@/services/loopService';

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

interface WorkflowWizardProps {
  templateId: string;
  onSubmit: (workflowName: string, spec: string, parameters: Record<string, any>, loopConfig?: LoopConfiguration) => void;
  onCancel: () => void;
}

export const WorkflowWizard: React.FC<WorkflowWizardProps> = ({
  templateId,
  onSubmit,
  onCancel,
}) => {
  const [currentStep, setCurrentStep] = useState(0);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [wizardConfig, setWizardConfig] = useState<WizardConfig | null>(null);
  const [formData, setFormData] = useState<Record<string, any>>({});
  const [loopConfig, setLoopConfig] = useState<LoopConfiguration>({
    enable_result_analysis: true,
    enable_standards_compare: false,
    enable_defaults_compare: false,
    enable_ai_optimization: true,
    enable_report_generation: true,
    report_formats: ['html'],
  });
  const [form] = Form.useForm();

  useEffect(() => {
    loadWizardConfig();
  }, [templateId]);

  const loadWizardConfig = async () => {
    try {
      setLoading(true);
      const config = await wizardService.getWizardConfig(templateId);
      setWizardConfig(config);

      const defaults: Record<string, any> = {};
      config.parameters.forEach((param) => {
        if (param.default_value !== undefined) {
          defaults[param.name] = param.default_value;
        }
      });
      setFormData(defaults);
      form.setFieldsValue(defaults);
    } catch (error: any) {
      message.error('加载向导配置失败: ' + error.message);
    } finally {
      setLoading(false);
    }
  };

  const handleNext = async () => {
    if (!wizardConfig) return;

    try {
      // For parameter steps, validate form fields
      if (currentStep < wizardConfig.wizard_config.steps.length) {
        const currentStepConfig = wizardConfig.wizard_config.steps[currentStep];
        const stepFields = currentStepConfig.parameters;

        await form.validateFields(stepFields);

        const values = form.getFieldsValue();
        setFormData({ ...formData, ...values });
      }

      // Move to next step (parameters → loop config → review)
      if (currentStep < wizardConfig.wizard_config.steps.length + 1) {
        setCurrentStep(currentStep + 1);
      }
    } catch (error) {
      message.warning('请填写所有必填字段');
    }
  };

  const handlePrevious = () => {
    if (currentStep > 0) {
      setCurrentStep(currentStep - 1);
    }
  };

  const handleSubmit = async () => {
    if (!wizardConfig) return;

    try {
      setSubmitting(true);

      await form.validateFields();
      const allValues = form.getFieldsValue();

      // 处理 container_image（因为 mode="tags" 返回数组）
      if (allValues.container_image && Array.isArray(allValues.container_image)) {
        allValues.container_image = allValues.container_image[0] || '';
      }

      const workflowName = allValues.workflow_name || wizardConfig.template_name + '-' + Date.now();

      // Create workflow with loop configuration
      const loopStatus = await loopService.createWorkflowWithLoop({
        template_id: templateId,
        workflow_name: workflowName,
        parameters: allValues,
        loop_config: loopConfig,
      });

      message.success({
        content: (
          <div>
            <div>✅ 工作流创建成功！</div>
            <div style={{ fontSize: 12, marginTop: 4 }}>
              Loop ID: {loopStatus.loop_id}
            </div>
          </div>
        ),
        duration: 3,
      });

      onSubmit(workflowName, '', allValues, loopConfig);
    } catch (error: any) {
      message.error('提交失败: ' + error.message);
    } finally {
      setSubmitting(false);
    }
  };

  const renderFormField = (param: ParameterDefinition) => {
    const rules = [];

    if (param.validation?.required || param.required) {
      rules.push({ required: true, message: param.display_name + ' 是必填项' });
    }

    let component;

    switch (param.type) {
      case 'number':
        component = (
          <InputNumber
            style={{ width: '100%' }}
            placeholder={param.placeholder}
            min={param.validation?.min}
            max={param.validation?.max}
            size="small"
          />
        );
        break;

      case 'select':
        component = (
          <Select
            placeholder={param.placeholder || '选择' + param.display_name}
            size="small"
          >
            {param.options?.map((opt) => (
              <Select.Option key={String(opt.value)} value={opt.value}>
                {opt.icon && <span style={{ marginRight: 6, fontSize: 12 }}>{opt.icon}</span>}
                {opt.label}
                {opt.recommended && (
                  <Tag color="blue" style={{ marginLeft: 6, fontSize: 11 }}>
                    推荐
                  </Tag>
                )}
              </Select.Option>
            ))}
          </Select>
        );
        break;

      case 'boolean':
        component = <Switch size="small" />;
        break;

      case 'textarea':
        component = (
          <TextArea
            rows={3}
            placeholder={param.placeholder}
            maxLength={param.validation?.max_length}
            size="small"
          />
        );
        break;

      default:
        component = (
          <Input
            placeholder={param.placeholder}
            maxLength={param.validation?.max_length}
            size="small"
          />
        );
    }

    return (
      <Form.Item
        key={param.name}
        name={param.name}
        label={param.display_name}
        rules={rules}
        tooltip={param.help_text}
        help={param.description}
        valuePropName={param.type === 'boolean' ? 'checked' : 'value'}
        style={{ marginBottom: 12 }}
      >
        {component}
      </Form.Item>
    );
  };

  const renderStepContent = () => {
    if (!wizardConfig) return null;

    const steps = wizardConfig.wizard_config.steps;

    // Loop configuration step (after parameter steps)
    if (currentStep === steps.length) {
      return renderLoopConfigStep();
    }

    // Review step (after loop config)
    if (currentStep === steps.length + 1) {
      return renderReviewStep();
    }

    // Parameter steps
    const step = steps[currentStep];
    const stepParams = wizardConfig.parameters.filter((p) =>
      step.parameters.includes(p.name)
    );

    return (
      <div>
        <div style={{
          marginBottom: 10,
          padding: '10px 16px',
          background: 'white',
          borderRadius: 6,
          border: '1px solid #f0f0f0',
          boxShadow: '0 1px 3px rgba(0,0,0,0.04)',
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 2 }}>
            {step.icon && <span style={{ fontSize: 18 }}>{step.icon}</span>}
            <span style={{ fontSize: 14, fontWeight: 600, color: '#262626' }}>
              {step.title}
            </span>
            {step.optional && (
              <Tag style={{ fontSize: 11, marginLeft: 4 }}>可选</Tag>
            )}
          </div>
          <Paragraph type="secondary" style={{ marginBottom: 0, fontSize: 12, marginTop: 2 }}>
            {step.description}
          </Paragraph>
        </div>

        {step.help_text && (
          <Alert
            message={step.help_text}
            type="info"
            showIcon
            icon={<InfoCircleOutlined style={{ fontSize: 12 }} />}
            style={{ marginBottom: 10, fontSize: 12, padding: '6px 12px', borderRadius: 6 }}
          />
        )}

        <div style={{
          background: 'white',
          padding: '14px 18px',
          borderRadius: 6,
          border: '1px solid #f0f0f0',
          boxShadow: '0 1px 3px rgba(0,0,0,0.04)',
        }}>
          <Row gutter={[12, 8]}>
            {stepParams.map((param) => (
              <Col key={param.name} xs={24} sm={24} md={12}>
                {renderFormField(param)}
              </Col>
            ))}

            {/* Add container_image field in the first step */}
            {currentStep === 0 && (
              <Col xs={24} sm={24} md={12}>
                <Form.Item
                  name="container_image"
                  label="容器镜像"
                  tooltip="可选：覆盖默认的 Docker 镜像。可以选择预设镜像或输入自定义镜像地址"
                  help="留空则使用步骤默认镜像，或输入/粘贴自定义镜像地址"
                >
                  <Select
                    mode="tags"
                    maxCount={1}
                    placeholder="选择预设镜像或输入自定义镜像地址"
                    allowClear
                    size="small"
                    showSearch
                    filterOption={false}
                    options={[
                      { label: '默认镜像（推荐）', value: '' },
                      { label: 'PostgreSQL Alpine - 轻量测试', value: 'docker.io/library/postgres:18-alpine' },
                      { label: 'Alpine Linux - 最小化', value: 'docker.io/library/alpine:latest' },
                      { label: 'BusyBox - 超轻量', value: 'docker.io/library/busybox:latest' },
                    ]}
                    style={{ width: '100%' }}
                  />
                </Form.Item>
              </Col>
            )}
          </Row>
        </div>
      </div>
    );
  };

  const renderLoopConfigStep = () => {
    return (
      <div>
        <div style={{
          marginBottom: 10,
          padding: '10px 16px',
          background: 'white',
          borderRadius: 6,
          border: '1px solid #f0f0f0',
          boxShadow: '0 1px 3px rgba(0,0,0,0.04)',
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <ExperimentOutlined style={{ color: '#667eea', fontSize: 18 }} />
            <div>
              <span style={{ fontSize: 14, fontWeight: 600, color: '#262626' }}>测试闭环配置</span>
              <Paragraph type="secondary" style={{ marginBottom: 0, fontSize: 12 }}>
                启用后将创建包含4个独立步骤的DAG工作流
              </Paragraph>
            </div>
          </div>
        </div>

        <Alert
          message={<span style={{ fontSize: 12 }}>测试闭环包含4个独立步骤节点</span>}
          description={
            <div style={{ fontSize: 11, lineHeight: 1.6 }}>
              <div>1️⃣ AI结果分析 - 使用LLM分析执行结果和性能指标</div>
              <div>2️⃣ 行业标准对比 - 与MLPerf等业界标准对比</div>
              <div>3️⃣ AI优化建议 - 基于分析生成参数优化建议</div>
              <div>4️⃣ 自动生成报告 - 生成HTML/PDF/JSON格式报告</div>
              <div style={{ marginTop: 4, color: '#667eea' }}>✨ 启用后将自动创建包含5个节点的DAG（执行+4个分析步骤）</div>
            </div>
          }
          type="info"
          showIcon
          icon={<InfoCircleOutlined style={{ fontSize: 12 }} />}
          style={{ marginBottom: 10, fontSize: 12, padding: '6px 12px', borderRadius: 6 }}
        />

        <div style={{ background: 'white', padding: '14px 18px', borderRadius: 6, border: '1px solid #f0f0f0', boxShadow: '0 1px 3px rgba(0,0,0,0.04)' }}>
          <span style={{ fontSize: 13, fontWeight: 600, color: '#262626', display: 'block', marginBottom: 10 }}>配置各步骤选项</span>
          <Space direction="vertical" size={6} style={{ width: '100%' }}>
            {[
              { key: 'enable_result_analysis', icon: <BarChartOutlined />, color: '#1890ff', step: 1, title: 'AI结果分析', desc: '分析测试结果，识别性能瓶颈和问题（独立DAG节点）' },
              { key: 'enable_standards_compare', icon: <BarChartOutlined />, color: '#52c41a', step: 2, title: '行业标准对比', desc: '与MLPerf等业界标准进行对比分析（独立DAG节点）' },
              { key: 'enable_defaults_compare', icon: <BarChartOutlined />, color: '#faad14', step: '可选', title: '系统默认参数对比', desc: '对比您的配置与系统默认参数' },
              { key: 'enable_ai_optimization', icon: <BulbOutlined />, color: '#722ed1', step: 3, title: 'AI优化建议', desc: '使用AI分析结果并提供智能优化建议（独立DAG节点）' },
            ].map((item) => (
              <div key={item.key} style={{ padding: '6px 10px', borderRadius: 5, background: '#fafbfc', border: '1px solid #f0f0f0', transition: 'all 0.2s' }}>
                <Checkbox
                  checked={loopConfig[item.key as keyof LoopConfiguration] as boolean}
                  onChange={(e) =>
                    setLoopConfig({ ...loopConfig, [item.key]: e.target.checked })
                  }
                >
                  <Space size={6}>
                    <span style={{ color: item.color, fontSize: 13 }}>{item.icon}</span>
                    <span style={{ fontWeight: 600, fontSize: 12 }}>步骤{item.step}: {item.title}</span>
                  </Space>
                </Checkbox>
                <div style={{ marginLeft: 24, marginTop: 2 }}>
                  <Text type="secondary" style={{ fontSize: 11 }}>{item.desc}</Text>
                </div>
              </div>
            ))}

            <Divider style={{ margin: '2px 0' }} />

            <div style={{ padding: '6px 10px', borderRadius: 5, background: '#fafbfc', border: '1px solid #f0f0f0' }}>
              <Checkbox
                checked={loopConfig.enable_report_generation}
                onChange={(e) =>
                  setLoopConfig({ ...loopConfig, enable_report_generation: e.target.checked })
                }
              >
                <Space size={6}>
                  <FileTextOutlined style={{ color: '#13c2c2', fontSize: 13 }} />
                  <span style={{ fontWeight: 600, fontSize: 12 }}>步骤4: 自动生成报告</span>
                </Space>
              </Checkbox>
              <div style={{ marginLeft: 24, marginTop: 2 }}>
                <Text type="secondary" style={{ fontSize: 11 }}>生成可视化测试报告（独立DAG节点）</Text>
              </div>

              {loopConfig.enable_report_generation && (
                <div style={{ marginLeft: 24, marginTop: 8, padding: '8px 12px', background: '#f0f5ff', borderRadius: 5 }}>
                  <Checkbox.Group
                    value={loopConfig.report_formats}
                    onChange={(values) =>
                      setLoopConfig({ ...loopConfig, report_formats: values as string[] })
                    }
                  >
                    <Space direction="vertical">
                      <Checkbox value="html"><span style={{ fontSize: 12 }}>HTML 报告 (交互式网页)</span></Checkbox>
                      <Checkbox value="pdf"><span style={{ fontSize: 12 }}>PDF 报告 (可下载文档)</span></Checkbox>
                      <Checkbox value="json"><span style={{ fontSize: 12 }}>JSON 数据 (API集成)</span></Checkbox>
                    </Space>
                  </Checkbox.Group>
                </div>
              )}
            </div>
          </Space>
        </div>
      </div>
    );
  };

  const renderReviewStep = () => {
    if (!wizardConfig) return null;

    const reviewConfig = wizardConfig.wizard_config.review_step;
    const allValues = form.getFieldsValue();

    return (
      <div>
        <div style={{
          marginBottom: 10,
          padding: '10px 16px',
          background: 'white',
          borderRadius: 6,
          border: '1px solid #f0f0f0',
          boxShadow: '0 1px 3px rgba(0,0,0,0.04)',
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <CheckOutlined style={{ color: '#52c41a', fontSize: 18 }} />
            <div>
              <span style={{ fontSize: 14, fontWeight: 600, color: '#262626' }}>{reviewConfig?.title || '确认配置'}</span>
              <Paragraph type="secondary" style={{ marginBottom: 0, fontSize: 12 }}>
                {reviewConfig?.description || '请检查所有配置参数是否正确'}
              </Paragraph>
            </div>
          </div>
        </div>

        <div style={{ background: 'white', padding: '14px 18px', borderRadius: 6, border: '1px solid #f0f0f0', boxShadow: '0 1px 3px rgba(0,0,0,0.04)', marginBottom: 10 }}>
          <Form.Item
            name="workflow_name"
            label="工作流名称"
            rules={[{ required: true, message: '请输入工作流名称' }]}
            style={{ marginBottom: 0 }}
          >
            <Input placeholder="输入工作流名称" size="small" />
          </Form.Item>
        </div>

        {reviewConfig?.sections?.map((section) => {
          const sectionParams = wizardConfig.parameters.filter((p) =>
            section.parameters.includes(p.name)
          );

          return (
            <div
              key={section.title}
              style={{ background: 'white', padding: '12px 18px', borderRadius: 6, border: '1px solid #f0f0f0', boxShadow: '0 1px 3px rgba(0,0,0,0.04)', marginBottom: 10 }}
            >
              <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 8 }}>{section.title}</span>
              <Descriptions column={1} size="small" labelStyle={{ fontSize: 12 }} contentStyle={{ fontSize: 12 }}>
                {sectionParams.map((param) => (
                  <Descriptions.Item key={param.name} label={param.display_name}>
                    {String(allValues[param.name] || '未设置')}
                  </Descriptions.Item>
                ))}
              </Descriptions>
            </div>
          );
        })}

        {/* If no sections defined, show all parameters */}
        {!reviewConfig?.sections && (
          <div style={{ background: 'white', padding: '12px 18px', borderRadius: 6, border: '1px solid #f0f0f0', boxShadow: '0 1px 3px rgba(0,0,0,0.04)' }}>
            <span style={{ fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 8 }}>参数配置</span>
            <Descriptions column={1} size="small" labelStyle={{ fontSize: 12 }} contentStyle={{ fontSize: 12 }}>
              {wizardConfig.parameters.map((param) => (
                <Descriptions.Item key={param.name} label={param.display_name}>
                  {String(allValues[param.name] || '未设置')}
                </Descriptions.Item>
              ))}
            </Descriptions>
          </div>
        )}
      </div>
    );
  };

  if (loading) {
    return (
      <div style={{ padding: 80, textAlign: 'center', background: 'linear-gradient(135deg, #f8f9ff 0%, #ffffff 100%)', borderRadius: 12 }}>
        <Spin size="large">
          <div style={{ padding: 48 }}>
            <Text type="secondary" style={{ fontSize: 14 }}>加载向导配置中...</Text>
          </div>
        </Spin>
      </div>
    );
  }

  if (!wizardConfig) {
    return (
      <div style={{ padding: 48, background: 'linear-gradient(135deg, #fff2f0 0%, #ffffff 100%)', borderRadius: 12 }}>
        <Alert message="无法加载向导配置" type="error" showIcon />
      </div>
    );
  }

  const steps = wizardConfig.wizard_config.steps;
  const isLoopConfigStep = currentStep === steps.length;
  const isReviewStep = currentStep === steps.length + 1;
  const isFirstStep = currentStep === 0;

  // 步骤项配置
  const stepItems = [
    ...steps.map((step) => ({
      title: step.title,
      icon: step.icon ? <span style={{ fontSize: 16 }}>{step.icon}</span> : undefined,
      description: step.optional ? '(可选)' : undefined,
    })),
    {
      title: '测试闭环',
      icon: <ExperimentOutlined />,
      description: '(可选)',
    },
    {
      title: '确认配置',
      icon: <CheckOutlined />,
    },
  ];

  const totalSteps = stepItems.length;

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
          {wizardConfig.template_name} - 创建向导
        </Title>
        <Text style={{ color: 'rgba(255,255,255,0.85)', fontSize: 12 }}>
          步骤 {currentStep + 1} / {totalSteps}
        </Text>
      </div>

      {/* 步骤指示器 */}
      <div style={{
        background: 'white',
        padding: '12px 20px',
        borderBottom: '1px solid #f0f0f0',
      }}>
        <Steps
          current={currentStep}
          size="small"
          labelPlacement="vertical"
          style={{ marginBottom: 0 }}
          items={stepItems}
        />
      </div>

      {/* 内容区域 */}
      <div style={{ background: '#fafbfc', padding: '16px', borderRadius: '0 0 12px 12px', minHeight: 260 }}>
        <Form form={form} layout="vertical" initialValues={formData} size="small">
          {renderStepContent()}
        </Form>
      </div>

      {/* 操作按钮 */}
      <Divider style={{ margin: '12px 0' }} />
      <div style={{ display: 'flex', justifyContent: 'space-between' }}>
        <Space>
          <Button size="small" icon={<CloseOutlined />} onClick={onCancel}>
            取消
          </Button>
        </Space>

        <Space>
          {!isFirstStep && (
            <Button size="small" icon={<LeftOutlined />} onClick={handlePrevious}>
              上一步
            </Button>
          )}

          {!isReviewStep ? (
            <Button type="primary" size="small" icon={<RightOutlined />} onClick={handleNext}>
              下一步
            </Button>
          ) : (
            <Button
              type="primary"
              size="small"
              icon={<RocketOutlined />}
              onClick={handleSubmit}
              loading={submitting}
            >
              创建工作流
            </Button>
          )}
        </Space>
      </div>
    </div>
  );
};

export default WorkflowWizard;

'use client';

import { useEffect, useState } from 'react';
import {
  Card,
  Table,
  Tag,
  Space,
  Button,
  Input,
  message,
  Typography,
  Tabs,
  Tooltip,
  Popconfirm,
  Row,
  Col,
  Badge,
  Modal,
  Form,
  Spin,
  Empty,
  Divider,
  Alert,
} from 'antd';
import {
  RocketOutlined,
  DeleteOutlined,
  StopOutlined,
  EyeOutlined,
  ReloadOutlined,
  SyncOutlined,
  PlayCircleOutlined,
  CheckCircleOutlined,
  CloseCircleOutlined,
  ApartmentOutlined,
  ThunderboltOutlined,
  CodeOutlined,
  AppstoreOutlined,
  StarOutlined,
  DownloadOutlined,
  ApiOutlined,
  RobotOutlined,
  FireOutlined,
  BarChartOutlined,
  ClockCircleOutlined,
  ExperimentOutlined,
  EditOutlined,
  SettingOutlined,
  FormOutlined,
  DatabaseOutlined,
  FileTextOutlined,
  SafetyOutlined,
  StarFilled,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { workflowService } from '@/services';
import type { Workflow } from '@/types';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import WorkflowWizard from '@/components/WorkflowWizard';
import { WorkflowDAGEditor } from '@/components/WorkflowDAGEditor';
import { StepLibrary } from '@/components/WorkflowDAGEditor/StepLibrary';
import type { StepDefinition } from '@/services/stepService';
import { atomicStepService } from '@/services/atomicStepService';
import type { AtomicStep, AtomicStepCategory } from '@/types/atomic-step';
import AtomicStepWizard from '@/components/AtomicStepWizard';
import { useEnhancedWorkflows } from '@/hooks/useEnhancedWorkflows';

dayjs.extend(relativeTime);

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

// 原子步骤分类配置
const atomicStepCategories = [
  { value: 'all', label: '全部', icon: <ApiOutlined /> },
  { value: 'data', label: '数据处理', icon: <DatabaseOutlined /> },
  { value: 'training', label: '训练相关', icon: <ExperimentOutlined /> },
  { value: 'evaluation', label: '评估相关', icon: <BarChartOutlined /> },
  { value: 'benchmark', label: '基准测试', icon: <RocketOutlined /> },
  { value: 'analysis', label: '分析相关', icon: <FileTextOutlined /> },
  { value: 'stability', label: '稳定性', icon: <SafetyOutlined /> },
];

// 分类颜色和标签映射
const atomicCategoryColors: Record<string, string> = {
  data: '#1890ff',
  training: '#ff4d4f',
  evaluation: '#52c41a',
  benchmark: '#faad14',
  analysis: '#722ed1',
  stability: '#eb2f96',
};

const atomicCategoryLabels: Record<string, string> = {
  data: '数据处理',
  training: '训练相关',
  evaluation: '评估相关',
  benchmark: '基准测试',
  analysis: '分析相关',
  stability: '稳定性',
};

// Emoji图标映射 - 为每个步骤分配合适的emoji
const stepEmojis: Record<string, string> = {
  // 数据处理
  'data-download': '📥',
  'data-preprocess': '🔧',
  'data-augmentation': '🎨',
  'data-validation': '✅',
  'data-split': '✂️',

  // 训练相关
  'pytorch-train': '🔥',
  'tensorflow-train': '🧠',
  'checkpoint-save': '💾',
  'tensorboard-log': '📊',
  'distributed-train': '🌐',
  'model-export': '📦',

  // 评估相关
  'model-eval': '📈',
  'metrics-collect': '📏',
  'confusion-matrix': '🎯',
  'roc-auc-calc': '📉',

  // 基准测试
  'gpu-compute-benchmark': '🎮',
  'gpu-memory-benchmark': '💻',
  'gpu-comm-benchmark': '🔗',
  'cpu-benchmark': '⚙️',
  'memory-benchmark': '💾',
  'disk-io-benchmark': '💿',
  'network-benchmark': '🌐',

  // 分析相关
  'log-parser': '📋',
  'metric-analyzer': '📊',
  'ai-insight': '🤖',
  'report-generator': '📄',

  // 稳定性
  'chaos-pod-kill': '💥',
  'chaos-network-delay': '🐌',
  'chaos-cpu-stress': '🔥',
  'health-checker': '🏥',
};

// 工作流模板定义
interface WorkflowTemplate {
  id: string;
  category: string;
  icon: string;
  badge: string;
  badgeColor: string;
  title: string;
  description: string;
  rating: number;
  downloads: number;
  tags: string[];
}

const templates: WorkflowTemplate[] = [
  {
    id: 'pytorch-training',
    category: 'ml',
    icon: '🧠',
    badge: 'ML训练',
    badgeColor: '#722ed1',
    title: 'PyTorch分布式训练',
    description: '支持ResNet/VGG/EfficientNet等模型的分布式训练',
    rating: 4.9,
    downloads: 2156,
    tags: ['PyTorch', 'DDP', 'ResNet'],
  },
  {
    id: 'llm-finetuning',
    category: 'ml',
    icon: '🦙',
    badge: 'LLM微调',
    badgeColor: '#722ed1',
    title: 'LLM LoRA微调',
    description: '大语言模型LoRA微调，支持Llama/Mistral/Qwen等模型',
    rating: 4.8,
    downloads: 1892,
    tags: ['HuggingFace', 'LoRA', 'Llama'],
  },
  {
    id: 'gpu-benchmark',
    category: 'testing',
    icon: '🎮',
    badge: 'GPU测试',
    badgeColor: '#faad14',
    title: 'GPU基准测试',
    description: 'GPU压力测试和CUDA性能评估',
    rating: 4.8,
    downloads: 3421,
    tags: ['CUDA', 'Benchmark', 'Stress'],
  },
  {
    id: 'comprehensive-benchmark',
    category: 'testing',
    icon: '⚡',
    badge: '综合测试',
    badgeColor: '#faad14',
    title: '全维度性能测试',
    description: 'GPU/CPU/内存/网络/存储综合评估',
    rating: 4.7,
    downloads: 2789,
    tags: ['Comprehensive', 'System'],
  },
  {
    id: 'memory-network-disk-benchmark',
    category: 'testing',
    icon: '💾',
    badge: '存储测试',
    badgeColor: '#faad14',
    title: '内存/网络/磁盘测试',
    description: '内存带宽、网络吞吐量、磁盘IO性能测试',
    rating: 4.6,
    downloads: 1567,
    tags: ['Memory', 'Network', 'Disk'],
  },
  {
    id: 'ai-analysis-loop',
    category: 'analysis',
    icon: '🤖',
    badge: 'AI分析',
    badgeColor: '#13c2c2',
    title: 'AI分析闭环',
    description: '自动收集工作流结果并进行AI智能分析',
    rating: 4.9,
    downloads: 1234,
    tags: ['AI', 'LLM', 'Automation'],
  },
  {
    id: 'ai-training-analysis',
    category: 'analysis',
    icon: '📊',
    badge: '训练分析',
    badgeColor: '#13c2c2',
    title: 'AI训练结果分析',
    description: '深度学习训练过程和结果的智能分析',
    rating: 4.7,
    downloads: 987,
    tags: ['Training', 'Analysis'],
  },
  {
    id: 'long-running-stability-test',
    category: 'stability',
    icon: '⏱️',
    badge: '稳定性',
    badgeColor: '#52c41a',
    title: '长时间稳定性测试',
    description: '7x24小时压力测试，验证系统长期稳定性',
    rating: 4.8,
    downloads: 1456,
    tags: ['Stability', '24/7', 'Stress'],
  },
  {
    id: 'fault-injection-test',
    category: 'stability',
    icon: '💥',
    badge: '故障注入',
    badgeColor: '#52c41a',
    title: '故障注入测试',
    description: '模拟各种故障场景，测试系统容错能力',
    rating: 4.6,
    downloads: 892,
    tags: ['Chaos', 'Fault'],
  },
  {
    id: 'inference-performance-test',
    category: 'business',
    icon: '🚀',
    badge: '推理测试',
    badgeColor: '#1890ff',
    title: '推理性能测试',
    description: 'AI模型推理服务性能测试 (ResNet-50, BERT-base等)',
    rating: 4.8,
    downloads: 1678,
    tags: ['Inference', 'PyTorch', 'ONNX'],
  },
  {
    id: 'scientific-computing-test',
    category: 'business',
    icon: '🔬',
    badge: '科学计算',
    badgeColor: '#1890ff',
    title: '科学计算测试',
    description: '高性能科学计算工作负载性能评估',
    rating: 4.5,
    downloads: 745,
    tags: ['HPC', 'Scientific'],
  },
  {
    id: 'complete-ml-loop',
    category: 'testing',
    icon: '🔄',
    badge: '完整闭环',
    badgeColor: '#faad14',
    title: '完整ML训练闭环',
    description: '数据准备→模型训练→评估→部署完整流程',
    rating: 4.9,
    downloads: 2345,
    tags: ['E2E', 'ML', 'Production'],
  },
];

// LLM Provider interface
interface LLMProvider {
  id: string;
  name: string;
  model: string;
  description: string;
  speed: 'fast' | 'medium' | 'slow';
  quality: number; // 1-5 stars
  responseTime: string;
  available: boolean;
  baseUrl?: string; // Base URL for local models
  provider: string; // Provider type (openai, anthropic, deepseek, local)
}

// Pre-configured LLM providers (fallback if API not available)
const DEFAULT_LLM_PROVIDERS: LLMProvider[] = [
  {
    id: 'ollama-granite',
    name: 'Granite 3.3',
    model: 'granite3.3:2b',
    description: '快速本地模型，适合快速原型',
    speed: 'fast',
    quality: 4,
    responseTime: '10-30秒',
    available: true,
    baseUrl: 'http://localhost:11434',
    provider: 'local',
  },
  {
    id: 'ollama-deepseek',
    name: 'DeepSeek R1',
    model: 'deepseek-r1:latest',
    description: '高质量本地模型，适合复杂工作流',
    speed: 'slow',
    quality: 5,
    responseTime: '60-120秒',
    available: true,
    baseUrl: 'http://localhost:11434',
    provider: 'local',
  },
  {
    id: 'ollama-llama',
    name: 'Llama 3.2',
    model: 'llama3.2:latest',
    description: '平衡性能的本地模型',
    speed: 'medium',
    quality: 4,
    responseTime: '30-60秒',
    available: false,
    baseUrl: 'http://localhost:11434',
    provider: 'local',
  },
];

export default function WorkflowsPage() {
  const [activeTab, setActiveTab] = useState('templates');
  const [aiPrompt, setAiPrompt] = useState('');
  const [aiGenerating, setAiGenerating] = useState(false);
  const [selectedCategory, setSelectedCategory] = useState('all');
  const [selectedLLM, setSelectedLLM] = useState('ollama-granite');
  const [llmProviders, setLlmProviders] = useState<LLMProvider[]>(DEFAULT_LLM_PROVIDERS);
  const [editingProvider, setEditingProvider] = useState<LLMProvider | null>(null);
  const [isEditModalVisible, setIsEditModalVisible] = useState(false);
  const [editForm] = Form.useForm();
  const [selectedTemplateId, setSelectedTemplateId] = useState<string | null>(null);
  const [showWizard, setShowWizard] = useState(false);
  const [isWizardModalVisible, setIsWizardModalVisible] = useState(false);

  // Atomic Step Wizard state
  const [selectedAtomicStep, setSelectedAtomicStep] = useState<AtomicStep | null>(null);
  const [isAtomicStepWizardVisible, setIsAtomicStepWizardVisible] = useState(false);

  // Atomic Steps state
  const [atomicSteps, setAtomicSteps] = useState<AtomicStep[]>([]);
  const [filteredAtomicSteps, setFilteredAtomicSteps] = useState<AtomicStep[]>([]);
  const [atomicStepsLoading, setAtomicStepsLoading] = useState(false);
  const [selectedAtomicCategory, setSelectedAtomicCategory] = useState('all');
  const [atomicStepsStats, setAtomicStepsStats] = useState<{
    total: number;
    by_category: Record<string, number>;
  }>({ total: 0, by_category: {} });

  // Load atomic steps when atomic-steps tab is active
  useEffect(() => {
    if (activeTab === 'atomic-steps' && atomicSteps.length === 0) {
      loadAtomicSteps();
    }
  }, [activeTab]);

  // Filter atomic steps by category
  useEffect(() => {
    filterAtomicSteps();
  }, [selectedAtomicCategory, atomicSteps]);

  const loadAtomicSteps = async () => {
    try {
      setAtomicStepsLoading(true);
      console.log('Loading atomic steps from API...');
      const data = await atomicStepService.listSteps();
      console.log('Loaded atomic steps:', data);
      setAtomicSteps(data);

      // 计算统计信息
      const categoryCounts: Record<string, number> = {};
      data.forEach((step) => {
        if (!categoryCounts[step.category]) {
          categoryCounts[step.category] = 0;
        }
        categoryCounts[step.category]++;
      });

      setAtomicStepsStats({
        total: data.length,
        by_category: categoryCounts,
      });

      message.success(`成功加载 ${data.length} 个原子步骤`);
    } catch (error: any) {
      const errorMsg = error?.response?.data?.error || error?.message || '未知错误';
      message.error(`加载原子步骤失败: ${errorMsg}`);
      console.error('Failed to load atomic steps:', error);
    } finally {
      setAtomicStepsLoading(false);
    }
  };

  const filterAtomicSteps = () => {
    let filtered = atomicSteps;

    // 按分类过滤
    if (selectedAtomicCategory !== 'all') {
      filtered = filtered.filter((s) => s.category === selectedAtomicCategory);
    }

    setFilteredAtomicSteps(filtered);
  };

  const handleUseAtomicStep = (step: AtomicStep) => {
    setSelectedAtomicStep(step);
    setIsAtomicStepWizardVisible(true);
  };

  const handleAtomicStepWizardSubmit = async (workflowName: string, parameters: Record<string, any>, loopConfig?: any) => {
    if (!selectedAtomicStep) return;

    try {
      const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';

      // 构建包含单个原子步骤的工作流规范
      const workflowSpec = {
        apiVersion: 'argoproj.io/v1alpha1',
        kind: 'Workflow',
        metadata: {
          generateName: `${selectedAtomicStep.id}-`,
          labels: {
            'cogninexus.io/atomic-step': selectedAtomicStep.id,
            'cogninexus.io/category': selectedAtomicStep.category,
          },
        },
        spec: {
          entrypoint: selectedAtomicStep.id,
          templates: [
            {
              name: selectedAtomicStep.id,
              container: {
                ...selectedAtomicStep.container,
                // 替换参数占位符
                args: selectedAtomicStep.container.args?.map((arg: string) => {
                  let result = arg;
                  Object.keys(parameters).forEach((key) => {
                    result = result.replace(`{{inputs.parameters.${key}}}`, String(parameters[key]));
                  });
                  return result;
                }),
              },
              inputs: selectedAtomicStep.inputs,
              outputs: selectedAtomicStep.outputs,
              resources: selectedAtomicStep.resources,
            },
          ],
        },
      };

      // 如果启用了闭环，使用闭环API
      const endpoint = loopConfig ? '/api/v1/workflows/with-loop' : '/api/v1/workflows';
      const requestBody = loopConfig ? {
        template_id: selectedAtomicStep.id,
        workflow_name: workflowName,
        parameters: parameters,
        loop_config: loopConfig,
      } : {
        name: workflowName,
        spec: workflowSpec,
        description: `使用原子步骤: ${selectedAtomicStep.display_name}`,
      };

      const response = await fetch(`${WORKFLOW_API_BASE}${endpoint}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(requestBody),
      });

      if (!response.ok) {
        const errorText = await response.text();
        throw new Error(`工作流创建失败: ${errorText}`);
      }

      setIsAtomicStepWizardVisible(false);
      setSelectedAtomicStep(null);

      message.success({
        content: (
          <div>
            <div>✅ 工作流已创建成功！</div>
            <div style={{ fontSize: 12, marginTop: 4 }}>
              名称: {workflowName}
            </div>
            {loopConfig && (
              <div style={{ fontSize: 12 }}>
                测试闭环已启用
              </div>
            )}
          </div>
        ),
        duration: 3,
      });

      setTimeout(() => {
        message.info('工作流正在后台执行，可在监控页面查看状态');
      }, 1500);
    } catch (error: any) {
      message.error(`工作流创建失败: ${error.message}`);
    }
  };

  const handleAtomicStepWizardCancel = () => {
    setIsAtomicStepWizardVisible(false);
    setSelectedAtomicStep(null);
  };

  // Load LLM providers from backend settings
  useEffect(() => {
    const loadLLMProviders = async () => {
      try {
        const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';
        const response = await fetch(`${WORKFLOW_API_BASE}/api/v1/settings/llm-providers`);

        if (response.ok) {
          const data = await response.json();
          if (data.providers && data.providers.length > 0) {
            // Convert backend format to frontend format
            const providers: LLMProvider[] = data.providers
              .filter((p: any) => p.enabled) // Only show enabled providers
              .map((p: any) => ({
                id: p.id,
                name: p.name,
                model: p.model,
                description: p.description || '',
                speed: estimateSpeed(p.estimated_response_time),
                quality: estimateQuality(p.provider),
                responseTime: p.estimated_response_time || '未知',
                available: true,
                baseUrl: p.base_url || undefined,
                provider: p.provider,
              }));

            setLlmProviders(providers);

            // Set default provider as selected
            const defaultProvider = data.providers.find((p: any) => p.is_default);
            if (defaultProvider) {
              setSelectedLLM(defaultProvider.id);
            }
          }
        }
      } catch (error) {
        console.error('Failed to load LLM providers:', error);
        // Keep using DEFAULT_LLM_PROVIDERS as fallback
      }
    };

    loadLLMProviders();
  }, []);

  // Helper function to estimate speed from response time
  const estimateSpeed = (responseTime?: string): 'fast' | 'medium' | 'slow' => {
    if (!responseTime) return 'medium';
    const lower = responseTime.toLowerCase();
    if (lower.includes('10') || lower.includes('5-15') || lower.includes('20')) return 'fast';
    if (lower.includes('60') || lower.includes('120')) return 'slow';
    return 'medium';
  };

  // Helper function to estimate quality from provider type
  const estimateQuality = (provider: string): number => {
    const qualityMap: Record<string, number> = {
      'anthropic': 5,
      'openai': 5,
      'deepseek': 5,
      'local': 4,
    };
    return qualityMap[provider] || 4;
  };

  // Handle quick edit of provider
  const handleQuickEdit = (provider: LLMProvider) => {
    setEditingProvider(provider);
    editForm.setFieldsValue({
      base_url: provider.baseUrl || '',
    });
    setIsEditModalVisible(true);
  };

  // Save quick edit
  const handleSaveQuickEdit = async () => {
    try {
      const values = await editForm.validateFields();
      const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';

      const response = await fetch(`${WORKFLOW_API_BASE}/api/v1/settings/llm-providers/${editingProvider!.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          name: editingProvider!.name,
          provider: editingProvider!.provider,
          model: editingProvider!.model,
          base_url: values.base_url,
          temperature: 0.7,
          max_tokens: 4096,
          timeout: 60,
          enabled: true,
        }),
      });

      if (response.ok) {
        message.success('连接配置已更新');
        setIsEditModalVisible(false);
        // Reload providers
        const loadResponse = await fetch(`${WORKFLOW_API_BASE}/api/v1/settings/llm-providers`);
        if (loadResponse.ok) {
          const data = await loadResponse.json();
          if (data.providers && data.providers.length > 0) {
            const providers: LLMProvider[] = data.providers
              .filter((p: any) => p.enabled)
              .map((p: any) => ({
                id: p.id,
                name: p.name,
                model: p.model,
                description: p.description || '',
                speed: estimateSpeed(p.estimated_response_time),
                quality: estimateQuality(p.provider),
                responseTime: p.estimated_response_time || '未知',
                available: true,
                baseUrl: p.base_url || undefined,
                provider: p.provider,
              }));
            setLlmProviders(providers);
          }
        }
      } else {
        message.error('更新失败');
      }
    } catch (error) {
      message.error('更新失败: ' + error);
    }
  };

  const handleGenerateWorkflow = async () => {
    if (!aiPrompt.trim()) {
      message.warning('请描述您的工作流需求');
      return;
    }

    setAiGenerating(true);
    const hideLoading = message.loading('AI正在生成工作流模板...', 0);

    try {
      const WORKFLOW_API_BASE = process.env.NEXT_PUBLIC_WORKFLOW_API_URL || 'http://localhost:8080';

      // Step 1: Call AI to generate workflow template from natural language
      const aiResponse = await fetch(`${WORKFLOW_API_BASE}/api/v1/ai/generate-template`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          user_input: aiPrompt,
          llm_provider: selectedLLM, // Include selected LLM provider
        }),
      });

      if (!aiResponse.ok) {
        const errorText = await aiResponse.text();
        throw new Error(`AI生成失败 (${aiResponse.status}): ${errorText}`);
      }

      const aiResult = await aiResponse.json();
      hideLoading();

      // The AI should return a workflow template specification
      // Check if we got a valid response
      if (!aiResult || (!aiResult.template && !aiResult.workflow && !aiResult.spec)) {
        throw new Error('AI返回的模板格式无效');
      }

      message.success({
        content: (
          <div>
            <div>✅ AI工作流生成成功！</div>
            {aiResult.name && (
              <div style={{ fontSize: 12, marginTop: 4 }}>
                模板名称: {aiResult.name}
              </div>
            )}
            {aiResult.description && (
              <div style={{ fontSize: 12 }}>
                {aiResult.description}
              </div>
            )}
          </div>
        ),
        duration: 4,
      });

      // Step 2: Create workflow using the AI-generated template
      const workflowName = `AI工作流-${new Date().getTime()}`;

      try {
        const createResponse = await fetch(`${WORKFLOW_API_BASE}/api/v1/workflows`, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({
            name: workflowName,
            spec: aiResult.template || aiResult.workflow || aiResult.spec,
            description: aiPrompt,
          }),
        });

        if (createResponse.ok) {
          const result = await createResponse.json();
          message.success(`工作流已提交执行: ${workflowName}`);

          setTimeout(() => {
            message.info('请到"工作流状态"标签查看执行情况');
          }, 1500);
        } else {
          // Template generated but workflow creation failed
          message.warning({
            content: (
              <div>
                <div>✅ AI模板生成成功</div>
                <div style={{ fontSize: 12, marginTop: 4, color: '#faad14' }}>
                  工作流提交失败，但您可以保存此模板稍后使用
                </div>
              </div>
            ),
            duration: 5,
          });
        }
      } catch (createError) {
        console.warn('工作流创建失败，但AI模板已生成:', createError);
        message.info({
          content: (
            <div>
              <div>✅ AI模板已生成</div>
              <div style={{ fontSize: 11, marginTop: 4 }}>
                工作流服务可能未完全启动，请稍后重试
              </div>
            </div>
          ),
          duration: 5,
        });
      }

      setAiPrompt('');

    } catch (error: any) {
      hideLoading();
      console.error('AI工作流生成失败:', error);

      // Check if it's a connection error
      if (error.message?.includes('fetch') || error.message?.includes('NetworkError')) {
        message.error({
          content: (
            <div>
              <div>❌ 无法连接到AI服务</div>
              <div style={{ fontSize: 11, marginTop: 4 }}>
                请确保后端服务已启动: ./start-workflow-service-ollama.sh
              </div>
            </div>
          ),
          duration: 6,
        });
      } else {
        message.error(`AI生成失败: ${error.message || '未知错误'}`);
      }
    } finally {
      setAiGenerating(false);
    }
  };

  const handleUseTemplate = (templateId: string) => {
    setSelectedTemplateId(templateId);
    setIsWizardModalVisible(true);
  };

  const handleWizardSubmit = async (workflowName: string, spec: string, parameters: Record<string, any>, loopConfig?: any) => {
    try {
      setIsWizardModalVisible(false);
      setSelectedTemplateId(null);

      message.success({
        content: (
          <div>
            <div>✅ 工作流已创建成功！</div>
            <div style={{ fontSize: 12, marginTop: 4 }}>
              名称: {workflowName}
            </div>
            {loopConfig && (
              <div style={{ fontSize: 12 }}>
                测试闭环已启用
              </div>
            )}
          </div>
        ),
        duration: 3,
      });

      setTimeout(() => {
        message.info('工作流正在后台执行，可在监控页面查看状态');
      }, 1500);
    } catch (error: any) {
      message.error(`工作流提交失败: ${error.message}`);
    }
  };

  const handleWizardCancel = () => {
    setIsWizardModalVisible(false);
    setSelectedTemplateId(null);
  };

  const filteredTemplates = selectedCategory === 'all'
    ? templates
    : templates.filter(t => t.category === selectedCategory);

  const tabItems = [
    {
      key: 'templates',
      label: (
        <span>
          <AppstoreOutlined /> 模板库
        </span>
      ),
      children: (
        <div style={{ padding: '24px 0' }}>
          <Card
            style={{
              background: '#fff',
              borderRadius: '8px',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
          >
            <div style={{ marginBottom: 16 }}>
              <Text strong style={{ fontSize: 20 }}>
                📚 工作流模板库
              </Text>
            </div>
            <Paragraph type="secondary" style={{ marginBottom: 24, fontSize: 14 }}>
              预定义的工作流模板，点击"使用模板"通过向导快速创建工作流
            </Paragraph>

            {/* Category Filters */}
            <Space style={{ marginBottom: 24 }} wrap>
              <Button
                type={selectedCategory === 'all' ? 'primary' : 'default'}
                onClick={() => setSelectedCategory('all')}
              >
                全部
              </Button>
              <Button
                type={selectedCategory === 'ml' ? 'primary' : 'default'}
                icon={<RobotOutlined />}
                onClick={() => setSelectedCategory('ml')}
              >
                机器学习
              </Button>
              <Button
                type={selectedCategory === 'testing' ? 'primary' : 'default'}
                icon={<FireOutlined />}
                onClick={() => setSelectedCategory('testing')}
              >
                性能测试
              </Button>
              <Button
                type={selectedCategory === 'analysis' ? 'primary' : 'default'}
                icon={<BarChartOutlined />}
                onClick={() => setSelectedCategory('analysis')}
              >
                结果分析
              </Button>
              <Button
                type={selectedCategory === 'stability' ? 'primary' : 'default'}
                icon={<ClockCircleOutlined />}
                onClick={() => setSelectedCategory('stability')}
              >
                稳定性
              </Button>
              <Button
                type={selectedCategory === 'business' ? 'primary' : 'default'}
                icon={<ExperimentOutlined />}
                onClick={() => setSelectedCategory('business')}
              >
                业务场景
              </Button>
            </Space>

            {/* Template Grid - 每行4列 */}
            <Row gutter={[12, 12]}>
              {filteredTemplates.map((template) => (
                <Col xs={24} sm={12} md={8} lg={6} key={template.id}>
                  <Card
                    hoverable
                    style={{
                      borderRadius: '8px',
                      border: '1px solid #f0f0f0',
                      height: '100%',
                    }}
                    bodyStyle={{ padding: '12px' }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 8 }}>
                      <div style={{ fontSize: 28 }}>{template.icon}</div>
                      <Tag color={template.badgeColor} style={{ fontSize: 11, fontWeight: 600, padding: '0 6px' }}>{template.badge}</Tag>
                    </div>
                    <div style={{ marginBottom: 6 }}>
                      <Text strong style={{ fontSize: 15 }}>{template.title}</Text>
                    </div>
                    <Paragraph
                      type="secondary"
                      style={{ fontSize: 12, marginBottom: 8, minHeight: 36 }}
                      ellipsis={{ rows: 2 }}
                    >
                      {template.description}
                    </Paragraph>
                    <div style={{ display: 'flex', gap: 12, marginBottom: 8, fontSize: 12 }}>
                      <span>
                        <StarOutlined style={{ color: '#faad14' }} /> {template.rating}
                      </span>
                      <span>
                        <DownloadOutlined /> {template.downloads.toLocaleString()}次
                      </span>
                    </div>
                    <div style={{ marginBottom: 10 }}>
                      <Space size={[4, 4]} wrap>
                        {template.tags.map((tag) => (
                          <Tag key={tag} style={{ fontSize: 11, marginRight: 0, padding: '0 6px' }}>
                            {tag}
                          </Tag>
                        ))}
                      </Space>
                    </div>
                    <Button
                      type="primary"
                      block
                      size="small"
                      onClick={() => handleUseTemplate(template.id)}
                    >
                      使用模板
                    </Button>
                  </Card>
                </Col>
              ))}
            </Row>
          </Card>
        </div>
      ),
    },
    {
      key: 'ai-create',
      label: (
        <span>
          <ThunderboltOutlined /> AI快速创建
        </span>
      ),
      children: (
        <div style={{ padding: '24px 0' }}>
          <Card
            style={{
              background: '#fff',
              borderRadius: '8px',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
          >
            <div style={{ marginBottom: 16 }}>
              <Text strong style={{ fontSize: 20 }}>
                ✨ AI自然语言工作流创建器
              </Text>
            </div>
            <Paragraph type="secondary" style={{ marginBottom: 24, fontSize: 14 }}>
              使用自然语言描述您的需求，AI将自动为您生成完整的工作流模板
            </Paragraph>

            {/* LLM Provider Selector */}
            <div style={{ marginBottom: 20 }}>
              <div style={{ marginBottom: 8 }}>
                <Text strong style={{ fontSize: 14 }}>
                  <RobotOutlined style={{ marginRight: 6 }} />
                  选择AI模型：
                </Text>
              </div>
              <Row gutter={12}>
                {llmProviders.map(provider => {
                  const selected = selectedLLM === provider.id;
                  const speedColors = {
                    fast: '#52c41a',
                    medium: '#faad14',
                    slow: '#ff4d4f'
                  };
                  const speedIcons = {
                    fast: '⚡',
                    medium: '⏱️',
                    slow: '🐌'
                  };

                  return (
                    <Col key={provider.id} xs={24} sm={12} md={8}>
                      <Card
                        size="small"
                        hoverable={provider.available}
                        style={{
                          cursor: provider.available ? 'pointer' : 'not-allowed',
                          border: selected ? '2px solid #1890ff' : '1px solid #d9d9d9',
                          background: !provider.available ? '#f5f5f5' : selected ? '#e6f7ff' : '#fff',
                          opacity: provider.available ? 1 : 0.6,
                          transition: 'all 0.3s',
                        }}
                        bodyStyle={{ padding: 12 }}
                      >
                        <div
                          style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}
                          onClick={() => provider.available && setSelectedLLM(provider.id)}
                        >
                          <div style={{ flex: 1 }}>
                            <div style={{ fontWeight: 600, fontSize: 14, marginBottom: 4 }}>
                              {speedIcons[provider.speed]} {provider.name}
                              {selected && <Badge color="#1890ff" style={{ marginLeft: 6 }} />}
                            </div>
                            <div style={{ fontSize: 11, color: '#8c8c8c', marginBottom: 6 }}>
                              {provider.model}
                            </div>
                            {provider.baseUrl && provider.provider === 'local' && (
                              <div style={{ fontSize: 10, color: '#8c8c8c', marginBottom: 6, fontFamily: 'monospace' }}>
                                🔗 {provider.baseUrl}
                              </div>
                            )}
                            <div style={{ fontSize: 12, color: '#595959', marginBottom: 6 }}>
                              {provider.description}
                            </div>
                            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
                              <Tag color={speedColors[provider.speed]} style={{ margin: 0, fontSize: 11 }}>
                                {provider.responseTime}
                              </Tag>
                              <Tag color="blue" style={{ margin: 0, fontSize: 11 }}>
                                {'⭐'.repeat(provider.quality)}
                              </Tag>
                              {!provider.available && (
                                <Tag color="red" style={{ margin: 0, fontSize: 11 }}>不可用</Tag>
                              )}
                              {provider.provider === 'local' && (
                                <Tooltip title="快速编辑连接">
                                  <Button
                                    type="text"
                                    size="small"
                                    icon={<EditOutlined />}
                                    onClick={(e) => {
                                      e.stopPropagation();
                                      handleQuickEdit(provider);
                                    }}
                                    style={{ padding: '0 4px', height: 20 }}
                                  />
                                </Tooltip>
                              )}
                            </div>
                          </div>
                        </div>
                      </Card>
                    </Col>
                  );
                })}
              </Row>
            </div>

            <div style={{ marginBottom: 16 }}>
              <Text strong style={{ fontSize: 14 }}>描述您的工作流需求：</Text>
            </div>
            <TextArea
              value={aiPrompt}
              onChange={(e) => setAiPrompt(e.target.value)}
              placeholder="例如：创建GPU性能测试工作流，测试A100计算能力..."
              rows={6}
              style={{ marginBottom: 12, fontSize: 14 }}
            />

            {/* Quick Examples */}
            <div style={{ marginBottom: 16 }}>
              <Text type="secondary" style={{ fontSize: 12, marginRight: 8 }}>
                💡 快速示例:
              </Text>
              <Space size={[8, 8]} wrap>
                {[
                  '训练ResNet-50模型，使用2个GPU',
                  '创建完整的ML流水线：数据处理→训练→评估→部署',
                  '运行GPU性能基准测试',
                  'LLM微调工作流，使用LoRA方法'
                ].map((example, idx) => (
                  <Tag
                    key={idx}
                    style={{ cursor: 'pointer', fontSize: 11 }}
                    onClick={() => setAiPrompt(example)}
                  >
                    {example}
                  </Tag>
                ))}
              </Space>
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12 }}>
              <Button
                type="primary"
                size="large"
                icon={<RocketOutlined />}
                loading={aiGenerating}
                onClick={handleGenerateWorkflow}
                style={{
                  background: 'linear-gradient(135deg, #667eea, #764ba2)',
                  border: 'none',
                  boxShadow: '0 4px 12px rgba(102, 126, 234, 0.4)',
                }}
              >
                🚀 AI生成工作流
              </Button>
              <div style={{ fontSize: 13, color: '#8c8c8c' }}>
                {(() => {
                  const currentProvider = llmProviders.find(p => p.id === selectedLLM);
                  return currentProvider ? (
                    <Space size={4}>
                      <ClockCircleOutlined />
                      <span>预计生成时间: {currentProvider.responseTime}</span>
                    </Space>
                  ) : null;
                })()}
              </div>
            </div>
          </Card>
        </div>
      ),
    },
    {
      key: 'dag-editor',
      label: (
        <span>
          <CodeOutlined /> DAG编辑器
        </span>
      ),
      children: (
        <div style={{ height: 'calc(100vh - 200px)' }}>
          <WorkflowDAGEditor
            onSave={(nodes, edges) => {
              message.success('Workflow saved successfully!');
            }}
          />
        </div>
      ),
    },
    {
      key: 'atomic-steps',
      label: (
        <span>
          <ApiOutlined /> 原子步骤库
        </span>
      ),
      children: (
        <div style={{ padding: '24px 0' }}>
          <Card
            style={{
              background: '#fff',
              borderRadius: '8px',
              boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
            }}
          >
            <div style={{ marginBottom: 16 }}>
              <Text strong style={{ fontSize: 20 }}>
                🧩 原子步骤库
              </Text>
            </div>
            <Paragraph type="secondary" style={{ marginBottom: 24, fontSize: 14 }}>
              {atomicStepsStats.total}个生产级原子步骤，点击"使用步骤"快速添加到工作流
            </Paragraph>

            {/* Category Filters */}
            <Space style={{ marginBottom: 24 }} wrap>
              {atomicStepCategories.map((cat) => (
                <Button
                  key={cat.value}
                  type={selectedAtomicCategory === cat.value ? 'primary' : 'default'}
                  icon={cat.icon}
                  onClick={() => setSelectedAtomicCategory(cat.value)}
                >
                  {cat.label}
                </Button>
              ))}
            </Space>

            {/* Steps Grid - 每行4列 */}
            {atomicStepsLoading ? (
              <div style={{ textAlign: 'center', padding: '100px 0' }}>
                <Spin size="large" />
                <div style={{ marginTop: 16 }}>
                  <Text type="secondary">加载原子步骤库...</Text>
                </div>
              </div>
            ) : filteredAtomicSteps.length === 0 ? (
              <Empty description="未找到相关步骤" />
            ) : (
              <Row gutter={[12, 12]}>
                {filteredAtomicSteps.map((step) => {
                  // 模拟评分和下载次数（实际应该从后端获取）
                  const mockRating = (4.5 + Math.random() * 0.4).toFixed(1);
                  const mockDownloads = Math.floor(100 + Math.random() * 500);

                  return (
                    <Col key={step.id} xs={24} sm={12} md={8} lg={6}>
                      <Badge.Ribbon
                        text={atomicCategoryLabels[step.category] || step.category}
                        color={atomicCategoryColors[step.category] || 'blue'}
                      >
                        <Card
                          hoverable
                          style={{
                            borderRadius: '8px',
                            border: '1px solid #f0f0f0',
                            height: '100%',
                          }}
                          bodyStyle={{ padding: '12px' }}
                        >
                          <div style={{ display: 'flex', alignItems: 'flex-start', marginBottom: 8 }}>
                            <div
                              style={{
                                fontSize: 28,
                                marginRight: 8,
                                flexShrink: 0,
                              }}
                            >
                              {stepEmojis[step.id] || '🔧'}
                            </div>
                            <div style={{ flex: 1, minWidth: 0 }}>
                              <Text strong style={{ fontSize: 14, display: 'block', marginBottom: 2 }}>
                                {step.display_name}
                              </Text>
                              <Paragraph
                                ellipsis={{ rows: 2 }}
                                type="secondary"
                                style={{ marginBottom: 6, fontSize: 12, minHeight: 32 }}
                              >
                                {step.description}
                              </Paragraph>
                            </div>
                          </div>

                          <div style={{ display: 'flex', gap: 12, marginBottom: 8, fontSize: 12 }}>
                            <Space size={4}>
                              <StarFilled style={{ color: '#faad14', fontSize: 12 }} />
                              <Text style={{ fontSize: 12 }}>{mockRating}</Text>
                            </Space>
                            <Space size={4}>
                              <DownloadOutlined style={{ fontSize: 12 }} />
                              <Text style={{ fontSize: 12 }}>{mockDownloads}次</Text>
                            </Space>
                          </div>

                          <div style={{ marginBottom: 10 }}>
                            <Space wrap size={[4, 4]}>
                              {step.gpu_required && (
                                <Tag style={{ margin: 0, fontSize: 11, padding: '0 6px' }} color="red">
                                  GPU
                                </Tag>
                              )}
                              {step.estimated_duration_minutes && (
                                <Tag style={{ margin: 0, fontSize: 11, padding: '0 6px' }}>
                                  ~{step.estimated_duration_minutes}分钟
                                </Tag>
                              )}
                            </Space>
                          </div>

                          <Button
                            type="primary"
                            block
                            size="small"
                            icon={<PlayCircleOutlined />}
                            onClick={() => handleUseAtomicStep(step)}
                          >
                            使用步骤
                          </Button>
                        </Card>
                      </Badge.Ribbon>
                    </Col>
                  );
                })}
              </Row>
            )}
          </Card>
        </div>
      ),
    },
  ];

  return (
    <div>
      {/* Tab Navigation with Button Style */}
      <Card
        style={{
          background: '#fff',
          borderRadius: '8px',
          boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
          marginBottom: '24px',
        }}
        bodyStyle={{ padding: '24px' }}
      >
        {/* Custom Tab Buttons */}
        <div style={{ marginBottom: '24px', borderBottom: '2px solid #f0f0f0', paddingBottom: '16px' }}>
          <Space size={12} wrap>
            <Button
              type={activeTab === 'templates' ? 'primary' : 'default'}
              size="large"
              icon={<AppstoreOutlined />}
              onClick={() => setActiveTab('templates')}
              style={{
                borderRadius: '6px',
                height: '40px',
                paddingLeft: '20px',
                paddingRight: '20px',
                fontSize: '14px',
                fontWeight: activeTab === 'templates' ? 500 : 400,
              }}
            >
              模板库
            </Button>
            <Button
              type={activeTab === 'ai-create' ? 'primary' : 'default'}
              size="large"
              icon={<ThunderboltOutlined />}
              onClick={() => setActiveTab('ai-create')}
              style={{
                borderRadius: '6px',
                height: '40px',
                paddingLeft: '20px',
                paddingRight: '20px',
                fontSize: '14px',
                fontWeight: activeTab === 'ai-create' ? 500 : 400,
              }}
            >
              AI快速创建
            </Button>
            <Button
              type={activeTab === 'dag-editor' ? 'primary' : 'default'}
              size="large"
              icon={<CodeOutlined />}
              onClick={() => setActiveTab('dag-editor')}
              style={{
                borderRadius: '6px',
                height: '40px',
                paddingLeft: '20px',
                paddingRight: '20px',
                fontSize: '14px',
                fontWeight: activeTab === 'dag-editor' ? 500 : 400,
              }}
            >
              DAG编辑器
            </Button>
            <Button
              type={activeTab === 'atomic-steps' ? 'primary' : 'default'}
              size="large"
              icon={<ApiOutlined />}
              onClick={() => setActiveTab('atomic-steps')}
              style={{
                borderRadius: '6px',
                height: '40px',
                paddingLeft: '20px',
                paddingRight: '20px',
                fontSize: '14px',
                fontWeight: activeTab === 'atomic-steps' ? 500 : 400,
              }}
            >
              原子步骤库
            </Button>
          </Space>
        </div>

        {/* Tab Content */}
        <div>
          {activeTab === 'templates' && tabItems[0].children}
          {activeTab === 'ai-create' && tabItems[1].children}
          {activeTab === 'dag-editor' && tabItems[2].children}
          {activeTab === 'atomic-steps' && tabItems[3].children}
        </div>
      </Card>

      {/* Quick Edit Modal */}
      <Modal
        title={
          <Space>
            <SettingOutlined />
            <span>快速编辑连接</span>
          </Space>
        }
        open={isEditModalVisible}
        onCancel={() => setIsEditModalVisible(false)}
        onOk={handleSaveQuickEdit}
        okText="保存"
        cancelText="取消"
        width={500}
      >
        {editingProvider && (
          <div>
            <div style={{ marginBottom: 16 }}>
              <Text strong style={{ fontSize: 16 }}>{editingProvider.name}</Text>
              <div style={{ fontSize: 12, color: '#8c8c8c', marginTop: 4 }}>
                模型: {editingProvider.model}
              </div>
            </div>
            <Form form={editForm} layout="vertical">
              <Form.Item
                label="Base URL"
                name="base_url"
                rules={[
                  { required: true, message: '请输入Base URL' },
                  { type: 'url', message: '请输入有效的URL' },
                ]}
                extra="示例: http://localhost:11434 或 http://192.168.1.100:8080"
              >
                <Input
                  placeholder="http://localhost:11434"
                  prefix="🔗"
                  size="large"
                />
              </Form.Item>
              <div style={{ background: '#f0f5ff', padding: 12, borderRadius: 8, marginTop: 16 }}>
                <Text type="secondary" style={{ fontSize: 12 }}>
                  💡 提示: 修改后立即生效，无需重启服务
                </Text>
              </div>
            </Form>
          </div>
        )}
      </Modal>

      {/* Wizard Modal */}
      <Modal
        title={
          <Space size={6}>
            <FormOutlined style={{ fontSize: 16 }} />
            <span style={{ fontSize: 15 }}>工作流创建向导</span>
          </Space>
        }
        open={isWizardModalVisible}
        onCancel={handleWizardCancel}
        footer={null}
        width={700}
        destroyOnClose
        styles={{
          body: { paddingTop: 12, paddingBottom: 12 }
        }}
      >
        {selectedTemplateId && (
          <WorkflowWizard
            templateId={selectedTemplateId}
            onSubmit={handleWizardSubmit}
            onCancel={handleWizardCancel}
          />
        )}
      </Modal>

      {/* Atomic Step Wizard Modal */}
      <Modal
        title={
          <Space size="small">
            <RocketOutlined style={{ fontSize: 14 }} />
            <span style={{ fontSize: 14 }}>使用原子步骤创建工作流</span>
          </Space>
        }
        open={isAtomicStepWizardVisible}
        onCancel={handleAtomicStepWizardCancel}
        footer={null}
        width={600}
        destroyOnClose
        styles={{
          body: { padding: '12px 24px' },
          header: { padding: '12px 24px' }
        }}
      >
        {selectedAtomicStep && (
          <AtomicStepWizard
            step={selectedAtomicStep}
            onSubmit={handleAtomicStepWizardSubmit}
            onCancel={handleAtomicStepWizardCancel}
          />
        )}
      </Modal>
    </div>
  );
}

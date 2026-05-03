'use client';

import { useState, useEffect } from 'react';
import { useParams, useRouter } from 'next/navigation';
import {
  Card,
  Typography,
  Space,
  Button,
  Alert,
  Spin,
  Tabs,
  message,
} from 'antd';
import {
  DownloadOutlined,
  EyeOutlined,
  LeftOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import { loopService, LoopExecutionStatus } from '@/services/loopService';
import {
  LoopProgressWidget,
  LoopStageTimeline,
  LoopIterationChart,
  LoopParameterComparison,
  LoopMetricsCard,
} from '@/components/loop';

const { Title, Paragraph } = Typography;

export default function LoopMonitorPage() {
  const params = useParams();
  const router = useRouter();
  const workflowId = params.id as string;

  const [loading, setLoading] = useState(true);
  const [loopStatus, setLoopStatus] = useState<LoopExecutionStatus | null>(null);
  const [autoRefresh, setAutoRefresh] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Sample iteration data (would come from API in production)
  const [iterationData] = useState([
    {
      iteration: 1,
      timestamp: new Date(Date.now() - 3600000).toISOString(),
      metrics: { throughput: 120.5, latency: 45.2, errorRate: 0.1 },
    },
    {
      iteration: 2,
      timestamp: new Date(Date.now() - 1800000).toISOString(),
      metrics: { throughput: 135.2, latency: 42.8, errorRate: 0.08 },
    },
    {
      iteration: 3,
      timestamp: new Date().toISOString(),
      metrics: { throughput: 148.7, latency: 38.5, errorRate: 0.05 },
    },
  ]);

  // Sample parameter comparison data
  const [parameterData] = useState([
    {
      parameter: 'batch_size',
      description: '批处理大小',
      baseline: 32,
      current: 64,
      optimal: 64,
      unit: '',
      type: 'number' as const,
    },
    {
      parameter: 'learning_rate',
      description: '学习率',
      baseline: 0.01,
      current: 0.001,
      optimal: 0.001,
      unit: '',
      type: 'number' as const,
    },
    {
      parameter: 'num_workers',
      description: '工作线程数',
      baseline: 4,
      current: 8,
      optimal: 12,
      unit: '',
      type: 'number' as const,
    },
  ]);

  // Sample metrics data
  const [metricsData] = useState([
    {
      name: '吞吐量',
      value: 148.7,
      unit: 'req/s',
      baseline: 120.5,
      target: 150,
      trend: 'up' as const,
      trendValue: 23.4,
      description: '每秒处理的请求数',
    },
    {
      name: '延迟',
      value: 38.5,
      unit: 'ms',
      baseline: 45.2,
      target: 35,
      trend: 'down' as const,
      trendValue: -14.8,
      description: '平均响应时间',
    },
    {
      name: '错误率',
      value: 0.05,
      unit: '%',
      baseline: 0.1,
      target: 0.01,
      trend: 'down' as const,
      trendValue: -50,
      description: '失败请求占比',
    },
    {
      name: 'CPU使用率',
      value: 72.3,
      unit: '%',
      baseline: 65.0,
      target: 80,
      trend: 'up' as const,
      trendValue: 11.2,
      description: 'CPU资源利用率',
    },
  ]);

  useEffect(() => {
    loadLoopStatus();

    // Auto-refresh every 3 seconds if loop is running
    let interval: NodeJS.Timeout | null = null;
    if (autoRefresh && loopStatus?.status === 'running') {
      interval = setInterval(() => {
        loadLoopStatus();
      }, 3000);
    }

    return () => {
      if (interval) clearInterval(interval);
    };
  }, [workflowId, autoRefresh, loopStatus?.status]);

  const loadLoopStatus = async () => {
    try {
      setError(null);
      const status = await loopService.getLoopStatus(workflowId);
      setLoopStatus(status);
      setLoading(false);

      // Stop auto-refresh if loop is completed or failed
      if (status.status !== 'running') {
        setAutoRefresh(false);
      }
    } catch (err: any) {
      setError(err.message);
      setLoading(false);
      setAutoRefresh(false);
    }
  };

  const handleDownloadReport = async (format: 'html' | 'pdf' | 'json') => {
    try {
      const blob = await loopService.downloadReport(workflowId, format);
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `workflow-${workflowId}-report.${format}`;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
      message.success(`${format.toUpperCase()} 报告下载成功`);
    } catch (err: any) {
      message.error(`下载失败: ${err.message}`);
    }
  };

  const handleViewReport = () => {
    const reportUrl = loopService.getReportUrl(workflowId, 'html');
    window.open(reportUrl, '_blank');
  };

  const stageLabels: Record<string, string> = {
    test_execution: '测试执行',
    result_collection: '结果收集',
    result_analysis: '结果分析',
    standards_comparison: '业界标准对比',
    defaults_comparison: '系统默认参数对比',
    ai_optimization: 'AI优化建议',
    report_generation: '报告生成',
  };

  const getStageDescription = (stage: string): string => {
    const descriptions: Record<string, string> = {
      test_execution: '执行工作流测试任务',
      result_collection: '收集测试执行结果和产物',
      result_analysis: '分析测试结果和性能指标',
      standards_comparison: '对比业界标准和最佳实践',
      defaults_comparison: '对比系统默认参数配置',
      ai_optimization: '生成AI优化建议和改进方案',
      report_generation: '生成完整的测试分析报告',
    };
    return descriptions[stage] || '';
  };

  if (loading) {
    return (
      <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', minHeight: 400 }}>
        <Spin size="large" tip="加载闭环状态..." />
      </div>
    );
  }

  if (error) {
    return (
      <Card>
        <Alert
          message="加载失败"
          description={error}
          type="error"
          showIcon
          action={
            <Button size="small" onClick={loadLoopStatus} icon={<ReloadOutlined />}>
              重试
            </Button>
          }
        />
      </Card>
    );
  }

  if (!loopStatus) {
    return (
      <Card>
        <Alert message="未找到闭环状态" type="warning" showIcon />
      </Card>
    );
  }

  // Convert loopStatus to stage info for timeline
  const allStages = [
    'test_execution',
    'result_collection',
    'result_analysis',
    'standards_comparison',
    'defaults_comparison',
    'ai_optimization',
    'report_generation',
  ];

  const stageInfos = allStages.map((stageName) => {
    const isCompleted = loopStatus.completed_stages.includes(stageName);
    const isCurrent = loopStatus.current_stage === stageName;

    return {
      name: stageName,
      displayName: stageLabels[stageName] || stageName,
      status: isCompleted
        ? ('completed' as const)
        : isCurrent
        ? ('running' as const)
        : ('pending' as const),
      description: getStageDescription(stageName),
    };
  });

  return (
    <div>
      {/* Header */}
      <div style={{ marginBottom: 24 }}>
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Space>
            <Button icon={<LeftOutlined />} onClick={() => router.back()}>
              返回
            </Button>
            <Title level={3} style={{ margin: 0 }}>
              工作流闭环监控
            </Title>
          </Space>
          <Space>
            {loopStatus.status === 'completed' && loopStatus.reports && (
              <>
                {loopStatus.reports.html_url && (
                  <Button icon={<EyeOutlined />} onClick={handleViewReport}>
                    查看报告
                  </Button>
                )}
                <Button.Group>
                  {loopStatus.reports.html_url && (
                    <Button icon={<DownloadOutlined />} onClick={() => handleDownloadReport('html')}>
                      HTML
                    </Button>
                  )}
                  {loopStatus.reports.pdf_url && (
                    <Button icon={<DownloadOutlined />} onClick={() => handleDownloadReport('pdf')}>
                      PDF
                    </Button>
                  )}
                  {loopStatus.reports.json_data && (
                    <Button icon={<DownloadOutlined />} onClick={() => handleDownloadReport('json')}>
                      JSON
                    </Button>
                  )}
                </Button.Group>
              </>
            )}
            <Button icon={<ReloadOutlined />} onClick={loadLoopStatus}>
              刷新
            </Button>
          </Space>
        </Space>
      </div>

      {/* Progress Overview */}
      <div style={{ marginBottom: 24 }}>
        <LoopProgressWidget loopStatus={loopStatus} />
      </div>

      {/* Tabbed Content */}
      <Tabs
        defaultActiveKey="timeline"
        items={[
          {
            key: 'timeline',
            label: '执行时间线',
            children: (
              <LoopStageTimeline
                stages={stageInfos}
                currentStage={loopStatus.current_stage}
                showMetrics={true}
              />
            ),
          },
          {
            key: 'metrics',
            label: '性能指标',
            children: (
              <LoopMetricsCard
                metrics={metricsData}
                showTrends={true}
                showTargets={true}
              />
            ),
          },
          {
            key: 'iterations',
            label: '迭代趋势',
            children: (
              <LoopIterationChart
                data={iterationData}
                metricKeys={['throughput', 'latency', 'errorRate']}
              />
            ),
          },
          {
            key: 'parameters',
            label: '参数对比',
            children: (
              <LoopParameterComparison
                data={parameterData}
                showOptimal={true}
              />
            ),
          },
        ]}
      />

      {/* Error Display */}
      {loopStatus.error && (
        <Alert
          message="执行错误"
          description={loopStatus.error}
          type="error"
          showIcon
          style={{ marginTop: 24 }}
        />
      )}

      {/* Auto-refresh Indicator */}
      {loopStatus.status === 'running' && (
        <Card size="small" style={{ marginTop: 16, textAlign: 'center' }}>
          <Space>
            <ReloadOutlined spin={autoRefresh} />
            <Paragraph style={{ margin: 0 }}>
              {autoRefresh ? '自动刷新已启用 (每3秒)' : '自动刷新已禁用'}
            </Paragraph>
            <Button size="small" onClick={() => setAutoRefresh(!autoRefresh)}>
              {autoRefresh ? '停止' : '启用'}自动刷新
            </Button>
          </Space>
        </Card>
      )}
    </div>
  );
}

'use client';

import { useEffect, useState } from 'react';
import { Card, Typography } from 'antd';
import { ArrowUpOutlined, ArrowDownOutlined } from '@ant-design/icons';

const { Title, Text } = Typography;

// 统计卡片数据类型
interface StatCardData {
  title: string;
  value: string | number;
  unit?: string;
  trend?: {
    value: string;
    isUp: boolean;
  };
  status?: string;
  borderColor: string;
}

// GPU集群数据类型
interface ClusterData {
  model: string;
  count: number;
  color: string;
}

export default function Dashboard() {
  const [stats, setStats] = useState({
    totalGPU: 0,
    availableGPU: 0,
    runningJobs: 0,
    activeWorkflows: 0,
    avgUtilization: 0,
  });

  const [clusterData, setClusterData] = useState<ClusterData[]>([]);

  // 从API获取实时数据
  useEffect(() => {
    const fetchStats = async () => {
      try {
        // 调用后端Dashboard API (通过API Gateway路由到Observability Service)
        // API Gateway (8000) → Observability Service (8086)
        const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8000';
        const response = await fetch(`${API_BASE}/api/v1/dashboard/stats`);
        if (response.ok) {
          const data = await response.json();

          // 更新统计数据
          setStats({
            totalGPU: data.total_gpus || 0,
            availableGPU: data.available_gpus || 0,
            runningJobs: data.running_jobs || 0,
            activeWorkflows: data.active_workflows || 0,
            // 计算平均利用率
            avgUtilization: data.total_gpus > 0
              ? ((data.total_gpus - data.available_gpus) / data.total_gpus * 100).toFixed(1)
              : 0,
          });

          // TODO: 从后端获取集群数据（不同GPU型号的分布）
          // 暂时使用模拟数据，等后端API支持后替换
          setClusterData([
            { model: 'A100', count: Math.floor(data.total_gpus * 0.4) || 0, color: '#52c41a' },
            { model: 'H100', count: Math.floor(data.total_gpus * 0.3) || 0, color: '#1890ff' },
            { model: 'V100', count: Math.floor(data.total_gpus * 0.2) || 0, color: '#faad14' },
            { model: 'T4', count: Math.floor(data.total_gpus * 0.1) || 0, color: '#ff4d4f' },
          ]);
        }
      } catch (error) {
        console.error('Failed to fetch dashboard stats:', error);
        // API调用失败时不设置默认值，保持为0
      }
    };

    fetchStats();
    const interval = setInterval(fetchStats, 30000); // 每30秒刷新
    return () => clearInterval(interval);
  }, []);

  // 统计卡片配置
  const statCards: StatCardData[] = [
    {
      title: '可用GPU',
      value: stats.availableGPU,
      status: `总共${stats.totalGPU}个`,
      borderColor: '#52c41a',
    },
    {
      title: '运行任务',
      value: stats.runningJobs,
      status: '正在执行',
      borderColor: '#1890ff',
    },
    {
      title: '活跃工作流',
      value: stats.activeWorkflows,
      status: '工作流数',
      borderColor: '#faad14',
    },
    {
      title: 'GPU平均利用率',
      value: `${stats.avgUtilization}%`,
      status: '资源使用率',
      borderColor: '#722ed1',
    },
  ];

  // 计算最大值用于柱状图比例（降低最大高度）
  const maxCount = Math.max(...clusterData.map(d => d.count));

  return (
    <div style={{ width: '100%', minWidth: 1100 }}>
      {/* 统计卡片 */}
      <div style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(4, 1fr)',
        gap: '12px',
        marginBottom: '16px'
      }}>
        {statCards.map((card, index) => (
          <div key={index}>
            <Card
              bordered={false}
              style={{
                borderLeft: `4px solid ${card.borderColor}`,
                boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
                height: '100px',
              }}
              bodyStyle={{ padding: '12px', height: '100%', display: 'flex', flexDirection: 'column', justifyContent: 'space-between' }}
            >
              <div>
                <Text type="secondary" style={{ fontSize: 12 }}>
                  {card.title}
                </Text>
                <div style={{ marginTop: 2 }}>
                  <Text
                    style={{
                      fontSize: 28,
                      fontWeight: 600,
                      color: card.borderColor,
                      lineHeight: 1,
                    }}
                  >
                    {card.value}
                  </Text>
                </div>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 6, minHeight: 20 }}>
                {card.trend && (
                  <>
                    {card.trend.isUp ? (
                      <ArrowUpOutlined style={{ color: '#52c41a', fontSize: 12 }} />
                    ) : (
                      <ArrowDownOutlined style={{ color: '#ff4d4f', fontSize: 12 }} />
                    )}
                    <Text style={{ color: card.trend.isUp ? '#52c41a' : '#ff4d4f', fontSize: 12 }}>
                      {card.trend.value}
                    </Text>
                  </>
                )}
                <Text type="secondary" style={{ fontSize: 11 }}>
                  {card.status}
                </Text>
              </div>
            </Card>
          </div>
        ))}
      </div>

      {/* 集群概览 */}
      <Card
        title={
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <span style={{ fontSize: 16 }}>🖥️</span>
            <Text strong style={{ fontSize: 14 }}>集群概览</Text>
          </div>
        }
        bordered={false}
        style={{ boxShadow: '0 2px 8px rgba(0,0,0,0.06)', marginBottom: '16px' }}
        bodyStyle={{ padding: '12px' }}
      >
        <div style={{ padding: '8px 0' }}>
          <div style={{ display: "grid", gridTemplateColumns: "repeat(4, 1fr)", gap: "16px", alignItems: 'flex-end' }}>
            {clusterData.map((item, index) => (
              <div key={index}>
                <div style={{ textAlign: 'center' }}>
                  {/* 数字标签 */}
                  <div style={{ marginBottom: 4 }}>
                    <Text style={{ fontSize: 14, fontWeight: 600, color: item.color }}>
                      {item.count}
                    </Text>
                  </div>
                  {/* 柱状图 - 降低最大高度到120px */}
                  <div
                    style={{
                      height: `${(item.count / maxCount) * 120}px`,
                      minHeight: '40px',
                      backgroundColor: item.color,
                      borderRadius: '4px 4px 0 0',
                      transition: 'all 0.3s',
                      boxShadow: '0 2px 8px rgba(0,0,0,0.1)',
                    }}
                  />
                  {/* 型号标签 */}
                  <div
                    style={{
                      marginTop: 6,
                      padding: '4px',
                      backgroundColor: '#f5f5f5',
                      borderRadius: 4,
                    }}
                  >
                    <Text strong style={{ fontSize: 12 }}>
                      {item.model}
                    </Text>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      </Card>

      {/* GPU型号详情 */}
      <div style={{ marginTop: "16px" }}>
        <div>
          <Card
            title={
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <span style={{ fontSize: 16 }}>📊</span>
                <Text strong style={{ fontSize: 14 }}>GPU型号详情</Text>
              </div>
            }
            bordered={false}
            style={{ boxShadow: '0 2px 8px rgba(0,0,0,0.06)', marginBottom: '16px' }}
            bodyStyle={{ padding: '12px' }}
          >
            <div style={{ display: "grid", gridTemplateColumns: "repeat(4, 1fr)", gap: "12px" }}>
              {clusterData.map((item, index) => (
                <div key={index}>
                  <div
                    style={{
                      padding: 10,
                      backgroundColor: '#fafafa',
                      borderRadius: 6,
                      borderLeft: `4px solid ${item.color}`,
                    }}
                  >
                    <div style={{ marginBottom: 4 }}>
                      <Text strong style={{ fontSize: 13 }}>{item.model}</Text>
                    </div>
                    <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 2, fontSize: 11 }}>
                      <Text type="secondary">总数量:</Text>
                      <Text strong>{item.count}</Text>
                    </div>
                    <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 2, fontSize: 11 }}>
                      <Text type="secondary">已使用:</Text>
                      <Text strong style={{ color: '#1890ff' }}>
                        {Math.floor(item.count * 0.7)}
                      </Text>
                    </div>
                    <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 11 }}>
                      <Text type="secondary">可用:</Text>
                      <Text strong style={{ color: '#52c41a' }}>
                        {Math.floor(item.count * 0.3)}
                      </Text>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </Card>
        </div>
      </div>

      {/* 快速操作 */}
      <div style={{ marginTop: "16px" }}>
        <div>
          <Card
            title={
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <span style={{ fontSize: 16 }}>⚡</span>
                <Text strong style={{ fontSize: 14 }}>快速操作</Text>
              </div>
            }
            bordered={false}
            style={{ boxShadow: '0 2px 8px rgba(0,0,0,0.06)' }}
            bodyStyle={{ padding: '12px' }}
          >
            <div style={{ display: "grid", gridTemplateColumns: "repeat(4, 1fr)", gap: "12px" }}>
              {[
                { icon: '🚀', title: '创建任务', path: '/dashboard/jobs', color: '#1890ff' },
                { icon: '🎮', title: '查看GPU', path: '/dashboard/gpu', color: '#52c41a' },
                { icon: '🔄', title: '创建工作流', path: '/dashboard/workflows', color: '#722ed1' },
                { icon: '📈', title: '查看监控', path: '/dashboard/monitoring', color: '#fa8c16' },
              ].map((item, index) => (
                <div key={index}>
                  <a href={item.path} style={{ textDecoration: 'none' }}>
                    <div
                      style={{
                        padding: 12,
                        textAlign: 'center',
                        backgroundColor: '#fafafa',
                        borderRadius: 6,
                        cursor: 'pointer',
                        transition: 'all 0.3s',
                        border: '2px solid transparent',
                      }}
                      onMouseEnter={(e) => {
                        e.currentTarget.style.backgroundColor = `${item.color}10`;
                        e.currentTarget.style.borderColor = item.color;
                      }}
                      onMouseLeave={(e) => {
                        e.currentTarget.style.backgroundColor = '#fafafa';
                        e.currentTarget.style.borderColor = 'transparent';
                      }}
                    >
                      <div style={{ fontSize: 24, marginBottom: 4 }}>{item.icon}</div>
                      <Text strong style={{ fontSize: 12 }}>{item.title}</Text>
                    </div>
                  </a>
                </div>
              ))}
            </div>
          </Card>
        </div>
      </div>
    </div>
  );
}

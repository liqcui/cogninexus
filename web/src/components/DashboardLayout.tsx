'use client';

import { useState, useEffect } from 'react';
import { useRouter, usePathname } from 'next/navigation';
import { Layout, Avatar, Dropdown, Typography, Space } from 'antd';
import {
  DashboardOutlined,
  CloudServerOutlined,
  RocketOutlined,
  ApartmentOutlined,
  MonitorOutlined,
  DollarOutlined,
  RobotOutlined,
  FileTextOutlined,
  SettingOutlined,
  UserOutlined,
  LogoutOutlined,
  MessageOutlined,
} from '@ant-design/icons';
import { useAuthStore } from '@/store/auth';
import { apiClient } from '@/services/api';

const { Header, Content } = Layout;
const { Text } = Typography;

interface DashboardLayoutProps {
  children: React.ReactNode;
}

export default function DashboardLayout({ children }: DashboardLayoutProps) {
  const router = useRouter();
  const pathname = usePathname();
  const { user, logout } = useAuthStore();
  const [stats, setStats] = useState({
    gpuTotal: 0,
    gpuAvailable: 0,
    jobsRunning: 0,
    workflowsActive: 0,
  });

  // 获取实时统计数据
  useEffect(() => {
    const fetchStats = async () => {
      try {
        // 调用后端API获取统计数据
        const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
        const response = await fetch(`${API_BASE}/api/dashboard/stats`);
        if (response.ok) {
          const data = await response.json();
          setStats({
            gpuTotal: data.total_gpus || 0,
            gpuAvailable: data.available_gpus || 0,
            jobsRunning: data.running_jobs || 0,
            workflowsActive: data.active_workflows || 0,
          });
        }
      } catch (error) {
        console.error('Failed to fetch dashboard stats:', error);
        // 如果API调用失败，使用默认值
        setStats({
          gpuTotal: 256,
          gpuAvailable: 189,
          jobsRunning: 42,
          workflowsActive: 18,
        });
      }
    };

    fetchStats();
    // 每30秒刷新一次统计数据
    const interval = setInterval(fetchStats, 30000);

    return () => clearInterval(interval);
  }, []);

  const handleLogout = async () => {
    await apiClient.logout();
    logout();
    router.push('/login');
  };

  const menuItems = [
    {
      key: '/dashboard',
      icon: <DashboardOutlined />,
      label: '📊 总览',
      path: '/dashboard',
    },
    {
      key: '/dashboard/gpu',
      icon: <CloudServerOutlined />,
      label: '🎮 GPU资源',
      path: '/dashboard/gpu',
    },
    {
      key: '/dashboard/workflows',
      icon: <ApartmentOutlined />,
      label: '🔄 工作流',
      path: '/dashboard/workflows',
    },
    {
      key: '/dashboard/jobs',
      icon: <RocketOutlined />,
      label: '📦 任务管理',
      path: '/dashboard/jobs',
    },
    {
      key: '/dashboard/monitoring',
      icon: <MonitorOutlined />,
      label: '📈 监控告警',
      path: '/dashboard/monitoring',
    },
    {
      key: '/dashboard/billing',
      icon: <DollarOutlined />,
      label: '💰 计费管理',
      path: '/dashboard/billing',
    },
    {
      key: '/dashboard/ai-insights',
      icon: <RobotOutlined />,
      label: '🤖 AI洞察',
      path: '/dashboard/ai-insights',
    },
    {
      key: '/dashboard/ai-assistant',
      icon: <MessageOutlined />,
      label: '💬 AI助手',
      path: '/dashboard/ai-assistant',
    },
    {
      key: '/dashboard/reports',
      icon: <FileTextOutlined />,
      label: '📄 报告中心',
      path: '/dashboard/reports',
    },
    {
      key: '/dashboard/settings',
      icon: <SettingOutlined />,
      label: '⚙️ 系统设置',
      path: '/dashboard/settings',
    },
  ];

  const userMenuItems = [
    {
      key: 'profile',
      icon: <UserOutlined />,
      label: '个人信息',
    },
    {
      type: 'divider' as const,
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: handleLogout,
    },
  ];

  return (
    <Layout style={{ minHeight: '100vh', background: 'var(--bg-color)', width: '100%' }}>
      {/* Header - DEMO 风格渐变背景 */}
      <Header className="cogni-header" style={{ padding: 0 }}>
        <div>
          <h1>⚡ CogniNexus</h1>
          <div className="subtitle">企业级GPU算力基础架构平台</div>

          {/* 统计信息 */}
          <div className="stats">
            <div className="stat-item">
              <span className="number">{stats.gpuTotal}</span>
              <span className="label">GPU总数</span>
            </div>
            <div className="stat-item">
              <span className="number">{stats.gpuAvailable}</span>
              <span className="label">可用GPU</span>
            </div>
            <div className="stat-item">
              <span className="number">{stats.jobsRunning}</span>
              <span className="label">运行任务</span>
            </div>
            <div className="stat-item">
              <span className="number">{stats.workflowsActive}</span>
              <span className="label">活跃工作流</span>
            </div>
          </div>
        </div>
      </Header>

      {/* Navigation - 水平导航栏 */}
      <div className="cogni-nav-container">
        <div className="cogni-nav">
          {menuItems.map((item) => (
            <div
              key={item.key}
              className={`cogni-nav-item ${pathname === item.path ? 'active' : ''}`}
              onClick={() => router.push(item.path)}
            >
              {item.icon} {item.label}
            </div>
          ))}

          {/* 用户信息 */}
          <div style={{ marginLeft: 'auto', padding: '10px 20px', display: 'flex', alignItems: 'center' }}>
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <div style={{ cursor: 'pointer', display: 'flex', alignItems: 'center', gap: 8 }}>
                <Avatar icon={<UserOutlined />} style={{ background: 'linear-gradient(135deg, #1890ff, #40a9ff)' }} />
                <Text style={{ color: 'var(--text-primary)', fontWeight: 500 }}>{user?.username || '用户'}</Text>
              </div>
            </Dropdown>
          </div>
        </div>
      </div>

      {/* Content */}
      <Content
        className="cogni-container"
        style={{
          maxWidth: 1600,
          margin: '0 auto',
          padding: '24px clamp(16px, 3vw, 40px)',
          width: '100%',
        }}
      >
        {children}
      </Content>
    </Layout>
  );
}

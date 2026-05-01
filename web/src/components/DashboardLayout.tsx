'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { Layout, Menu, Avatar, Dropdown, Typography } from 'antd';
import {
  DashboardOutlined,
  CloudServerOutlined,
  RocketOutlined,
  ScheduleOutlined,
  ApartmentOutlined,
  MonitorOutlined,
  DollarOutlined,
  RobotOutlined,
  ContainerOutlined,
  AuditOutlined,
  TeamOutlined,
  UserOutlined,
  LogoutOutlined,
} from '@ant-design/icons';
import { useAuthStore } from '@/store/auth';
import { apiClient } from '@/services/api';

const { Header, Sider, Content } = Layout;
const { Text } = Typography;

interface DashboardLayoutProps {
  children: React.ReactNode;
}

export default function DashboardLayout({ children }: DashboardLayoutProps) {
  const router = useRouter();
  const { user, logout } = useAuthStore();
  const [collapsed, setCollapsed] = useState(false);

  const handleLogout = async () => {
    await apiClient.logout();
    logout();
    router.push('/login');
  };

  const menuItems = [
    {
      key: 'dashboard',
      icon: <DashboardOutlined />,
      label: 'Dashboard',
      onClick: () => router.push('/dashboard'),
    },
    {
      key: 'gpu',
      icon: <CloudServerOutlined />,
      label: 'GPU Resources',
      onClick: () => router.push('/dashboard/gpu'),
    },
    {
      key: 'jobs',
      icon: <RocketOutlined />,
      label: 'Jobs',
      onClick: () => router.push('/dashboard/jobs'),
    },
    {
      key: 'scheduler',
      icon: <ScheduleOutlined />,
      label: 'Scheduler',
      onClick: () => router.push('/dashboard/scheduler'),
    },
    {
      key: 'workflows',
      icon: <ApartmentOutlined />,
      label: 'Workflows',
      onClick: () => router.push('/dashboard/workflows'),
    },
    {
      key: 'monitoring',
      icon: <MonitorOutlined />,
      label: 'Monitoring',
      onClick: () => router.push('/dashboard/monitoring'),
    },
    {
      key: 'billing',
      icon: <DollarOutlined />,
      label: 'Billing',
      onClick: () => router.push('/dashboard/billing'),
    },
    {
      key: 'ai',
      icon: <RobotOutlined />,
      label: 'AI Gateway',
      onClick: () => router.push('/dashboard/ai'),
    },
    {
      key: 'images',
      icon: <ContainerOutlined />,
      label: 'Images',
      onClick: () => router.push('/dashboard/images'),
    },
    {
      key: 'audit',
      icon: <AuditOutlined />,
      label: 'Audit',
      onClick: () => router.push('/dashboard/audit'),
    },
    {
      key: 'users',
      icon: <TeamOutlined />,
      label: 'Users',
      onClick: () => router.push('/dashboard/users'),
    },
  ];

  const userMenuItems = [
    {
      key: 'profile',
      icon: <UserOutlined />,
      label: 'Profile',
    },
    {
      type: 'divider' as const,
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: 'Logout',
      onClick: handleLogout,
    },
  ];

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider
        collapsible
        collapsed={collapsed}
        onCollapse={setCollapsed}
        width={240}
        style={{
          overflow: 'auto',
          height: '100vh',
          position: 'fixed',
          left: 0,
          top: 0,
          bottom: 0,
        }}
      >
        <div
          style={{
            height: 64,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            color: '#fff',
            fontSize: collapsed ? 16 : 20,
            fontWeight: 'bold',
          }}
        >
          {collapsed ? 'GPU' : 'GPUkubeAI'}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          defaultSelectedKeys={['dashboard']}
          items={menuItems}
        />
      </Sider>

      <Layout style={{ marginLeft: collapsed ? 80 : 240, transition: 'all 0.2s' }}>
        <Header
          style={{
            padding: '0 24px',
            background: '#fff',
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            boxShadow: '0 2px 8px rgba(0, 0, 0, 0.1)',
          }}
        >
          <div />
          <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
            <div style={{ cursor: 'pointer', display: 'flex', alignItems: 'center', gap: 8 }}>
              <Avatar icon={<UserOutlined />} />
              <Text>{user?.username || 'User'}</Text>
            </div>
          </Dropdown>
        </Header>

        <Content
          style={{
            margin: '24px',
            padding: 24,
            background: '#fff',
            borderRadius: 8,
            minHeight: 'calc(100vh - 112px)',
          }}
        >
          {children}
        </Content>
      </Layout>
    </Layout>
  );
}

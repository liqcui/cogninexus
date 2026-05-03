'use client';

import { useRouter } from 'next/navigation';
import { useEffect } from 'react';
import { Card, List, Typography } from 'antd';
import {
  RobotOutlined,
  SettingOutlined,
  UserOutlined,
  SafetyOutlined,
  BellOutlined,
} from '@ant-design/icons';

const { Title, Paragraph } = Typography;

// Settings sections
const settingsSections = [
  {
    key: 'llm',
    title: 'LLM 提供商配置',
    description: '配置和管理AI大语言模型提供商，包括OpenAI、Anthropic、DeepSeek和本地Ollama',
    icon: <RobotOutlined style={{ fontSize: 24, color: '#1890ff' }} />,
    path: '/dashboard/settings/llm',
  },
  {
    key: 'general',
    title: '通用设置',
    description: '系统通用配置，包括语言、时区、主题等',
    icon: <SettingOutlined style={{ fontSize: 24, color: '#52c41a' }} />,
    path: '/dashboard/settings/general',
    disabled: true,
  },
  {
    key: 'user',
    title: '用户管理',
    description: '用户和权限管理，RBAC配置',
    icon: <UserOutlined style={{ fontSize: 24, color: '#722ed1' }} />,
    path: '/dashboard/settings/user',
    disabled: true,
  },
  {
    key: 'security',
    title: '安全设置',
    description: 'API密钥、访问控制、审计日志配置',
    icon: <SafetyOutlined style={{ fontSize: 24, color: '#fa8c16' }} />,
    path: '/dashboard/settings/security',
    disabled: true,
  },
  {
    key: 'notifications',
    title: '通知设置',
    description: '邮件、Webhook、Slack等通知渠道配置',
    icon: <BellOutlined style={{ fontSize: 24, color: '#eb2f96' }} />,
    path: '/dashboard/settings/notifications',
    disabled: true,
  },
];

export default function SettingsPage() {
  const router = useRouter();

  // Auto-redirect to LLM settings if this is the only available section
  useEffect(() => {
    const availableSections = settingsSections.filter((s) => !s.disabled);
    if (availableSections.length === 1) {
      router.push(availableSections[0].path);
    }
  }, [router]);

  return (
    <div style={{ padding: 24 }}>
      <Title level={2}>系统设置</Title>
      <Paragraph style={{ fontSize: 16, marginBottom: 32 }}>
        管理系统配置、用户权限、安全策略和集成设置
      </Paragraph>

      <List
        grid={{ gutter: 16, xs: 1, sm: 1, md: 2, lg: 2, xl: 2, xxl: 3 }}
        dataSource={settingsSections}
        renderItem={(item) => (
          <List.Item>
            <Card
              hoverable={!item.disabled}
              style={{
                opacity: item.disabled ? 0.5 : 1,
                cursor: item.disabled ? 'not-allowed' : 'pointer',
              }}
              onClick={() => {
                if (!item.disabled) {
                  router.push(item.path);
                }
              }}
            >
              <Card.Meta
                avatar={item.icon}
                title={
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <span>{item.title}</span>
                    {item.disabled && (
                      <span style={{ fontSize: 12, color: '#999' }}>(即将推出)</span>
                    )}
                  </div>
                }
                description={item.description}
              />
            </Card>
          </List.Item>
        )}
      />
    </div>
  );
}

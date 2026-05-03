'use client';

import React, { useState } from 'react';
import { Tabs, Typography } from 'antd';
import { FileTextOutlined, ApiOutlined } from '@ant-design/icons';
import dynamic from 'next/dynamic';

const { Title, Text } = Typography;

// 动态导入组件以避免初始加载过重
const TemplatesTab = dynamic(() => import('@/components/TemplatesTab'), { ssr: false });
const AtomicStepsTab = dynamic(() => import('@/components/AtomicStepsTab'), { ssr: false });

export default function WorkflowLibraryPage() {
  const [activeTab, setActiveTab] = useState('templates');

  const tabItems = [
    {
      key: 'templates',
      label: (
        <span>
          <FileTextOutlined />
          工作流模板库
        </span>
      ),
      children: <TemplatesTab />,
    },
    {
      key: 'atomic-steps',
      label: (
        <span>
          <ApiOutlined />
          原子步骤库
        </span>
      ),
      children: <AtomicStepsTab />,
    },
  ];

  return (
    <div>
      <div style={{ marginBottom: 24 }}>
        <Title level={2}>📚 工作流资源库</Title>
        <Text type="secondary">
          预定义的工作流模板和原子步骤，快速构建AI训练和测试流程
        </Text>
      </div>

      <Tabs
        activeKey={activeTab}
        onChange={setActiveTab}
        size="large"
        items={tabItems}
      />
    </div>
  );
}

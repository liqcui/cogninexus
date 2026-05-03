'use client';

import React, { useState, useEffect } from 'react';
import { Modal, List, Card, Tag, Empty, Spin, message, Input, Space } from 'antd';
import {
  SearchOutlined,
  ThunderboltOutlined,
  ExperimentOutlined,
  RocketOutlined,
} from '@ant-design/icons';
import { workflowService, WorkflowTemplate } from '@/services/workflowService';

interface TemplateSelectorProps {
  visible: boolean;
  onClose: () => void;
  onSelect: (template: WorkflowTemplate) => void;
}

const templateIcons: Record<string, React.ReactNode> = {
  training: <ThunderboltOutlined style={{ fontSize: 24, color: '#1890ff' }} />,
  testing: <ExperimentOutlined style={{ fontSize: 24, color: '#52c41a' }} />,
  pipeline: <RocketOutlined style={{ fontSize: 24, color: '#722ed1' }} />,
};

export function TemplateSelector({ visible, onClose, onSelect }: TemplateSelectorProps) {
  const [templates, setTemplates] = useState<WorkflowTemplate[]>([]);
  const [filteredTemplates, setFilteredTemplates] = useState<WorkflowTemplate[]>([]);
  const [loading, setLoading] = useState(false);
  const [searchText, setSearchText] = useState('');

  useEffect(() => {
    if (visible) {
      loadTemplates();
    }
  }, [visible]);

  useEffect(() => {
    filterTemplates();
  }, [templates, searchText]);

  const loadTemplates = async () => {
    setLoading(true);
    try {
      const data = await workflowService.listTemplates();
      setTemplates(data);
      if (data.length > 0) {
        message.success(`已加载 ${data.length} 个工作流模板`);
      }
    } catch (error) {
      console.error('Failed to load templates:', error);
      message.error('加载工作流模板失败');
    } finally {
      setLoading(false);
    }
  };

  const filterTemplates = () => {
    if (!searchText) {
      setFilteredTemplates(templates);
      return;
    }

    const search = searchText.toLowerCase();
    const filtered = templates.filter(
      (t) =>
        t.name.toLowerCase().includes(search) ||
        t.description?.toLowerCase().includes(search) ||
        t.category?.toLowerCase().includes(search)
    );
    setFilteredTemplates(filtered);
  };

  const handleSelect = (template: WorkflowTemplate) => {
    onSelect(template);
    onClose();
    setSearchText('');
  };

  return (
    <Modal
      title="选择工作流模板"
      open={visible}
      onCancel={onClose}
      footer={null}
      width={800}
    >
      <Space direction="vertical" style={{ width: '100%' }} size={16}>
        <Input
          placeholder="搜索模板..."
          prefix={<SearchOutlined />}
          value={searchText}
          onChange={(e) => setSearchText(e.target.value)}
          allowClear
        />

        {loading ? (
          <div style={{ textAlign: 'center', padding: '60px 0' }}>
            <Spin size="large" tip="加载模板中..." />
          </div>
        ) : filteredTemplates.length === 0 ? (
          <Empty
            description={searchText ? '未找到模板' : '暂无可用模板'}
            style={{ padding: '60px 0' }}
          />
        ) : (
          <List
            grid={{ gutter: 16, xs: 1, sm: 1, md: 2, lg: 2, xl: 2, xxl: 2 }}
            dataSource={filteredTemplates}
            renderItem={(template) => (
              <List.Item>
                <Card
                  hoverable
                  onClick={() => handleSelect(template)}
                  style={{ height: '100%' }}
                >
                  <div style={{ display: 'flex', gap: 16 }}>
                    <div style={{ flexShrink: 0 }}>
                      {templateIcons[template.category || 'pipeline'] || templateIcons.pipeline}
                    </div>
                    <div style={{ flex: 1, minWidth: 0 }}>
                      <div
                        style={{
                          fontSize: 16,
                          fontWeight: 500,
                          marginBottom: 8,
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap',
                        }}
                      >
                        {template.name}
                      </div>
                      {template.description && (
                        <div
                          style={{
                            fontSize: 13,
                            color: '#666',
                            marginBottom: 8,
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                            display: '-webkit-box',
                            WebkitLineClamp: 2,
                            WebkitBoxOrient: 'vertical',
                          }}
                        >
                          {template.description}
                        </div>
                      )}
                      <Space size={4} wrap>
                        {template.category && (
                          <Tag color="blue" style={{ fontSize: 11 }}>
                            {template.category}
                          </Tag>
                        )}
                        {template.dag?.nodes && (
                          <Tag style={{ fontSize: 11 }}>
                            {template.dag.nodes.length} steps
                          </Tag>
                        )}
                      </Space>
                    </div>
                  </div>
                </Card>
              </List.Item>
            )}
          />
        )}
      </Space>
    </Modal>
  );
}

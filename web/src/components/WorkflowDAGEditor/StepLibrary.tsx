'use client';

import React, { useState, useEffect } from 'react';
import { Card, Input, Tabs, List, Avatar, Spin, message, Empty, Tag, Button, Popconfirm } from 'antd';
import { SearchOutlined, PlusOutlined, DeleteOutlined } from '@ant-design/icons';
import { stepService, StepDefinition } from '@/services/stepService';
import { getStepIcon } from './StepIcon';

interface StepLibraryProps {
  onStepDragStart: (step: StepDefinition) => void;
  onCreateCustomStep?: () => void;
  refreshKey?: number;
}

const categories = [
  { key: 'all', label: '全部步骤' },
  { key: 'training', label: '训练' },
  { key: 'testing', label: '测试' },
  { key: 'analysis', label: '分析' },
  { key: 'preprocessing', label: '预处理' },
  { key: 'custom', label: '自定义' },
];

export function StepLibrary({ onStepDragStart, onCreateCustomStep, refreshKey = 0 }: StepLibraryProps) {
  const [steps, setSteps] = useState<StepDefinition[]>([]);
  const [filteredSteps, setFilteredSteps] = useState<StepDefinition[]>([]);
  const [loading, setLoading] = useState(false);
  const [category, setCategory] = useState<string>('all');
  const [searchText, setSearchText] = useState('');

  useEffect(() => {
    loadSteps();
  }, [refreshKey]);

  useEffect(() => {
    filterSteps();
  }, [steps, category, searchText]);

  const loadSteps = async () => {
    setLoading(true);
    try {
      console.log('Loading steps from:', 'http://localhost:8081/api/v1/workflow/steps');
      const data = await stepService.listSteps();
      console.log('Loaded steps:', data);
      setSteps(data);
      if (data.length > 0) {
        message.success(`已加载 ${data.length} 个工作流步骤`);
      }
    } catch (error: any) {
      const errorMsg = error.response?.data?.error || error.message || 'Unknown error';
      message.error(`加载步骤失败: ${errorMsg}`);
      console.error('Error loading steps:', error);
      console.error('Error details:', {
        status: error.response?.status,
        data: error.response?.data,
        message: error.message,
      });
    } finally {
      setLoading(false);
    }
  };

  const filterSteps = () => {
    let filtered = steps;

    // Filter by category
    if (category !== 'all') {
      filtered = filtered.filter((step) => {
        if (category === 'custom') {
          return step.is_custom;
        }
        return step.category === category;
      });
    }

    // Filter by search text
    if (searchText) {
      const search = searchText.toLowerCase();
      filtered = filtered.filter(
        (step) =>
          step.name.toLowerCase().includes(search) ||
          step.category.toLowerCase().includes(search) ||
          step.type.toLowerCase().includes(search)
      );
    }

    setFilteredSteps(filtered);
  };

  const handleDragStart = (event: React.DragEvent, step: StepDefinition) => {
    event.dataTransfer.effectAllowed = 'move';
    event.dataTransfer.setData('application/reactflow', JSON.stringify(step));
    onStepDragStart(step);
  };

  const handleDeleteStep = async (stepId: string, stepName: string) => {
    try {
      await stepService.deleteStep(stepId);
      message.success(`步骤 "${stepName}" 已成功删除`);
      loadSteps(); // Reload steps list
    } catch (error: any) {
      const errorMsg = error.response?.data?.error || error.message || 'Unknown error';
      message.error(`删除步骤失败: ${errorMsg}`);
      console.error('Error deleting step:', error);
    }
  };

  return (
    <Card
      title="步骤库"
      style={{ height: '100%', display: 'flex', flexDirection: 'column' }}
      bodyStyle={{ flex: 1, overflow: 'auto', padding: '12px' }}
      extra={
        onCreateCustomStep && (
          <Button
            type="primary"
            size="small"
            icon={<PlusOutlined />}
            onClick={onCreateCustomStep}
          >
            创建步骤
          </Button>
        )
      }
    >
      {/* Search */}
      <Input
        placeholder="搜索步骤..."
        prefix={<SearchOutlined />}
        value={searchText}
        onChange={(e) => setSearchText(e.target.value)}
        style={{ marginBottom: 12 }}
        allowClear
      />

      {/* Category Tabs */}
      <Tabs
        activeKey={category}
        onChange={setCategory}
        size="small"
        items={categories.map((cat) => ({
          key: cat.key,
          label: cat.label,
        }))}
        style={{ marginBottom: 12 }}
      />

      {/* Step List */}
      {loading ? (
        <div style={{ textAlign: 'center', padding: '40px 0' }}>
          <Spin tip="加载步骤中..." />
        </div>
      ) : filteredSteps.length === 0 ? (
        <Empty
          description={searchText ? '未找到步骤' : '暂无可用步骤'}
          style={{ marginTop: 40 }}
        />
      ) : (
        <List
          dataSource={filteredSteps}
          renderItem={(step) => (
            <List.Item
              draggable
              onDragStart={(e) => handleDragStart(e, step)}
              style={{
                cursor: 'grab',
                padding: '8px 12px',
                borderRadius: 6,
                border: '1px solid #f0f0f0',
                marginBottom: 8,
                backgroundColor: '#fafafa',
                transition: 'all 0.2s',
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.backgroundColor = '#e6f7ff';
                e.currentTarget.style.borderColor = '#1890ff';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.backgroundColor = '#fafafa';
                e.currentTarget.style.borderColor = '#f0f0f0';
              }}
              actions={
                step.is_custom
                  ? [
                      <Popconfirm
                        key="delete"
                        title="删除自定义步骤"
                        description={`确定要删除 "${step.name}" 吗?`}
                        onConfirm={(e) => {
                          e?.stopPropagation();
                          handleDeleteStep(step.id, step.name);
                        }}
                        okText="删除"
                        cancelText="取消"
                        okButtonProps={{ danger: true }}
                      >
                        <Button
                          type="text"
                          size="small"
                          danger
                          icon={<DeleteOutlined />}
                          onClick={(e) => e.stopPropagation()}
                          style={{ padding: '4px 8px' }}
                        />
                      </Popconfirm>,
                    ]
                  : undefined
              }
            >
              <List.Item.Meta
                avatar={
                  <Avatar
                    icon={getStepIcon(step.icon)}
                    size="small"
                    style={{ backgroundColor: '#f0f0f0', color: '#1890ff' }}
                  />
                }
                title={
                  <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                    <span style={{ fontSize: 13, fontWeight: 500 }}>
                      {step.name}
                    </span>
                    {step.resources?.gpu && step.resources.gpu > 0 && (
                      <Tag color="purple" style={{ fontSize: 10, margin: 0 }}>
                        GPU
                      </Tag>
                    )}
                  </div>
                }
                description={
                  <div style={{ fontSize: 11 }}>
                    <div style={{ color: '#999' }}>{step.category}</div>
                    {step.is_custom && (
                      <Tag
                        color="blue"
                        style={{ fontSize: 10, marginTop: 4, marginLeft: 0 }}
                      >
                        自定义
                      </Tag>
                    )}
                  </div>
                }
              />
            </List.Item>
          )}
        />
      )}

      <div
        style={{
          marginTop: 12,
          padding: '8px 12px',
          fontSize: 11,
          color: '#999',
          backgroundColor: '#f5f5f5',
          borderRadius: 4,
          textAlign: 'center',
        }}
      >
        💡 拖拽步骤到画布来构建工作流
      </div>
    </Card>
  );
}

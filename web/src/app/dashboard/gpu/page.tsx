'use client';

import { useState, useEffect } from 'react';
import { Card, Typography, Progress, Input, Select, Space, Pagination } from 'antd';
import { SearchOutlined } from '@ant-design/icons';

const { Title, Text } = Typography;
const { Option } = Select;

// GPU节点数据类型
interface GPUNode {
  id: string;
  name: string;
  model: string;
  memory: number;
  status: string;
  utilization: number;
  temperature: number;
}

export default function GPUResourcesPage() {
  const [allNodes, setAllNodes] = useState<GPUNode[]>([]);
  const [filteredNodes, setFilteredNodes] = useState<GPUNode[]>(allNodes);
  const [searchText, setSearchText] = useState('');
  const [statusFilter, setStatusFilter] = useState<string>('all');
  const [modelFilter, setModelFilter] = useState<string>('all');

  // 分页
  const [currentPage, setCurrentPage] = useState(1);
  const [pageSize, setPageSize] = useState(30);

  // 获取GPU节点数据
  useEffect(() => {
    const fetchGPUNodes = async () => {
      try {
        const response = await fetch('http://localhost:8080/api/gpu/nodes');
        if (!response.ok) {
          throw new Error('Failed to fetch GPU nodes');
        }
        const data = await response.json();
        setAllNodes(data || []);
      } catch (error) {
        console.error('Failed to fetch GPU nodes:', error);
        // 如果API调用失败，保持空数组
        setAllNodes([]);
      }
    };

    fetchGPUNodes();
    // 每30秒刷新一次
    const interval = setInterval(fetchGPUNodes, 30000);
    return () => clearInterval(interval);
  }, []);

  // 过滤逻辑
  useEffect(() => {
    let filtered = allNodes;

    // 搜索过滤
    if (searchText) {
      filtered = filtered.filter(node =>
        node.name.toLowerCase().includes(searchText.toLowerCase())
      );
    }

    // 状态过滤
    if (statusFilter !== 'all') {
      filtered = filtered.filter(node => node.status === statusFilter);
    }

    // 型号过滤
    if (modelFilter !== 'all') {
      filtered = filtered.filter(node => node.model === modelFilter);
    }

    setFilteredNodes(filtered);
    setCurrentPage(1); // 重置到第一页
  }, [searchText, statusFilter, modelFilter, allNodes]);

  // 当前页的数据
  const paginatedNodes = filteredNodes.slice(
    (currentPage - 1) * pageSize,
    currentPage * pageSize
  );


  // 获取状态颜色
  const getStatusColor = (status: string) => {
    switch (status) {
      case 'available':
        return '#52c41a';
      case 'allocated':
        return '#faad14';
      case 'maintenance':
        return '#ff4d4f';
      case 'error':
        return '#ff4d4f';
      default:
        return '#d9d9d9';
    }
  };

  // 获取状态文本
  const getStatusText = (status: string) => {
    switch (status) {
      case 'available':
        return 'AVAILABLE';
      case 'allocated':
        return 'ALLOCATED';
      case 'maintenance':
        return 'MAINTENANCE';
      case 'error':
        return 'ERROR';
      default:
        return 'UNKNOWN';
    }
  };

  // 获取进度条颜色
  const getProgressColor = (value: number, type: 'utilization' | 'temperature') => {
    if (type === 'utilization') {
      if (value > 80) return '#faad14';
      if (value > 0) return '#52c41a';
      return '#d9d9d9';
    } else {
      if (value > 75) return '#ff4d4f';
      if (value > 60) return '#faad14';
      return '#52c41a';
    }
  };

  return (
    <div>
      <Card
        title={
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <span style={{ fontSize: 16 }}>🎮</span>
              <Text strong style={{ fontSize: 14 }}>GPU节点监控</Text>
              <Text type="secondary" style={{ fontSize: 12 }}>
                （共{allNodes.length}个节点，显示{filteredNodes.length}个）
              </Text>
            </div>
            <Space>
              <Input
                placeholder="搜索节点名称"
                prefix={<SearchOutlined />}
                style={{ width: 200 }}
                value={searchText}
                onChange={(e) => setSearchText(e.target.value)}
                allowClear
              />
              <Select
                value={statusFilter}
                onChange={setStatusFilter}
                style={{ width: 120 }}
              >
                <Option value="all">全部状态</Option>
                <Option value="available">可用</Option>
                <Option value="allocated">已分配</Option>
                <Option value="maintenance">维护中</Option>
              </Select>
              <Select
                value={modelFilter}
                onChange={setModelFilter}
                style={{ width: 150 }}
              >
                <Option value="all">全部型号</Option>
                <Option value="NVIDIA A100">A100</Option>
                <Option value="NVIDIA H100">H100</Option>
                <Option value="NVIDIA V100">V100</Option>
                <Option value="NVIDIA T4">T4</Option>
              </Select>
            </Space>
          </div>
        }
        bordered={false}
        style={{ boxShadow: '0 2px 8px rgba(0,0,0,0.06)' }}
        bodyStyle={{ padding: '12px' }}
      >
        {/* GPU Grid */}
        <div
          style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(5, 1fr)',
            gap: '12px',
            marginBottom: '16px',
          }}
        >
          {paginatedNodes.map((gpu, index) => (
            <div
              key={index}
              style={{
                background: '#fff',
                borderRadius: '8px',
                padding: '12px',
                boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
                border: `2px solid ${getStatusColor(gpu.status)}`,
                transition: 'all 0.3s',
                cursor: 'pointer',
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.transform = 'translateY(-4px)';
                e.currentTarget.style.boxShadow = '0 8px 16px rgba(0,0,0,0.12)';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.transform = 'translateY(0)';
                e.currentTarget.style.boxShadow = '0 2px 8px rgba(0,0,0,0.06)';
              }}
            >
              {/* Header */}
              <div
                style={{
                  display: 'flex',
                  justifyContent: 'space-between',
                  alignItems: 'center',
                  marginBottom: '10px',
                }}
              >
                <Text strong style={{ fontSize: 13 }}>
                  {gpu.name}
                </Text>
                <div
                  style={{
                    padding: '2px 8px',
                    borderRadius: '8px',
                    background: getStatusColor(gpu.status),
                    color: 'white',
                    fontSize: '10px',
                    fontWeight: 600,
                  }}
                >
                  {getStatusText(gpu.status)}
                </div>
              </div>

              {/* GPU Info */}
              <div style={{ marginBottom: '8px' }}>
                <div
                  style={{
                    display: 'flex',
                    justifyContent: 'space-between',
                    marginBottom: '4px',
                  }}
                >
                  <Text type="secondary" style={{ fontSize: 11 }}>
                    型号
                  </Text>
                  <Text strong style={{ fontSize: 11 }}>
                    {gpu.model.replace('NVIDIA ', '')}
                  </Text>
                </div>
                <div
                  style={{
                    display: 'flex',
                    justifyContent: 'space-between',
                  }}
                >
                  <Text type="secondary" style={{ fontSize: 11 }}>
                    显存
                  </Text>
                  <Text strong style={{ fontSize: 11 }}>
                    {gpu.memory}GB
                  </Text>
                </div>
              </div>

              {/* Metrics */}
              <div style={{ marginTop: '10px' }}>
                {/* Utilization */}
                <div style={{ marginBottom: '8px' }}>
                  <div
                    style={{
                      display: 'flex',
                      justifyContent: 'space-between',
                      marginBottom: '2px',
                    }}
                  >
                    <Text type="secondary" style={{ fontSize: 10 }}>
                      利用率
                    </Text>
                    <Text strong style={{ fontSize: 10 }}>
                      {gpu.utilization}%
                    </Text>
                  </div>
                  <Progress
                    percent={gpu.utilization}
                    strokeColor={getProgressColor(gpu.utilization, 'utilization')}
                    showInfo={false}
                    size="small"
                    strokeWidth={4}
                  />
                </div>

                {/* Temperature */}
                <div>
                  <div
                    style={{
                      display: 'flex',
                      justifyContent: 'space-between',
                      marginBottom: '2px',
                    }}
                  >
                    <Text type="secondary" style={{ fontSize: 10 }}>
                      温度
                    </Text>
                    <Text strong style={{ fontSize: 10 }}>
                      {gpu.temperature}°C
                    </Text>
                  </div>
                  <Progress
                    percent={gpu.temperature}
                    strokeColor={getProgressColor(gpu.temperature, 'temperature')}
                    showInfo={false}
                    size="small"
                    strokeWidth={4}
                  />
                </div>
              </div>
            </div>
          ))}
        </div>

        {/* Pagination */}
        <div style={{ display: 'flex', justifyContent: 'center', marginTop: '16px' }}>
          <Pagination
            current={currentPage}
            pageSize={pageSize}
            total={filteredNodes.length}
            onChange={(page, size) => {
              setCurrentPage(page);
              if (size) setPageSize(size);
            }}
            showSizeChanger
            showQuickJumper
            showTotal={(total) => `共 ${total} 个节点`}
            pageSizeOptions={['30', '50', '100', '200']}
          />
        </div>
      </Card>
    </div>
  );
}

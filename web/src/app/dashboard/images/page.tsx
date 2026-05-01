'use client';

import { useEffect, useState } from 'react';
import {
  Card,
  Table,
  Tag,
  Space,
  Button,
  Row,
  Col,
  Typography,
  Statistic,
  Tabs,
  Input,
  message,
  Modal,
  Form,
  Drawer,
  Descriptions,
  Progress,
  Badge,
  Tooltip,
} from 'antd';
import {
  AppstoreOutlined,
  ReloadOutlined,
  PlusOutlined,
  ScanOutlined,
  SafetyOutlined,
  CheckCircleOutlined,
  WarningOutlined,
  CloseCircleOutlined,
  ExclamationCircleOutlined,
  CloudUploadOutlined,
  DeleteOutlined,
  EyeOutlined,
} from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import DashboardLayout from '@/components/DashboardLayout';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(relativeTime);

const { Title, Text } = Typography;
const { Search } = Input;

// Mock data types
interface Registry {
  id: string;
  name: string;
  url: string;
  type: string;
  status: string;
  images_count: number;
  created_at: string;
}

interface Image {
  id: string;
  registry_id: string;
  name: string;
  tag: string;
  size_mb: number;
  created_at: string;
  pushed_at: string;
  scan_status: string;
  vulnerabilities?: {
    critical: number;
    high: number;
    medium: number;
    low: number;
  };
}

interface VulnerabilityScanResult {
  image_id: string;
  scan_date: string;
  scanner: string;
  total_vulnerabilities: number;
  vulnerabilities: {
    id: string;
    severity: string;
    package: string;
    version: string;
    fixed_version?: string;
    description: string;
  }[];
}

export default function ImagesPage() {
  const [loading, setLoading] = useState(false);
  const [registries, setRegistries] = useState<Registry[]>([]);
  const [images, setImages] = useState<Image[]>([]);
  const [selectedImage, setSelectedImage] = useState<Image | null>(null);
  const [scanResult, setScanResult] = useState<VulnerabilityScanResult | null>(null);
  const [registryModalVisible, setRegistryModalVisible] = useState(false);
  const [scanDrawerVisible, setScanDrawerVisible] = useState(false);
  const [form] = Form.useForm();
  const [searchText, setSearchText] = useState('');
  const [stats, setStats] = useState({
    totalRegistries: 0,
    totalImages: 0,
    scannedImages: 0,
    criticalVulns: 0,
  });

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    setLoading(true);
    try {
      // Simulate loading registries
      const mockRegistries: Registry[] = [
        {
          id: '1',
          name: 'Harbor Registry',
          url: 'harbor.example.com',
          type: 'Harbor',
          status: 'healthy',
          images_count: 45,
          created_at: dayjs().subtract(60, 'days').toISOString(),
        },
        {
          id: '2',
          name: 'Docker Hub',
          url: 'hub.docker.com',
          type: 'DockerHub',
          status: 'healthy',
          images_count: 12,
          created_at: dayjs().subtract(90, 'days').toISOString(),
        },
      ];

      // Simulate loading images
      const mockImages: Image[] = [
        {
          id: '1',
          registry_id: '1',
          name: 'pytorch/pytorch',
          tag: '2.0.1-cuda11.8-cudnn8-runtime',
          size_mb: 4528,
          created_at: dayjs().subtract(30, 'days').toISOString(),
          pushed_at: dayjs().subtract(2, 'days').toISOString(),
          scan_status: 'completed',
          vulnerabilities: { critical: 2, high: 5, medium: 12, low: 8 },
        },
        {
          id: '2',
          registry_id: '1',
          name: 'tensorflow/tensorflow',
          tag: '2.13.0-gpu',
          size_mb: 3842,
          created_at: dayjs().subtract(45, 'days').toISOString(),
          pushed_at: dayjs().subtract(5, 'days').toISOString(),
          scan_status: 'completed',
          vulnerabilities: { critical: 0, high: 3, medium: 8, low: 15 },
        },
        {
          id: '3',
          registry_id: '1',
          name: 'nvidia/cuda',
          tag: '12.2.0-base-ubuntu22.04',
          size_mb: 2156,
          created_at: dayjs().subtract(10, 'days').toISOString(),
          pushed_at: dayjs().subtract(1, 'day').toISOString(),
          scan_status: 'completed',
          vulnerabilities: { critical: 0, high: 0, medium: 2, low: 4 },
        },
        {
          id: '4',
          registry_id: '2',
          name: 'python',
          tag: '3.11-slim',
          size_mb: 125,
          created_at: dayjs().subtract(5, 'days').toISOString(),
          pushed_at: dayjs().subtract(1, 'hour').toISOString(),
          scan_status: 'scanning',
        },
        {
          id: '5',
          registry_id: '1',
          name: 'jupyter/datascience-notebook',
          tag: 'latest',
          size_mb: 5128,
          created_at: dayjs().subtract(7, 'days').toISOString(),
          pushed_at: dayjs().subtract(3, 'hours').toISOString(),
          scan_status: 'not_scanned',
        },
      ];

      setRegistries(mockRegistries);
      setImages(mockImages);

      const scannedCount = mockImages.filter(img => img.scan_status === 'completed').length;
      const criticalCount = mockImages.reduce(
        (sum, img) => sum + (img.vulnerabilities?.critical || 0),
        0
      );

      setStats({
        totalRegistries: mockRegistries.length,
        totalImages: mockImages.length,
        scannedImages: scannedCount,
        criticalVulns: criticalCount,
      });
    } catch (error) {
      console.error('Failed to load data:', error);
      message.error('Failed to load data');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateRegistry = async (values: any) => {
    try {
      message.success('Registry created successfully');
      setRegistryModalVisible(false);
      form.resetFields();
      loadData();
    } catch (error) {
      message.error('Failed to create registry');
    }
  };

  const handleScanImage = async (imageId: string) => {
    try {
      message.success('Image scan started');
      loadData();
    } catch (error) {
      message.error('Failed to start scan');
    }
  };

  const handleViewScanResults = async (image: Image) => {
    try {
      // Simulate loading scan results
      const mockScanResult: VulnerabilityScanResult = {
        image_id: image.id,
        scan_date: dayjs().subtract(1, 'hour').toISOString(),
        scanner: 'Trivy v0.45.0',
        total_vulnerabilities: 27,
        vulnerabilities: [
          {
            id: 'CVE-2023-12345',
            severity: 'CRITICAL',
            package: 'openssl',
            version: '1.1.1n',
            fixed_version: '1.1.1q',
            description: 'OpenSSL vulnerability allowing remote code execution',
          },
          {
            id: 'CVE-2023-67890',
            severity: 'CRITICAL',
            package: 'libcurl',
            version: '7.68.0',
            fixed_version: '7.88.1',
            description: 'Buffer overflow in curl library',
          },
          {
            id: 'CVE-2023-11111',
            severity: 'HIGH',
            package: 'numpy',
            version: '1.21.0',
            fixed_version: '1.21.6',
            description: 'Arbitrary code execution via crafted array',
          },
          {
            id: 'CVE-2023-22222',
            severity: 'HIGH',
            package: 'pillow',
            version: '9.0.0',
            fixed_version: '9.5.0',
            description: 'Image processing vulnerability',
          },
          {
            id: 'CVE-2023-33333',
            severity: 'HIGH',
            package: 'requests',
            version: '2.27.0',
            fixed_version: '2.31.0',
            description: 'SSRF vulnerability in HTTP library',
          },
        ],
      };

      setScanResult(mockScanResult);
      setSelectedImage(image);
      setScanDrawerVisible(true);
    } catch (error) {
      message.error('Failed to load scan results');
    }
  };

  const handleDeleteImage = async (imageId: string) => {
    try {
      message.success('Image deleted successfully');
      loadData();
    } catch (error) {
      message.error('Failed to delete image');
    }
  };

  const registryColumns: ColumnsType<Registry> = [
    {
      title: 'Registry Name',
      dataIndex: 'name',
      key: 'name',
      render: (name: string) => (
        <Space>
          <AppstoreOutlined />
          <Text strong>{name}</Text>
        </Space>
      ),
    },
    {
      title: 'URL',
      dataIndex: 'url',
      key: 'url',
      render: (url: string) => <Text code>{url}</Text>,
    },
    {
      title: 'Type',
      dataIndex: 'type',
      key: 'type',
      render: (type: string) => <Tag color="blue">{type}</Tag>,
    },
    {
      title: 'Status',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag
          icon={status === 'healthy' ? <CheckCircleOutlined /> : <CloseCircleOutlined />}
          color={status === 'healthy' ? 'success' : 'error'}
        >
          {status.charAt(0).toUpperCase() + status.slice(1)}
        </Tag>
      ),
    },
    {
      title: 'Images',
      dataIndex: 'images_count',
      key: 'images_count',
      align: 'right',
    },
    {
      title: 'Created',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => dayjs(date).format('YYYY-MM-DD'),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_, record) => (
        <Space>
          <Button type="link" size="small">
            Test Connection
          </Button>
          <Button type="link" size="small" danger>
            Delete
          </Button>
        </Space>
      ),
    },
  ];

  const imageColumns: ColumnsType<Image> = [
    {
      title: 'Image',
      key: 'image',
      render: (_, record) => (
        <Space direction="vertical" size="small">
          <Text strong>{record.name}</Text>
          <Tag color="geekblue">{record.tag}</Tag>
        </Space>
      ),
    },
    {
      title: 'Size',
      dataIndex: 'size_mb',
      key: 'size_mb',
      align: 'right',
      render: (size: number) => `${size.toLocaleString()} MB`,
    },
    {
      title: 'Scan Status',
      dataIndex: 'scan_status',
      key: 'scan_status',
      render: (status: string) => {
        const statusConfig: Record<string, { color: string; icon: any; text: string }> = {
          completed: { color: 'success', icon: <CheckCircleOutlined />, text: 'Completed' },
          scanning: { color: 'processing', icon: <ScanOutlined />, text: 'Scanning' },
          not_scanned: { color: 'default', icon: <ExclamationCircleOutlined />, text: 'Not Scanned' },
          failed: { color: 'error', icon: <CloseCircleOutlined />, text: 'Failed' },
        };
        const config = statusConfig[status] || statusConfig.not_scanned;
        return (
          <Tag icon={config.icon} color={config.color}>
            {config.text}
          </Tag>
        );
      },
    },
    {
      title: 'Vulnerabilities',
      key: 'vulnerabilities',
      render: (_, record) => {
        if (!record.vulnerabilities || record.scan_status !== 'completed') {
          return <Text type="secondary">-</Text>;
        }
        const { critical, high, medium, low } = record.vulnerabilities;
        return (
          <Space size="small">
            {critical > 0 && (
              <Tooltip title="Critical">
                <Badge count={critical} style={{ backgroundColor: '#ff4d4f' }} />
              </Tooltip>
            )}
            {high > 0 && (
              <Tooltip title="High">
                <Badge count={high} style={{ backgroundColor: '#fa8c16' }} />
              </Tooltip>
            )}
            {medium > 0 && (
              <Tooltip title="Medium">
                <Badge count={medium} style={{ backgroundColor: '#faad14' }} />
              </Tooltip>
            )}
            {low > 0 && (
              <Tooltip title="Low">
                <Badge count={low} style={{ backgroundColor: '#52c41a' }} />
              </Tooltip>
            )}
          </Space>
        );
      },
    },
    {
      title: 'Pushed',
      dataIndex: 'pushed_at',
      key: 'pushed_at',
      render: (date: string) => dayjs(date).fromNow(),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_, record) => (
        <Space>
          {record.scan_status === 'completed' && (
            <Button
              type="link"
              size="small"
              icon={<EyeOutlined />}
              onClick={() => handleViewScanResults(record)}
            >
              View Results
            </Button>
          )}
          {record.scan_status !== 'scanning' && (
            <Button
              type="link"
              size="small"
              icon={<ScanOutlined />}
              onClick={() => handleScanImage(record.id)}
            >
              Scan
            </Button>
          )}
          <Button
            type="link"
            size="small"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDeleteImage(record.id)}
          >
            Delete
          </Button>
        </Space>
      ),
    },
  ];

  const filteredImages = images.filter(
    image =>
      image.name.toLowerCase().includes(searchText.toLowerCase()) ||
      image.tag.toLowerCase().includes(searchText.toLowerCase())
  );

  return (
    <DashboardLayout>
      <div style={{ marginBottom: 24 }}>
        <Space style={{ width: '100%', justifyContent: 'space-between' }}>
          <Title level={2} style={{ margin: 0 }}>Image Management</Title>
          <Space>
            <Button icon={<ReloadOutlined />} onClick={loadData}>
              Refresh
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setRegistryModalVisible(true)}
            >
              Add Registry
            </Button>
          </Space>
        </Space>
      </div>

      {/* Statistics Cards */}
      <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Registries"
              value={stats.totalRegistries}
              prefix={<AppstoreOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total Images"
              value={stats.totalImages}
              prefix={<CloudUploadOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Scanned Images"
              value={stats.scannedImages}
              prefix={<SafetyOutlined />}
              valueStyle={{ color: '#722ed1' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Critical Vulnerabilities"
              value={stats.criticalVulns}
              prefix={<WarningOutlined />}
              valueStyle={{ color: '#ff4d4f' }}
            />
          </Card>
        </Col>
      </Row>

      <Tabs
        items={[
          {
            key: 'images',
            label: `Images (${images.length})`,
            children: (
              <Card>
                <div style={{ marginBottom: 16 }}>
                  <Search
                    placeholder="Search images..."
                    onChange={(e) => setSearchText(e.target.value)}
                    style={{ width: 300 }}
                  />
                </div>
                <Table
                  columns={imageColumns}
                  dataSource={filteredImages}
                  rowKey="id"
                  loading={loading}
                  pagination={{
                    pageSize: 10,
                    showTotal: (total) => `Total ${total} images`,
                  }}
                />
              </Card>
            ),
          },
          {
            key: 'registries',
            label: `Registries (${registries.length})`,
            children: (
              <Card>
                <Table
                  columns={registryColumns}
                  dataSource={registries}
                  rowKey="id"
                  loading={loading}
                  pagination={false}
                />
              </Card>
            ),
          },
        ]}
      />

      {/* Create Registry Modal */}
      <Modal
        title="Add Container Registry"
        open={registryModalVisible}
        onCancel={() => {
          setRegistryModalVisible(false);
          form.resetFields();
        }}
        footer={null}
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleCreateRegistry}
        >
          <Form.Item
            name="name"
            label="Registry Name"
            rules={[{ required: true, message: 'Please enter registry name' }]}
          >
            <Input placeholder="e.g., Harbor Registry" />
          </Form.Item>

          <Form.Item
            name="type"
            label="Registry Type"
            rules={[{ required: true, message: 'Please select type' }]}
          >
            <Input placeholder="Harbor, DockerHub, ECR, GCR, etc." />
          </Form.Item>

          <Form.Item
            name="url"
            label="Registry URL"
            rules={[{ required: true, message: 'Please enter URL' }]}
          >
            <Input placeholder="https://harbor.example.com" />
          </Form.Item>

          <Form.Item
            name="username"
            label="Username"
          >
            <Input placeholder="Registry username" />
          </Form.Item>

          <Form.Item
            name="password"
            label="Password"
          >
            <Input.Password placeholder="Registry password" />
          </Form.Item>

          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit">
                Add Registry
              </Button>
              <Button onClick={() => setRegistryModalVisible(false)}>
                Cancel
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      {/* Scan Results Drawer */}
      <Drawer
        title={`Scan Results - ${selectedImage?.name}:${selectedImage?.tag}`}
        open={scanDrawerVisible}
        onClose={() => setScanDrawerVisible(false)}
        width={800}
      >
        {scanResult && (
          <Space direction="vertical" style={{ width: '100%' }} size="large">
            <Card>
              <Descriptions column={2} bordered>
                <Descriptions.Item label="Scanner">
                  {scanResult.scanner}
                </Descriptions.Item>
                <Descriptions.Item label="Scan Date">
                  {dayjs(scanResult.scan_date).format('YYYY-MM-DD HH:mm:ss')}
                </Descriptions.Item>
                <Descriptions.Item label="Total Vulnerabilities">
                  <Badge
                    count={scanResult.total_vulnerabilities}
                    showZero
                    style={{ backgroundColor: '#ff4d4f' }}
                  />
                </Descriptions.Item>
                <Descriptions.Item label="Status">
                  <Tag icon={<CheckCircleOutlined />} color="success">
                    Scan Complete
                  </Tag>
                </Descriptions.Item>
              </Descriptions>
            </Card>

            <Card title="Vulnerability Breakdown">
              <Space direction="vertical" style={{ width: '100%' }}>
                {selectedImage?.vulnerabilities && (
                  <>
                    <div>
                      <Text>Critical: </Text>
                      <Progress
                        percent={(selectedImage.vulnerabilities.critical / scanResult.total_vulnerabilities) * 100}
                        strokeColor="#ff4d4f"
                        format={() => selectedImage.vulnerabilities!.critical}
                      />
                    </div>
                    <div>
                      <Text>High: </Text>
                      <Progress
                        percent={(selectedImage.vulnerabilities.high / scanResult.total_vulnerabilities) * 100}
                        strokeColor="#fa8c16"
                        format={() => selectedImage.vulnerabilities!.high}
                      />
                    </div>
                    <div>
                      <Text>Medium: </Text>
                      <Progress
                        percent={(selectedImage.vulnerabilities.medium / scanResult.total_vulnerabilities) * 100}
                        strokeColor="#faad14"
                        format={() => selectedImage.vulnerabilities!.medium}
                      />
                    </div>
                    <div>
                      <Text>Low: </Text>
                      <Progress
                        percent={(selectedImage.vulnerabilities.low / scanResult.total_vulnerabilities) * 100}
                        strokeColor="#52c41a"
                        format={() => selectedImage.vulnerabilities!.low}
                      />
                    </div>
                  </>
                )}
              </Space>
            </Card>

            <Card title="Vulnerabilities (Top 5)">
              <Table
                dataSource={scanResult.vulnerabilities}
                rowKey="id"
                pagination={false}
                columns={[
                  {
                    title: 'CVE ID',
                    dataIndex: 'id',
                    key: 'id',
                    render: (id: string) => <Text code>{id}</Text>,
                  },
                  {
                    title: 'Severity',
                    dataIndex: 'severity',
                    key: 'severity',
                    render: (severity: string) => {
                      const colors: Record<string, string> = {
                        CRITICAL: 'red',
                        HIGH: 'orange',
                        MEDIUM: 'gold',
                        LOW: 'green',
                      };
                      return <Tag color={colors[severity]}>{severity}</Tag>;
                    },
                  },
                  {
                    title: 'Package',
                    dataIndex: 'package',
                    key: 'package',
                  },
                  {
                    title: 'Version',
                    dataIndex: 'version',
                    key: 'version',
                  },
                  {
                    title: 'Fixed Version',
                    dataIndex: 'fixed_version',
                    key: 'fixed_version',
                    render: (version?: string) => version || <Text type="secondary">-</Text>,
                  },
                ]}
                expandable={{
                  expandedRowRender: (record) => (
                    <Paragraph style={{ margin: 0 }}>{record.description}</Paragraph>
                  ),
                }}
              />
            </Card>
          </Space>
        )}
      </Drawer>
    </DashboardLayout>
  );
}

'use client';

import React, { useState, useEffect } from 'react';
import {
  Card,
  Timeline,
  Space,
  Button,
  Tag,
  Typography,
  Drawer,
  Descriptions,
  Modal,
  Input,
  Form,
  message,
  Popconfirm,
  Empty,
  Divider,
  Alert,
  Select,
} from 'antd';
import {
  HistoryOutlined,
  BranchesOutlined,
  RollbackOutlined,
  SaveOutlined,
  DiffOutlined,
  ClockCircleOutlined,
  UserOutlined,
  TagOutlined,
  DeleteOutlined,
  CopyOutlined,
  StarOutlined,
  StarFilled,
  EyeOutlined,
} from '@ant-design/icons';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(relativeTime);

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;

interface Version {
  id: string;
  version: string;
  description: string;
  author: string;
  createdAt: string;
  yaml: string;
  dagData?: any;
  isCurrent?: boolean;
  isStarred?: boolean;
  tags?: string[];
}

interface VersionControlProps {
  workflowId: string;
  currentVersion?: string;
  onVersionChange?: (version: Version) => void;
  onSaveVersion?: (description: string) => Promise<void>;
}

const VersionControl: React.FC<VersionControlProps> = ({
  workflowId,
  currentVersion,
  onVersionChange,
  onSaveVersion,
}) => {
  const [versions, setVersions] = useState<Version[]>([]);
  const [selectedVersion, setSelectedVersion] = useState<Version | null>(null);
  const [compareVersion, setCompareVersion] = useState<Version | null>(null);
  const [detailsVisible, setDetailsVisible] = useState(false);
  const [diffVisible, setDiffVisible] = useState(false);
  const [saveModalVisible, setSaveModalVisible] = useState(false);
  const [form] = Form.useForm();

  // Mock data - replace with actual API call
  useEffect(() => {
    const mockVersions: Version[] = [
      {
        id: 'v3',
        version: '3.0.0',
        description: 'Added AI analysis step with LLM integration',
        author: 'alice@cogninexus.io',
        createdAt: '2024-05-01T10:00:00Z',
        yaml: '# Version 3.0.0 YAML...',
        isCurrent: true,
        isStarred: true,
        tags: ['production', 'stable'],
      },
      {
        id: 'v2',
        version: '2.1.0',
        description: 'Improved error handling and retry logic',
        author: 'bob@cogninexus.io',
        createdAt: '2024-04-15T14:30:00Z',
        yaml: '# Version 2.1.0 YAML...',
        isStarred: false,
        tags: ['staging'],
      },
      {
        id: 'v1',
        version: '2.0.0',
        description: 'Major refactor: switched to pure Go architecture',
        author: 'alice@cogninexus.io',
        createdAt: '2024-04-01T09:00:00Z',
        yaml: '# Version 2.0.0 YAML...',
        isStarred: true,
        tags: [],
      },
      {
        id: 'v0',
        version: '1.0.0',
        description: 'Initial workflow version',
        author: 'charlie@cogninexus.io',
        createdAt: '2024-03-15T12:00:00Z',
        yaml: '# Version 1.0.0 YAML...',
        isStarred: false,
        tags: ['deprecated'],
      },
    ];

    setVersions(mockVersions);
  }, [workflowId]);

  const handleViewDetails = (version: Version) => {
    setSelectedVersion(version);
    setDetailsVisible(true);
  };

  const handleCompare = (version: Version) => {
    if (!selectedVersion) {
      setSelectedVersion(version);
      message.info('Select another version to compare');
      return;
    }

    setCompareVersion(version);
    setDiffVisible(true);
  };

  const handleRestore = async (version: Version) => {
    try {
      // Simulate API call
      await new Promise((resolve) => setTimeout(resolve, 1000));

      // Update current version
      setVersions((prev) =>
        prev.map((v) => ({
          ...v,
          isCurrent: v.id === version.id,
        }))
      );

      onVersionChange?.(version);
      message.success(`Restored to version ${version.version}`);
    } catch (error) {
      message.error('Failed to restore version');
    }
  };

  const handleSaveVersion = async () => {
    try {
      const values = await form.validateFields();
      await onSaveVersion?.(values.description);

      setSaveModalVisible(false);
      form.resetFields();
      message.success('Version saved successfully');
    } catch (error) {
      message.error('Failed to save version');
    }
  };

  const handleToggleStar = (versionId: string) => {
    setVersions((prev) =>
      prev.map((v) =>
        v.id === versionId ? { ...v, isStarred: !v.isStarred } : v
      )
    );
  };

  const handleDeleteVersion = async (versionId: string) => {
    try {
      await new Promise((resolve) => setTimeout(resolve, 500));
      setVersions((prev) => prev.filter((v) => v.id !== versionId));
      message.success('Version deleted');
    } catch (error) {
      message.error('Failed to delete version');
    }
  };

  const getDiffSummary = () => {
    if (!selectedVersion || !compareVersion) return '';

    // Simple diff - in real implementation, use proper diff library
    const lines1 = selectedVersion.yaml.split('\n').length;
    const lines2 = compareVersion.yaml.split('\n').length;
    const diff = Math.abs(lines1 - lines2);

    return `${diff} line(s) changed`;
  };

  return (
    <Card
      title={
        <Space>
          <HistoryOutlined />
          <Text strong>Version History</Text>
        </Space>
      }
      extra={
        <Button
          type="primary"
          icon={<SaveOutlined />}
          onClick={() => setSaveModalVisible(true)}
        >
          Save Version
        </Button>
      }
    >
      {versions.length === 0 ? (
        <Empty description="No versions found" />
      ) : (
        <Timeline mode="left">
          {versions.map((version) => (
            <Timeline.Item
              key={version.id}
              color={version.isCurrent ? 'green' : 'blue'}
              dot={
                version.isCurrent ? (
                  <ClockCircleOutlined style={{ fontSize: 16, color: '#52c41a' }} />
                ) : undefined
              }
              label={
                <Space direction="vertical" size={0}>
                  <Space>
                    <Text strong>{version.version}</Text>
                    {version.isCurrent && <Tag color="green">CURRENT</Tag>}
                    {version.isStarred && (
                      <StarFilled style={{ color: '#faad14' }} />
                    )}
                  </Space>
                  <Text type="secondary" style={{ fontSize: 12 }}>
                    {dayjs(version.createdAt).format('YYYY-MM-DD HH:mm')}
                  </Text>
                  <Text type="secondary" style={{ fontSize: 12 }}>
                    {dayjs(version.createdAt).fromNow()}
                  </Text>
                </Space>
              }
            >
              <Card size="small">
                <Paragraph ellipsis={{ rows: 2 }}>{version.description}</Paragraph>

                <Space split={<Divider type="vertical" />} wrap>
                  <Text type="secondary" style={{ fontSize: 12 }}>
                    <UserOutlined /> {version.author}
                  </Text>

                  {version.tags && version.tags.length > 0 && (
                    <Space size={4}>
                      {version.tags.map((tag) => (
                        <Tag key={tag} color="blue" style={{ fontSize: 11 }}>
                          {tag}
                        </Tag>
                      ))}
                    </Space>
                  )}
                </Space>

                <Divider style={{ margin: '12px 0' }} />

                <Space wrap>
                  <Button
                    size="small"
                    icon={<EyeOutlined />}
                    onClick={() => handleViewDetails(version)}
                  >
                    Details
                  </Button>

                  <Button
                    size="small"
                    icon={<DiffOutlined />}
                    onClick={() => handleCompare(version)}
                  >
                    Compare
                  </Button>

                  {!version.isCurrent && (
                    <Popconfirm
                      title="Restore this version?"
                      description="This will make this version the current one."
                      onConfirm={() => handleRestore(version)}
                    >
                      <Button size="small" icon={<RollbackOutlined />}>
                        Restore
                      </Button>
                    </Popconfirm>
                  )}

                  <Button
                    size="small"
                    type={version.isStarred ? 'primary' : 'default'}
                    icon={version.isStarred ? <StarFilled /> : <StarOutlined />}
                    onClick={() => handleToggleStar(version.id)}
                  />

                  {!version.isCurrent && (
                    <Popconfirm
                      title="Delete this version?"
                      description="This action cannot be undone."
                      onConfirm={() => handleDeleteVersion(version.id)}
                    >
                      <Button size="small" danger icon={<DeleteOutlined />} />
                    </Popconfirm>
                  )}
                </Space>
              </Card>
            </Timeline.Item>
          ))}
        </Timeline>
      )}

      {/* Version Details Drawer */}
      <Drawer
        title={`Version ${selectedVersion?.version} Details`}
        open={detailsVisible}
        onClose={() => setDetailsVisible(false)}
        width={600}
      >
        {selectedVersion && (
          <>
            <Descriptions column={1} bordered>
              <Descriptions.Item label="Version">{selectedVersion.version}</Descriptions.Item>
              <Descriptions.Item label="Author">{selectedVersion.author}</Descriptions.Item>
              <Descriptions.Item label="Created">
                {dayjs(selectedVersion.createdAt).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
              <Descriptions.Item label="Status">
                {selectedVersion.isCurrent ? (
                  <Tag color="green">CURRENT</Tag>
                ) : (
                  <Tag>ARCHIVED</Tag>
                )}
              </Descriptions.Item>
              <Descriptions.Item label="Tags">
                <Space>
                  {selectedVersion.tags?.map((tag) => (
                    <Tag key={tag} color="blue">
                      {tag}
                    </Tag>
                  ))}
                  {!selectedVersion.tags?.length && <Text type="secondary">No tags</Text>}
                </Space>
              </Descriptions.Item>
              <Descriptions.Item label="Description">
                {selectedVersion.description}
              </Descriptions.Item>
            </Descriptions>

            <Divider />

            <Title level={5}>YAML Definition</Title>
            <pre
              style={{
                background: '#f5f5f5',
                padding: 16,
                borderRadius: 4,
                overflow: 'auto',
                maxHeight: 400,
              }}
            >
              {selectedVersion.yaml}
            </pre>

            <Space style={{ marginTop: 16 }}>
              <Button
                icon={<CopyOutlined />}
                onClick={() => {
                  navigator.clipboard.writeText(selectedVersion.yaml);
                  message.success('YAML copied to clipboard');
                }}
              >
                Copy YAML
              </Button>

              {!selectedVersion.isCurrent && (
                <Button
                  type="primary"
                  icon={<RollbackOutlined />}
                  onClick={() => {
                    handleRestore(selectedVersion);
                    setDetailsVisible(false);
                  }}
                >
                  Restore Version
                </Button>
              )}
            </Space>
          </>
        )}
      </Drawer>

      {/* Diff Modal */}
      <Modal
        title="Version Comparison"
        open={diffVisible}
        onCancel={() => {
          setDiffVisible(false);
          setCompareVersion(null);
        }}
        width={900}
        footer={null}
      >
        {selectedVersion && compareVersion && (
          <>
            <Alert
              message={
                <Space>
                  <Text>
                    Comparing <Tag color="blue">{selectedVersion.version}</Tag> with{' '}
                    <Tag color="blue">{compareVersion.version}</Tag>
                  </Text>
                  <Tag>{getDiffSummary()}</Tag>
                </Space>
              }
              type="info"
              style={{ marginBottom: 16 }}
            />

            <div style={{ display: 'flex', gap: 16 }}>
              <div style={{ flex: 1 }}>
                <Title level={5}>{selectedVersion.version}</Title>
                <pre
                  style={{
                    background: '#f5f5f5',
                    padding: 16,
                    borderRadius: 4,
                    overflow: 'auto',
                    height: 400,
                    fontSize: 12,
                  }}
                >
                  {selectedVersion.yaml}
                </pre>
              </div>

              <div style={{ flex: 1 }}>
                <Title level={5}>{compareVersion.version}</Title>
                <pre
                  style={{
                    background: '#f5f5f5',
                    padding: 16,
                    borderRadius: 4,
                    overflow: 'auto',
                    height: 400,
                    fontSize: 12,
                  }}
                >
                  {compareVersion.yaml}
                </pre>
              </div>
            </div>
          </>
        )}
      </Modal>

      {/* Save Version Modal */}
      <Modal
        title="Save New Version"
        open={saveModalVisible}
        onOk={handleSaveVersion}
        onCancel={() => {
          setSaveModalVisible(false);
          form.resetFields();
        }}
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="description"
            label="Version Description"
            rules={[{ required: true, message: 'Please enter version description' }]}
          >
            <TextArea
              rows={4}
              placeholder="Describe what changed in this version..."
            />
          </Form.Item>

          <Form.Item name="tags" label="Tags (Optional)">
            <Select mode="tags" placeholder="Add tags..." />
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
};

export default VersionControl;

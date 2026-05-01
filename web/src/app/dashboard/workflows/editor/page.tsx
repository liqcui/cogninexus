'use client';

import React, { useState } from 'react';
import { Card, Tabs, Button, Space, message, Modal } from 'antd';
import {
  AppstoreOutlined,
  CodeOutlined,
  HistoryOutlined,
  PlayCircleOutlined,
  SaveOutlined,
  LeftOutlined,
} from '@ant-design/icons';
import { useRouter } from 'next/navigation';
import DashboardLayout from '@/components/DashboardLayout';
import WorkflowEditor from '@/components/WorkflowEditor';
import YAMLEditor from '@/components/YAMLEditor';
import VersionControl from '@/components/VersionControl';

const { TabPane } = Tabs;

export default function WorkflowEditorPage() {
  const router = useRouter();
  const [activeTab, setActiveTab] = useState('visual');
  const [yamlContent, setYamlContent] = useState('');
  const [hasUnsavedChanges, setHasUnsavedChanges] = useState(false);

  const handleSave = async (workflow: any) => {
    try {
      // Simulate API call
      await new Promise((resolve) => setTimeout(resolve, 1000));
      setYamlContent(workflow.yaml);
      setHasUnsavedChanges(false);
      message.success('Workflow saved successfully');
    } catch (error) {
      message.error('Failed to save workflow');
    }
  };

  const handleRun = async (workflow: any) => {
    try {
      // Simulate API call
      await new Promise((resolve) => setTimeout(resolve, 1000));
      message.success('Workflow submitted successfully');

      Modal.success({
        title: 'Workflow Submitted',
        content: 'Your workflow has been submitted and is now running.',
        onOk: () => {
          router.push('/dashboard/workflows');
        },
      });
    } catch (error) {
      message.error('Failed to submit workflow');
    }
  };

  const handleSaveVersion = async (description: string) => {
    try {
      await new Promise((resolve) => setTimeout(resolve, 1000));
      message.success('Version saved');
    } catch (error) {
      message.error('Failed to save version');
    }
  };

  const handleBack = () => {
    if (hasUnsavedChanges) {
      Modal.confirm({
        title: 'Unsaved Changes',
        content: 'You have unsaved changes. Are you sure you want to leave?',
        onOk: () => {
          router.push('/dashboard/workflows');
        },
      });
    } else {
      router.push('/dashboard/workflows');
    }
  };

  return (
    <DashboardLayout>
      <Card
        title={
          <Space>
            <Button icon={<LeftOutlined />} onClick={handleBack}>
              Back
            </Button>
            <span>Workflow Editor</span>
          </Space>
        }
        extra={
          <Space>
            <Button
              icon={<SaveOutlined />}
              onClick={() => setHasUnsavedChanges(false)}
            >
              Save
            </Button>
            <Button
              type="primary"
              icon={<PlayCircleOutlined />}
              onClick={() => message.info('Running workflow...')}
            >
              Run
            </Button>
          </Space>
        }
      >
        <Tabs activeKey={activeTab} onChange={setActiveTab}>
          <TabPane
            tab={
              <span>
                <AppstoreOutlined />
                Visual Editor
              </span>
            }
            key="visual"
          >
            <div style={{ height: 600 }}>
              <WorkflowEditor
                onSave={handleSave}
                onRun={handleRun}
              />
            </div>
          </TabPane>

          <TabPane
            tab={
              <span>
                <CodeOutlined />
                YAML Editor
              </span>
            }
            key="yaml"
          >
            <YAMLEditor
              value={yamlContent}
              onChange={(value) => {
                setYamlContent(value);
                setHasUnsavedChanges(true);
              }}
              height={600}
            />
          </TabPane>

          <TabPane
            tab={
              <span>
                <HistoryOutlined />
                Version History
              </span>
            }
            key="versions"
          >
            <VersionControl
              workflowId="current-workflow"
              onSaveVersion={handleSaveVersion}
            />
          </TabPane>
        </Tabs>
      </Card>
    </DashboardLayout>
  );
}

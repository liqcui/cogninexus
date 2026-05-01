'use client';

import { useEffect, useState } from 'react';
import { Row, Col, Card, Statistic, Typography, Spin, Progress } from 'antd';
import {
  CloudServerOutlined,
  RocketOutlined,
  UserOutlined,
  DollarOutlined,
  ThunderboltOutlined,
  DatabaseOutlined,
} from '@ant-design/icons';
import DashboardLayout from '@/components/DashboardLayout';
import { gpuService, jobService, tenantService, billingService } from '@/services';
import type { Statistics } from '@/types';
import { useAuthStore } from '@/store/auth';

const { Title } = Typography;

export default function Dashboard() {
  const { user } = useAuthStore();
  const [loading, setLoading] = useState(true);
  const [gpuStats, setGpuStats] = useState<any>(null);
  const [jobStats, setJobStats] = useState<any>(null);
  const [tenantStats, setTenantStats] = useState<Statistics | null>(null);
  const [billingStats, setBillingStats] = useState<any>(null);

  useEffect(() => {
    loadDashboardData();
  }, []);

  const loadDashboardData = async () => {
    setLoading(true);
    try {
      const [gpuData, jobData, tenantData, billingData] = await Promise.all([
        gpuService.getNodes().catch(() => ({ data: [], total: 0 })),
        jobService.getStatistics().catch(() => ({})),
        user?.tenant_id
          ? tenantService.getStatistics(user.tenant_id).catch(() => null)
          : Promise.resolve(null),
        billingService.getStatistics().catch(() => ({})),
      ]);

      // Calculate GPU stats
      const totalGPUs = gpuData.data?.reduce((sum: number, node: any) => sum + node.gpu_count, 0) || 0;
      setGpuStats({ total: totalGPUs, nodes: gpuData.total });

      setJobStats(jobData);
      setTenantStats(tenantData);
      setBillingStats(billingData);
    } catch (error) {
      console.error('Failed to load dashboard data:', error);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <DashboardLayout>
        <div style={{ textAlign: 'center', padding: '100px 0' }}>
          <Spin size="large" />
        </div>
      </DashboardLayout>
    );
  }

  const gpuUtilization = tenantStats?.gpu_utilization || 0;
  const storageUtilization = tenantStats?.storage_utilization || 0;

  return (
    <DashboardLayout>
      <Title level={2}>Dashboard</Title>

      <Row gutter={[16, 16]} style={{ marginTop: 24 }}>
        {/* GPU Resources */}
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Total GPUs"
              value={gpuStats?.total || 0}
              prefix={<CloudServerOutlined />}
              valueStyle={{ color: '#3f8600' }}
            />
            <div style={{ marginTop: 16 }}>
              <Progress
                percent={Math.round(gpuUtilization)}
                size="small"
                status={gpuUtilization > 80 ? 'exception' : 'active'}
              />
              <div style={{ fontSize: 12, color: '#666', marginTop: 4 }}>
                GPU Nodes: {gpuStats?.nodes || 0}
              </div>
            </div>
          </Card>
        </Col>

        {/* Running Jobs */}
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Running Jobs"
              value={jobStats?.running_jobs || 0}
              prefix={<RocketOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
            <div style={{ marginTop: 16, fontSize: 12, color: '#666' }}>
              Total Jobs: {jobStats?.total_jobs || 0}
            </div>
          </Card>
        </Col>

        {/* Active Users */}
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Active Users"
              value={tenantStats?.active_users || 0}
              prefix={<UserOutlined />}
              valueStyle={{ color: '#722ed1' }}
            />
            <div style={{ marginTop: 16, fontSize: 12, color: '#666' }}>
              Total Users: {tenantStats?.total_users || 0}
            </div>
          </Card>
        </Col>

        {/* Current Month Cost */}
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="Current Month Cost"
              value={billingStats?.current_month_cost || 0}
              prefix={<DollarOutlined />}
              precision={2}
              valueStyle={{ color: '#cf1322' }}
            />
            <div style={{ marginTop: 16, fontSize: 12, color: '#666' }}>
              Total Cost: ${billingStats?.total_cost || 0}
            </div>
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        {/* GPU Utilization */}
        <Col xs={24} lg={12}>
          <Card title="GPU Utilization">
            <div style={{ padding: '20px 0' }}>
              <Progress
                type="dashboard"
                percent={Math.round(gpuUtilization)}
                strokeColor={{
                  '0%': '#108ee9',
                  '100%': '#87d068',
                }}
              />
              <div style={{ textAlign: 'center', marginTop: 16 }}>
                <Statistic
                  title="GPU Quota"
                  value={tenantStats?.gpu_quota || 0}
                  suffix={<ThunderboltOutlined />}
                />
              </div>
            </div>
          </Card>
        </Col>

        {/* Storage Utilization */}
        <Col xs={24} lg={12}>
          <Card title="Storage Utilization">
            <div style={{ padding: '20px 0' }}>
              <Progress
                type="dashboard"
                percent={Math.round(storageUtilization)}
                strokeColor={{
                  '0%': '#108ee9',
                  '100%': '#87d068',
                }}
              />
              <div style={{ textAlign: 'center', marginTop: 16 }}>
                <Statistic
                  title="Storage Quota"
                  value={tenantStats?.storage_quota_gb || 0}
                  suffix="GB"
                  prefix={<DatabaseOutlined />}
                />
              </div>
            </div>
          </Card>
        </Col>
      </Row>

      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col span={24}>
          <Card title="Quick Actions">
            <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap' }}>
              <a href="/dashboard/jobs" style={{ textDecoration: 'none' }}>
                <Card.Grid style={{ width: 200, textAlign: 'center' }}>
                  <RocketOutlined style={{ fontSize: 32, marginBottom: 8 }} />
                  <div>Create Job</div>
                </Card.Grid>
              </a>
              <a href="/dashboard/gpu" style={{ textDecoration: 'none' }}>
                <Card.Grid style={{ width: 200, textAlign: 'center' }}>
                  <CloudServerOutlined style={{ fontSize: 32, marginBottom: 8 }} />
                  <div>View GPUs</div>
                </Card.Grid>
              </a>
              <a href="/dashboard/workflows" style={{ textDecoration: 'none' }}>
                <Card.Grid style={{ width: 200, textAlign: 'center' }}>
                  <ThunderboltOutlined style={{ fontSize: 32, marginBottom: 8 }} />
                  <div>Create Workflow</div>
                </Card.Grid>
              </a>
              <a href="/dashboard/monitoring" style={{ textDecoration: 'none' }}>
                <Card.Grid style={{ width: 200, textAlign: 'center' }}>
                  <DatabaseOutlined style={{ fontSize: 32, marginBottom: 8 }} />
                  <div>View Metrics</div>
                </Card.Grid>
              </a>
            </div>
          </Card>
        </Col>
      </Row>
    </DashboardLayout>
  );
}

import React from 'react';
import {
  FireOutlined,
  ThunderboltOutlined,
  DashboardOutlined,
  ExperimentOutlined,
  DatabaseOutlined,
  BarChartOutlined,
  CheckCircleOutlined,
  QuestionCircleOutlined,
  RocketOutlined,
  ApiOutlined,
  CodeOutlined,
  CloudOutlined,
  SettingOutlined,
  FundOutlined,
  LineChartOutlined,
  ProjectOutlined,
  BulbOutlined,
  DeploymentUnitOutlined,
} from '@ant-design/icons';

// 图标映射表
const ICON_MAP: Record<string, React.ReactNode> = {
  // Training
  'fire': <FireOutlined />,
  'thunderbolt': <ThunderboltOutlined />,
  'rocket': <RocketOutlined />,

  // Testing
  'dashboard': <DashboardOutlined />,
  'experiment': <ExperimentOutlined />,
  'fund': <FundOutlined />,

  // Data
  'database': <DatabaseOutlined />,
  'cloud': <CloudOutlined />,
  'api': <ApiOutlined />,

  // Analysis
  'bar-chart': <BarChartOutlined />,
  'line-chart': <LineChartOutlined />,
  'project': <ProjectOutlined />,

  // General
  'check-circle': <CheckCircleOutlined />,
  'code': <CodeOutlined />,
  'setting': <SettingOutlined />,
  'bulb': <BulbOutlined />,
  'deployment-unit': <DeploymentUnitOutlined />,

  // Default
  'question': <QuestionCircleOutlined />,
};

interface StepIconProps {
  iconKey?: string;
  style?: React.CSSProperties;
  className?: string;
}

export const StepIcon: React.FC<StepIconProps> = ({ iconKey, style, className }) => {
  // 如果iconKey为空或未找到，使用默认图标
  const IconComponent = iconKey && ICON_MAP[iconKey]
    ? ICON_MAP[iconKey]
    : ICON_MAP['question'];

  return (
    <span style={style} className={className}>
      {IconComponent}
    </span>
  );
};

// 获取图标React节点
export const getStepIcon = (iconKey?: string): React.ReactNode => {
  if (!iconKey) return ICON_MAP['question'];
  return ICON_MAP[iconKey] || ICON_MAP['question'];
};

// 检查图标是否存在
export const hasIcon = (iconKey?: string): boolean => {
  if (!iconKey) return false;
  return iconKey in ICON_MAP;
};

// 获取所有可用图标
export const getAvailableIcons = (): string[] => {
  return Object.keys(ICON_MAP).filter(key => key !== 'question');
};

export default StepIcon;

/**
 * AnalysisCard Component
 * 分析卡片组件 - 与HTML demo样式一致
 */

import React from 'react';

interface AnalysisCardProps {
  title: string;
  content: string;
  metric?: string;
  type?: 'default' | 'success' | 'warning' | 'error';
  icon?: string;
  className?: string;
}

export const AnalysisCard: React.FC<AnalysisCardProps> = ({
  title,
  content,
  metric,
  type = 'default',
  icon,
  className = '',
}) => {
  return (
    <div className={`cogni-analysis-card ${type} ${className}`}>
      <div className="analysis-card-title">
        {icon && <span>{icon}</span>} {title}
      </div>
      <div className="analysis-card-content">{content}</div>
      {metric && (
        <div className="cogni-analysis-metric">{metric}</div>
      )}
    </div>
  );
};

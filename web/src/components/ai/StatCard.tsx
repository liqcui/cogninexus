/**
 * StatCard Component
 * 统计卡片组件 - 与HTML demo样式一致
 */

import React from 'react';

interface StatCardProps {
  value: string | number;
  label: string;
  trend?: string;
  type?: 'default' | 'success' | 'warning' | 'error';
  className?: string;
}

export const StatCard: React.FC<StatCardProps> = ({
  value,
  label,
  trend,
  type = 'default',
  className = '',
}) => {
  const getTrendClass = () => {
    if (!trend) return '';
    return trend.includes('↑') || trend.includes('+') ? 'up' : 'down';
  };

  return (
    <div className={`cogni-stat-card ${type} ${className}`}>
      <div className="cogni-stat-value">{value}</div>
      <div className="cogni-stat-label">{label}</div>
      {trend && (
        <div className={`cogni-stat-trend ${getTrendClass()}`}>
          {trend}
        </div>
      )}
    </div>
  );
};

/**
 * SuggestionItem Component
 * 优化建议组件 - 与HTML demo样式一致
 */

import React from 'react';

interface SuggestionItemProps {
  title: string;
  description: string;
  priority: 'high' | 'medium' | 'low';
  impact?: string;
  currentConfig?: Record<string, any>;
  suggestedConfig?: Record<string, any>;
  complexity?: 'EASY' | 'MEDIUM' | 'HARD';
  className?: string;
}

export const SuggestionItem: React.FC<SuggestionItemProps> = ({
  title,
  description,
  priority,
  impact,
  currentConfig,
  suggestedConfig,
  complexity,
  className = '',
}) => {
  const getBadgeClass = (value: string) => {
    const lower = value.toLowerCase();
    if (lower === 'easy') return 'success';
    if (lower === 'medium') return 'warning';
    if (lower === 'hard') return 'error';
    return 'info';
  };

  return (
    <div className={`cogni-suggestion-item ${className}`}>
      <div className="cogni-suggestion-header">
        <span className="cogni-suggestion-title">{title}</span>
        <span className={`cogni-suggestion-priority ${priority}`}>
          {priority.toUpperCase()}
        </span>
      </div>

      <div className="suggestion-description">
        {description}

        {currentConfig && (
          <div style={{ marginTop: 12 }}>
            <strong>当前配置:</strong>{' '}
            {typeof currentConfig === 'object'
              ? JSON.stringify(currentConfig)
              : String(currentConfig)}
          </div>
        )}

        {suggestedConfig && (
          <div style={{ marginTop: 8 }}>
            <strong>建议配置:</strong>{' '}
            {typeof suggestedConfig === 'object'
              ? JSON.stringify(suggestedConfig)
              : String(suggestedConfig)}
          </div>
        )}

        {complexity && (
          <div style={{ marginTop: 8 }}>
            <strong>实施复杂度:</strong>{' '}
            <span className={`cogni-badge ${getBadgeClass(complexity)}`}>
              {complexity}
            </span>
          </div>
        )}
      </div>

      {impact && (
        <div className="suggestion-impact">{impact}</div>
      )}
    </div>
  );
};

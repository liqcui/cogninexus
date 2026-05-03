/**
 * ExamplePrompts Component
 * 示例提示词组件 - 与HTML demo样式一致
 */

import React from 'react';

export interface ExamplePrompt {
  title: string;
  content: string;
  icon: string;
}

interface ExamplePromptsProps {
  prompts: ExamplePrompt[];
  onSelect: (content: string) => void;
  className?: string;
}

export const ExamplePrompts: React.FC<ExamplePromptsProps> = ({
  prompts,
  onSelect,
  className = '',
}) => {
  return (
    <div
      className={className}
      style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
        gap: 16,
        marginTop: 16,
      }}
    >
      {prompts.map((prompt, index) => (
        <div
          key={index}
          className="cogni-example-prompt"
          onClick={() => onSelect(prompt.content)}
        >
          <div className="cogni-example-prompt-title">
            {prompt.icon} {prompt.title}
          </div>
          <div className="cogni-example-prompt-content">
            {prompt.content}
          </div>
        </div>
      ))}
    </div>
  );
};

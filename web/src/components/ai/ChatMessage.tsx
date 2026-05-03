/**
 * ChatMessage Component
 * 聊天消息组件 - 与HTML demo样式一致
 */

import React from 'react';

interface ChatMessageProps {
  role: 'user' | 'ai' | 'assistant';
  content: string;
  timestamp: string;
  className?: string;
}

export const ChatMessage: React.FC<ChatMessageProps> = ({
  role,
  content,
  timestamp,
  className = '',
}) => {
  const displayRole = role === 'assistant' ? 'ai' : role;

  return (
    <div className={`cogni-chat-message ${displayRole} ${className}`}>
      <div className={`cogni-chat-avatar ${displayRole}`}>
        {displayRole === 'user' ? '👤' : '🤖'}
      </div>
      <div>
        <div className="cogni-chat-bubble">{content}</div>
        <div className="chat-time">{timestamp}</div>
      </div>
    </div>
  );
};

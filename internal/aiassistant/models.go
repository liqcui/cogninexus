package aiassistant

import (
	"time"
)

// Conversation 对话记录
type Conversation struct {
	ID        int       `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	SessionID string    `json:"session_id" db:"session_id"`
	Role      string    `json:"role" db:"role"` // user, assistant
	Content   string    `json:"content" db:"content"`
	Metadata  string    `json:"metadata,omitempty" db:"metadata"` // JSON metadata
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Message   string              `json:"message" binding:"required"`
	SessionID string              `json:"session_id"`
	History   []ConversationEntry `json:"history"`
}

// ConversationEntry 对话条目
type ConversationEntry struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	Reply     string `json:"reply"`
	SessionID string `json:"session_id"`
}

// GetHistoryRequest 获取历史记录请求
type GetHistoryRequest struct {
	SessionID string `form:"session_id"`
	Limit     int    `form:"limit"`
}

// HotTopic 热门话题
type HotTopic struct {
	Topic       string `json:"topic"`
	Count       int    `json:"count"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

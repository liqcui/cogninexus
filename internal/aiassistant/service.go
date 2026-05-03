package aiassistant

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/errors"
)

// Service AI助手服务
type Service struct {
	db       *database.DB
	aiClient AIClient
}

// AIClient interface for AI model integration
type AIClient interface {
	SimpleChat(ctx context.Context, userMessage, systemPrompt, model string) (string, error)
}

// NewService 创建AI助手服务
func NewService(db *database.DB, aiClient AIClient) *Service {
	return &Service{
		db:       db,
		aiClient: aiClient,
	}
}

// Chat 处理聊天请求
func (s *Service) Chat(ctx context.Context, userID string, req *ChatRequest) (*ChatResponse, error) {
	// 生成或使用session ID
	sessionID := req.SessionID
	if sessionID == "" {
		sessionID = uuid.New().String()
	}

	// 保存用户消息
	if err := s.saveMessage(ctx, userID, sessionID, "user", req.Message); err != nil {
		return nil, err
	}

	// 生成AI响应
	// TODO: 集成实际的AI模型（如OpenAI, Claude等）
	reply := s.generateReply(req.Message, req.History)

	// 保存AI响应
	if err := s.saveMessage(ctx, userID, sessionID, "assistant", reply); err != nil {
		return nil, err
	}

	return &ChatResponse{
		Reply:     reply,
		SessionID: sessionID,
	}, nil
}

// GetHistory 获取对话历史
func (s *Service) GetHistory(ctx context.Context, userID string, req *GetHistoryRequest) ([]*Conversation, error) {
	limit := req.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	query := `
		SELECT id, user_id, session_id, role, content, metadata, created_at
		FROM ai_assistant_conversations
		WHERE user_id = $1
	`
	args := []interface{}{userID}

	if req.SessionID != "" {
		query += ` AND session_id = $2`
		args = append(args, req.SessionID)
	}

	query += ` ORDER BY created_at DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1)
	args = append(args, limit)

	var conversations []*Conversation
	if err := s.db.Select(&conversations, query, args...); err != nil {
		return nil, errors.NewDatabaseError("failed to get conversation history", err)
	}

	// 反转顺序，使其按时间升序
	for i, j := 0, len(conversations)-1; i < j; i, j = i+1, j-1 {
		conversations[i], conversations[j] = conversations[j], conversations[i]
	}

	return conversations, nil
}

// GetHotTopics 获取热门话题
func (s *Service) GetHotTopics(ctx context.Context, limit int) ([]*HotTopic, error) {
	if limit <= 0 || limit > 20 {
		limit = 5
	}

	// TODO: 基于对话内容分析热门话题
	// 这里返回模拟数据
	topics := []*HotTopic{
		{
			Topic:       "如何优化工作流性能",
			Count:       156,
			Category:    "工作流",
			Description: "学习如何提升工作流执行效率",
		},
		{
			Topic:       "GPU资源分配策略",
			Count:       142,
			Category:    "资源管理",
			Description: "了解GPU资源的最佳分配方式",
		},
		{
			Topic:       "模型训练最佳实践",
			Count:       128,
			Category:    "AI/ML",
			Description: "掌握模型训练的技巧和方法",
		},
		{
			Topic:       "成本优化建议",
			Count:       95,
			Category:    "成本管理",
			Description: "降低云资源使用成本的方法",
		},
		{
			Topic:       "监控告警配置",
			Count:       87,
			Category:    "监控",
			Description: "设置有效的监控告警规则",
		},
	}

	if limit < len(topics) {
		return topics[:limit], nil
	}

	return topics, nil
}

// DeleteSession 删除会话
func (s *Service) DeleteSession(ctx context.Context, userID, sessionID string) error {
	query := `
		DELETE FROM ai_assistant_conversations
		WHERE user_id = $1 AND session_id = $2
	`

	result, err := s.db.Exec(query, userID, sessionID)
	if err != nil {
		return errors.NewDatabaseError("failed to delete session", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.NewNotFoundError("session not found")
	}

	return nil
}

// saveMessage 保存消息到数据库
func (s *Service) saveMessage(ctx context.Context, userID, sessionID, role, content string) error {
	query := `
		INSERT INTO ai_assistant_conversations (user_id, session_id, role, content, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := s.db.Exec(query, userID, sessionID, role, content, time.Now())
	if err != nil {
		return errors.NewDatabaseError("failed to save message", err)
	}

	return nil
}

// generateReply 生成AI回复
func (s *Service) generateReply(message string, history []ConversationEntry) string {
	// Use AI client if available
	if s.aiClient != nil {
		systemPrompt := `你是CogniNexus AI助手，一个专业的GPU资源管理和AI工作流编排平台助手。
你的职责是帮助用户了解和使用以下功能：
- 工作流管理：创建和管理AI工作流，支持DAG结构
- GPU资源调度：分配和管理GPU资源
- 成本优化：分析使用情况，提供优化建议
- 监控告警：配置告警规则，实时监控系统状态
- 报告生成：创建和调度自动化报告
请用简洁、专业的语言回答用户问题。`

		// Use Claude as default model (or OpenAI if Claude not available)
		model := "claude-3-sonnet-20240229" // or "gpt-4"

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		reply, err := s.aiClient.SimpleChat(ctx, message, systemPrompt, model)
		if err == nil && reply != "" {
			return reply
		}
		// Fall back to keyword matching if AI fails
	}

	// Fallback: 简单的关键词匹配
	keywords := map[string]string{
		"工作流":  "CogniNexus支持创建和管理复杂的AI工作流。您可以使用我们的可视化编辑器来设计工作流，支持DAG（有向无环图）结构，可以并行执行多个任务。",
		"GPU":  "我们的平台提供灵活的GPU资源管理。您可以按需分配GPU资源，支持多种GPU类型（NVIDIA A100, V100等），并提供实时监控和使用统计。",
		"监控":  "平台内置了全面的监控系统，支持自定义告警规则。您可以监控GPU使用率、温度、内存占用等指标，并通过邮件、Webhook等方式接收告警通知。",
		"成本":  "我们提供详细的成本分析和优化建议。系统会分析您的资源使用情况，识别潜在的成本节省机会，帮助您更高效地使用云资源。",
		"报告":  "报告中心提供多种预定义模板，支持自定义报告。您可以生成PDF、HTML等格式的报告，并设置定时任务自动生成和发送报告。",
		"模型":  "平台集成了多个主流AI模型提供商（OpenAI、Anthropic、Meta等）。您可以在工作流中使用这些模型，我们提供统一的API接口和调用统计。",
	}

	for keyword, response := range keywords {
		if contains(message, keyword) {
			return response
		}
	}

	return "感谢您的提问！我是CogniNexus AI助手，可以帮助您了解工作流管理、GPU资源调度、成本优化、监控告警等功能。请告诉我您想了解哪方面的内容？"
}

// contains 检查字符串是否包含子串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && (s[0:len(substr)] == substr || contains(s[1:], substr)))
}

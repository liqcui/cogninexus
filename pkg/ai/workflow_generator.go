package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// WorkflowGenerator AI工作流生成器
type WorkflowGenerator struct {
	llmClient LLMClient
}

// NewWorkflowGenerator 创建工作流生成器
func NewWorkflowGenerator(llmClient LLMClient) *WorkflowGenerator {
	return &WorkflowGenerator{
		llmClient: llmClient,
	}
}

// GenerateTemplateRequest 生成模板请求
type GenerateTemplateRequest struct {
	UserInput       string                 `json:"user_input"`        // 用户自然语言输入
	TemplateType    string                 `json:"template_type"`     // benchmark, training, inference, stability
	Constraints     map[string]interface{} `json:"constraints"`       // 约束条件
	ExistingContext *ConversationContext   `json:"existing_context"`  // 已有对话上下文
}

// GenerateTemplateResponse 生成模板响应
type GenerateTemplateResponse struct {
	TemplateName    string                 `json:"template_name"`
	Category        string                 `json:"category"`
	Description     string                 `json:"description"`
	Parameters      []AIParameterDef       `json:"parameters"`
	WorkflowSteps   []AIWorkflowStep       `json:"workflow_steps"`
	TestCases       []AITestCase           `json:"test_cases,omitempty"`       // 可选：测试用例
	Reasoning       string                 `json:"reasoning"`                   // AI的推理过程
	Suggestions     []string               `json:"suggestions"`                 // 优化建议
	YAMLTemplate    string                 `json:"yaml_template,omitempty"`     // 可选：生成的YAML模板
}

// AIParameterDef AI生成的参数定义
type AIParameterDef struct {
	Name         string      `json:"name"`
	DisplayName  string      `json:"display_name"`
	Type         string      `json:"type"`
	DefaultValue interface{} `json:"default_value"`
	Description  string      `json:"description"`
	Required     bool        `json:"required"`
	Min          *float64    `json:"min,omitempty"`
	Max          *float64    `json:"max,omitempty"`
	Options      []string    `json:"options,omitempty"`
}

// AIWorkflowStep AI生成的工作流步骤
type AIWorkflowStep struct {
	Name         string                 `json:"name"`
	Type         string                 `json:"type"`          // container, script, dag
	Image        string                 `json:"image,omitempty"`
	Command      []string               `json:"command,omitempty"`
	Args         []string               `json:"args,omitempty"`
	Dependencies []string               `json:"dependencies,omitempty"`
	Resources    map[string]interface{} `json:"resources,omitempty"`
}

// AITestCase AI生成的测试用例
type AITestCase struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
	Expected    string                 `json:"expected"`
}

// GenerateTemplate 生成工作流模板
func (g *WorkflowGenerator) GenerateTemplate(ctx context.Context, req *GenerateTemplateRequest) (*GenerateTemplateResponse, error) {
	// 构建提示词
	prompt := g.buildTemplateGenerationPrompt(req)

	// 调用LLM
	chatReq := &ChatRequest{
		Messages: []Message{
			{
				Role:    "system",
				Content: CreateSystemPrompt("workflow_creator"),
			},
		},
	}

	// 添加历史上下文
	if req.ExistingContext != nil {
		chatReq.Messages = append(chatReq.Messages, req.ExistingContext.Messages...)
	}

	// 添加当前请求
	chatReq.Messages = append(chatReq.Messages, Message{
		Role:    "user",
		Content: prompt,
	})

	response, err := g.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return nil, fmt.Errorf("LLM chat failed: %w", err)
	}

	// 解析LLM响应
	return g.parseTemplateResponse(response.Content)
}

// buildTemplateGenerationPrompt 构建模板生成提示词（简化版，减少生成时间）
func (g *WorkflowGenerator) buildTemplateGenerationPrompt(req *GenerateTemplateRequest) string {
	var sb strings.Builder

	sb.WriteString("Create a workflow template for: ")
	sb.WriteString(req.UserInput)
	sb.WriteString("\n\n")

	if req.TemplateType != "" {
		sb.WriteString(fmt.Sprintf("Type: %s\n\n", req.TemplateType))
	}

	sb.WriteString("IMPORTANT: Respond ONLY with valid JSON. No extra text.\n\n")
	sb.WriteString("Required format:\n")
	sb.WriteString("{\n")
	sb.WriteString("  \"template_name\": \"name\",\n")
	sb.WriteString("  \"category\": \"training\",\n")
	sb.WriteString("  \"description\": \"description\",\n")
	sb.WriteString("  \"parameters\": [],\n")
	sb.WriteString("  \"workflow_steps\": [],\n")
	sb.WriteString("  \"reasoning\": \"reason\",\n")
	sb.WriteString("  \"suggestions\": []\n")
	sb.WriteString("}\n\n")
	sb.WriteString("Rules:\n")
	sb.WriteString("- Use double quotes for strings\n")
	sb.WriteString("- No trailing commas\n")
	sb.WriteString("- category must be one of: training, inference, benchmark\n")
	sb.WriteString("- Keep all arrays simple\n")

	return sb.String()
}

// parseTemplateResponse 解析模板响应
func (g *WorkflowGenerator) parseTemplateResponse(content string) (*GenerateTemplateResponse, error) {
	// 提取JSON部分
	jsonContent := extractJSON(content)
	if jsonContent == "" {
		return nil, fmt.Errorf("no valid JSON found in response")
	}

	// 清理JSON：移除尾随逗号（LLM常见错误）
	jsonContent = cleanJSON(jsonContent)

	var response GenerateTemplateResponse
	if err := json.Unmarshal([]byte(jsonContent), &response); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %w", err)
	}

	return &response, nil
}

// GenerateWorkflowFromNL 从自然语言生成工作流
func (g *WorkflowGenerator) GenerateWorkflowFromNL(ctx context.Context, userInput string) (*GenerateTemplateResponse, error) {
	// 添加60秒超时控制
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	// 直接生成模板，跳过意图分析以减少LLM调用次数和总时间
	req := &GenerateTemplateRequest{
		UserInput:    userInput,
		TemplateType: "training", // 默认为训练类型
	}

	response, err := g.GenerateTemplate(ctx, req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("workflow generation timeout after 60 seconds")
		}
		return nil, err
	}

	return response, nil
}

// IntentAnalysis 意图分析结果
type IntentAnalysis struct {
	TemplateType string                 `json:"template_type"`
	Action       string                 `json:"action"` // create_template, run_test, analyze_results
	Constraints  map[string]interface{} `json:"constraints"`
	Confidence   float64                `json:"confidence"`
}

// analyzeIntent 分析用户意图
func (g *WorkflowGenerator) analyzeIntent(ctx context.Context, userInput string) (*IntentAnalysis, error) {
	prompt := fmt.Sprintf(`Analyze the following user input and determine their intent:

User Input: %s

Please identify:
1. Template type (benchmark, training, inference, stability, or custom)
2. Action (create_template, run_test, analyze_results, optimize_config)
3. Any constraints or specific requirements
4. Confidence level (0.0-1.0)

Respond in JSON format:
{
  "template_type": "...",
  "action": "...",
  "constraints": {...},
  "confidence": 0.0
}`, userInput)

	chatReq := &ChatRequest{
		Messages: []Message{
			{
				Role:    "system",
				Content: "You are an expert at understanding user intent for GPU performance testing and AI workload management.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	response, err := g.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return nil, err
	}

	jsonContent := extractJSON(response.Content)
	var intent IntentAnalysis
	if err := json.Unmarshal([]byte(jsonContent), &intent); err != nil {
		return nil, fmt.Errorf("failed to parse intent: %w", err)
	}

	return &intent, nil
}

// InteractiveTemplateBuilder 交互式模板构建器
type InteractiveTemplateBuilder struct {
	generator *WorkflowGenerator
	context   *ConversationContext
}

// NewInteractiveTemplateBuilder 创建交互式构建器
func NewInteractiveTemplateBuilder(llmClient LLMClient, sessionID string) *InteractiveTemplateBuilder {
	return &InteractiveTemplateBuilder{
		generator: NewWorkflowGenerator(llmClient),
		context:   NewConversationContext(sessionID),
	}
}

// ProcessUserInput 处理用户输入
func (b *InteractiveTemplateBuilder) ProcessUserInput(ctx context.Context, userInput string) (string, error) {
	// 添加用户消息到上下文
	b.context.AddMessage("user", userInput)

	// 根据当前步骤处理
	if b.context.CurrentStep == "" {
		// 初始步骤：分析意图
		intent, err := b.generator.analyzeIntent(ctx, userInput)
		if err != nil {
			return "", err
		}

		b.context.UserIntent = intent.Action
		b.context.CurrentStep = "gather_requirements"
		b.context.CollectedData["intent"] = intent

		// 生成下一步问题
		return b.generateNextQuestion(ctx)
	}

	// 收集参数
	return b.continueGatheringRequirements(ctx, userInput)
}

// generateNextQuestion 生成下一个问题
func (b *InteractiveTemplateBuilder) generateNextQuestion(ctx context.Context) (string, error) {
	prompt := fmt.Sprintf(`Based on the conversation history and current step (%s), generate the next question to ask the user.

Current intent: %s
Collected data: %v

Generate a helpful, specific question to gather the required information.`,
		b.context.CurrentStep,
		b.context.UserIntent,
		b.context.CollectedData)

	chatReq := &ChatRequest{
		Messages: append([]Message{
			{
				Role:    "system",
				Content: CreateSystemPrompt("workflow_creator"),
			},
		}, append(b.context.Messages, Message{
			Role:    "user",
			Content: prompt,
		})...),
	}

	response, err := b.generator.llmClient.Chat(ctx, chatReq)
	if err != nil {
		return "", err
	}

	// 添加助手响应到上下文
	b.context.AddMessage("assistant", response.Content)

	return response.Content, nil
}

// continueGatheringRequirements 继续收集需求
func (b *InteractiveTemplateBuilder) continueGatheringRequirements(ctx context.Context, userInput string) (string, error) {
	// 检查是否收集完成
	if strings.Contains(strings.ToLower(userInput), "finish") ||
	   strings.Contains(strings.ToLower(userInput), "generate") ||
	   strings.Contains(strings.ToLower(userInput), "create") {
		// 生成最终模板
		return b.generateFinalTemplate(ctx)
	}

	// 继续收集
	return b.generateNextQuestion(ctx)
}

// generateFinalTemplate 生成最终模板
func (b *InteractiveTemplateBuilder) generateFinalTemplate(ctx context.Context) (string, error) {
	// 总结所有收集的信息
	summary := b.summarizeCollectedData()

	req := &GenerateTemplateRequest{
		UserInput:       summary,
		ExistingContext: b.context,
	}

	if intent, ok := b.context.CollectedData["intent"].(*IntentAnalysis); ok {
		req.TemplateType = intent.TemplateType
		req.Constraints = intent.Constraints
	}

	response, err := b.generator.GenerateTemplate(ctx, req)
	if err != nil {
		return "", err
	}

	// 格式化响应
	result := fmt.Sprintf("Template generated successfully!\n\n")
	result += fmt.Sprintf("Name: %s\n", response.TemplateName)
	result += fmt.Sprintf("Category: %s\n", response.Category)
	result += fmt.Sprintf("Description: %s\n\n", response.Description)
	result += fmt.Sprintf("Parameters: %d\n", len(response.Parameters))
	result += fmt.Sprintf("Workflow Steps: %d\n", len(response.WorkflowSteps))
	result += fmt.Sprintf("Test Cases: %d\n\n", len(response.TestCases))
	result += fmt.Sprintf("Reasoning:\n%s\n\n", response.Reasoning)

	if len(response.Suggestions) > 0 {
		result += "Suggestions:\n"
		for i, suggestion := range response.Suggestions {
			result += fmt.Sprintf("%d. %s\n", i+1, suggestion)
		}
	}

	return result, nil
}

// summarizeCollectedData 总结收集的数据
func (b *InteractiveTemplateBuilder) summarizeCollectedData() string {
	var sb strings.Builder
	sb.WriteString("Based on our conversation:\n\n")

	for key, value := range b.context.CollectedData {
		sb.WriteString(fmt.Sprintf("%s: %v\n", key, value))
	}

	return sb.String()
}

// extractJSON 从文本中提取JSON
func extractJSON(text string) string {
	// 查找JSON代码块
	if start := strings.Index(text, "```json"); start != -1 {
		start += 7
		if end := strings.Index(text[start:], "```"); end != -1 {
			return strings.TrimSpace(text[start : start+end])
		}
	}

	// 查找裸JSON
	if start := strings.Index(text, "{"); start != -1 {
		if end := strings.LastIndex(text, "}"); end != -1 {
			return text[start : end+1]
		}
	}

	return ""
}

// cleanJSON 清理JSON字符串，移除常见的LLM生成错误
func cleanJSON(jsonStr string) string {
	// 移除数组或对象中的尾随逗号
	// 例如: [1, 2, 3,] -> [1, 2, 3]
	// 例如: {"a": 1, "b": 2,} -> {"a": 1, "b": 2}

	var result strings.Builder
	runes := []rune(jsonStr)

	for i := 0; i < len(runes); i++ {
		ch := runes[i]

		// 如果是逗号，检查后面是否直接跟着 ] 或 }
		if ch == ',' {
			// 跳过空白字符
			j := i + 1
			for j < len(runes) && (runes[j] == ' ' || runes[j] == '\n' || runes[j] == '\r' || runes[j] == '\t') {
				j++
			}

			// 如果逗号后面是 ] 或 }，跳过这个逗号
			if j < len(runes) && (runes[j] == ']' || runes[j] == '}') {
				continue
			}
		}

		result.WriteRune(ch)
	}

	return result.String()
}

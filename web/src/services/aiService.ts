/**
 * AI Service
 * AI功能API服务
 */

import request from '@/utils/request';
import type {
  GenerateTemplateRequest,
  GenerateTemplateResponse,
  StartInteractiveSessionRequest,
  InteractiveSessionResponse,
  ContinueInteractiveSessionRequest,
  ContinueInteractiveSessionResponse,
  AnalyzeTestResultsRequest,
  AIOptimizationSuggestion,
  OptimizeParametersRequest,
  OptimizeParametersResponse,
  AskAIRequest,
  AskAIResponse,
  ChatRequest,
  ChatResponse,
} from '@/types/ai';

const AI_API_BASE = '/api/v1/ai';

/**
 * Generate workflow template from natural language
 * 从自然语言生成工作流模板
 */
export async function generateTemplateFromNL(
  data: GenerateTemplateRequest
): Promise<GenerateTemplateResponse> {
  return request(`${AI_API_BASE}/generate-template`, {
    method: 'POST',
    data,
  });
}

/**
 * Start interactive template creation session
 * 启动交互式模板创建会话
 */
export async function startInteractiveSession(
  data: StartInteractiveSessionRequest
): Promise<InteractiveSessionResponse> {
  return request(`${AI_API_BASE}/interactive/start`, {
    method: 'POST',
    data,
  });
}

/**
 * Continue interactive template creation session
 * 继续交互式模板创建会话
 */
export async function continueInteractiveSession(
  data: ContinueInteractiveSessionRequest
): Promise<ContinueInteractiveSessionResponse> {
  return request(`${AI_API_BASE}/interactive/continue`, {
    method: 'POST',
    data,
  });
}

/**
 * AI analyze test results
 * AI分析测试结果
 */
export async function analyzeTestResultsWithAI(
  data: AnalyzeTestResultsRequest
): Promise<AIOptimizationSuggestion> {
  return request(`${AI_API_BASE}/analyze-results`, {
    method: 'POST',
    data,
  });
}

/**
 * AI optimize parameters
 * AI优化参数
 */
export async function optimizeParameters(
  data: OptimizeParametersRequest
): Promise<OptimizeParametersResponse> {
  return request(`${AI_API_BASE}/optimize-parameters`, {
    method: 'POST',
    data,
  });
}

/**
 * Ask AI about test results
 * 询问AI关于测试结果
 */
export async function askAI(data: AskAIRequest): Promise<AskAIResponse> {
  return request(`${AI_API_BASE}/ask`, {
    method: 'POST',
    data,
  });
}

/**
 * Chat with AI
 * 与AI聊天
 */
export async function chat(data: ChatRequest): Promise<ChatResponse> {
  return request(`${AI_API_BASE}/chat`, {
    method: 'POST',
    data,
  });
}

/**
 * Stream chat with AI (using EventSource for SSE)
 * 流式聊天
 */
export function streamChat(
  data: ChatRequest,
  onMessage: (chunk: string) => void,
  onError?: (error: Error) => void,
  onComplete?: () => void
): EventSource {
  const url = `${AI_API_BASE}/chat`;

  // Create a POST request with streaming
  const eventSource = new EventSource(url);

  eventSource.onmessage = (event) => {
    if (event.data === '[DONE]') {
      eventSource.close();
      onComplete?.();
      return;
    }

    try {
      const chunk = JSON.parse(event.data);
      onMessage(chunk.content || chunk);
    } catch (error) {
      onMessage(event.data);
    }
  };

  eventSource.onerror = (error) => {
    eventSource.close();
    onError?.(error as Error);
  };

  return eventSource;
}

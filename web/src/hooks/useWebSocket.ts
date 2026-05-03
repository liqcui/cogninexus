'use client';

import { useEffect, useRef, useState, useCallback } from 'react';
import { useAuth } from '@/contexts/AuthContext';

export interface WebSocketOptions {
  onOpen?: (event: Event) => void;
  onMessage?: (event: MessageEvent) => void;
  onError?: (event: Event) => void;
  onClose?: (event: CloseEvent) => void;
  reconnectInterval?: number;
  maxReconnectAttempts?: number;
  shouldReconnect?: boolean;
}

export interface WebSocketHookReturn {
  sendMessage: (message: any) => void;
  lastMessage: MessageEvent | null;
  readyState: number;
  isConnected: boolean;
  reconnect: () => void;
}

const WS_BASE_URL = process.env.NEXT_PUBLIC_WS_URL ||
  (typeof window !== 'undefined' && window.location.protocol === 'https:'
    ? 'wss://localhost:8081'
    : 'ws://localhost:8081');

export const useWebSocket = (
  url: string,
  options: WebSocketOptions = {}
): WebSocketHookReturn => {
  const {
    onOpen,
    onMessage,
    onError,
    onClose,
    reconnectInterval = 5000,
    maxReconnectAttempts = 10,
    shouldReconnect = true,
  } = options;

  const { token } = useAuth();
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const reconnectAttemptsRef = useRef(0);
  const [lastMessage, setLastMessage] = useState<MessageEvent | null>(null);
  const [readyState, setReadyState] = useState<number>(WebSocket.CONNECTING);
  const [isConnected, setIsConnected] = useState(false);

  // Build full URL with auth token
  const getWebSocketUrl = useCallback(() => {
    const fullUrl = url.startsWith('ws') ? url : `${WS_BASE_URL}${url}`;

    // Don't add token to URL in query params for security
    // Instead, we'll send it in the first message after connection
    return fullUrl;
  }, [url]);

  // Send authentication message
  const sendAuthMessage = useCallback((ws: WebSocket) => {
    if (token && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'auth',
        token: token,
      }));
    }
  }, [token]);

  // Connect to WebSocket
  const connect = useCallback(() => {
    if (!token) {
      console.warn('No auth token available for WebSocket connection');
      return;
    }

    try {
      const wsUrl = getWebSocketUrl();
      const ws = new WebSocket(wsUrl);

      ws.onopen = (event) => {
        console.log('WebSocket connected:', wsUrl);
        setReadyState(WebSocket.OPEN);
        setIsConnected(true);
        reconnectAttemptsRef.current = 0;

        // Send auth token after connection
        sendAuthMessage(ws);

        if (onOpen) {
          onOpen(event);
        }
      };

      ws.onmessage = (event) => {
        setLastMessage(event);

        if (onMessage) {
          onMessage(event);
        }
      };

      ws.onerror = (event) => {
        console.error('WebSocket error:', event);

        if (onError) {
          onError(event);
        }
      };

      ws.onclose = (event) => {
        console.log('WebSocket closed:', event.code, event.reason);
        setReadyState(WebSocket.CLOSED);
        setIsConnected(false);
        wsRef.current = null;

        if (onClose) {
          onClose(event);
        }

        // Attempt to reconnect
        if (
          shouldReconnect &&
          reconnectAttemptsRef.current < maxReconnectAttempts &&
          event.code !== 1000 // Normal closure
        ) {
          const backoffDelay = Math.min(
            reconnectInterval * Math.pow(2, reconnectAttemptsRef.current),
            30000 // Max 30 seconds
          );

          console.log(
            `Reconnecting in ${backoffDelay}ms (attempt ${reconnectAttemptsRef.current + 1}/${maxReconnectAttempts})...`
          );

          reconnectTimeoutRef.current = setTimeout(() => {
            reconnectAttemptsRef.current += 1;
            connect();
          }, backoffDelay);
        }
      };

      wsRef.current = ws;
    } catch (error) {
      console.error('Failed to create WebSocket connection:', error);
    }
  }, [
    token,
    getWebSocketUrl,
    sendAuthMessage,
    onOpen,
    onMessage,
    onError,
    onClose,
    shouldReconnect,
    maxReconnectAttempts,
    reconnectInterval,
  ]);

  // Send message
  const sendMessage = useCallback((message: any) => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      const payload = typeof message === 'string' ? message : JSON.stringify(message);
      wsRef.current.send(payload);
    } else {
      console.warn('WebSocket is not connected. Message not sent:', message);
    }
  }, []);

  // Manual reconnect
  const reconnect = useCallback(() => {
    if (wsRef.current) {
      wsRef.current.close();
    }
    reconnectAttemptsRef.current = 0;
    connect();
  }, [connect]);

  // Connect on mount and when token changes
  useEffect(() => {
    if (token) {
      connect();
    }

    // Cleanup on unmount
    return () => {
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      if (wsRef.current) {
        wsRef.current.close(1000, 'Component unmounted');
      }
    };
  }, [token, connect]);

  // Send periodic ping to keep connection alive
  useEffect(() => {
    if (!isConnected) return;

    const pingInterval = setInterval(() => {
      sendMessage({ type: 'ping' });
    }, 30000); // Every 30 seconds

    return () => clearInterval(pingInterval);
  }, [isConnected, sendMessage]);

  return {
    sendMessage,
    lastMessage,
    readyState,
    isConnected,
    reconnect,
  };
};

// Workflow-specific WebSocket hook
export const useWorkflowWebSocket = (workflowId: string | undefined) => {
  const [workflowState, setWorkflowState] = useState<any>(null);
  const [events, setEvents] = useState<any[]>([]);

  const { sendMessage, lastMessage, readyState, isConnected, reconnect } = useWebSocket(
    workflowId ? `/api/v2/ws/workflows/${workflowId}` : '',
    {
      onMessage: (event) => {
        try {
          const message = JSON.parse(event.data);

          // Add to events log
          setEvents((prev) => [...prev, message]);

          // Handle different event types
          switch (message.type) {
            case 'initial_state':
              setWorkflowState(message.data);
              break;

            case 'workflow_started':
            case 'workflow_running':
            case 'workflow_success':
            case 'workflow_failed':
              setWorkflowState((prev: any) => ({
                ...prev,
                workflow: {
                  ...prev?.workflow,
                  ...message.data,
                },
              }));
              break;

            case 'step_started':
            case 'step_completed':
            case 'step_failed':
              setWorkflowState((prev: any) => {
                if (!prev?.steps) return prev;

                const stepId = message.data.step_id;
                const updatedSteps = prev.steps.map((step: any) =>
                  step.id === stepId ? { ...step, ...message.data } : step
                );

                return {
                  ...prev,
                  steps: updatedSteps,
                };
              });
              break;

            case 'status_update':
            case 'phase_update':
              setWorkflowState((prev: any) => ({
                ...prev,
                workflow: {
                  ...prev?.workflow,
                  status: message.data.new_status || prev?.workflow?.status,
                  phase: message.data.new_phase || prev?.workflow?.phase,
                },
              }));
              break;

            default:
              console.log('Unknown message type:', message.type);
          }
        } catch (error) {
          console.error('Failed to parse WebSocket message:', error);
        }
      },
      shouldReconnect: true,
      maxReconnectAttempts: 10,
    }
  );

  return {
    workflowState,
    events,
    sendMessage,
    lastMessage,
    readyState,
    isConnected,
    reconnect,
  };
};

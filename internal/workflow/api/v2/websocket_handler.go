package v2

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"go.uber.org/zap"
)

// WebSocketHandler handles WebSocket connections for real-time updates
type WebSocketHandler struct {
	workflowRepo repositories.WorkflowRepository
	stepRepo     repositories.StepRepository
	hub          *WebSocketHub
	logger       *zap.Logger
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(
	workflowRepo repositories.WorkflowRepository,
	stepRepo repositories.StepRepository,
	logger *zap.Logger,
) *WebSocketHandler {
	hub := NewWebSocketHub(logger)
	go hub.Run()

	return &WebSocketHandler{
		workflowRepo: workflowRepo,
		stepRepo:     stepRepo,
		hub:          hub,
		logger:       logger,
	}
}

// WebSocket upgrader configuration
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// TODO: In production, validate origin properly
		return true
	},
}

// HandleWorkflowConnection handles WebSocket connection for a specific workflow
// GET /api/v2/ws/workflows/:id
func (h *WebSocketHandler) HandleWorkflowConnection(c *gin.Context) {
	workflowIDStr := c.Param("id")
	workflowID, err := uuid.Parse(workflowIDStr)
	if err != nil {
		BadRequestResponse(c, fmt.Errorf("invalid workflow ID: %w", err))
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("Failed to upgrade to WebSocket", zap.Error(err))
		return
	}

	// Create client
	client := &WebSocketClient{
		id:         uuid.New().String(),
		conn:       conn,
		send:       make(chan []byte, 256),
		workflowID: workflowID,
		hub:        h.hub,
		logger:     h.logger,
	}

	// Register client
	h.hub.register <- client

	// Send initial workflow state
	go h.sendInitialState(client, workflowID)

	// Start client goroutines
	go client.writePump()
	go client.readPump()
}

// sendInitialState sends the current workflow state to the newly connected client
func (h *WebSocketHandler) sendInitialState(client *WebSocketClient, workflowID uuid.UUID) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get workflow
	workflow, err := h.workflowRepo.GetByID(ctx, workflowID)
	if err != nil {
		h.logger.Error("Failed to get workflow for initial state",
			zap.String("workflow_id", workflowID.String()),
			zap.Error(err),
		)
		return
	}

	// Get steps
	steps, err := h.stepRepo.GetByWorkflowID(ctx, workflowID)
	if err != nil {
		h.logger.Error("Failed to get steps for initial state",
			zap.String("workflow_id", workflowID.String()),
			zap.Error(err),
		)
		return
	}

	// Send initial state event
	event := WorkflowEvent{
		Type:       EventTypeInitialState,
		WorkflowID: workflowID.String(),
		Timestamp:  time.Now(),
		Data: map[string]interface{}{
			"workflow": workflow,
			"steps":    steps,
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		h.logger.Error("Failed to marshal initial state", zap.Error(err))
		return
	}

	select {
	case client.send <- data:
	default:
		h.logger.Warn("Client send buffer full, dropping initial state")
	}
}

// BroadcastWorkflowUpdate broadcasts a workflow update to all connected clients
func (h *WebSocketHandler) BroadcastWorkflowUpdate(workflowID uuid.UUID, eventType string, data interface{}) {
	event := WorkflowEvent{
		Type:       eventType,
		WorkflowID: workflowID.String(),
		Timestamp:  time.Now(),
		Data:       data,
	}

	eventData, err := json.Marshal(event)
	if err != nil {
		h.logger.Error("Failed to marshal workflow event", zap.Error(err))
		return
	}

	h.hub.broadcast <- &BroadcastMessage{
		workflowID: workflowID,
		data:       eventData,
	}
}

// WorkflowEvent represents a WebSocket event
type WorkflowEvent struct {
	Type       string      `json:"type"`
	WorkflowID string      `json:"workflow_id"`
	Timestamp  time.Time   `json:"timestamp"`
	Data       interface{} `json:"data"`
}

// Event types
const (
	EventTypeInitialState     = "initial_state"
	EventTypeWorkflowStarted  = "workflow_started"
	EventTypeWorkflowRunning  = "workflow_running"
	EventTypeWorkflowSuccess  = "workflow_success"
	EventTypeWorkflowFailed   = "workflow_failed"
	EventTypeStepStarted      = "step_started"
	EventTypeStepCompleted    = "step_completed"
	EventTypeStepFailed       = "step_failed"
	EventTypeStatusUpdate     = "status_update"
	EventTypePhaseUpdate      = "phase_update"
)

// WebSocketHub maintains active WebSocket connections and broadcasts messages
type WebSocketHub struct {
	// Registered clients by workflow ID
	clients map[uuid.UUID]map[*WebSocketClient]bool

	// Register requests from clients
	register chan *WebSocketClient

	// Unregister requests from clients
	unregister chan *WebSocketClient

	// Broadcast messages to clients
	broadcast chan *BroadcastMessage

	// Mutex for thread-safe access
	mu sync.RWMutex

	logger *zap.Logger
}

// BroadcastMessage represents a message to broadcast
type BroadcastMessage struct {
	workflowID uuid.UUID
	data       []byte
}

// NewWebSocketHub creates a new WebSocket hub
func NewWebSocketHub(logger *zap.Logger) *WebSocketHub {
	return &WebSocketHub{
		clients:    make(map[uuid.UUID]map[*WebSocketClient]bool),
		register:   make(chan *WebSocketClient),
		unregister: make(chan *WebSocketClient),
		broadcast:  make(chan *BroadcastMessage),
		logger:     logger,
	}
}

// Run starts the hub's main loop
func (h *WebSocketHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if h.clients[client.workflowID] == nil {
				h.clients[client.workflowID] = make(map[*WebSocketClient]bool)
			}
			h.clients[client.workflowID][client] = true
			h.mu.Unlock()

			h.logger.Info("WebSocket client registered",
				zap.String("client_id", client.id),
				zap.String("workflow_id", client.workflowID.String()),
			)

		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.clients[client.workflowID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.send)

					// Clean up empty workflow entries
					if len(clients) == 0 {
						delete(h.clients, client.workflowID)
					}
				}
			}
			h.mu.Unlock()

			h.logger.Info("WebSocket client unregistered",
				zap.String("client_id", client.id),
				zap.String("workflow_id", client.workflowID.String()),
			)

		case message := <-h.broadcast:
			h.mu.RLock()
			clients := h.clients[message.workflowID]
			h.mu.RUnlock()

			for client := range clients {
				select {
				case client.send <- message.data:
				default:
					// Client's send buffer is full, close it
					h.mu.Lock()
					close(client.send)
					delete(h.clients[message.workflowID], client)
					h.mu.Unlock()

					h.logger.Warn("WebSocket client send buffer full, closing connection",
						zap.String("client_id", client.id),
					)
				}
			}
		}
	}
}

// GetClientCount returns the number of connected clients for a workflow
func (h *WebSocketHub) GetClientCount(workflowID uuid.UUID) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[workflowID])
}

// GetTotalClientCount returns the total number of connected clients
func (h *WebSocketHub) GetTotalClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	total := 0
	for _, clients := range h.clients {
		total += len(clients)
	}
	return total
}

// WebSocketClient represents a WebSocket client connection
type WebSocketClient struct {
	id         string
	conn       *websocket.Conn
	send       chan []byte
	workflowID uuid.UUID
	hub        *WebSocketHub
	logger     *zap.Logger
}

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512
)

// readPump pumps messages from the WebSocket connection to the hub
func (c *WebSocketClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.logger.Error("WebSocket read error",
					zap.String("client_id", c.id),
					zap.Error(err),
				)
			}
			break
		}

		// Handle client messages if needed (e.g., ping/pong, subscribe to specific events)
		c.handleClientMessage(message)
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *WebSocketClient) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current WebSocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleClientMessage handles messages received from the client
func (c *WebSocketClient) handleClientMessage(message []byte) {
	// Parse message
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		c.logger.Warn("Failed to parse client message",
			zap.String("client_id", c.id),
			zap.Error(err),
		)
		return
	}

	// Handle different message types
	msgType, ok := msg["type"].(string)
	if !ok {
		return
	}

	switch msgType {
	case "ping":
		// Respond with pong
		pong := map[string]interface{}{
			"type":      "pong",
			"timestamp": time.Now(),
		}
		if data, err := json.Marshal(pong); err == nil {
			select {
			case c.send <- data:
			default:
			}
		}
	case "subscribe":
		// Handle subscription to specific event types (future enhancement)
		c.logger.Debug("Client subscribe request",
			zap.String("client_id", c.id),
			zap.Any("message", msg),
		)
	}
}

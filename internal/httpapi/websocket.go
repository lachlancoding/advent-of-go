package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/lachlancoding/advent-of-go/internal/solver"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// WebSocketHub manages WebSocket connections and broadcasting
type WebSocketHub struct {
	clients    map[*websocket.Conn]bool
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	broadcast  chan []byte
	mutex      sync.RWMutex
}

// NewWebSocketHub creates a new WebSocket hub
func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients:    make(map[*websocket.Conn]bool),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
		broadcast:  make(chan []byte),
	}
}

// Run starts the WebSocket hub
func (h *WebSocketHub) Run() {
	for {
		select {
		case conn := <-h.register:
			h.mutex.Lock()
			h.clients[conn] = true
			h.mutex.Unlock()
			log.Printf("WebSocket client connected. Total clients: %d", len(h.clients))

		case conn := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[conn]; ok {
				delete(h.clients, conn)
				conn.Close()
			}
			h.mutex.Unlock()
			log.Printf("WebSocket client disconnected. Total clients: %d", len(h.clients))

		case message := <-h.broadcast:
			h.mutex.RLock()
			for conn := range h.clients {
				err := conn.WriteMessage(websocket.TextMessage, message)
				if err != nil {
					log.Printf("Error writing to WebSocket: %v", err)
					conn.Close()
					delete(h.clients, conn)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// Broadcast sends a message to all connected clients
func (h *WebSocketHub) Broadcast(message interface{}) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling WebSocket message: %v", err)
		return
	}
	select {
	case h.broadcast <- data:
	default:
		log.Printf("WebSocket broadcast channel full, dropping message")
	}
}

// JobStatusMessage represents a job status update
type JobStatusMessage struct {
	Type        string `json:"type"`
	ExecutionID string `json:"execution_id"`
	Status      string `json:"status"`
	TotalSteps  int    `json:"total_steps,omitempty"`
	CurrentStep int    `json:"current_step,omitempty"`
	Complete    bool   `json:"complete"`
	Answer      string `json:"answer,omitempty"`
	Error       string `json:"error,omitempty"`
	Timestamp   int64  `json:"timestamp"`
}

// HandleWebSocket handles WebSocket connections
func HandleWebSocket(hub *WebSocketHub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}

		hub.register <- conn

		// Send a welcome message
		welcome := JobStatusMessage{
			Type:      "connected",
			Status:    "connected",
			Timestamp: time.Now().Unix(),
		}
		hub.Broadcast(welcome)

		// Handle incoming messages (for now, just keep connection alive)
		go func() {
			defer func() {
				hub.unregister <- conn
			}()
			for {
				_, _, err := conn.ReadMessage()
				if err != nil {
					if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
						log.Printf("WebSocket error: %v", err)
					}
					break
				}
			}
		}()
	}
}

// StartJobStatusMonitor starts monitoring job status and broadcasting updates
func StartJobStatusMonitor(hub *WebSocketHub) {
	// Track which executions we've already notified as complete
	completedExecutions := make(map[string]bool)

	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			executions := solver.ListExecutions()
			for _, exec := range executions {
				// Skip if we've already notified this execution as complete
				if completedExecutions[exec.ID] {
					continue
				}

				// Only broadcast if execution is recent (within last 5 minutes) or still running
				if time.Since(exec.UpdatedAt) < 5*time.Minute || !exec.IsComplete {
					message := JobStatusMessage{
						Type:        "job_status",
						ExecutionID: exec.ID,
						Status:      getStatusString(exec),
						TotalSteps:  len(exec.States),
						CurrentStep: exec.Current,
						Complete:    exec.IsComplete,
						Answer:      exec.Answer,
						Error:       exec.Error,
						Timestamp:   exec.UpdatedAt.Unix(),
					}
					hub.Broadcast(message)

					// Mark as completed if this execution is now complete
					if exec.IsComplete {
						completedExecutions[exec.ID] = true
					}
				}
			}
		}
	}()
}

func getStatusString(exec *solver.Execution) string {
	if exec.IsComplete {
		if exec.Error != "" {
			return "failed"
		}
		return "complete"
	}
	return "running"
}

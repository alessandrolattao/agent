// Package httpapi provides the HTTP and WebSocket API for the agent.
package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"

	"github.com/alessandrolattao/agent/internal/agent"
)

// Server is the HTTP/WebSocket server for the agent API.
type Server struct {
	agent    *agent.Agent
	upgrader websocket.Upgrader
}

// WSMessage represents a WebSocket message exchanged with the client.
type WSMessage struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

// NewServer creates a new API server backed by the given agent.
func NewServer(a *agent.Agent) *Server {
	return &Server{
		agent: a,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(_ *http.Request) bool {
				return true // Allow all origins in dev
			},
		},
	}
}

// SetupRoutes returns the HTTP handler with all routes registered.
func (s *Server) SetupRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/chat/ws", s.handleWebSocket)
	mux.HandleFunc("/api/health", s.handleHealth)

	// Serve Vue frontend static files
	fs := http.FileServer(http.Dir("frontend/dist"))
	mux.Handle("/", fs)

	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade error: %v", err)
		return
	}
	defer func() { _ = conn.Close() }()

	session := agent.NewSession()
	var writeMu sync.Mutex

	log.Printf("client connected: %s", conn.RemoteAddr())

	for {
		var msg WSMessage
		if err := conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("read error: %v", err)
			}
			break
		}

		if msg.Type != "message" {
			continue
		}

		response, err := s.agent.Chat(session, msg.Content, func(chunk string) {
			writeMu.Lock()
			defer writeMu.Unlock()
			_ = conn.WriteJSON(WSMessage{Type: "stream", Content: chunk})
		})

		writeMu.Lock()
		if err != nil {
			_ = conn.WriteJSON(WSMessage{Type: "error", Content: err.Error()})
		} else {
			_ = conn.WriteJSON(WSMessage{Type: "message", Content: response})
		}
		writeMu.Unlock()
	}

	log.Printf("client disconnected: %s", conn.RemoteAddr())
}

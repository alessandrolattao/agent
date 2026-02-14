package api

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"

	"github.com/alessandrolattao/agent/internal/agent"
)

type Server struct {
	agent    *agent.Agent
	upgrader websocket.Upgrader
}

type WSMessage struct {
	Type    string `json:"type"`    // "message", "stream", "error"
	Content string `json:"content"`
}

func NewServer(a *agent.Agent) *Server {
	return &Server{
		agent: a,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins in dev
			},
		},
	}
}

func (s *Server) SetupRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/chat/ws", s.handleWebSocket)
	mux.HandleFunc("/api/health", s.handleHealth)

	// Serve Vue frontend static files
	fs := http.FileServer(http.Dir("frontend/dist"))
	mux.Handle("/", fs)

	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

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
			conn.WriteJSON(WSMessage{Type: "stream", Content: chunk})
		})

		writeMu.Lock()
		if err != nil {
			conn.WriteJSON(WSMessage{Type: "error", Content: err.Error()})
		} else {
			conn.WriteJSON(WSMessage{Type: "message", Content: response})
		}
		writeMu.Unlock()
	}

	log.Printf("client disconnected: %s", conn.RemoteAddr())
}

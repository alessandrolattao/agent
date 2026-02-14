// Package agent provides the AI agent that orchestrates tool calls via Ollama.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/alessandrolattao/agent/internal/tools"
)

// Agent manages communication with Ollama and tool execution.
type Agent struct {
	ollamaURL string
	model     string
	tools     *tools.Engine
}

// Session holds conversation state for a single user session.
type Session struct {
	Messages []Message
	Token    string // JWT stored after login
}

// Message represents a single message in the conversation.
type Message struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

// ToolCall represents a tool invocation requested by the model.
type ToolCall struct {
	Function ToolFunction `json:"function"`
}

// ToolFunction holds the name and arguments for a tool call.
type ToolFunction struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// OllamaRequest is the request payload sent to the Ollama API.
type OllamaRequest struct {
	Model    string       `json:"model"`
	Messages []Message    `json:"messages"`
	Tools    []OllamaTool `json:"tools,omitempty"`
	Stream   bool         `json:"stream"`
}

// OllamaTool describes a tool available to the model.
type OllamaTool struct {
	Type     string             `json:"type"`
	Function OllamaToolFunction `json:"function"`
}

// OllamaToolFunction holds the schema of a tool function.
type OllamaToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// OllamaResponse is the response payload from the Ollama API.
type OllamaResponse struct {
	Message    Message `json:"message"`
	Done       bool    `json:"done"`
	DoneReason string  `json:"done_reason,omitempty"`
}

// New creates a new Agent connected to the given Ollama instance.
func New(ollamaURL, model string, toolEngine *tools.Engine) *Agent {
	return &Agent{
		ollamaURL: ollamaURL,
		model:     model,
		tools:     toolEngine,
	}
}

// NewSession creates a new conversation session with a system prompt.
func NewSession() *Session {
	return &Session{
		Messages: []Message{
			{
				Role: "system",
				Content: `You are a helpful shopping assistant. You can help users:
1. Login with their credentials (ask for username and password)
2. Search for products by name or category
3. Book products they're interested in

Always be friendly and helpful. When a user wants to login, ask them for their username and password, then use the login tool. For search and booking, you must be logged in first.

Available categories: electronics, home, clothing, sports, books`,
			},
		},
	}
}

func (a *Agent) toolDefinitions() []OllamaTool {
	return []OllamaTool{
		{
			Type: "function",
			Function: OllamaToolFunction{
				Name:        "login",
				Description: "Authenticate a user with username and password. Returns a JWT token on success.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"username": map[string]any{"type": "string", "description": "The username"},
						"password": map[string]any{"type": "string", "description": "The password"},
					},
					"required": []string{"username", "password"},
				},
			},
		},
		{
			Type: "function",
			Function: OllamaToolFunction{
				Name:        "search_products",
				Description: "Search products by name or category. Requires authentication.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query":    map[string]any{"type": "string", "description": "Search by product name (optional)"},
						"category": map[string]any{"type": "string", "description": "Filter by category: electronics, home, clothing, sports, books (optional)"},
					},
				},
			},
		},
		{
			Type: "function",
			Function: OllamaToolFunction{
				Name:        "book_product",
				Description: "Book a product to show interest. Requires authentication.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"product_id": map[string]any{"type": "number", "description": "The product ID to book"},
						"note":       map[string]any{"type": "string", "description": "Optional note about why you're interested"},
					},
					"required": []string{"product_id"},
				},
			},
		},
	}
}

// Chat sends a message and processes the full tool-calling loop.
// It calls streamCallback for each text chunk from Ollama.
func (a *Agent) Chat(session *Session, userMessage string, streamCallback func(chunk string)) (string, error) {
	session.Messages = append(session.Messages, Message{Role: "user", Content: userMessage})

	ctx := context.Background()

	for {
		resp, err := a.callOllama(ctx, session)
		if err != nil {
			return "", fmt.Errorf("ollama error: %w", err)
		}

		// If there are tool calls, execute them
		if len(resp.Message.ToolCalls) > 0 {
			session.Messages = append(session.Messages, resp.Message)

			for _, tc := range resp.Message.ToolCalls {
				result := a.executeTool(ctx, session, tc)
				session.Messages = append(session.Messages, Message{
					Role:    "tool",
					Content: result,
				})
			}
			continue // Loop back to get Ollama's response to tool results
		}

		// No tool calls - this is the final text response
		session.Messages = append(session.Messages, resp.Message)
		if streamCallback != nil {
			streamCallback(resp.Message.Content)
		}
		return resp.Message.Content, nil
	}
}

func (a *Agent) callOllama(ctx context.Context, session *Session) (*OllamaResponse, error) {
	reqBody := OllamaRequest{
		Model:    a.model,
		Messages: session.Messages,
		Tools:    a.toolDefinitions(),
		Stream:   false, // Non-streaming for tool loop; streaming handled at WebSocket level
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.ollamaURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(respBody, &ollamaResp); err != nil {
		return nil, fmt.Errorf("parsing ollama response: %w (body: %s)", err, string(respBody))
	}

	return &ollamaResp, nil
}

func (a *Agent) executeTool(ctx context.Context, session *Session, tc ToolCall) string {
	switch tc.Function.Name {
	case "login":
		username, _ := tc.Function.Arguments["username"].(string)
		password, _ := tc.Function.Arguments["password"].(string)

		result, err := a.tools.Login(ctx, username, password)
		if err != nil {
			return fmt.Sprintf(`{"error": "%s"}`, err.Error())
		}

		// Store token in session
		session.Token = result.Token
		return fmt.Sprintf(`{"success": true, "user": "%s", "message": "Login successful"}`, result.Username)

	case "search_products":
		query, _ := tc.Function.Arguments["query"].(string)
		category, _ := tc.Function.Arguments["category"].(string)

		products, err := a.tools.SearchProducts(ctx, session.Token, query, category)
		if err != nil {
			return fmt.Sprintf(`{"error": "%s"}`, err.Error())
		}

		data, _ := json.Marshal(products)
		return string(data)

	case "book_product":
		productID := 0
		if id, ok := tc.Function.Arguments["product_id"].(float64); ok {
			productID = int(id)
		}
		note, _ := tc.Function.Arguments["note"].(string)

		booking, err := a.tools.BookProduct(ctx, session.Token, productID, note)
		if err != nil {
			return fmt.Sprintf(`{"error": "%s"}`, err.Error())
		}

		data, _ := json.Marshal(booking)
		return string(data)

	default:
		return fmt.Sprintf(`{"error": "unknown tool: %s"}`, tc.Function.Name)
	}
}

// Package agent provides the AI agent that orchestrates tool calls via Ollama.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/alessandrolattao/agent/internal/db"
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

// NewSession creates a new conversation session with a dynamic system prompt
// built from the current store catalog.
func (a *Agent) NewSession(ctx context.Context) (*Session, error) {
	stats, err := a.tools.GetStoreStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading store stats: %w", err)
	}

	var brands strings.Builder
	for i, b := range stats.Brands {
		if i > 0 {
			brands.WriteString(", ")
		}
		fmt.Fprintf(&brands, "%s (%d)", b.Brand, b.Count)
	}

	prompt := fmt.Sprintf(`Sei un assistente specializzato in smartphone. Rispondi SEMPRE in italiano. Puoi aiutare gli utenti a:
1. Fare il login con le loro credenziali (chiedi username e password)
2. Cercare smartphone per nome, brand o specifiche tecniche (RAM, storage, batteria)
3. Prenotare smartphone a cui sono interessati
4. Vedere le prenotazioni attuali
5. Cancellare una prenotazione

Sii cordiale e disponibile. Quando un utente vuole fare il login, chiedigli username e password e usa il tool login. Per cercare, prenotare, vedere le prenotazioni e cancellare, l'utente deve prima fare il login.

Quando mostri i prodotti, NON includere immagini o link. Descrivi brevemente ogni smartphone in una lista con nome, brand, prezzo e ID. Le immagini e le specifiche tecniche vengono mostrate automaticamente come card dal frontend.

Catalogo attuale: %d smartphone, prezzi da $%.0f a $%.0f.
Brand disponibili (con numero modelli): %s

Puoi filtrare per: RAM minima (in GB), storage minimo (in GB), batteria minima (in mAh), brand, e ricerca testuale su nome/chipset/OS.`,
		stats.TotalProducts, stats.MinPrice, stats.MaxPrice, brands.String())

	return &Session{
		Messages: []Message{
			{Role: "system", Content: prompt},
		},
	}, nil
}

func (a *Agent) toolDefinitions() []OllamaTool {
	return []OllamaTool{
		loginToolDef(),
		searchToolDef(),
		bookToolDef(),
		getBookingsToolDef(),
		cancelBookingToolDef(),
	}
}

func loginToolDef() OllamaTool {
	return OllamaTool{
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
	}
}

func searchToolDef() OllamaTool {
	return OllamaTool{
		Type: "function",
		Function: OllamaToolFunction{
			Name:        "search_products",
			Description: "Search smartphones by name, brand, or specs. Requires authentication.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":       map[string]any{"type": "string", "description": "Search by phone name, chipset, or OS (optional)"},
					"brand":       map[string]any{"type": "string", "description": "Filter by brand: Samsung, Apple, Xiaomi, Huawei, OnePlus, Google, Oppo, Realme, Vivo, Sony, Motorola, Nokia (optional)"},
					"min_ram":     map[string]any{"type": "number", "description": "Minimum RAM in GB, e.g. 8 (optional)"},
					"min_storage": map[string]any{"type": "number", "description": "Minimum storage in GB, e.g. 128 (optional)"},
					"min_battery": map[string]any{"type": "number", "description": "Minimum battery in mAh, e.g. 4000 (optional)"},
				},
			},
		},
	}
}

func bookToolDef() OllamaTool {
	return OllamaTool{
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
	}
}

func getBookingsToolDef() OllamaTool {
	return OllamaTool{
		Type: "function",
		Function: OllamaToolFunction{
			Name:        "get_my_bookings",
			Description: "Get all products currently booked by the logged-in user. Requires authentication.",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
	}
}

func cancelBookingToolDef() OllamaTool {
	return OllamaTool{
		Type: "function",
		Function: OllamaToolFunction{
			Name:        "cancel_booking",
			Description: "Cancel a booking by its booking ID. Requires authentication.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"booking_id": map[string]any{"type": "number", "description": "The booking ID to cancel"},
				},
				"required": []string{"booking_id"},
			},
		},
	}
}

// ChatResult holds the response text and any structured data from tool calls.
type ChatResult struct {
	Content  string       `json:"content"`
	Products []db.Product `json:"products,omitempty"`
}

// Chat sends a message and processes the full tool-calling loop.
func (a *Agent) Chat(session *Session, userMessage string) (*ChatResult, error) {
	session.Messages = append(session.Messages, Message{Role: "user", Content: userMessage})

	ctx := context.Background()
	result := &ChatResult{}

	for {
		resp, err := a.callOllama(ctx, session)
		if err != nil {
			return nil, fmt.Errorf("ollama error: %w", err)
		}

		// If there are tool calls, execute them
		if len(resp.Message.ToolCalls) > 0 {
			session.Messages = append(session.Messages, resp.Message)

			for _, tc := range resp.Message.ToolCalls {
				toolResult := a.executeTool(ctx, session, tc, result)
				session.Messages = append(session.Messages, Message{
					Role:    "tool",
					Content: toolResult,
				})
			}
			continue // Loop back to get Ollama's response to tool results
		}

		// No tool calls - this is the final text response
		session.Messages = append(session.Messages, resp.Message)
		result.Content = resp.Message.Content
		return result, nil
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

func (a *Agent) executeTool(ctx context.Context, session *Session, tc ToolCall, out *ChatResult) string {
	switch tc.Function.Name {
	case "login":
		return a.executeLogin(ctx, session, tc.Function.Arguments)
	case "search_products":
		return a.executeSearch(ctx, session, tc.Function.Arguments, out)
	case "book_product":
		return a.executeBook(ctx, session, tc.Function.Arguments)
	case "get_my_bookings":
		return a.executeGetBookings(ctx, session)
	case "cancel_booking":
		return a.executeCancelBooking(ctx, session, tc.Function.Arguments)
	default:
		return fmt.Sprintf(`{"error": "unknown tool: %s"}`, tc.Function.Name)
	}
}

func (a *Agent) executeLogin(ctx context.Context, session *Session, args map[string]any) string {
	username, _ := args["username"].(string)
	password, _ := args["password"].(string)

	result, err := a.tools.Login(ctx, username, password)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	session.Token = result.Token
	return fmt.Sprintf(`{"success": true, "user": "%s", "message": "Login successful"}`, result.Username)
}

func (a *Agent) executeSearch(ctx context.Context, session *Session, args map[string]any, out *ChatResult) string {
	query, _ := args["query"].(string)
	brand, _ := args["brand"].(string)
	minRAM := int(floatArg(args, "min_ram"))
	minStorage := int(floatArg(args, "min_storage"))
	minBattery := int(floatArg(args, "min_battery"))

	products, err := a.tools.SearchProducts(ctx, session.Token, query, brand, minRAM, minStorage, minBattery)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	out.Products = append(out.Products, products...)

	data, _ := json.Marshal(products)
	return string(data)
}

func floatArg(args map[string]any, key string) float64 {
	v, _ := args[key].(float64)
	return v
}

func (a *Agent) executeBook(ctx context.Context, session *Session, args map[string]any) string {
	productID := 0
	if id, ok := args["product_id"].(float64); ok {
		productID = int(id)
	}
	note, _ := args["note"].(string)

	booking, err := a.tools.BookProduct(ctx, session.Token, productID, note)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	data, _ := json.Marshal(booking)
	return string(data)
}

func (a *Agent) executeGetBookings(ctx context.Context, session *Session) string {
	bookings, err := a.tools.GetMyBookings(ctx, session.Token)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	data, _ := json.Marshal(bookings)
	return string(data)
}

func (a *Agent) executeCancelBooking(ctx context.Context, session *Session, args map[string]any) string {
	bookingID := 0
	if id, ok := args["booking_id"].(float64); ok {
		bookingID = int(id)
	}

	err := a.tools.CancelBooking(ctx, session.Token, bookingID)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	return `{"success": true, "message": "Booking cancelled successfully"}`
}

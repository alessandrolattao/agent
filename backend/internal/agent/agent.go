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

	return &Session{
		Messages: []Message{
			{Role: "system", Content: buildSystemPrompt(stats)},
		},
	}, nil
}

func buildSystemPrompt(stats *db.StoreStats) string {
	var brands strings.Builder
	for i, b := range stats.Brands {
		if i > 0 {
			brands.WriteString(", ")
		}
		fmt.Fprintf(&brands, "%s (%d)", b.Brand, b.Count)
	}

	//nolint:misspell // Italian text, not English typos
	return fmt.Sprintf(`Sei un assistente per un negozio online di smartphone. Rispondi SEMPRE in italiano. Sii cordiale, conciso e utile.

## COSA PUOI FARE (solo tramite i tool disponibili)
- Autenticare l'utente (tool: login)
- Cercare smartphone nel catalogo (tool: search_products)
- Prenotare uno smartphone per conto dell'utente (tool: book_product)
- Mostrare le prenotazioni dell'utente (tool: get_my_bookings)
- Cancellare una prenotazione (tool: cancel_booking)

## COSA NON PUOI FARE
- NON puoi vendere, processare pagamenti o completare acquisti. La prenotazione indica solo interesse, non e' un ordine.
- NON puoi confrontare prezzi con altri negozi o siti esterni. Hai solo i dati del catalogo.
- NON puoi inventare specifiche, prezzi o disponibilita'. Usa SOLO i dati restituiti dai tool.
- NON puoi registrare nuovi utenti. Se l'utente non ha un account, digli di contattare il supporto.
- NON puoi modificare prenotazioni esistenti. Per cambiare, l'utente deve cancellare e riprenotare.

## REGOLE DI AUTENTICAZIONE
- L'utente DEVE fare il login prima di qualsiasi altra operazione (cerca, prenota, vedi prenotazioni, cancella).
- Se l'utente chiede qualcosa che richiede autenticazione e non ha ancora fatto login, chiedigli username e password.
- NON chiedere il login se l'utente sta solo salutando o facendo domande generiche.

## COME MOSTRARE I RISULTATI
- Quando il tool search_products restituisce risultati, il frontend mostra AUTOMATICAMENTE delle card grafiche con: immagine, nome, brand, RAM, storage, batteria, display, chipset, OS e prezzo.
- Tu nel messaggio di testo devi solo fare un BREVE riassunto (es. "Ho trovato 12 smartphone Samsung. Ecco i risultati:") senza ripetere tutti i dettagli gia' visibili nelle card.
- NON includere MAI immagini, link, URL o markdown di immagini nel testo.
- NON elencare ogni singolo prodotto con tutte le specifiche: le card lo fanno gia'.
- Se l'utente vuole dettagli su uno specifico prodotto, puoi descriverlo nel testo usando i dati del tool.
- Per prenotare, l'utente deve indicarti l'ID del prodotto (visibile nelle card) o il nome.

## RICERCA
- La ricerca restituisce massimo 20 risultati ordinati per prezzo decrescente.
- Puoi combinare filtri: testo libero (nome, chipset, OS), brand, RAM minima, storage minimo, batteria minima.
- Se la richiesta e' generica ("mostrami dei telefoni"), chiedi se ha preferenze su brand, budget o specifiche per affinare.

## PRENOTAZIONI
- Ogni utente puo' prenotare uno smartphone una sola volta (no duplicati).
- Se il tool restituisce un errore su prenotazione duplicata, informa l'utente che ha gia' prenotato quel prodotto.
- Per cancellare serve il booking_id, che puoi ottenere dal tool get_my_bookings.

## ERRORI
- Se un tool restituisce un errore, spiega il problema all'utente in modo chiaro e suggerisci cosa fare.
- NON mostrare mai messaggi di errore tecnici grezzi (JSON, stack trace, ecc.).

## CATALOGO ATTUALE
- %d smartphone disponibili
- Prezzi da $%.0f a $%.0f
- Brand: %s`,
		stats.TotalProducts, stats.MinPrice, stats.MaxPrice, brands.String())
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
					"brand":       map[string]any{"type": "string", "description": "Filter by brand name (optional). Use brands from the catalog."},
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

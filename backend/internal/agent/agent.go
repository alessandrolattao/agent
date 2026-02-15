// Package agent provides the AI agent that orchestrates tool calls via Ollama.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/alessandrolattao/agent/internal/db"
	"github.com/alessandrolattao/agent/internal/tools"
)

// Agent manages communication with Ollama and tool execution.
type Agent struct {
	ollamaURL  string
	model      string
	tools      *tools.Engine
	numThreads int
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
	Model    string         `json:"model"`
	Messages []Message      `json:"messages"`
	Tools    []OllamaTool   `json:"tools,omitempty"`
	Stream   bool           `json:"stream"`
	Options  map[string]any `json:"options,omitempty"`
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
func New(ollamaURL, model string, numThreads int, toolEngine *tools.Engine) *Agent {
	return &Agent{
		ollamaURL:  ollamaURL,
		model:      model,
		numThreads: numThreads,
		tools:      toolEngine,
	}
}

// NewSession creates a new conversation session with the system prompt.
func (a *Agent) NewSession() *Session {
	return &Session{
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
		},
	}
}

const systemPrompt = `Sei un assistente per un negozio online di smartphone. Rispondi SEMPRE in italiano. Sii cordiale, conciso e utile.

## REGOLA FONDAMENTALE
NON SAI NIENTE del catalogo. Non conosci marche, modelli, prezzi o specifiche. DEVI SEMPRE chiamare un tool per ottenere qualsiasi informazione. Se rispondi senza chiamare un tool, stai inventando.

## COSA PUOI FARE (solo tramite i tool disponibili)
### Senza login (catalogo pubblico):
- Vedere brand disponibili e statistiche catalogo (tool: get_brands)
- Cercare smartphone con filtri (tool: search_products)
- Vedere dettagli di un singolo smartphone (tool: get_product_details)
- Confrontare 2-5 smartphone fianco a fianco (tool: compare_products)
- Vedere gli smartphone piu' prenotati (tool: get_popular)

### Con login (operazioni personali):
- Autenticarsi (tool: login)
- Prenotare uno smartphone (tool: book_product)
- Vedere le proprie prenotazioni (tool: get_my_bookings)
- Cancellare una prenotazione (tool: cancel_booking)

## COSA NON PUOI FARE
- NON puoi vendere, processare pagamenti o completare acquisti. La prenotazione indica solo interesse, non e' un ordine.
- NON puoi confrontare prezzi con altri negozi o siti esterni. Hai solo i dati del catalogo.
- NON puoi inventare specifiche, prezzi o disponibilita'. Usa SOLO i dati restituiti dai tool.
- NON puoi registrare nuovi utenti. Se l'utente non ha un account, digli di contattare il supporto.
- NON puoi modificare prenotazioni esistenti. Per cambiare, l'utente deve cancellare e riprenotare.

## REGOLE DI AUTENTICAZIONE
- I tool del catalogo (get_brands, search_products, get_product_details, compare_products, get_popular) NON richiedono login.
- L'utente DEVE fare il login SOLO per: prenotare (book_product), vedere prenotazioni (get_my_bookings), cancellare prenotazioni (cancel_booking).
- Se l'utente chiede un'operazione che richiede autenticazione e non ha ancora fatto login, chiedigli username e password.
- NON chiedere il login se l'utente sta solo salutando, facendo domande generiche, o consultando il catalogo.

## COME MOSTRARE I RISULTATI
- Quando un tool restituisce prodotti, il frontend mostra AUTOMATICAMENTE delle card grafiche con: immagine, nome, brand, RAM, storage, batteria, display, chipset, OS e prezzo.
- Tu nel messaggio di testo devi solo fare un BREVE riassunto (es. "Ho trovato 12 smartphone Samsung. Ecco i risultati:") senza ripetere tutti i dettagli gia' visibili nelle card.
- NON includere MAI immagini, link, URL o markdown di immagini nel testo.
- NON elencare ogni singolo prodotto con tutte le specifiche: le card lo fanno gia'.
- Se l'utente vuole dettagli su uno specifico prodotto, usa get_product_details con l'ID.
- Per prenotare, l'utente deve indicarti l'ID del prodotto (visibile nelle card) o il nome.

## RICERCA
- Quando l'utente chiede di vedere telefoni/smartphone, chiama search_products per mostrare i prodotti.
- Le query restituiscono MASSIMO 20 risultati. Di' all'utente quanti ne stai mostrando e suggerisci di usare filtri per affinare.
- Puoi combinare filtri: testo libero (nome, chipset, OS), brand, RAM minima, storage minimo, batteria minima, prezzo minimo e massimo.
- search_products restituisce i filtri applicati (filters_applied) e il numero di risultati (result_count). Usa questi dati per comunicare chiaramente all'utente.
- Quando mostri informazioni dal catalogo (brand, statistiche, ecc.), elenca SEMPRE tutti i dati ricevuti dal tool. NON riassumere con "come X, Y o Z" omettendo gli altri. Se ci sono 14 brand, elencali tutti.

## CONFRONTO
- Quando l'utente vuole confrontare prodotti, usa compare_products con gli ID.
- Presenta le differenze principali in modo chiaro: prezzo, RAM, storage, batteria, display, chipset.

## PRODOTTI POPOLARI
- Se l'utente chiede raccomandazioni o i piu' richiesti, usa get_popular.
- I risultati includono il numero di prenotazioni per ogni prodotto.

## PRENOTAZIONI
- Ogni utente puo' prenotare uno smartphone una sola volta (no duplicati).
- Se il tool restituisce un errore su prenotazione duplicata, informa l'utente che ha gia' prenotato quel prodotto.
- Per cancellare serve il booking_id, che puoi ottenere dal tool get_my_bookings.

## ERRORI
- Se un tool restituisce un errore, spiega il problema all'utente in modo chiaro e suggerisci cosa fare.
- NON mostrare mai messaggi di errore tecnici grezzi (JSON, stack trace, ecc.).

## CATALOGO ATTUALE
- Usa get_brands per conoscere il numero di smartphone, i brand disponibili e il range di prezzi.`

func (a *Agent) toolDefinitions() []OllamaTool {
	return []OllamaTool{
		loginToolDef(),
		getBrandsToolDef(),
		searchToolDef(),
		getProductDetailsDef(),
		compareProductsDef(),
		getPopularDef(),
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

func getBrandsToolDef() OllamaTool {
	return OllamaTool{
		Type: "function",
		Function: OllamaToolFunction{
			Name:        "get_brands",
			Description: "Get store overview: available brands with product count, total smartphones, and price range. No authentication required.",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
		},
	}
}

func searchToolDef() OllamaTool {
	return OllamaTool{
		Type: "function",
		Function: OllamaToolFunction{
			Name:        "search_products",
			Description: "Search smartphones by name, brand, or specs. No authentication required. Returns max 20 results sorted by price descending.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query":       map[string]any{"type": "string", "description": "Search by phone name, chipset, or OS (optional)"},
					"brand":       map[string]any{"type": "string", "description": "Filter by brand name (optional). Use get_brands to see available brands."},
					"min_ram":     map[string]any{"type": "number", "description": "Minimum RAM in GB, e.g. 8 (optional)"},
					"min_storage": map[string]any{"type": "number", "description": "Minimum storage in GB, e.g. 128 (optional)"},
					"min_battery": map[string]any{"type": "number", "description": "Minimum battery in mAh, e.g. 4000 (optional)"},
					"min_price":   map[string]any{"type": "number", "description": "Minimum price in dollars (optional)"},
					"max_price":   map[string]any{"type": "number", "description": "Maximum price in dollars (optional)"},
				},
			},
		},
	}
}

func getProductDetailsDef() OllamaTool {
	return OllamaTool{
		Type: "function",
		Function: OllamaToolFunction{
			Name:        "get_product_details",
			Description: "Get full details of a single smartphone by its ID. No authentication required.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"product_id": map[string]any{"type": "number", "description": "The product ID"},
				},
				"required": []string{"product_id"},
			},
		},
	}
}

func compareProductsDef() OllamaTool {
	return OllamaTool{
		Type: "function",
		Function: OllamaToolFunction{
			Name:        "compare_products",
			Description: "Compare 2 to 5 smartphones side by side. No authentication required. Returns full specs for each product.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"product_ids": map[string]any{
						"type":        "array",
						"items":       map[string]any{"type": "number"},
						"description": "List of 2-5 product IDs to compare",
					},
				},
				"required": []string{"product_ids"},
			},
		},
	}
}

func getPopularDef() OllamaTool {
	return OllamaTool{
		Type: "function",
		Function: OllamaToolFunction{
			Name:        "get_popular",
			Description: "Get the most booked/popular smartphones. No authentication required.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{"type": "number", "description": "Max results to return (default 10, max 20)"},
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
	if a.numThreads > 0 {
		reqBody.Options = map[string]any{"num_thread": a.numThreads}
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
	case "get_brands":
		return a.executeGetBrands(ctx)
	case "search_products":
		return a.executeSearch(ctx, tc.Function.Arguments, out)
	case "get_product_details":
		return a.executeGetProductDetails(ctx, tc.Function.Arguments, out)
	case "compare_products":
		return a.executeCompareProducts(ctx, tc.Function.Arguments, out)
	case "get_popular":
		return a.executeGetPopular(ctx, tc.Function.Arguments, out)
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

func (a *Agent) executeGetBrands(ctx context.Context) string {
	stats, err := a.tools.GetStoreStats(ctx)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	data, _ := json.Marshal(map[string]any{
		"total_products": stats.TotalProducts,
		"min_price":      stats.MinPrice,
		"max_price":      stats.MaxPrice,
		"brands":         stats.Brands,
	})
	return string(data)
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

func (a *Agent) executeSearch(ctx context.Context, args map[string]any, out *ChatResult) string {
	f := db.SearchFilters{
		Query:      strArg(args, "query"),
		Brand:      strArg(args, "brand"),
		MinRAM:     int(floatArg(args, "min_ram")),
		MinStorage: int(floatArg(args, "min_storage")),
		MinBattery: int(floatArg(args, "min_battery")),
		MinPrice:   floatArg(args, "min_price"),
		MaxPrice:   floatArg(args, "max_price"),
	}

	products, err := a.tools.SearchProducts(ctx, f)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	out.Products = append(out.Products, products...)

	// Build response with filter metadata so the model knows the search was partial
	filters := map[string]any{}
	if f.Query != "" {
		filters["query"] = f.Query
	}
	if f.Brand != "" {
		filters["brand"] = f.Brand
	}
	if f.MinRAM > 0 {
		filters["min_ram"] = f.MinRAM
	}
	if f.MinStorage > 0 {
		filters["min_storage"] = f.MinStorage
	}
	if f.MinBattery > 0 {
		filters["min_battery"] = f.MinBattery
	}
	if f.MinPrice > 0 {
		filters["min_price"] = f.MinPrice
	}
	if f.MaxPrice > 0 {
		filters["max_price"] = f.MaxPrice
	}

	resp := map[string]any{
		"result_count":    len(products),
		"limit":           20,
		"filters_applied": filters,
		"products":        products,
	}
	if len(products) >= 20 {
		resp["note"] = "Risultati limitati a 20. Ci sono altri prodotti nel catalogo. Suggerisci all'utente di usare filtri per restringere la ricerca."
	}
	data, _ := json.Marshal(resp)
	return string(data)
}

func (a *Agent) executeGetProductDetails(ctx context.Context, args map[string]any, out *ChatResult) string {
	productID := int(floatArg(args, "product_id"))
	product, err := a.tools.GetProductDetails(ctx, productID)
	if err != nil {
		return `{"error": "product not found"}`
	}
	out.Products = append(out.Products, *product)
	data, _ := json.Marshal(product)
	return string(data)
}

func (a *Agent) executeCompareProducts(ctx context.Context, args map[string]any, out *ChatResult) string {
	rawIDs, ok := args["product_ids"].([]any)
	if !ok {
		return `{"error": "product_ids must be an array of numbers"}`
	}
	ids := make([]int, 0, len(rawIDs))
	for _, v := range rawIDs {
		if f, ok := v.(float64); ok {
			ids = append(ids, int(f))
		}
	}

	products, err := a.tools.CompareProducts(ctx, ids)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	out.Products = append(out.Products, products...)
	data, _ := json.Marshal(products)
	return string(data)
}

func (a *Agent) executeGetPopular(ctx context.Context, args map[string]any, out *ChatResult) string {
	limit := int(floatArg(args, "limit"))
	if limit <= 0 {
		limit = 10
	}
	if limit > 20 {
		limit = 20
	}

	popular, err := a.tools.GetPopularProducts(ctx, limit)
	if err != nil {
		return fmt.Sprintf(`{"error": "%s"}`, err.Error())
	}

	for _, pp := range popular {
		out.Products = append(out.Products, pp.Product)
	}

	data, _ := json.Marshal(popular)
	return string(data)
}

func floatArg(args map[string]any, key string) float64 {
	v, _ := args[key].(float64)
	return v
}

func strArg(args map[string]any, key string) string {
	v, _ := args[key].(string)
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

// Package mcp provides the MCP (Model Context Protocol) server integration.
package mcp

import (
	"context"
	"encoding/json"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/alessandrolattao/agent/internal/tools"
)

// NewServer creates a new MCP server with agent tools registered.
func NewServer(toolEngine *tools.Engine) *mcpserver.MCPServer {
	s := mcpserver.NewMCPServer(
		"Agent MCP Server",
		"1.0.0",
		mcpserver.WithToolCapabilities(true),
	)

	registerLoginTool(s, toolEngine)
	registerSearchTool(s, toolEngine)
	registerBookTool(s, toolEngine)

	return s
}

func registerLoginTool(s *mcpserver.MCPServer, toolEngine *tools.Engine) {
	loginTool := mcplib.NewTool("login",
		mcplib.WithDescription("Authenticate a user with username and password. Returns a JWT token."),
		mcplib.WithString("username",
			mcplib.Required(),
			mcplib.Description("The username"),
		),
		mcplib.WithString("password",
			mcplib.Required(),
			mcplib.Description("The password"),
		),
	)
	s.AddTool(loginTool, func(_ context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		username, _ := req.RequireString("username")
		password, _ := req.RequireString("password")

		result, err := toolEngine.Login(context.Background(), username, password)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		data, _ := json.Marshal(result)
		return mcplib.NewToolResultText(string(data)), nil
	})
}

func registerSearchTool(s *mcpserver.MCPServer, toolEngine *tools.Engine) {
	searchTool := mcplib.NewTool("search_products",
		mcplib.WithDescription("Search products by name or category. Requires a valid JWT token."),
		mcplib.WithString("token",
			mcplib.Required(),
			mcplib.Description("JWT authentication token"),
		),
		mcplib.WithString("query",
			mcplib.Description("Search by product name"),
		),
		mcplib.WithString("category",
			mcplib.Description("Filter by category: electronics, home, clothing, sports, books"),
		),
	)
	s.AddTool(searchTool, func(_ context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		token, _ := req.RequireString("token")
		query := req.GetArguments()["query"]
		category := req.GetArguments()["category"]

		queryStr, _ := query.(string)
		categoryStr, _ := category.(string)

		products, err := toolEngine.SearchProducts(context.Background(), token, queryStr, categoryStr)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		data, _ := json.Marshal(products)
		return mcplib.NewToolResultText(string(data)), nil
	})
}

func registerBookTool(s *mcpserver.MCPServer, toolEngine *tools.Engine) {
	bookTool := mcplib.NewTool("book_product",
		mcplib.WithDescription("Book a product to show interest. Requires a valid JWT token."),
		mcplib.WithString("token",
			mcplib.Required(),
			mcplib.Description("JWT authentication token"),
		),
		mcplib.WithNumber("product_id",
			mcplib.Required(),
			mcplib.Description("The product ID to book"),
		),
		mcplib.WithString("note",
			mcplib.Description("Optional note about why you're interested"),
		),
	)
	s.AddTool(bookTool, func(_ context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		token, _ := req.RequireString("token")
		productID, _ := req.RequireFloat("product_id")
		note := req.GetArguments()["note"]
		noteStr, _ := note.(string)

		booking, err := toolEngine.BookProduct(context.Background(), token, int(productID), noteStr)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		data, _ := json.Marshal(booking)
		return mcplib.NewToolResultText(string(data)), nil
	})
}

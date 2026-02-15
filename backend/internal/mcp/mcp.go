// Package mcp provides the MCP (Model Context Protocol) server integration.
package mcp

import (
	"context"
	"encoding/json"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/alessandrolattao/agent/internal/db"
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
	registerGetBookingsTool(s, toolEngine)
	registerCancelBookingTool(s, toolEngine)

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
		mcplib.WithDescription("Search smartphones by name, brand, or specs. No authentication required."),
		mcplib.WithString("query",
			mcplib.Description("Search by phone name, chipset, or OS"),
		),
		mcplib.WithString("brand",
			mcplib.Description("Filter by brand name"),
		),
		mcplib.WithNumber("min_ram",
			mcplib.Description("Minimum RAM in GB"),
		),
		mcplib.WithNumber("min_storage",
			mcplib.Description("Minimum storage in GB"),
		),
		mcplib.WithNumber("min_battery",
			mcplib.Description("Minimum battery in mAh"),
		),
		mcplib.WithNumber("min_price",
			mcplib.Description("Minimum price in dollars"),
		),
		mcplib.WithNumber("max_price",
			mcplib.Description("Maximum price in dollars"),
		),
	)
	s.AddTool(searchTool, func(_ context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		args := req.GetArguments()
		f := db.SearchFilters{
			Query:      strMCP(args, "query"),
			Brand:      strMCP(args, "brand"),
			MinRAM:     int(floatMCP(args, "min_ram")),
			MinStorage: int(floatMCP(args, "min_storage")),
			MinBattery: int(floatMCP(args, "min_battery")),
			MinPrice:   floatMCP(args, "min_price"),
			MaxPrice:   floatMCP(args, "max_price"),
		}

		products, err := toolEngine.SearchProducts(context.Background(), f)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		data, _ := json.Marshal(products)
		return mcplib.NewToolResultText(string(data)), nil
	})
}

func floatMCP(args map[string]any, key string) float64 {
	v, _ := args[key].(float64)
	return v
}

func strMCP(args map[string]any, key string) string {
	v, _ := args[key].(string)
	return v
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

func registerGetBookingsTool(s *mcpserver.MCPServer, toolEngine *tools.Engine) {
	getBookingsTool := mcplib.NewTool("get_my_bookings",
		mcplib.WithDescription("Get all products currently booked by the authenticated user. Requires a valid JWT token."),
		mcplib.WithString("token",
			mcplib.Required(),
			mcplib.Description("JWT authentication token"),
		),
	)
	s.AddTool(getBookingsTool, func(_ context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		token, _ := req.RequireString("token")

		bookings, err := toolEngine.GetMyBookings(context.Background(), token)
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		data, _ := json.Marshal(bookings)
		return mcplib.NewToolResultText(string(data)), nil
	})
}

func registerCancelBookingTool(s *mcpserver.MCPServer, toolEngine *tools.Engine) {
	cancelTool := mcplib.NewTool("cancel_booking",
		mcplib.WithDescription("Cancel a booking by its ID. Requires a valid JWT token."),
		mcplib.WithString("token",
			mcplib.Required(),
			mcplib.Description("JWT authentication token"),
		),
		mcplib.WithNumber("booking_id",
			mcplib.Required(),
			mcplib.Description("The booking ID to cancel"),
		),
	)
	s.AddTool(cancelTool, func(_ context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		token, _ := req.RequireString("token")
		bookingID, _ := req.RequireFloat("booking_id")

		err := toolEngine.CancelBooking(context.Background(), token, int(bookingID))
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}

		return mcplib.NewToolResultText(`{"success": true, "message": "Booking cancelled successfully"}`), nil
	})
}

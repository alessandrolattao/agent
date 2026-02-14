// Package main is the entry point for the MCP server.
package main

import (
	"fmt"
	"os"

	mcpserver "github.com/mark3labs/mcp-go/server"

	"github.com/alessandrolattao/agent/internal/auth"
	"github.com/alessandrolattao/agent/internal/db"
	agentmcp "github.com/alessandrolattao/agent/internal/mcp"
	"github.com/alessandrolattao/agent/internal/tools"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	dbPath := envOr("DB_PATH", "data/agent.db")
	jwtSecret := envOr("JWT_SECRET", "change-me-in-production")

	database, err := db.New(dbPath)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer func() { _ = database.Close() }()

	a := auth.New(jwtSecret)
	toolEngine := tools.New(database, a)
	srv := agentmcp.NewServer(toolEngine)

	if err := mcpserver.ServeStdio(srv); err != nil {
		return fmt.Errorf("mcp server: %w", err)
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

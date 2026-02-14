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
	dbPath := envOr("DB_PATH", "data/agent.db")
	jwtSecret := envOr("JWT_SECRET", "change-me-in-production")

	database, err := db.New(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "database error: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	a := auth.New(jwtSecret)
	toolEngine := tools.New(database, a)
	srv := agentmcp.NewServer(toolEngine)

	if err := mcpserver.ServeStdio(srv); err != nil {
		fmt.Fprintf(os.Stderr, "mcp server error: %v\n", err)
		os.Exit(1)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

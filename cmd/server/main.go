package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/alessandrolattao/agent/internal/agent"
	"github.com/alessandrolattao/agent/internal/api"
	"github.com/alessandrolattao/agent/internal/auth"
	"github.com/alessandrolattao/agent/internal/db"
	"github.com/alessandrolattao/agent/internal/tools"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Config
	dbPath := envOr("DB_PATH", "data/agent.db")
	jwtSecret := envOr("JWT_SECRET", "change-me-in-production")
	ollamaURL := envOr("OLLAMA_URL", "http://localhost:11434")
	model := envOr("OLLAMA_MODEL", "llama3.1:8b")
	addr := envOr("ADDR", ":8080")

	// Init database
	database, err := db.New(dbPath)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer database.Close()

	// Init auth
	a := auth.New(jwtSecret)

	// Init tools
	toolEngine := tools.New(database, a)

	// Init agent
	ag := agent.New(ollamaURL, model, toolEngine)

	// Init HTTP server
	srv := api.NewServer(ag)

	log.Printf("server starting on %s", addr)
	log.Printf("ollama: %s (model: %s)", ollamaURL, model)
	log.Printf("database: %s", dbPath)

	return http.ListenAndServe(addr, srv.SetupRoutes())
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Package main is the entry point for the HTTP server.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/alessandrolattao/agent/internal/agent"
	httpapi "github.com/alessandrolattao/agent/internal/api"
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
	dsn := envOr("DATABASE_URL", "postgres://agent:agent@localhost:5432/agent?sslmode=disable")
	jwtSecret := envOr("JWT_SECRET", "change-me-in-production")
	ollamaURL := envOr("OLLAMA_URL", "http://localhost:11434")
	model := envOr("OLLAMA_MODEL", "llama3.1:8b")
	numThreads, _ := strconv.Atoi(envOr("OLLAMA_THREADS", "0"))
	addr := envOr("ADDR", ":8080")

	// Init database
	database, err := db.New(dsn)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer func() { _ = database.Close() }()

	// Init auth
	a := auth.New(jwtSecret)

	// Init tools
	toolEngine := tools.New(database, a)

	// Init agent
	ag := agent.New(ollamaURL, model, numThreads, toolEngine)

	// Init HTTP server
	srv := httpapi.NewServer(ag)

	log.Printf("server starting on %s", addr)
	log.Printf("ollama: %s (model: %s, threads: %d)", ollamaURL, model, numThreads)
	log.Printf("database: postgres")

	httpServer := &http.Server{
		Addr:         addr,
		Handler:      srv.SetupRoutes(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	return httpServer.ListenAndServe()
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

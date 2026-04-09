package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"todoist-mcp-server/internal/config"
	"todoist-mcp-server/internal/mcp"
	"todoist-mcp-server/internal/todoist"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Validate required configuration
	if cfg.TodoistToken == "" {
		log.Fatal("TODOIST_API_TOKEN environment variable is required")
	}

	// Initialize Todoist client
	todoistClient := todoist.NewClient(cfg.TodoistToken)

	// Create MCP server
	server := mcp.NewServer(cfg, todoistClient)

	// Set up context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Received shutdown signal")
		cancel()
	}()

	// Run server in appropriate mode
	var err error
	switch cfg.ServerMode {
	case "http":
		log.Printf("Starting server in HTTP mode on %s:%d", cfg.HTTPHost, cfg.HTTPPort)
		err = server.RunHTTP(ctx)
	case "stdio":
		log.Println("Starting server in stdio mode")
		err = server.Run(ctx)
	default:
		log.Fatalf("Invalid server mode: %s. Supported modes: stdio, http", cfg.ServerMode)
	}

	if err != nil {
		log.Fatalf("Server error: %v", err)
	}

	log.Println("Server shutdown complete")
}

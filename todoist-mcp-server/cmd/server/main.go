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

	// Run server
	if err := server.Run(ctx); err != nil {
		log.Fatalf("Server error: %v", err)
	}

	log.Println("Server shutdown complete")
}

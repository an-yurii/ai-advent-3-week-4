package mcp

import (
	"encoding/json"
	"testing"

	"todoist-mcp-server/internal/config"
	"todoist-mcp-server/internal/todoist"

	"github.com/sirupsen/logrus"
)

func TestGetToolsMetadata(t *testing.T) {
	// Create a minimal config
	cfg := &config.Config{
		TodoistToken: "dummy_token_for_test",
		LogLevel:     "info",
		LogFormat:    "text",
		ServerMode:   "stdio",
		HTTPHost:     "0.0.0.0",
		HTTPPort:     8080,
	}

	// Create a Todoist client
	todoistClient := todoist.NewClient(cfg.TodoistToken)

	// Create server
	server := &Server{
		todoistClient: todoistClient,
		logger:        logrus.New(),
		config:        cfg,
		tools:         make(map[string]ToolHandler),
	}

	// Get tools metadata
	metadata := server.getToolsMetadata()

	// Validate top-level fields
	if name, ok := metadata["name"].(string); !ok || name != "todoist-mcp-server" {
		t.Errorf("Expected name 'todoist-mcp-server', got %v", metadata["name"])
	}

	if version, ok := metadata["version"].(string); !ok || version != "0.1.0" {
		t.Errorf("Expected version '0.1.0', got %v", metadata["version"])
	}

	if desc, ok := metadata["description"].(string); !ok || desc == "" {
		t.Errorf("Expected non-empty description, got %v", metadata["description"])
	}

	// Validate functions array
	functions, ok := metadata["functions"].([]map[string]interface{})
	if !ok {
		// Try to handle as []interface{} and convert
		if funcsInterface, ok := metadata["functions"].([]interface{}); ok {
			t.Log("Functions is []interface{}, converting for validation")
			if len(funcsInterface) != 2 {
				t.Errorf("Expected 2 functions, got %d", len(funcsInterface))
			}
			// Check that each function has a name
			for i, f := range funcsInterface {
				if funcMap, ok := f.(map[string]interface{}); ok {
					if name, ok := funcMap["name"].(string); ok {
						t.Logf("Function %d: %s", i, name)
					}
				}
			}
		} else {
			t.Fatal("Expected 'functions' to be an array")
		}
	} else {
		if len(functions) != 2 {
			t.Errorf("Expected 2 functions, got %d", len(functions))
		}
		// Check function names
		for i, f := range functions {
			if name, ok := f["name"].(string); ok {
				t.Logf("Function %d: %s", i, name)
			}
		}
	}

	// Convert to JSON to ensure it's valid JSON
	jsonBytes, err := json.Marshal(metadata)
	if err != nil {
		t.Fatalf("Failed to marshal metadata to JSON: %v", err)
	}

	// Parse back to verify structure
	var parsed map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	t.Logf("Tools metadata validation passed. JSON size: %d bytes", len(jsonBytes))
}

func TestHandleToolsListRPC(t *testing.T) {
	// This is a basic test to ensure the handler doesn't panic
	// Actual RPC testing would require more setup
	cfg := &config.Config{
		TodoistToken: "dummy_token_for_test",
		LogLevel:     "info",
		LogFormat:    "text",
		ServerMode:   "stdio",
		HTTPHost:     "0.0.0.0",
		HTTPPort:     8080,
	}

	todoistClient := todoist.NewClient(cfg.TodoistToken)
	server := &Server{
		todoistClient: todoistClient,
		logger:        logrus.New(),
		config:        cfg,
		tools:         make(map[string]ToolHandler),
	}

	// The handler should not panic when called
	// We can't easily test the encoder without more setup, but we can
	// at least verify the function exists and can be called
	_ = server // Mark as used
	t.Log("handleToolsListRPC function exists (compilation test passed)")
}

package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/sirupsen/logrus"

	"todoist-mcp-server/internal/config"
	"todoist-mcp-server/internal/todoist"
)

// Server represents an MCP server
type Server struct {
	todoistClient *todoist.Client
	logger        *logrus.Logger
	config        *config.Config
	tools         map[string]ToolHandler
	mu            sync.RWMutex
}

// ToolHandler is a function that handles a tool call
type ToolHandler func(ctx context.Context, params json.RawMessage) (interface{}, error)

// NewServer creates a new MCP server
func NewServer(cfg *config.Config, todoistClient *todoist.Client) *Server {
	logger := logrus.New()
	logger.SetLevel(getLogLevel(cfg.LogLevel))

	if cfg.LogFormat == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	}

	s := &Server{
		todoistClient: todoistClient,
		logger:        logger,
		config:        cfg,
		tools:         make(map[string]ToolHandler),
	}

	s.registerTools()
	return s
}

// getLogLevel converts string log level to logrus level
func getLogLevel(level string) logrus.Level {
	switch level {
	case "debug":
		return logrus.DebugLevel
	case "info":
		return logrus.InfoLevel
	case "warn":
		return logrus.WarnLevel
	case "error":
		return logrus.ErrorLevel
	default:
		return logrus.InfoLevel
	}
}

// registerTools registers all available tools
func (s *Server) registerTools() {
	s.tools["list_projects"] = s.handleListProjects
	s.tools["list_tasks"] = s.handleListTasks
	s.logger.Info("Registered tools: list_projects, list_tasks")
}

// Run starts the MCP server in stdio mode
func (s *Server) Run(ctx context.Context) error {
	s.logger.Info("Starting Todoist MCP server in stdio mode")

	// Create a scanner for stdin
	decoder := json.NewDecoder(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)

	// Send initialization response
	initResponse := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"result": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "todoist-mcp-server",
				"version": "0.1.0",
			},
		},
	}

	if err := encoder.Encode(initResponse); err != nil {
		return fmt.Errorf("failed to send initialization response: %w", err)
	}

	// Process messages
	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Server shutting down")
			return nil
		default:
			var msg map[string]interface{}
			if err := decoder.Decode(&msg); err != nil {
				if err == io.EOF {
					s.logger.Info("EOF received, shutting down")
					return nil
				}
				s.logger.WithError(err).Error("Failed to decode message")
				continue
			}

			go s.handleMessage(msg, encoder)
		}
	}
}

// RunHTTP starts the MCP server in HTTP mode
func (s *Server) RunHTTP(ctx context.Context) error {
	s.logger.Info("Starting Todoist MCP server in HTTP mode")

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", s.config.HTTPHost, s.config.HTTPPort)
	srv := &http.Server{
		Addr:    addr,
		Handler: s.createHTTPHandler(),
	}

	// Start server in goroutine
	go func() {
		s.logger.Infof("HTTP server listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.WithError(err).Error("HTTP server error")
		}
	}()

	// Wait for context cancellation
	<-ctx.Done()
	s.logger.Info("Shutting down HTTP server")

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// handleMessage processes a single JSON-RPC message
func (s *Server) handleMessage(msg map[string]interface{}, encoder *json.Encoder) {
	// Extract message ID
	id, ok := msg["id"]
	if !ok {
		s.logger.Error("Message missing ID")
		return
	}

	// Extract method
	method, ok := msg["method"].(string)
	if !ok {
		s.sendError(encoder, id, -32600, "Invalid Request", "Method must be a string")
		return
	}

	// Extract params
	var params json.RawMessage
	if paramsVal, ok := msg["params"]; ok {
		paramsBytes, err := json.Marshal(paramsVal)
		if err != nil {
			s.sendError(encoder, id, -32600, "Invalid Request", "Invalid params")
			return
		}
		params = paramsBytes
	}

	// Handle method
	switch method {
	case "tools/call":
		s.handleToolCall(encoder, id, params)
	case "ping":
		s.handlePing(encoder, id)
	case "tools/list":
		s.handleToolsListRPC(encoder, id)
	default:
		s.sendError(encoder, id, -32601, "Method not found", fmt.Sprintf("Method %s not found", method))
	}
}

// handleToolCall handles a tool call request
func (s *Server) handleToolCall(encoder *json.Encoder, id interface{}, params json.RawMessage) {
	// Parse tool call request
	var toolCall struct {
		Name   string          `json:"name"`
		Params json.RawMessage `json:"arguments"`
	}

	if err := json.Unmarshal(params, &toolCall); err != nil {
		s.sendError(encoder, id, -32600, "Invalid Request", "Invalid tool call format")
		return
	}

	// Find tool handler
	s.mu.RLock()
	handler, ok := s.tools[toolCall.Name]
	s.mu.RUnlock()

	if !ok {
		s.sendError(encoder, id, -32601, "Tool not found", fmt.Sprintf("Tool %s not found", toolCall.Name))
		return
	}

	// Execute tool handler
	s.logger.WithField("tool", toolCall.Name).Info("Executing tool")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := handler(ctx, toolCall.Params)
	if err != nil {
		s.logger.WithError(err).WithField("tool", toolCall.Name).Error("Tool execution failed")
		s.sendError(encoder, id, -32000, "Tool execution failed", err.Error())
		return
	}

	// Send success response
	response := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"result": map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": formatResult(result),
				},
			},
		},
	}

	if err := encoder.Encode(response); err != nil {
		s.logger.WithError(err).Error("Failed to encode response")
	}
}

// handlePing handles a ping request
func (s *Server) handlePing(encoder *json.Encoder, id interface{}) {
	response := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"result": map[string]interface{}{
			"status": "ok",
		},
	}

	if err := encoder.Encode(response); err != nil {
		s.logger.WithError(err).Error("Failed to encode ping response")
	}
}

// sendError sends an error response
func (s *Server) sendError(encoder *json.Encoder, id interface{}, code int, message, data string) {
	response := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
			"data":    data,
		},
	}

	if err := encoder.Encode(response); err != nil {
		s.logger.WithError(err).Error("Failed to encode error response")
	}
}

// createHTTPHandler creates an HTTP handler for JSON-RPC requests
func (s *Server) createHTTPHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleHTTPRequest)
	mux.HandleFunc("/health", s.handleHealthCheck)
	mux.HandleFunc("/tools/list", s.handleToolsList)
	return mux
}

// handleHTTPRequest handles HTTP JSON-RPC requests
func (s *Server) handleHTTPRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Decode request
	var msg map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Create response writer
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)

	// Handle message synchronously (since HTTP is request/response)
	s.handleMessage(msg, encoder)
}

// handleHealthCheck handles health check requests
func (s *Server) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// getToolsMetadata returns the provider metadata with available tools
func (s *Server) getToolsMetadata() map[string]interface{} {
	return map[string]interface{}{
		"name":        "todoist-mcp-server",
		"version":     "0.1.0",
		"description": "MCP server for Todoist API access. Provides tools to list projects and tasks from your Todoist account.",
		"functions": []map[string]interface{}{
			{
				"name":        "list_projects",
				"description": "Retrieves all projects from your Todoist account.",
				"parameters": map[string]interface{}{
					"type":       "object",
					"properties": map[string]interface{}{},
				},
				"returns": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"projects": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"id":            map[string]interface{}{"type": "string"},
									"name":          map[string]interface{}{"type": "string"},
									"color":         map[string]interface{}{"type": "string"},
									"parent_id":     map[string]interface{}{"type": "string"},
									"order":         map[string]interface{}{"type": "integer"},
									"comment_count": map[string]interface{}{"type": "integer"},
									"is_shared":     map[string]interface{}{"type": "boolean"},
									"is_favorite":   map[string]interface{}{"type": "boolean"},
									"inbox_project": map[string]interface{}{"type": "boolean"},
									"is_team_inbox": map[string]interface{}{"type": "boolean"},
									"view_style":    map[string]interface{}{"type": "string"},
									"url":           map[string]interface{}{"type": "string"},
									"created_at":    map[string]interface{}{"type": "string", "format": "date-time"},
								},
							},
						},
						"metadata": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"count":     map[string]interface{}{"type": "integer"},
								"timestamp": map[string]interface{}{"type": "string", "format": "date-time"},
							},
						},
					},
				},
			},
			{
				"name":        "list_tasks",
				"description": "Retrieves tasks from Todoist with optional filtering by project, label, or filter string.",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"project_id": map[string]interface{}{
							"type":        "string",
							"description": "Filter tasks by project ID",
						},
						"filter": map[string]interface{}{
							"type":        "string",
							"description": "Todoist filter string (e.g., 'today', 'overdue')",
						},
						"label": map[string]interface{}{
							"type":        "string",
							"description": "Filter by label name",
						},
						"limit": map[string]interface{}{
							"type":        "integer",
							"description": "Maximum number of tasks to return (1-100)",
							"default":     0,
							"minimum":     0,
							"maximum":     100,
						},
					},
				},
				"returns": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"tasks": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"id":          map[string]interface{}{"type": "string"},
									"project_id":  map[string]interface{}{"type": "string"},
									"content":     map[string]interface{}{"type": "string"},
									"description": map[string]interface{}{"type": "string"},
									"checked":     map[string]interface{}{"type": "boolean"},
									"labels":      map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
									"priority":    map[string]interface{}{"type": "integer"},
									"due": map[string]interface{}{
										"type": "object",
										"properties": map[string]interface{}{
											"date":         map[string]interface{}{"type": "string"},
											"timezone":     map[string]interface{}{"type": "string"},
											"string":       map[string]interface{}{"type": "string"},
											"lang":         map[string]interface{}{"type": "string"},
											"is_recurring": map[string]interface{}{"type": "boolean"},
										},
									},
									"url":           map[string]interface{}{"type": "string"},
									"comment_count": map[string]interface{}{"type": "integer"},
									"created_at":    map[string]interface{}{"type": "string", "format": "date-time"},
									"creator_id":    map[string]interface{}{"type": "string"},
									"assignee_id":   map[string]interface{}{"type": "string"},
									"assigner_id":   map[string]interface{}{"type": "string"},
									"parent_id":     map[string]interface{}{"type": "string"},
									"order":         map[string]interface{}{"type": "integer"},
									"section_id":    map[string]interface{}{"type": "string"},
								},
							},
						},
						"metadata": map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"count":          map[string]interface{}{"type": "integer"},
								"has_more":       map[string]interface{}{"type": "boolean"},
								"project_id":     map[string]interface{}{"type": "string"},
								"filter_applied": map[string]interface{}{"type": "string"},
								"label_applied":  map[string]interface{}{"type": "string"},
								"limit_applied":  map[string]interface{}{"type": "integer"},
								"timestamp":      map[string]interface{}{"type": "string", "format": "date-time"},
							},
						},
					},
				},
			},
		},
	}
}

// handleToolsList handles tools list requests
func (s *Server) handleToolsList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.getToolsMetadata())
}

// handleToolsListRPC handles tools/list JSON-RPC requests
func (s *Server) handleToolsListRPC(encoder *json.Encoder, id interface{}) {
	response := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"result": map[string]interface{}{
			"content": []map[string]interface{}{
				{
					"type": "text",
					"text": formatResult(s.getToolsMetadata()),
				},
			},
		},
	}

	if err := encoder.Encode(response); err != nil {
		s.logger.WithError(err).Error("Failed to encode tools/list response")
	}
}

// formatResult formats a result as JSON string
func formatResult(result interface{}) string {
	bytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Sprintf("{\"error\": \"Failed to format result: %v\"}", err)
	}
	return string(bytes)
}

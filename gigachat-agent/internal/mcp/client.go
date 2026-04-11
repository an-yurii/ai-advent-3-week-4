package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"time"

	"gigachat-agent/internal/logger"
)

// Client represents an MCP client connection
type Client struct {
	name    string
	mode    string // "stdio" or "http"
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  io.ReadCloser
	decoder *json.Decoder

	httpClient *http.Client
	baseURL    string

	initResponse map[string]interface{}
	tools        []Tool
}

// Tool represents an MCP tool definition
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	InputSchema map[string]interface{} `json:"inputSchema,omitempty"`
}

// NewClient creates a new MCP client based on service configuration
func NewClient(ctx context.Context, svc ServiceConfig) (*Client, error) {
	switch svc.Type {
	case "stdio":
		return NewStdioClient(ctx, svc.Name, svc.Command, svc.Args...)
	case "http":
		return NewHTTPClient(ctx, svc.Name, svc.URL)
	default:
		return nil, fmt.Errorf("unsupported MCP service type: %s", svc.Type)
	}
}

// NewStdioClient creates a client for stdio-based MCP server
func NewStdioClient(ctx context.Context, name, command string, args ...string) (*Client, error) {
	cmd := exec.CommandContext(ctx, command, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stderr pipe: %w", err)
	}

	// Read stderr in background for debugging
	go func() {
		io.Copy(os.Stderr, stderr)
	}()

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start command: %w", err)
	}

	decoder := json.NewDecoder(stdout)

	// Read initialization response (first JSON object)
	var initResponse map[string]interface{}
	if err := decoder.Decode(&initResponse); err != nil {
		return nil, fmt.Errorf("failed to read initialization response: %w", err)
	}

	logger.Info(fmt.Sprintf("MCP client '%s' initialized via stdio", name))

	client := &Client{
		name:         name,
		mode:         "stdio",
		cmd:          cmd,
		stdin:        stdin,
		stdout:       stdout,
		decoder:      decoder,
		initResponse: initResponse,
	}

	// Discover tools
	if err := client.discoverTools(ctx); err != nil {
		logger.LogError(err, fmt.Sprintf("failed to discover tools for MCP client '%s'", name))
		// Continue anyway, tools may be discovered later
	}

	return client, nil
}

// NewHTTPClient creates a client for HTTP-based MCP server
func NewHTTPClient(ctx context.Context, name, baseURL string) (*Client, error) {
	client := &Client{
		name:       name,
		mode:       "http",
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    baseURL,
	}

	// Try to get initialization via HTTP (if server supports it)
	// For now, we'll just ping to test connection
	resp, err := client.SendRequest(ctx, "ping", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping MCP server: %w", err)
	}

	logger.Info(fmt.Sprintf("MCP client '%s' initialized via HTTP, ping response: %v", name, resp))

	// Discover tools
	if err := client.discoverTools(ctx); err != nil {
		logger.LogError(err, fmt.Sprintf("failed to discover tools for MCP client '%s'", name))
		// Continue anyway
	}

	return client, nil
}

// SendRequest sends a JSON-RPC request and returns the response
func (c *Client) SendRequest(ctx context.Context, method string, params interface{}) (map[string]interface{}, error) {
	switch c.mode {
	case "stdio":
		return c.sendStdioRequest(ctx, method, params)
	case "http":
		return c.sendHTTPRequest(ctx, method, params)
	default:
		return nil, fmt.Errorf("unsupported mode: %s", c.mode)
	}
}

func (c *Client) sendStdioRequest(ctx context.Context, method string, params interface{}) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      time.Now().UnixNano(),
		"method":  method,
	}
	if params != nil {
		request["params"] = params
	}

	data, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Write to stdin
	if _, err := c.stdin.Write(append(data, '\n')); err != nil {
		return nil, fmt.Errorf("failed to write to stdin: %w", err)
	}

	// Read response
	var response map[string]interface{}
	if err := c.decoder.Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return response, nil
}

func (c *Client) sendHTTPRequest(ctx context.Context, method string, params interface{}) (map[string]interface{}, error) {
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      time.Now().UnixNano(),
		"method":  method,
	}
	if params != nil {
		request["params"] = params
	}

	data, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode HTTP response: %w", err)
	}

	return response, nil
}

// extractContentFromResult extracts the text content from an MCP result.
// If the result follows the MCP spec with content array, returns the first text content's text.
// Otherwise returns the original result.
func extractContentFromResult(result interface{}) interface{} {
	// Try to cast to map[string]interface{}
	resultMap, ok := result.(map[string]interface{})
	if !ok {
		return result
	}
	// Check for content field
	contentVal, ok := resultMap["content"]
	if !ok {
		return result
	}
	// content should be an array
	contentArr, ok := contentVal.([]interface{})
	if !ok || len(contentArr) == 0 {
		return result
	}
	// Take first item
	firstItem, ok := contentArr[0].(map[string]interface{})
	if !ok {
		return result
	}
	// Check type and text
	if itemType, _ := firstItem["type"].(string); itemType == "text" {
		if text, ok := firstItem["text"].(string); ok {
			return text
		}
	}
	// Fallback to original result
	return result
}

// CallTool calls a specific tool with given parameters
func (c *Client) CallTool(ctx context.Context, toolName string, params map[string]interface{}) (interface{}, error) {
	toolCall := map[string]interface{}{
		"name":   toolName,
		"params": params,
	}

	response, err := c.SendRequest(ctx, "tools/call", toolCall)
	if err != nil {
		return nil, fmt.Errorf("tool call failed: %w", err)
	}

	// Check for error in response
	if errObj, ok := response["error"]; ok {
		errMap, ok := errObj.(map[string]interface{})
		if ok {
			return nil, fmt.Errorf("MCP error: %v", errMap)
		}
		return nil, fmt.Errorf("MCP error: %v", errObj)
	}

	// Extract result
	if result, ok := response["result"]; ok {
		// Extract text content from result according to MCP spec
		return extractContentFromResult(result), nil
	}

	return nil, fmt.Errorf("no result in response")
}

// discoverTools attempts to discover available tools from the MCP server
func (c *Client) discoverTools(ctx context.Context) error {
	logger.Info(fmt.Sprintf("Discovering tools for MCP client '%s'", c.name))
	// First try to get tools from initialization response
	if c.initResponse != nil {
		logger.Info("Has initResponse")
		if result, ok := c.initResponse["result"].(map[string]interface{}); ok {
			if capabilities, ok := result["capabilities"].(map[string]interface{}); ok {
				if tools, ok := capabilities["tools"].(map[string]interface{}); ok {
					c.tools = make([]Tool, 0, len(tools))
					for name, def := range tools {
						tool := Tool{Name: name}
						if defMap, ok := def.(map[string]interface{}); ok {
							if desc, ok := defMap["description"].(string); ok {
								tool.Description = desc
							}
							if schema, ok := defMap["inputSchema"].(map[string]interface{}); ok {
								tool.InputSchema = schema
							}
						}
						c.tools = append(c.tools, tool)
					}
					logger.Info(fmt.Sprintf("Discovered %d tools from initialization response for MCP client '%s'", len(c.tools), c.name))
					return nil
				}
			}
		}
	}

	// If no tools in initialization, try to call tools/list (if supported)
	logger.Info("No tools in initResponse, calling tools/list")
	response, err := c.SendRequest(ctx, "tools/list", nil)
	if err != nil {
		// Network or decoding error
		logger.Info(fmt.Sprintf("tools/list network error: %v", err))
		// Fallback to known tools for todoist-mcp-server
		if c.name == "todoist" {
			c.tools = []Tool{
				{Name: "list_projects", Description: "List all Todoist projects"},
				{Name: "list_tasks", Description: "List tasks with optional filters"},
			}
			logger.Info("Using hardcoded tools for todoist MCP server")
			return nil
		}
		return fmt.Errorf("failed to list tools: %w", err)
	}
	logger.Info(fmt.Sprintf("tools/list response: %v", response))
	// Check if response contains JSON-RPC error
	if errObj, ok := response["error"]; ok && errObj != nil {
		// Server returned an error for tools/list, fallback for todoist
		logger.Info(fmt.Sprintf("tools/list returned error: %v", errObj))
		if c.name == "todoist" {
			c.tools = []Tool{
				{Name: "list_projects", Description: "List all Todoist projects"},
				{Name: "list_tasks", Description: "List tasks with optional filters"},
			}
			logger.Info("Using hardcoded tools for todoist MCP server (tools/list not supported)")
			return nil
		}
		return fmt.Errorf("tools/list returned error: %v", errObj)
	}

	if result, ok := response["result"].(map[string]interface{}); ok {
		if tools, ok := result["tools"].([]interface{}); ok {
			c.tools = make([]Tool, 0, len(tools))
			for _, t := range tools {
				if toolMap, ok := t.(map[string]interface{}); ok {
					tool := Tool{}
					if name, ok := toolMap["name"].(string); ok {
						tool.Name = name
					}
					if desc, ok := toolMap["description"].(string); ok {
						tool.Description = desc
					}
					if schema, ok := toolMap["inputSchema"].(map[string]interface{}); ok {
						tool.InputSchema = schema
					}
					c.tools = append(c.tools, tool)
				}
			}
			logger.Info(fmt.Sprintf("Discovered %d tools via tools/list for MCP client '%s'", len(c.tools), c.name))
			return nil
		}
	}

	return fmt.Errorf("unable to discover tools from MCP server")
}

// GetTools returns the list of discovered tools
func (c *Client) GetTools() []Tool {
	return c.tools
}

// GetName returns the client name
func (c *Client) GetName() string {
	return c.name
}

// Close closes the client connection
func (c *Client) Close() error {
	if c.mode == "stdio" && c.cmd != nil {
		c.stdin.Close()
		c.cmd.Process.Signal(os.Interrupt)
		return c.cmd.Wait()
	}
	return nil
}

package mcp

import (
	"context"
	"fmt"

	"gigachat-agent/internal/api"
	"gigachat-agent/internal/logger"
)

// Manager manages multiple MCP clients
type Manager struct {
	clients map[string]*Client
	config  *Config
}

// NewManager creates a new MCP manager from configuration
func NewManager(ctx context.Context, configPath string) (*Manager, error) {
	config, err := LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load MCP config: %w", err)
	}

	m := &Manager{
		clients: make(map[string]*Client),
		config:  config,
	}

	// Initialize enabled services
	for _, svc := range config.MCP.Services {
		if !svc.Enabled {
			logger.Infof("MCP service '%s' is disabled, skipping", svc.Name)
			continue
		}

		client, err := NewClient(ctx, svc)
		if err != nil {
			logger.LogError(err, fmt.Sprintf("failed to initialize MCP service '%s'", svc.Name))
			// Continue with other services
			continue
		}

		m.clients[svc.Name] = client
		logger.Infof("MCP service '%s' initialized successfully", svc.Name)
	}

	return m, nil
}

// GetTools returns all tools from all connected MCP services
func (m *Manager) GetTools() []Tool {
	var tools []Tool
	for name, client := range m.clients {
		clientTools := client.GetTools()
		for _, tool := range clientTools {
			// Prefix tool name with service name to avoid collisions
			tool.Name = fmt.Sprintf("%s_%s", name, tool.Name)
			tools = append(tools, tool)
		}
	}
	return tools
}

// GetFunctions converts MCP tools to Gigachat API functions
func (m *Manager) GetFunctions() []api.Function {
	tools := m.GetTools()
	functions := make([]api.Function, 0, len(tools))

	for _, tool := range tools {
		// Convert input schema to proper JSON schema format
		parameters := tool.InputSchema
		if parameters == nil {
			// Default empty schema
			parameters = map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			}
		}

		functions = append(functions, api.Function{
			Name:        tool.Name,
			Description: tool.Description,
			Parameters:  parameters,
		})
	}

	return functions
}

// CallTool calls a tool by its full name (service_tool)
func (m *Manager) CallTool(ctx context.Context, fullToolName string, params map[string]interface{}) (interface{}, error) {
	// Parse service and tool name
	serviceName, toolName, err := parseToolName(fullToolName)
	if err != nil {
		return nil, err
	}

	client, ok := m.clients[serviceName]
	if !ok {
		return nil, fmt.Errorf("MCP service '%s' not found", serviceName)
	}

	return client.CallTool(ctx, toolName, params)
}

// parseToolName splits "service_tool" into service and tool names
func parseToolName(fullName string) (service, tool string, err error) {
	for i := 0; i < len(fullName); i++ {
		if fullName[i] == '_' {
			service = fullName[:i]
			tool = fullName[i+1:]
			if service == "" || tool == "" {
				return "", "", fmt.Errorf("invalid tool name format: %s", fullName)
			}
			return service, tool, nil
		}
	}
	return "", "", fmt.Errorf("tool name must be in format 'service_tool': %s", fullName)
}

// Close closes all MCP clients
func (m *Manager) Close() error {
	var lastErr error
	for name, client := range m.clients {
		if err := client.Close(); err != nil {
			logger.LogError(err, fmt.Sprintf("failed to close MCP client '%s'", name))
			lastErr = err
		}
	}
	return lastErr
}

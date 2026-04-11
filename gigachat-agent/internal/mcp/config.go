package mcp

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ServiceConfig represents configuration for a single MCP service
type ServiceConfig struct {
	Name    string   `yaml:"name"`
	Type    string   `yaml:"type"` // "http" or "stdio"
	URL     string   `yaml:"url,omitempty"`
	Command string   `yaml:"command,omitempty"`
	Args    []string `yaml:"args,omitempty"`
	Enabled bool     `yaml:"enabled,omitempty"`
}

// Config represents the top-level MCP configuration
type Config struct {
	MCP struct {
		Services []ServiceConfig `yaml:"services"`
	} `yaml:"mcp"`
}

// LoadConfig loads MCP configuration from a YAML file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read MCP config file %s: %w", path, err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse MCP config YAML: %w", err)
	}

	// Validate each service configuration
	for i, svc := range config.MCP.Services {
		if svc.Name == "" {
			return nil, fmt.Errorf("service at index %d has no name", i)
		}
		if svc.Type != "http" && svc.Type != "stdio" {
			return nil, fmt.Errorf("service %s: type must be 'http' or 'stdio', got %s", svc.Name, svc.Type)
		}
		if svc.Type == "http" && svc.URL == "" {
			return nil, fmt.Errorf("service %s: URL is required for HTTP type", svc.Name)
		}
		if svc.Type == "stdio" && svc.Command == "" {
			return nil, fmt.Errorf("service %s: command is required for stdio type", svc.Name)
		}
	}

	return &config, nil
}

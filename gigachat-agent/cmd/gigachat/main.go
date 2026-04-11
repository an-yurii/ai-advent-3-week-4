package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"gigachat-agent/internal/api"
	"gigachat-agent/internal/auth"
	"gigachat-agent/internal/config"
	"gigachat-agent/internal/logger"
	"gigachat-agent/internal/mcp"
	"gigachat-agent/pkg/utils"
)

var (
	// CLI flags
	systemPromptFile string
	query            string
	outputFormat     string
	verbose          bool
	configFile       string
	logFile          string
	mcpConfigFile    string
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "gigachat",
	Short: "CLI utility for interacting with Gigachat LLM",
	Long: `Gigachat CLI Agent - A command-line utility for interacting with the Gigachat LLM API.

This tool allows you to send queries to the Gigachat API with a system prompt
loaded from a file. It handles authentication token management automatically.

When MCP (Model Context Protocol) configuration is provided via --mcp-config,
the agent can connect to external tools and use them during conversations.`,
	RunE: run,
}

// Execute runs the CLI application
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Define CLI flags
	rootCmd.Flags().StringVarP(&systemPromptFile, "system-prompt", "s", "", "Path to system prompt file (required)")
	rootCmd.Flags().StringVarP(&query, "query", "q", "", "User query (optional, can be read from stdin)")
	rootCmd.Flags().StringVarP(&outputFormat, "output", "o", "text", "Output format: text or json")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose logging")
	rootCmd.Flags().StringVarP(&configFile, "config", "c", "", "Path to config file (optional)")
	rootCmd.Flags().StringVarP(&logFile, "log-file", "l", "gigachat-agent.log", "Path to log file (default: gigachat-agent.log)")
	rootCmd.Flags().StringVarP(&mcpConfigFile, "mcp-config", "m", "", "Path to MCP configuration file (optional)")

	// Mark required flags
	rootCmd.MarkFlagRequired("system-prompt")
}

func main() {
	if err := Execute(); err != nil {
		// Errors are already logged to the log file
		// Do not print to console to comply with requirements
		// Only exit with error code
		os.Exit(1)
	}
}

// enhanceSystemPromptWithTools enhances the system prompt with descriptions of available MCP tools
func enhanceSystemPromptWithTools(systemPrompt string, mcpManager *mcp.Manager) string {
	if mcpManager == nil {
		return systemPrompt
	}

	tools := mcpManager.GetTools()
	if len(tools) == 0 {
		return systemPrompt
	}

	var toolsDescription strings.Builder
	toolsDescription.WriteString("\n\n=== AVAILABLE TOOLS ===\n")
	toolsDescription.WriteString("You have access to the following tools. Use them when appropriate.\n\n")

	for i, tool := range tools {
		toolsDescription.WriteString(fmt.Sprintf("%d. %s\n", i+1, tool.Name))
		if tool.Description != "" {
			toolsDescription.WriteString(fmt.Sprintf("   Description: %s\n", tool.Description))
		}
		if tool.InputSchema != nil {
			// Try to format input schema as JSON for readability
			if schemaJSON, err := json.MarshalIndent(tool.InputSchema, "   ", "  "); err == nil {
				toolsDescription.WriteString(fmt.Sprintf("   Parameters: %s\n", string(schemaJSON)))
			}
		}
		toolsDescription.WriteString("\n")
	}

	toolsDescription.WriteString("=== TOOL USAGE INSTRUCTIONS ===\n")
	toolsDescription.WriteString("To use a tool, respond with the following format:\n")
	toolsDescription.WriteString("<tool_call>\n")
	toolsDescription.WriteString("<tool_name>tool_name_here</tool_name>\n")
	toolsDescription.WriteString("<parameters>\n")
	toolsDescription.WriteString("{\"param1\": \"value1\", \"param2\": \"value2\"}\n")
	toolsDescription.WriteString("</parameters>\n")
	toolsDescription.WriteString("</tool_call>\n")
	toolsDescription.WriteString("\nAfter you call a tool, you will receive the tool's response and can continue the conversation.\n")

	return systemPrompt + toolsDescription.String()
}

// parseToolCall parses a tool call from LLM response text
func parseToolCall(response string) (toolName string, params map[string]interface{}, found bool, err error) {
	// Look for <tool_call> tag
	startIdx := strings.Index(response, "<tool_call>")
	if startIdx == -1 {
		return "", nil, false, nil
	}

	endIdx := strings.Index(response, "</tool_call>")
	if endIdx == -1 {
		return "", nil, false, fmt.Errorf("unclosed <tool_call> tag")
	}

	toolCallText := response[startIdx+len("<tool_call>") : endIdx]
	toolCallText = strings.TrimSpace(toolCallText)

	// Try to parse tool name with <tool_name> tags (old format)
	toolNameStart := strings.Index(toolCallText, "<tool_name>")
	if toolNameStart != -1 {
		// Old format with <tool_name> tags
		toolNameEnd := strings.Index(toolCallText, "</tool_name>")
		if toolNameEnd == -1 {
			return "", nil, false, fmt.Errorf("unclosed <tool_name> tag")
		}
		toolName = toolCallText[toolNameStart+len("<tool_name>") : toolNameEnd]
		toolName = strings.TrimSpace(toolName)

		// Remove the <tool_name> section from toolCallText for parameter parsing
		toolCallText = toolCallText[toolNameEnd+len("</tool_name>"):]
	} else {
		// New format: tool name is on the first line after <tool_call>
		// Find the first non-empty line
		lines := strings.Split(toolCallText, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "<parameters>") {
				toolName = line
				break
			}
		}

		if toolName == "" {
			return "", nil, false, fmt.Errorf("could not find tool name")
		}
	}

	// Parse parameters
	paramsStart := strings.Index(toolCallText, "<parameters>")
	if paramsStart == -1 {
		return "", nil, false, fmt.Errorf("missing <parameters> tag")
	}

	// Find end of parameters - either </parameters> or end of toolCallText
	paramsEnd := strings.Index(toolCallText, "</parameters>")
	if paramsEnd == -1 {
		// No </parameters> tag found, use end of toolCallText
		paramsEnd = len(toolCallText)
	}

	paramsText := toolCallText[paramsStart+len("<parameters>") : paramsEnd]
	paramsText = strings.TrimSpace(paramsText)

	// Parse JSON parameters
	params = make(map[string]interface{})
	if err := json.Unmarshal([]byte(paramsText), &params); err != nil {
		return "", nil, false, fmt.Errorf("invalid JSON parameters: %w", err)
	}

	return toolName, params, true, nil
}

// extractToolCallResponse extracts the tool call from response and returns the remaining text
func extractToolCallResponse(response string) (toolCallText, remainingText string, found bool) {
	startIdx := strings.Index(response, "<tool_call>")
	if startIdx == -1 {
		return "", response, false
	}

	endIdx := strings.Index(response, "</tool_call>")
	if endIdx == -1 {
		return "", response, false
	}

	toolCallText = response[startIdx : endIdx+len("</tool_call>")]
	remainingText = strings.TrimSpace(response[:startIdx] + response[endIdx+len("</tool_call>"):])
	return toolCallText, remainingText, true
}

// processChatWithTools processes a chat conversation with tool calling support
func processChatWithTools(client api.Client, systemPrompt, userQuery string, mcpManager *mcp.Manager) (string, error) {
	// Initialize messages
	messages := []api.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userQuery},
	}

	maxIterations := 10
	for iteration := 0; iteration < maxIterations; iteration++ {
		logger.Info(fmt.Sprintf("Tool calling iteration %d/%d", iteration+1, maxIterations))
		logger.Info(fmt.Sprintf("Sending request with %d messages", len(messages)))

		// Send request to LLM with current message history
		response, err := client.ChatCompletionWithMessages(messages)
		if err != nil {
			return "", fmt.Errorf("API request failed in iteration %d: %w", iteration+1, err)
		}

		// Check if response contains a tool call
		toolName, params, found, err := parseToolCall(response)
		if err != nil {
			logger.LogError(err, "Failed to parse tool call")
			// Continue without tool call - treat as final answer
			logger.Info("Tool call parsing error, treating response as final answer")
			return response, nil
		}

		if !found {
			// No tool call found - this is the final answer
			logger.Info(fmt.Sprintf("No tool call found in iteration %d, returning final answer", iteration+1))
			return response, nil
		}

		// Tool call found - execute it
		logger.Info(fmt.Sprintf("Tool call detected: %s", toolName))
		logger.Info(fmt.Sprintf("Tool parameters: %v", params))

		// Call MCP tool
		ctx := context.Background()
		toolResult, err := mcpManager.CallTool(ctx, toolName, params)
		if err != nil {
			logger.LogError(err, fmt.Sprintf("Failed to execute tool %s", toolName))
			// Add error message to conversation history
			errorMsg := fmt.Sprintf("Error executing tool %s: %v", toolName, err)
			messages = append(messages,
				api.Message{Role: "assistant", Content: response},
				api.Message{Role: "tool", Content: errorMsg},
			)
			continue
		}

		// Format tool result as JSON string
		toolResultJSON, err := json.Marshal(toolResult)
		if err != nil {
			logger.LogError(err, "Failed to marshal tool result to JSON")
			toolResultJSON = []byte(fmt.Sprintf("%v", toolResult))
		}

		// Add assistant message (with tool call) and tool result to conversation history
		messages = append(messages,
			api.Message{Role: "assistant", Content: response},
			api.Message{Role: "tool", Content: string(toolResultJSON)},
		)

		logger.Info(fmt.Sprintf("Tool %s executed successfully, result added to conversation", toolName))
	}

	// If we reach here, we've exceeded max iterations
	return "", fmt.Errorf("maximum tool calling iterations (%d) exceeded", maxIterations)
}

// run is the main execution function
func run(cmd *cobra.Command, args []string) error {
	// Setup logging
	if err := setupLogging(); err != nil {
		// If we can't setup logging, we still need to report error to console
		return fmt.Errorf("failed to setup logging: %w", err)
	}
	defer logger.Close()

	// Load configuration
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		// Log error to file (if logger is initialized)
		logger.LogError(err, "configuration validation failed")
		return fmt.Errorf("configuration error: %w", err)
	}

	// Initialize MCP manager if configuration file is provided
	var mcpManager *mcp.Manager
	if mcpConfigFile != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		var err error
		mcpManager, err = mcp.NewManager(ctx, mcpConfigFile)
		if err != nil {
			logger.LogError(err, "failed to initialize MCP manager")
			// Continue without MCP support
			logger.Info("Continuing without MCP support")
		} else {
			defer mcpManager.Close()
			logger.Info(fmt.Sprintf("MCP manager initialized with config: %s", mcpConfigFile))
		}
	}

	// Read system prompt
	systemPrompt, err := utils.ReadSystemPrompt(systemPromptFile)
	if err != nil {
		logger.LogError(err, "failed to read system prompt")
		return fmt.Errorf("failed to read system prompt: %w", err)
	}

	// Enhance system prompt with tool descriptions if MCP manager is available
	enhancedSystemPrompt := enhanceSystemPromptWithTools(systemPrompt, mcpManager)
	if enhancedSystemPrompt != systemPrompt {
		logger.Info("System prompt enhanced with tool descriptions")
	}
	systemPrompt = enhancedSystemPrompt

	// Get user query
	userQuery, err := getUserQuery()
	if err != nil {
		logger.LogError(err, "failed to get user query")
		return fmt.Errorf("failed to get user query: %w", err)
	}

	// Initialize token manager
	// Gigachat uses a separate authentication endpoint
	tokenURL := "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"
	tokenManager := auth.NewTokenManager(
		cfg.ClientID,
		cfg.ClientSecret,
		tokenURL,
		cfg.TokenCachePath,
	)

	// Get authentication token
	token, err := tokenManager.GetToken()
	if err != nil {
		logger.LogError(err, "authentication failed")
		return fmt.Errorf("authentication failed: %w", err)
	}

	// Initialize API client
	client := api.NewClient(cfg.APIBaseURL, token)

	// Send request to Gigachat API
	logger.Info("Sending request to Gigachat API...")

	var response string

	// Check if we should use tool calling
	if mcpManager != nil && len(mcpManager.GetTools()) > 0 {
		logger.Info("MCP tools available, using tool calling mode")
		response, err = processChatWithTools(client, systemPrompt, userQuery, mcpManager)
		if err != nil {
			logger.LogError(err, "Tool calling failed")
			return fmt.Errorf("tool calling failed: %w", err)
		}
	} else {
		// Use regular chat completion without tool calling
		response, err = client.ChatCompletion(systemPrompt, userQuery)
		if err != nil {
			logger.LogError(err, "API request failed")
			return fmt.Errorf("API request failed: %w", err)
		}
	}

	// Output response (only LLM response to console)
	return outputResponse(response)
}

// setupLogging configures logging based on verbose flag
func setupLogging() error {
	// Determine log level
	logLevel := "info"
	if verbose {
		logLevel = "debug"
	}

	// Initialize logger with file
	if err := logger.InitWithFile(logLevel, logFile); err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}

	// Configure logrus to not output to console (errors will go to log file)
	logrus.SetOutput(io.Discard)

	return nil
}

// getUserQuery gets the user query from command line or stdin
func getUserQuery() (string, error) {
	// If query is provided via flag, use it
	if query != "" {
		return query, nil
	}

	// Otherwise, read from stdin
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		// stdin has data
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("failed to read from stdin: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	}

	// No query provided
	return "", fmt.Errorf("no query provided. Use --query flag or pipe input via stdin")
}

// outputResponse outputs the response in the requested format
func outputResponse(response string) error {
	switch outputFormat {
	case "text":
		fmt.Println(response)
	case "json":
		jsonOutput := fmt.Sprintf(`{"response": %q}`, response)
		fmt.Println(jsonOutput)
	default:
		return fmt.Errorf("unsupported output format: %s", outputFormat)
	}
	return nil
}

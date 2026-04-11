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

// enhanceSystemPromptWithTools enhances the system prompt (minimal enhancement for function calling)
func enhanceSystemPromptWithTools(systemPrompt string, mcpManager *mcp.Manager) string {
	if mcpManager == nil {
		return systemPrompt
	}

	tools := mcpManager.GetTools()
	if len(tools) == 0 {
		return systemPrompt
	}

	// For function calling, we don't need to add tool descriptions to the system prompt
	// The functions will be passed separately in the API request
	// We can add a simple instruction if needed
	var instruction strings.Builder
	instruction.WriteString("\n\nYou have access to tools that can be called as functions. ")
	instruction.WriteString("Use them when appropriate to help the user.\n")

	return systemPrompt + instruction.String()
}

// processChatWithTools processes a chat conversation with function calling support
func processChatWithTools(client api.Client, systemPrompt, userQuery string, mcpManager *mcp.Manager) (string, error) {
	// Initialize messages
	messages := []api.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: userQuery},
	}

	// Get functions from MCP manager if available
	var functions []api.Function
	if mcpManager != nil {
		functions = mcpManager.GetFunctions()
		logger.Info(fmt.Sprintf("Loaded %d functions from MCP manager", len(functions)))
	}

	maxIterations := 10
	for iteration := 0; iteration < maxIterations; iteration++ {
		logger.Info(fmt.Sprintf("Function calling iteration %d/%d", iteration+1, maxIterations))
		logger.Info(fmt.Sprintf("Sending request with %d messages and %d functions", len(messages), len(functions)))

		// Send request to LLM with current message history and functions
		var response api.ChatCompletionResponse
		var err error

		if len(functions) > 0 {
			// Use function calling API
			response, err = client.ChatCompletionWithMessagesAndFunctions(messages, functions)
		} else {
			// Fall back to regular chat completion
			content, err := client.ChatCompletionWithMessages(messages)
			if err != nil {
				return "", fmt.Errorf("API request failed in iteration %d: %w", iteration+1, err)
			}
			// Create a simple response object
			response = api.ChatCompletionResponse{
				Choices: []api.Choice{
					{
						Message: api.Message{
							Role:    "assistant",
							Content: content,
						},
						FinishReason: "stop",
					},
				},
			}
		}

		if err != nil {
			return "", fmt.Errorf("API request failed in iteration %d: %w", iteration+1, err)
		}

		if len(response.Choices) == 0 {
			return "", fmt.Errorf("no choices in API response")
		}

		choice := response.Choices[0]

		// Check if response contains a function call
		if choice.FinishReason == "function_call" && choice.Message.FunctionCall != nil {
			functionCall := choice.Message.FunctionCall
			logger.Info(fmt.Sprintf("Function call detected: %s", functionCall.Name))
			logger.Info(fmt.Sprintf("Function arguments: %s", functionCall.Arguments))

			// Parse function arguments
			var params map[string]interface{}
			if functionCall.Arguments != "" {
				if err := json.Unmarshal([]byte(functionCall.Arguments), &params); err != nil {
					logger.LogError(err, "Failed to parse function arguments")
					// Add error message to conversation history
					errorMsg := fmt.Sprintf("Error parsing function arguments for %s: %v", functionCall.Name, err)
					messages = append(messages,
						api.Message{Role: "assistant", Content: "", FunctionCall: functionCall},
						api.Message{Role: "function", Content: errorMsg, Name: functionCall.Name},
					)
					continue
				}
			} else {
				params = make(map[string]interface{})
			}

			// Call MCP tool
			ctx := context.Background()
			toolResult, err := mcpManager.CallTool(ctx, functionCall.Name, params)
			if err != nil {
				logger.LogError(err, fmt.Sprintf("Failed to execute function %s", functionCall.Name))
				// Add error message to conversation history
				errorMsg := fmt.Sprintf("Error executing function %s: %v", functionCall.Name, err)
				messages = append(messages,
					api.Message{Role: "assistant", Content: "", FunctionCall: functionCall},
					api.Message{Role: "function", Content: errorMsg, Name: functionCall.Name},
				)
				continue
			}

			// Determine content string based on tool result type
			var contentStr string
			if str, ok := toolResult.(string); ok {
				// Already a string, use as-is (assumes it's already properly formatted)
				contentStr = str
			} else {
				// Marshal to JSON
				toolResultJSON, err := json.Marshal(toolResult)
				if err != nil {
					logger.LogError(err, "Failed to marshal function result to JSON")
					contentStr = fmt.Sprintf("%v", toolResult)
				} else {
					contentStr = string(toolResultJSON)
				}
			}

			// Add assistant message (with function call) and function result to conversation history
			messages = append(messages,
				api.Message{Role: "assistant", Content: "", FunctionCall: functionCall},
				api.Message{Role: "function", Content: contentStr, Name: functionCall.Name},
			)

			logger.Info(fmt.Sprintf("Function %s executed successfully, result added to conversation", functionCall.Name))
			continue
		}

		// No function call - this is the final answer
		logger.Info(fmt.Sprintf("No function call in iteration %d, returning final answer", iteration+1))
		return choice.Message.Content, nil
	}

	// If we reach here, we've exceeded max iterations
	return "", fmt.Errorf("maximum function calling iterations (%d) exceeded", maxIterations)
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

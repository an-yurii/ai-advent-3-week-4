package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"gigachat-agent/internal/api"
	"gigachat-agent/internal/auth"
	"gigachat-agent/internal/config"
	"gigachat-agent/internal/logger"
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
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "gigachat",
	Short: "CLI utility for interacting with Gigachat LLM",
	Long: `Gigachat CLI Agent - A command-line utility for interacting with the Gigachat LLM API.

This tool allows you to send queries to the Gigachat API with a system prompt
loaded from a file. It handles authentication token management automatically.`,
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

	// Read system prompt
	systemPrompt, err := utils.ReadSystemPrompt(systemPromptFile)
	if err != nil {
		logger.LogError(err, "failed to read system prompt")
		return fmt.Errorf("failed to read system prompt: %w", err)
	}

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
	response, err := client.ChatCompletion(systemPrompt, userQuery)
	if err != nil {
		logger.LogError(err, "API request failed")
		return fmt.Errorf("API request failed: %w", err)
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

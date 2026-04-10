package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds the application configuration
type Config struct {
	// Authentication
	ClientID     string
	ClientSecret string

	// API
	APIBaseURL string

	// Token management
	TokenRefreshInterval time.Duration
	TokenCachePath       string

	// Request settings
	RequestTimeout time.Duration
	MaxRetries     int

	// Logging
	LogLevel  string
	LogFormat string

	// CLI
	OutputFormat string
}

// Load loads configuration from environment variables
func Load() *Config {
	// Try to load .env file, ignore errors if file doesn't exist
	_ = godotenv.Load()

	return &Config{
		// Authentication
		ClientID:     getEnv("GIGACHAT_CLIENT_ID", ""),
		ClientSecret: getEnv("GIGACHAT_CLIENT_SECRET", ""),

		// API
		APIBaseURL: getEnv("GIGACHAT_API_BASE_URL", "https://gigachat.devices.sberbank.ru/api/v1"),

		// Token management
		TokenRefreshInterval: getEnvAsDuration("GIGACHAT_TOKEN_REFRESH_INTERVAL", 55*time.Minute),
		TokenCachePath:       getEnv("GIGACHAT_TOKEN_CACHE_PATH", ""),

		// Request settings
		RequestTimeout: getEnvAsDuration("GIGACHAT_REQUEST_TIMEOUT", 30*time.Second),
		MaxRetries:     getEnvAsInt("GIGACHAT_MAX_RETRIES", 3),

		// Logging
		LogLevel:  getEnv("GIGACHAT_LOG_LEVEL", "info"),
		LogFormat: getEnv("GIGACHAT_LOG_FORMAT", "text"),

		// CLI
		OutputFormat: getEnv("GIGACHAT_OUTPUT_FORMAT", "text"),
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.ClientID == "" {
		return &ConfigError{Field: "GIGACHAT_CLIENT_ID", Message: "client ID is required"}
	}
	if c.ClientSecret == "" {
		return &ConfigError{Field: "GIGACHAT_CLIENT_SECRET", Message: "client secret is required"}
	}
	return nil
}

// ConfigError represents a configuration error
type ConfigError struct {
	Field   string
	Message string
}

func (e *ConfigError) Error() string {
	return e.Field + ": " + e.Message
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets an environment variable as an integer or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsDuration gets an environment variable as a duration or returns a default value
func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

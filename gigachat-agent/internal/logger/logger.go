package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"
)

// Logger is the application logger
var Logger *logrus.Logger
var logFile *os.File

// Init initializes the logger with the specified level and format
func Init(level, format string) error {
	Logger = logrus.New()

	// Set log level
	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	Logger.SetLevel(logLevel)

	// Set output to stderr (default)
	Logger.SetOutput(os.Stderr)

	// Set formatter
	switch format {
	case "json":
		Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	default:
		Logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			ForceColors:     true,
		})
	}

	return nil
}

// InitWithFile initializes the logger to write to a file with custom format
func InitWithFile(level, filePath string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(filePath)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create log directory: %w", err)
		}
	}

	// Open log file in append mode
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open log file: %w", err)
	}

	logFile = file

	// Create a new logger instance for file output
	Logger = logrus.New()

	// Set log level
	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	Logger.SetLevel(logLevel)

	// Set output to file only (not console)
	Logger.SetOutput(file)

	// Set custom formatter for file logging
	Logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
		DisableColors:   true,
	})

	return nil
}

// Close closes the log file
func Close() error {
	if logFile != nil {
		return logFile.Close()
	}
	return nil
}

// maskHeaders returns a string representation of headers with sensitive tokens masked
func maskHeaders(headers map[string]string) string {
	if len(headers) == 0 {
		return "map[]"
	}

	// Create a copy to avoid modifying the original
	masked := make(map[string]string)
	for k, v := range headers {
		masked[k] = v
	}

	// Mask Authorization header
	for key, value := range masked {
		if strings.EqualFold(key, "Authorization") {
			// Check if it's a Bearer token
			if strings.HasPrefix(value, "Bearer ") {
				masked[key] = "Bearer <token>"
			} else {
				// For other auth schemes, mask the whole value
				masked[key] = "<token>"
			}
			break // Assuming only one Authorization header
		}
	}

	return fmt.Sprintf("%v", masked)
}

// LogRequest logs an API request with the specified format: <дата-время> <содержимое заголовка> <содержимое тела запроса>
func LogRequest(headers map[string]string, body string) {
	if Logger == nil {
		return
	}

	headersStr := maskHeaders(headers)

	Logger.WithFields(logrus.Fields{
		"type":    "request",
		"headers": headersStr,
		"body":    body,
	}).Info("API Request")
}

// LogResponse logs an API response with the specified format
func LogResponse(headers map[string]string, body string) {
	if Logger == nil {
		return
	}

	headersStr := maskHeaders(headers)

	Logger.WithFields(logrus.Fields{
		"type":    "response",
		"headers": headersStr,
		"body":    body,
	}).Info("API Response")
}

// LogError logs an error with the specified format
func LogError(err error, context string) {
	if Logger == nil {
		return
	}

	Logger.WithFields(logrus.Fields{
		"type":    "error",
		"context": context,
		"error":   err.Error(),
	}).Error("Error occurred")
}

// Debug logs a debug message
func Debug(args ...interface{}) {
	Logger.Debug(args...)
}

// Debugf logs a debug message with format
func Debugf(format string, args ...interface{}) {
	Logger.Debugf(format, args...)
}

// Info logs an info message
func Info(args ...interface{}) {
	Logger.Info(args...)
}

// Infof logs an info message with format
func Infof(format string, args ...interface{}) {
	Logger.Infof(format, args...)
}

// Warn logs a warning message
func Warn(args ...interface{}) {
	Logger.Warn(args...)
}

// Warnf logs a warning message with format
func Warnf(format string, args ...interface{}) {
	Logger.Warnf(format, args...)
}

// Error logs an error message
func Error(args ...interface{}) {
	Logger.Error(args...)
}

// Errorf logs an error message with format
func Errorf(format string, args ...interface{}) {
	Logger.Errorf(format, args...)
}

// Fatal logs a fatal message and exits
func Fatal(args ...interface{}) {
	Logger.Fatal(args...)
}

// Fatalf logs a fatal message with format and exits
func Fatalf(format string, args ...interface{}) {
	Logger.Fatalf(format, args...)
}

// WithField adds a field to the log entry
func WithField(key string, value interface{}) *logrus.Entry {
	return Logger.WithField(key, value)
}

// WithFields adds multiple fields to the log entry
func WithFields(fields logrus.Fields) *logrus.Entry {
	return Logger.WithFields(fields)
}

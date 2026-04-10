package utils

import (
	"fmt"
	"os"
	"strings"
)

// ReadSystemPrompt reads the system prompt from a file
func ReadSystemPrompt(filePath string) (string, error) {
	if filePath == "" {
		return "", fmt.Errorf("file path is empty")
	}

	// Check if file exists
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("file does not exist: %s", filePath)
		}
		return "", fmt.Errorf("failed to access file: %w", err)
	}

	// Check if it's a directory
	if fileInfo.IsDir() {
		return "", fmt.Errorf("path is a directory, not a file: %s", filePath)
	}

	// Check file size (limit to 1MB for system prompts)
	if fileInfo.Size() > 1024*1024 {
		return "", fmt.Errorf("file is too large (max 1MB): %s", filePath)
	}

	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	// Trim whitespace
	prompt := strings.TrimSpace(string(content))

	// Validate that prompt is not empty
	if prompt == "" {
		return "", fmt.Errorf("system prompt file is empty: %s", filePath)
	}

	return prompt, nil
}

// ReadSystemPromptWithFallback reads the system prompt from a file with a fallback
func ReadSystemPromptWithFallback(filePath, fallbackPrompt string) (string, error) {
	if filePath == "" {
		return fallbackPrompt, nil
	}

	prompt, err := ReadSystemPrompt(filePath)
	if err != nil {
		return "", err
	}

	return prompt, nil
}

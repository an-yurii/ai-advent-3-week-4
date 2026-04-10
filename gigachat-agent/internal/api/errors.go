package api

import "fmt"

// APIErrorType represents the type of API error
type APIErrorType string

const (
	// ErrorTypeAuthentication represents authentication errors
	ErrorTypeAuthentication APIErrorType = "authentication"
	// ErrorTypeRateLimit represents rate limit errors
	ErrorTypeRateLimit APIErrorType = "rate_limit"
	// ErrorTypeServer represents server errors
	ErrorTypeServer APIErrorType = "server"
	// ErrorTypeClient represents client errors
	ErrorTypeClient APIErrorType = "client"
	// ErrorTypeNetwork represents network errors
	ErrorTypeNetwork APIErrorType = "network"
)

// APIError represents an error from the Gigachat API
type APIError struct {
	Type    APIErrorType
	Message string
	Code    string
	Status  int
	Err     error
}

// Error implements the error interface
func (e *APIError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (code: %s, status: %d): %v", e.Type, e.Message, e.Code, e.Status, e.Err)
	}
	return fmt.Sprintf("%s: %s (code: %s, status: %d)", e.Type, e.Message, e.Code, e.Status)
}

// Unwrap returns the underlying error
func (e *APIError) Unwrap() error {
	return e.Err
}

// NewAPIError creates a new API error
func NewAPIError(errorType APIErrorType, message, code string, status int, err error) *APIError {
	return &APIError{
		Type:    errorType,
		Message: message,
		Code:    code,
		Status:  status,
		Err:     err,
	}
}

// IsAuthenticationError checks if the error is an authentication error
func IsAuthenticationError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.Type == ErrorTypeAuthentication
	}
	return false
}

// IsRateLimitError checks if the error is a rate limit error
func IsRateLimitError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.Type == ErrorTypeRateLimit
	}
	return false
}

// IsRetryableError checks if the error is retryable
func IsRetryableError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.Type == ErrorTypeServer || apiErr.Type == ErrorTypeNetwork
	}
	return false
}

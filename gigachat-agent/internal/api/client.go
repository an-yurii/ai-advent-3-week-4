package api

import (
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

// Client interface defines the Gigachat API client methods
type Client interface {
	ChatCompletion(systemPrompt, userQuery string) (string, error)
	SetToken(token string)
}

// GigachatClient implements the Client interface
type GigachatClient struct {
	baseURL    string
	httpClient *resty.Client
	token      string
}

// NewClient creates a new Gigachat API client
func NewClient(baseURL, token string) Client {
	client := resty.New()

	// Configure default timeout
	client.SetTimeout(30 * time.Second)

	// Configure retry
	client.SetRetryCount(3)
	client.SetRetryWaitTime(1 * time.Second)
	client.SetRetryMaxWaitTime(5 * time.Second)

	// Add retry condition
	client.AddRetryCondition(func(r *resty.Response, err error) bool {
		if err != nil {
			return true
		}

		// Retry on server errors
		if r.StatusCode() >= 500 {
			return true
		}

		return false
	})

	return &GigachatClient{
		baseURL:    baseURL,
		httpClient: client,
		token:      token,
	}
}

// SetToken sets the authentication token
func (c *GigachatClient) SetToken(token string) {
	c.token = token
}

// ChatCompletion sends a chat completion request to the Gigachat API
func (c *GigachatClient) ChatCompletion(systemPrompt, userQuery string) (string, error) {
	if c.token == "" {
		return "", NewAPIError(ErrorTypeAuthentication, "authentication token is required", "missing_token", 401, nil)
	}

	// Prepare request
	request := ChatCompletionRequest{
		Model: "GigaChat",
		Messages: []Message{
			{
				Role:    "system",
				Content: systemPrompt,
			},
			{
				Role:    "user",
				Content: userQuery,
			},
		},
		Temperature: 0.7,
		MaxTokens:   1000,
	}

	// Send request
	resp, err := c.httpClient.R().
		SetHeader("Authorization", "Bearer "+c.token).
		SetHeader("Content-Type", "application/json").
		SetBody(request).
		SetResult(&ChatCompletionResponse{}).
		SetError(&ErrorResponse{}).
		Post(c.baseURL + "/v1/chat/completions")

	if err != nil {
		return "", NewAPIError(ErrorTypeNetwork, "network error", "network_error", 0, err)
	}

	// Check for API errors
	if resp.IsError() {
		errorResp, ok := resp.Error().(*ErrorResponse)
		if ok && errorResp.Error.Message != "" {
			return "", NewAPIError(
				mapErrorType(resp.StatusCode()),
				errorResp.Error.Message,
				errorResp.Error.Code,
				resp.StatusCode(),
				nil,
			)
		}

		return "", NewAPIError(
			mapErrorType(resp.StatusCode()),
			fmt.Sprintf("API request failed with status %d", resp.StatusCode()),
			"api_error",
			resp.StatusCode(),
			nil,
		)
	}

	// Extract response
	result, ok := resp.Result().(*ChatCompletionResponse)
	if !ok || len(result.Choices) == 0 {
		return "", NewAPIError(ErrorTypeClient, "invalid response format", "invalid_response", 0, nil)
	}

	return result.Choices[0].Message.Content, nil
}

// mapErrorType maps HTTP status code to error type
func mapErrorType(statusCode int) APIErrorType {
	switch {
	case statusCode == 401 || statusCode == 403:
		return ErrorTypeAuthentication
	case statusCode == 429:
		return ErrorTypeRateLimit
	case statusCode >= 400 && statusCode < 500:
		return ErrorTypeClient
	case statusCode >= 500:
		return ErrorTypeServer
	default:
		return ErrorTypeClient
	}
}

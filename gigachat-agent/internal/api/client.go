package api

import (
	"encoding/json"
	"fmt"
	"gigachat-agent/internal/logger"
	"time"

	"github.com/go-resty/resty/v2"
)

// Client interface defines the Gigachat API client methods
type Client interface {
	ChatCompletion(systemPrompt, userQuery string) (string, error)
	ChatCompletionWithMessages(messages []Message) (string, error)
	ChatCompletionWithMessagesAndFunctions(messages []Message, functions []Function) (ChatCompletionResponse, error)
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

	// Log request
	requestBody, _ := json.Marshal(request)
	headers := map[string]string{
		"Authorization": "Bearer " + c.token,
		"Content-Type":  "application/json",
	}
	logger.LogRequest(headers, string(requestBody))

	// Send request
	resp, err := c.httpClient.R().
		SetHeader("Authorization", "Bearer "+c.token).
		SetHeader("Content-Type", "application/json").
		SetBody(request).
		SetResult(&ChatCompletionResponse{}).
		SetError(&ErrorResponse{}).
		Post(c.baseURL + "/chat/completions")

	if err != nil {
		// Log error
		logger.LogError(err, "API request failed")
		return "", NewAPIError(ErrorTypeNetwork, "network error", "network_error", 0, err)
	}

	// Log response headers
	responseHeaders := make(map[string]string)
	for k, v := range resp.Header() {
		if len(v) > 0 {
			responseHeaders[k] = v[0]
		}
	}

	// Check for API errors
	if resp.IsError() {
		errorResp, ok := resp.Error().(*ErrorResponse)
		errorBody := ""
		if ok && errorResp.Error.Message != "" {
			errorBodyBytes, _ := json.Marshal(errorResp)
			errorBody = string(errorBodyBytes)
			logger.LogResponse(responseHeaders, errorBody)
			return "", NewAPIError(
				mapErrorType(resp.StatusCode()),
				errorResp.Error.Message,
				errorResp.Error.Code,
				resp.StatusCode(),
				nil,
			)
		}

		errorBody = fmt.Sprintf("Status: %d, Body: %s", resp.StatusCode(), resp.String())
		logger.LogResponse(responseHeaders, errorBody)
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
		logger.LogResponse(responseHeaders, "Invalid response format")
		return "", NewAPIError(ErrorTypeClient, "invalid response format", "invalid_response", 0, nil)
	}

	// Log successful response
	responseBody, _ := json.Marshal(result)
	logger.LogResponse(responseHeaders, string(responseBody))

	return result.Choices[0].Message.Content, nil
}

// ChatCompletionWithMessages sends a chat completion request with custom messages
func (c *GigachatClient) ChatCompletionWithMessages(messages []Message) (string, error) {
	if c.token == "" {
		return "", NewAPIError(ErrorTypeAuthentication, "authentication token is required", "missing_token", 401, nil)
	}

	// Prepare request
	request := ChatCompletionRequest{
		Model:       "GigaChat",
		Messages:    messages,
		Temperature: 0.7,
		MaxTokens:   1000,
	}

	// Log request
	requestBody, _ := json.Marshal(request)
	headers := map[string]string{
		"Authorization": "Bearer " + c.token,
		"Content-Type":  "application/json",
	}
	logger.LogRequest(headers, string(requestBody))

	// Send request
	resp, err := c.httpClient.R().
		SetHeader("Authorization", "Bearer "+c.token).
		SetHeader("Content-Type", "application/json").
		SetBody(request).
		SetResult(&ChatCompletionResponse{}).
		SetError(&ErrorResponse{}).
		Post(c.baseURL + "/chat/completions")

	if err != nil {
		// Log error
		logger.LogError(err, "API request failed")
		return "", NewAPIError(ErrorTypeNetwork, "network error", "network_error", 0, err)
	}

	// Log response headers
	responseHeaders := make(map[string]string)
	for k, v := range resp.Header() {
		if len(v) > 0 {
			responseHeaders[k] = v[0]
		}
	}

	// Check for API errors
	if resp.IsError() {
		errorResp, ok := resp.Error().(*ErrorResponse)
		errorBody := ""
		if ok && errorResp.Error.Message != "" {
			errorBodyBytes, _ := json.Marshal(errorResp)
			errorBody = string(errorBodyBytes)
			logger.LogResponse(responseHeaders, errorBody)
			return "", NewAPIError(
				mapErrorType(resp.StatusCode()),
				errorResp.Error.Message,
				errorResp.Error.Code,
				resp.StatusCode(),
				nil,
			)
		}

		errorBody = fmt.Sprintf("Status: %d, Body: %s", resp.StatusCode(), resp.String())
		logger.LogResponse(responseHeaders, errorBody)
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
		logger.LogResponse(responseHeaders, "Invalid response format")
		return "", NewAPIError(ErrorTypeClient, "invalid response format", "invalid_response", 0, nil)
	}

	// Log successful response
	responseBody, _ := json.Marshal(result)
	logger.LogResponse(responseHeaders, string(responseBody))

	return result.Choices[0].Message.Content, nil
}

// ChatCompletionWithMessagesAndFunctions sends a chat completion request with custom messages and functions
func (c *GigachatClient) ChatCompletionWithMessagesAndFunctions(messages []Message, functions []Function) (ChatCompletionResponse, error) {
	if c.token == "" {
		return ChatCompletionResponse{}, NewAPIError(ErrorTypeAuthentication, "authentication token is required", "missing_token", 401, nil)
	}

	// Prepare request
	request := ChatCompletionRequest{
		Model:       "GigaChat",
		Messages:    messages,
		Functions:   functions,
		Temperature: 0.7,
		MaxTokens:   1000,
	}

	// Log request
	requestBody, _ := json.Marshal(request)
	headers := map[string]string{
		"Authorization": "Bearer " + c.token,
		"Content-Type":  "application/json",
	}
	logger.LogRequest(headers, string(requestBody))

	// Send request
	resp, err := c.httpClient.R().
		SetHeader("Authorization", "Bearer "+c.token).
		SetHeader("Content-Type", "application/json").
		SetBody(request).
		SetResult(&ChatCompletionResponse{}).
		SetError(&ErrorResponse{}).
		Post(c.baseURL + "/chat/completions")

	if err != nil {
		// Log error
		logger.LogError(err, "API request failed")
		return ChatCompletionResponse{}, NewAPIError(ErrorTypeNetwork, "network error", "network_error", 0, err)
	}

	// Log response headers
	responseHeaders := make(map[string]string)
	for k, v := range resp.Header() {
		if len(v) > 0 {
			responseHeaders[k] = v[0]
		}
	}

	// Check for API errors
	if resp.IsError() {
		errorResp, ok := resp.Error().(*ErrorResponse)
		errorBody := ""
		if ok && errorResp.Error.Message != "" {
			errorBodyBytes, _ := json.Marshal(errorResp)
			errorBody = string(errorBodyBytes)
			logger.LogResponse(responseHeaders, errorBody)
			return ChatCompletionResponse{}, NewAPIError(
				mapErrorType(resp.StatusCode()),
				errorResp.Error.Message,
				errorResp.Error.Code,
				resp.StatusCode(),
				nil,
			)
		}

		errorBody = fmt.Sprintf("Status: %d, Body: %s", resp.StatusCode(), resp.String())
		logger.LogResponse(responseHeaders, errorBody)
		return ChatCompletionResponse{}, NewAPIError(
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
		logger.LogResponse(responseHeaders, "Invalid response format")
		return ChatCompletionResponse{}, NewAPIError(ErrorTypeClient, "invalid response format", "invalid_response", 0, nil)
	}

	// Log successful response
	responseBody, _ := json.Marshal(result)
	logger.LogResponse(responseHeaders, string(responseBody))

	return *result, nil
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

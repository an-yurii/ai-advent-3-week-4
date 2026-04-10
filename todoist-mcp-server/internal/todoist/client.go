package todoist

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

// Client represents a Todoist API client
type Client struct {
	restyClient *resty.Client
	token       string
	logger      *logrus.Logger
	baseURL     string
}

// ClientOption configures the Todoist client
type ClientOption func(*Client)

// NewClient creates a new Todoist API client
func NewClient(token string, options ...ClientOption) *Client {
	client := resty.New()
	client.SetBaseURL("https://api.todoist.com/api/v1")
	client.SetAuthToken(token)
	client.SetHeader("Content-Type", "application/json")
	client.SetTimeout(30 * time.Second)

	// Configure retry logic
	client.SetRetryCount(3).
		SetRetryWaitTime(1 * time.Second).
		SetRetryMaxWaitTime(5 * time.Second).
		AddRetryCondition(func(r *resty.Response, err error) bool {
			// Retry on 429 (Too Many Requests) or 5xx errors
			return r.StatusCode() == 429 || (r.StatusCode() >= 500 && r.StatusCode() < 600)
		})

	c := &Client{
		restyClient: client,
		token:       token,
		logger:      logrus.New(),
		baseURL:     "https://api.todoist.com/api/v1",
	}

	// Apply options
	for _, option := range options {
		option(c)
	}

	return c
}

// WithLogger sets a custom logger
func WithLogger(logger *logrus.Logger) ClientOption {
	return func(c *Client) {
		c.logger = logger
	}
}

// WithTimeout sets custom timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.restyClient.SetTimeout(timeout)
	}
}

// SetBaseURL sets a custom base URL (for testing)
func (c *Client) SetBaseURL(url string) {
	c.restyClient.SetBaseURL(url)
	c.baseURL = url
}

// GetProjects retrieves all projects from Todoist
func (c *Client) GetProjects(ctx context.Context) ([]Project, error) {
	c.logger.Debug("Fetching projects from Todoist")

	var response ProjectsResponse

	resp, err := c.restyClient.R().
		SetContext(ctx).
		SetResult(&response).
		Get("/projects")

	if err != nil {
		c.logger.WithError(err).Error("Failed to get projects")
		return nil, NewAppError(
			CodeNetworkError,
			"Failed to connect to Todoist API",
			"Network communication error",
			err,
		)
	}

	// Handle HTTP status codes
	switch resp.StatusCode() {
	case http.StatusOK:
		c.logger.WithField("count", len(response.Results)).Debug("Successfully fetched projects")
		return response.Results, nil

	case http.StatusUnauthorized:
		c.logger.Error("Invalid Todoist API token")
		return nil, NewAppError(
			CodeInvalidToken,
			"Invalid Todoist API token",
			"The provided API token is invalid or expired",
			nil,
		)

	case http.StatusTooManyRequests:
		c.logger.Warn("Rate limited by Todoist API")
		return nil, NewAppError(
			CodeRateLimited,
			"Rate limited by Todoist API",
			"Too many requests, please try again later",
			nil,
		)

	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable:
		c.logger.WithField("status_code", resp.StatusCode()).Error("Todoist API server error")
		return nil, NewAppError(
			CodeTodoistAPIError,
			"Todoist API server error",
			fmt.Sprintf("Todoist API returned status %d", resp.StatusCode()),
			nil,
		)

	default:
		c.logger.WithField("status_code", resp.StatusCode()).Error("Unexpected Todoist API response")
		return nil, NewAppError(
			CodeTodoistAPIError,
			"Unexpected Todoist API response",
			fmt.Sprintf("Todoist API returned status %d: %s", resp.StatusCode(), resp.Status()),
			nil,
		)
	}
}

// GetTasks retrieves tasks from Todoist with optional filtering
func (c *Client) GetTasks(ctx context.Context, opts GetTasksOptions) ([]Task, error) {
	c.logger.WithFields(logrus.Fields{
		"project_id": opts.ProjectID,
		"filter":     opts.Filter,
		"label":      opts.Label,
		"limit":      opts.Limit,
	}).Debug("Fetching tasks from Todoist")

	var response TasksResponse

	req := c.restyClient.R().
		SetContext(ctx).
		SetResult(&response)

	// Add query parameters if provided
	if opts.ProjectID != "" {
		req.SetQueryParam("project_id", opts.ProjectID)
	}
	if opts.Filter != "" {
		req.SetQueryParam("filter", opts.Filter)
	}
	if opts.Label != "" {
		req.SetQueryParam("label", opts.Label)
	}

	resp, err := req.Get("/tasks")

	if err != nil {
		c.logger.WithError(err).Error("Failed to get tasks")
		return nil, NewAppError(
			CodeNetworkError,
			"Failed to connect to Todoist API",
			"Network communication error",
			err,
		)
	}

	// Handle HTTP status codes
	switch resp.StatusCode() {
	case http.StatusOK:
		tasks := response.Results

		// Apply limit if specified
		if opts.Limit > 0 && len(tasks) > opts.Limit {
			tasks = tasks[:opts.Limit]
		}

		c.logger.WithField("count", len(tasks)).Debug("Successfully fetched tasks")
		return tasks, nil

	case http.StatusUnauthorized:
		c.logger.Error("Invalid Todoist API token")
		return nil, NewAppError(
			CodeInvalidToken,
			"Invalid Todoist API token",
			"The provided API token is invalid or expired",
			nil,
		)

	case http.StatusTooManyRequests:
		c.logger.Warn("Rate limited by Todoist API")
		return nil, NewAppError(
			CodeRateLimited,
			"Rate limited by Todoist API",
			"Too many requests, please try again later",
			nil,
		)

	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable:
		c.logger.WithField("status_code", resp.StatusCode()).Error("Todoist API server error")
		return nil, NewAppError(
			CodeTodoistAPIError,
			"Todoist API server error",
			fmt.Sprintf("Todoist API returned status %d", resp.StatusCode()),
			nil,
		)

	default:
		c.logger.WithField("status_code", resp.StatusCode()).Error("Unexpected Todoist API response")
		return nil, NewAppError(
			CodeTodoistAPIError,
			"Unexpected Todoist API response",
			fmt.Sprintf("Todoist API returned status %d: %s", resp.StatusCode(), resp.Status()),
			nil,
		)
	}
}

// ValidateToken checks if the token is valid by making a test request
func (c *Client) ValidateToken(ctx context.Context) error {
	resp, err := c.restyClient.R().
		SetContext(ctx).
		Head("/projects")

	if err != nil {
		return fmt.Errorf("failed to validate token: %w", err)
	}

	switch resp.StatusCode() {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return NewAppError(CodeInvalidToken, "Invalid Todoist API token", "Token validation failed", nil)
	default:
		return NewAPIError(resp.StatusCode(), "token validation failed")
	}
}

// GetProjectsWithRetry implements retry logic with exponential backoff
func (c *Client) GetProjectsWithRetry(ctx context.Context, maxRetries int) ([]Project, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			// Calculate exponential backoff
			backoff := time.Duration(1<<uint(attempt)) * time.Second
			c.logger.WithFields(logrus.Fields{
				"attempt": attempt,
				"backoff": backoff,
			}).Warn("Retrying Todoist API request")

			select {
			case <-time.After(backoff):
				// Continue with retry
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		projects, err := c.GetProjects(ctx)
		if err == nil {
			if attempt > 0 {
				c.logger.WithField("attempt", attempt).Info("Request succeeded after retry")
			}
			return projects, nil
		}

		lastErr = err

		// Check if error is retryable
		if !isRetryableError(err) {
			break
		}
	}

	return nil, lastErr
}

// isRetryableError checks if an error is retryable
func isRetryableError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		switch appErr.Code {
		case CodeNetworkError, CodeRateLimited, CodeTodoistAPIError:
			return true
		}
	}
	return false
}

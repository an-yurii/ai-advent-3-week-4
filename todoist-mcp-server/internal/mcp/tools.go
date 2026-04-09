package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"todoist-mcp-server/internal/todoist"
)

// handleListProjects handles the list_projects tool
func (s *Server) handleListProjects(ctx context.Context, params json.RawMessage) (interface{}, error) {
	s.logger.Debug("Handling list_projects tool")

	// Call Todoist API
	projects, err := s.todoistClient.GetProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}

	// Format response
	response := map[string]interface{}{
		"projects": projects,
		"metadata": map[string]interface{}{
			"count":     len(projects),
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		},
	}

	return response, nil
}

// handleListTasks handles the list_tasks tool
func (s *Server) handleListTasks(ctx context.Context, params json.RawMessage) (interface{}, error) {
	s.logger.Debug("Handling list_tasks tool")

	// Parse parameters
	var requestParams struct {
		ProjectID string `json:"project_id"`
		Filter    string `json:"filter"`
		Label     string `json:"label"`
		Limit     int    `json:"limit"`
	}

	if len(params) > 0 {
		if err := json.Unmarshal(params, &requestParams); err != nil {
			return nil, fmt.Errorf("invalid parameters: %w", err)
		}
	}

	// Validate limit
	if requestParams.Limit < 0 {
		requestParams.Limit = 0
	} else if requestParams.Limit > 100 {
		requestParams.Limit = 100
	}

	// Prepare options
	opts := todoist.GetTasksOptions{
		ProjectID: requestParams.ProjectID,
		Filter:    requestParams.Filter,
		Label:     requestParams.Label,
		Limit:     requestParams.Limit,
	}

	// Call Todoist API
	tasks, err := s.todoistClient.GetTasks(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}

	// Format response
	response := map[string]interface{}{
		"tasks": tasks,
		"metadata": map[string]interface{}{
			"count":          len(tasks),
			"has_more":       false,
			"project_id":     requestParams.ProjectID,
			"filter_applied": requestParams.Filter,
			"label_applied":  requestParams.Label,
			"limit_applied":  requestParams.Limit,
			"timestamp":      time.Now().UTC().Format(time.RFC3339),
		},
	}

	return response, nil
}

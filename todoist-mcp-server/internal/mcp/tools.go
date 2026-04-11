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

	// Filter projects to only required fields
	type filteredProject struct {
		ID           string    `json:"id"`
		Name         string    `json:"name"`
		Order        int       `json:"order"`
		InboxProject bool      `json:"inbox_project"`
		CreatedAt    time.Time `json:"created_at"`
	}

	filtered := make([]filteredProject, 0, len(projects))
	for _, p := range projects {
		filtered = append(filtered, filteredProject{
			ID:           p.ID,
			Name:         p.Name,
			Order:        p.Order,
			InboxProject: p.IsInboxProject,
			CreatedAt:    p.CreatedAt,
		})
	}

	return filtered, nil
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

	// Filter tasks to only required fields
	type filteredTask struct {
		ID        string    `json:"id"`
		ProjectID string    `json:"project_id"`
		Content   string    `json:"content"`
		Priority  int       `json:"priority"`
		DueDate   string    `json:"due_date"`
		CreatedAt time.Time `json:"created_at"`
		Order     int       `json:"order"`
	}

	filtered := make([]filteredTask, 0, len(tasks))
	for _, t := range tasks {
		dueDate := ""
		if t.Due != nil {
			dueDate = t.Due.Date
		}
		filtered = append(filtered, filteredTask{
			ID:        t.ID,
			ProjectID: t.ProjectID,
			Content:   t.Content,
			Priority:  t.Priority,
			DueDate:   dueDate,
			CreatedAt: t.CreatedAt,
			Order:     t.Order,
		})
	}

	return filtered, nil
}

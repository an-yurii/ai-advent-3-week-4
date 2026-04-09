package todoist

import "time"

// Project represents a Todoist project
type Project struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Color          string    `json:"color"`
	ParentID       string    `json:"parent_id,omitempty"`
	Order          int       `json:"order"`
	CommentCount   int       `json:"comment_count"`
	IsShared       bool      `json:"is_shared"`
	IsFavorite     bool      `json:"is_favorite"`
	IsInboxProject bool      `json:"is_inbox_project"`
	IsTeamInbox    bool      `json:"is_team_inbox"`
	ViewStyle      string    `json:"view_style"`
	URL            string    `json:"url"`
	CreatedAt      time.Time `json:"created_at,omitempty"`
}

// DueDate represents a Todoist task due date
type DueDate struct {
	Date        string `json:"date"`
	Timezone    string `json:"timezone,omitempty"`
	String      string `json:"string"`
	Lang        string `json:"lang"`
	IsRecurring bool   `json:"is_recurring"`
}

// Task represents a Todoist task
type Task struct {
	ID           string    `json:"id"`
	ProjectID    string    `json:"project_id"`
	Content      string    `json:"content"`
	Description  string    `json:"description"`
	IsCompleted  bool      `json:"is_completed"`
	Labels       []string  `json:"labels"`
	Priority     int       `json:"priority"`
	Due          *DueDate  `json:"due,omitempty"`
	URL          string    `json:"url"`
	CommentCount int       `json:"comment_count"`
	CreatedAt    time.Time `json:"created_at"`
	CreatorID    string    `json:"creator_id"`
	AssigneeID   string    `json:"assignee_id,omitempty"`
	AssignerID   string    `json:"assigner_id,omitempty"`
	ParentID     string    `json:"parent_id,omitempty"`
	Order        int       `json:"order"`
	SectionID    string    `json:"section_id,omitempty"`
}

// GetTasksOptions contains optional parameters for getting tasks
type GetTasksOptions struct {
	ProjectID string
	Filter    string
	Label     string
	Limit     int
}

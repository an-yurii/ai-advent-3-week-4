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
	IsInboxProject bool      `json:"inbox_project"`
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
	IsCompleted  bool      `json:"checked"`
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

// APIResponse represents the wrapper response from Todoist API v1
type APIResponse struct {
	Results    []interface{} `json:"results"`
	NextCursor string        `json:"next_cursor"`
}

// ProjectsResponse represents a projects API response
type ProjectsResponse struct {
	Results    []Project `json:"results"`
	NextCursor string    `json:"next_cursor"`
}

// TasksResponse represents a tasks API response
type TasksResponse struct {
	Results    []Task `json:"results"`
	NextCursor string `json:"next_cursor"`
}

// NewAPIProject represents the new API v1 project structure
type NewAPIProject struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Color          string    `json:"color"`
	ParentID       *string   `json:"parent_id"`
	ChildOrder     int       `json:"child_order"`
	CommentCount   int       `json:"comment_count"`
	IsShared       bool      `json:"is_shared"`
	IsFavorite     bool      `json:"is_favorite"`
	IsInboxProject bool      `json:"inbox_project"`
	ViewStyle      string    `json:"view_style"`
	URL            string    `json:"url"`
	CreatedAt      time.Time `json:"created_at"`
	CreatorUID     string    `json:"creator_uid"`
	IsArchived     bool      `json:"is_archived"`
	IsDeleted      bool      `json:"is_deleted"`
	IsFrozen       bool      `json:"is_frozen"`
	CanAssignTasks bool      `json:"can_assign_tasks"`
	CanComment     bool      `json:"can_comment"`
}

// NewAPITask represents the new API v1 task structure
type NewAPITask struct {
	ID             string    `json:"id"`
	ProjectID      string    `json:"project_id"`
	Content        string    `json:"content"`
	Description    string    `json:"description"`
	Checked        bool      `json:"checked"`
	Labels         []string  `json:"labels"`
	Priority       int       `json:"priority"`
	Due            *DueDate  `json:"due"`
	URL            string    `json:"url"`
	CommentCount   int       `json:"comment_count"`
	CreatedAt      time.Time `json:"created_at"`
	CreatorID      string    `json:"creator_id"`
	AssigneeID     string    `json:"assignee_id"`
	AssignerID     string    `json:"assigner_id"`
	ParentID       *string   `json:"parent_id"`
	Order          int       `json:"order"`
	SectionID      *string   `json:"section_id"`
	UserID         string    `json:"user_id"`
	AddedByUID     string    `json:"added_by_uid"`
	ResponsibleUID *string   `json:"responsible_uid"`
	DayOrder       int       `json:"day_order"`
}

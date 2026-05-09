package model

type TaskRequest struct {
	Title     string `json:"title"`
	ProjectID string `json:"project_id,omitempty"`
	Due       string `json:"due,omitempty"`
	Priority  string `json:"priority,omitempty"`
	Status    string `json:"status,omitempty"`
	Notes     string `json:"notes,omitempty"`
}

type Task struct {
	ID             string         `json:"id,omitempty"`
	Title          string         `json:"title"`
	ProjectName    string         `json:"project_name,omitempty"`
	ProjectID      string         `json:"project_id,omitempty"`
	Due            string         `json:"due,omitempty"`
	Priority       string         `json:"priority,omitempty"`
	Status         string         `json:"status,omitempty"`
	Notes          string         `json:"notes,omitempty"`
	URL            string         `json:"url,omitempty"`
	CreatedTime    string         `json:"created_time,omitempty"`
	LastEditedTime string         `json:"last_edited_time,omitempty"`
	Raw            map[string]any `json:"raw,omitempty"`
}

type ListTasksRequest struct {
	Status     string `json:"status,omitempty"`
	ProjectID  string `json:"project_id,omitempty"`
	Limit      int    `json:"limit,omitempty"`
	IncludeRaw bool   `json:"include_raw,omitempty"`
}

type UpdateTaskRequest struct {
	TaskID    string  `json:"task_id"`
	Title     *string `json:"title,omitempty"`
	Status    *string `json:"status,omitempty"`
	Priority  *string `json:"priority,omitempty"`
	ProjectID *string `json:"project_id,omitempty"`
	Due       *string `json:"due,omitempty"`
}

type TodayTasksResponse struct {
	Date  string `json:"date"`
	Tasks []Task `json:"tasks"`
}

type CreateTaskResponse struct {
	OK     bool `json:"ok"`
	DryRun bool `json:"dry_run"`
	Task   Task `json:"task"`
}

type BatchCreateTasksRequest struct {
	Tasks []TaskRequest `json:"tasks"`
}

type BatchTaskResult struct {
	OK      bool   `json:"ok"`
	DryRun  bool   `json:"dry_run"`
	Task    *Task  `json:"task,omitempty"`
	Error   string `json:"error,omitempty"`
	Index   int    `json:"index"`
	Preview bool   `json:"preview,omitempty"`
}

type BatchCreateTasksResponse struct {
	OK      bool              `json:"ok"`
	DryRun  bool              `json:"dry_run"`
	Results []BatchTaskResult `json:"results"`
}

package agent

import "notion_agent/internal/model"

const IntentCreateTask = "create_task"

type Command struct {
	Intent string             `json:"intent"`
	Task   *model.TaskRequest `json:"task,omitempty"`
}

type CommandResponse struct {
	OK     bool    `json:"ok"`
	Intent string  `json:"intent,omitempty"`
	Parsed Command `json:"parsed,omitempty"`
	Result any     `json:"result,omitempty"`
	Error  string  `json:"error,omitempty"`
}

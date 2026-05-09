package notion

import (
	"context"
	"fmt"
	"strings"

	"notion_agent/internal/model"
)

const (
	TaskFieldName     = "Name"
	TaskFieldStatus   = "Status"
	TaskFieldPriority = "Priority"
	TaskFieldDue      = "Due"
	TaskFieldProject  = "Project"
	TaskFieldNotes    = "Notes"
)

var (
	taskTitleCandidates    = []string{"Name", "Task name", "任务名称", "标题", "名称"}
	taskStatusCandidates   = []string{"Status", "状态"}
	taskPriorityCandidates = []string{"Priority", "优先级"}
	taskDueCandidates      = []string{"Due", "Date", "截止时间", "日期"}
	taskProjectCandidates  = []string{"Project", "Projects", "项目"}
)

type DatabaseClient interface {
	QueryDatabase(ctx context.Context, databaseID string, payload map[string]any) (QueryDatabaseResponse, error)
	CreatePage(ctx context.Context, databaseID string, properties map[string]any, children []map[string]any) (map[string]any, error)
	UpdatePage(ctx context.Context, pageID string, properties map[string]any) (map[string]any, error)
}

type TaskRepository struct {
	client     DatabaseClient
	databaseID string
}

func NewTaskRepository(client DatabaseClient, databaseID string) *TaskRepository {
	return &TaskRepository{client: client, databaseID: databaseID}
}

func (r *TaskRepository) CreateTask(ctx context.Context, req model.TaskRequest) (model.Task, error) {
	if strings.TrimSpace(r.databaseID) == "" {
		return model.Task{}, fmt.Errorf("%w: missing notion.tasks_db_id in config", ErrNotionNotConfigured)
	}
	properties := BuildTaskCreateProperties(req)
	raw, err := r.client.CreatePage(ctx, r.databaseID, properties, nil)
	if err != nil {
		return model.Task{}, err
	}
	return taskFromNotion(raw), nil
}

func (r *TaskRepository) ListTodayTasks(ctx context.Context, date string) ([]model.Task, error) {
	if strings.TrimSpace(r.databaseID) == "" {
		return nil, fmt.Errorf("%w: missing notion.tasks_db_id in config", ErrNotionNotConfigured)
	}

	filter := map[string]any{
		"or": []map[string]any{
			{
				"property": TaskFieldDue,
				"date":     map[string]any{"equals": date},
			},
			{
				"and": []map[string]any{
					{
						"property": TaskFieldStatus,
						"status":   map[string]any{"does_not_equal": "Done"},
					},
					{
						"property": TaskFieldDue,
						"date":     map[string]any{"on_or_before": date},
					},
				},
			},
		},
	}

	resp, err := r.client.QueryDatabase(ctx, r.databaseID, map[string]any{"filter": filter})
	if err != nil {
		return nil, err
	}

	tasks := make([]model.Task, 0, len(resp.Results))
	for _, raw := range resp.Results {
		tasks = append(tasks, taskFromNotion(raw))
	}
	return tasks, nil
}

func (r *TaskRepository) ListTasks(ctx context.Context, req model.ListTasksRequest) ([]model.Task, error) {
	if strings.TrimSpace(r.databaseID) == "" {
		return nil, fmt.Errorf("%w: missing notion.tasks_db_id in config", ErrNotionNotConfigured)
	}

	payload := map[string]any{"page_size": normalizeLimit(req.Limit)}
	filter := buildTaskListFilter(req)
	if len(filter) > 0 {
		payload["filter"] = filter
	}

	resp, err := r.client.QueryDatabase(ctx, r.databaseID, payload)
	if err != nil {
		return nil, err
	}

	tasks := make([]model.Task, 0, len(resp.Results))
	for _, raw := range resp.Results {
		tasks = append(tasks, taskFromNotion(raw))
	}
	return tasks, nil
}

func (r *TaskRepository) UpdateTask(ctx context.Context, req model.UpdateTaskRequest) (model.Task, error) {
	properties := buildTaskUpdateProperties(req)
	raw, err := r.client.UpdatePage(ctx, req.TaskID, properties)
	if err != nil {
		return model.Task{}, err
	}
	return taskFromNotion(raw), nil
}

func BuildTaskCreateProperties(req model.TaskRequest) map[string]any {
	properties := map[string]any{
		TaskFieldName: titleProperty(req.Title),
	}
	if req.Status != "" {
		properties[TaskFieldStatus] = statusProperty(req.Status)
	}
	if req.Priority != "" {
		properties[TaskFieldPriority] = selectProperty(req.Priority)
	}
	if req.Due != "" {
		properties[TaskFieldDue] = dateProperty(req.Due)
	}
	if req.ProjectID != "" {
		properties[TaskFieldProject] = relationProperty(req.ProjectID)
	}
	if req.Notes != "" {
		properties[TaskFieldNotes] = richTextProperty(req.Notes)
	}
	return properties
}

func buildTaskUpdateProperties(req model.UpdateTaskRequest) map[string]any {
	properties := map[string]any{}
	if req.Title != nil {
		properties[TaskFieldName] = titleProperty(*req.Title)
	}
	if req.Status != nil {
		properties[TaskFieldStatus] = statusProperty(*req.Status)
	}
	if req.Priority != nil {
		properties[TaskFieldPriority] = selectProperty(*req.Priority)
	}
	if req.Due != nil {
		if strings.TrimSpace(*req.Due) == "" {
			properties[TaskFieldDue] = clearDateProperty()
		} else {
			properties[TaskFieldDue] = dateProperty(*req.Due)
		}
	}
	if req.ProjectID != nil {
		if strings.TrimSpace(*req.ProjectID) == "" {
			properties[TaskFieldProject] = clearRelationProperty()
		} else {
			properties[TaskFieldProject] = relationProperty(*req.ProjectID)
		}
	}
	return properties
}

func buildTaskListFilter(req model.ListTasksRequest) map[string]any {
	var filters []map[string]any
	if status := strings.TrimSpace(req.Status); status != "" {
		filters = append(filters, map[string]any{
			"property": TaskFieldStatus,
			"status":   map[string]any{"equals": status},
		})
	}
	if projectID := strings.TrimSpace(req.ProjectID); projectID != "" {
		filters = append(filters, map[string]any{
			"property": TaskFieldProject,
			"relation": map[string]any{"contains": projectID},
		})
	}
	if len(filters) == 0 {
		return nil
	}
	if len(filters) == 1 {
		return filters[0]
	}
	return map[string]any{"and": filters}
}

func taskFromRequest(req model.TaskRequest) model.Task {
	return model.Task{
		Title:     req.Title,
		ProjectID: req.ProjectID,
		Due:       req.Due,
		Priority:  req.Priority,
		Status:    req.Status,
		Notes:     req.Notes,
	}
}

func taskFromNotion(raw map[string]any) model.Task {
	task := model.Task{
		ID:             stringValue(raw["id"]),
		URL:            stringValue(raw["url"]),
		CreatedTime:    stringValue(raw["created_time"]),
		LastEditedTime: stringValue(raw["last_edited_time"]),
		Raw:            raw,
	}
	props, _ := raw["properties"].(map[string]any)
	task.Title = GetTitle(props, taskTitleCandidates)
	task.Status = GetStatusOrSelect(props, taskStatusCandidates)
	task.Priority = GetStatusOrSelect(props, taskPriorityCandidates)
	task.ProjectID = GetFirstRelationID(props, taskProjectCandidates)
	task.Due = GetDate(props, taskDueCandidates)
	task.Notes = readRichText(props[TaskFieldNotes])
	return task
}

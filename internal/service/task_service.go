package service

import (
	"context"
	"errors"
	"strings"

	"notion_agent/internal/model"
)

type TaskRepository interface {
	CreateTask(ctx context.Context, req model.TaskRequest) (model.Task, error)
	ListTodayTasks(ctx context.Context, date string) ([]model.Task, error)
	ListTasks(ctx context.Context, req model.ListTasksRequest) ([]model.Task, error)
	UpdateTask(ctx context.Context, req model.UpdateTaskRequest) (model.Task, error)
}

type TaskService struct {
	repo     TaskRepository
	dryRun   bool
	timezone string
}

func NewTaskService(repo TaskRepository, dryRun bool, timezone string) *TaskService {
	return &TaskService{repo: repo, dryRun: dryRun, timezone: timezone}
}

func (s *TaskService) CreateTask(ctx context.Context, req model.TaskRequest) (model.Task, bool, error) {
	normalized, err := normalizeTask(req)
	if err != nil {
		return model.Task{}, s.dryRun, err
	}
	if s.dryRun {
		return taskPreview(normalized), true, nil
	}
	task, err := s.repo.CreateTask(ctx, normalized)
	return task, false, err
}

func (s *TaskService) CreateActionTask(ctx context.Context, req model.TaskRequest) (model.Task, error) {
	normalized, err := normalizeActionTask(req)
	if err != nil {
		return model.Task{}, err
	}
	return s.repo.CreateTask(ctx, normalized)
}

func (s *TaskService) CreateTasksBatch(ctx context.Context, reqs []model.TaskRequest) ([]model.BatchTaskResult, bool, error) {
	if len(reqs) > 50 {
		return nil, s.dryRun, errors.New("single batch can contain at most 50 tasks")
	}
	results := make([]model.BatchTaskResult, 0, len(reqs))
	for i, req := range reqs {
		task, dryRun, err := s.CreateTask(ctx, req)
		result := model.BatchTaskResult{Index: i, OK: err == nil, DryRun: dryRun}
		if err != nil {
			result.Error = err.Error()
		} else {
			result.Task = &task
			result.Preview = dryRun
		}
		results = append(results, result)
	}
	return results, s.dryRun, nil
}

func (s *TaskService) ListTodayTasks(ctx context.Context) (string, []model.Task, error) {
	date := model.TodayIn(s.timezone)
	tasks, err := s.repo.ListTodayTasks(ctx, date)
	return date, tasks, err
}

func (s *TaskService) ListTasks(ctx context.Context, req model.ListTasksRequest) ([]model.Task, error) {
	return s.repo.ListTasks(ctx, req)
}

func (s *TaskService) UpdateTask(ctx context.Context, req model.UpdateTaskRequest) (model.Task, error) {
	normalized, err := normalizeUpdateTask(req)
	if err != nil {
		return model.Task{}, err
	}
	return s.repo.UpdateTask(ctx, normalized)
}

func normalizeTask(req model.TaskRequest) (model.TaskRequest, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return model.TaskRequest{}, errors.New("title is required")
	}
	if err := model.ValidateDate(req.Due); err != nil {
		return model.TaskRequest{}, err
	}
	if strings.TrimSpace(req.Status) == "" {
		req.Status = "Not started"
	}
	return req, nil
}

func normalizeActionTask(req model.TaskRequest) (model.TaskRequest, error) {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return model.TaskRequest{}, errors.New("title is required")
	}
	if err := model.ValidateDate(req.Due); err != nil {
		return model.TaskRequest{}, err
	}
	if strings.TrimSpace(req.Status) == "" {
		req.Status = "Todo"
	}
	return req, nil
}

func normalizeUpdateTask(req model.UpdateTaskRequest) (model.UpdateTaskRequest, error) {
	req.TaskID = strings.TrimSpace(req.TaskID)
	if req.TaskID == "" {
		return model.UpdateTaskRequest{}, errors.New("task_id is required")
	}
	if req.Title == nil && req.Status == nil && req.Priority == nil && req.ProjectID == nil && req.Due == nil {
		return model.UpdateTaskRequest{}, errors.New("at least one update field is required")
	}
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		req.Title = &trimmed
	}
	if req.Status != nil {
		trimmed := strings.TrimSpace(*req.Status)
		req.Status = &trimmed
	}
	if req.Priority != nil {
		trimmed := strings.TrimSpace(*req.Priority)
		req.Priority = &trimmed
	}
	if req.ProjectID != nil {
		trimmed := strings.TrimSpace(*req.ProjectID)
		req.ProjectID = &trimmed
	}
	if req.Due != nil {
		trimmed := strings.TrimSpace(*req.Due)
		if err := model.ValidateDate(trimmed); err != nil {
			return model.UpdateTaskRequest{}, err
		}
		req.Due = &trimmed
	}
	return req, nil
}

func taskPreview(req model.TaskRequest) model.Task {
	return model.Task{
		Title:     req.Title,
		ProjectID: req.ProjectID,
		Due:       req.Due,
		Priority:  req.Priority,
		Status:    req.Status,
		Notes:     req.Notes,
	}
}

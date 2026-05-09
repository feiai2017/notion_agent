package http

import (
	"context"

	"notion_agent/internal/model"
)

type mockTaskRepo struct{}

func (m *mockTaskRepo) CreateTask(ctx context.Context, req model.TaskRequest) (model.Task, error) {
	return model.Task{Title: req.Title, Status: req.Status}, nil
}

func (m *mockTaskRepo) ListTodayTasks(ctx context.Context, date string) ([]model.Task, error) {
	return []model.Task{}, nil
}

func (m *mockTaskRepo) ListTasks(ctx context.Context, req model.ListTasksRequest) ([]model.Task, error) {
	return []model.Task{
		{
			ID:             "task-page-id",
			Title:          "Task name",
			Status:         "Todo",
			Priority:       "High",
			URL:            "https://www.notion.so/task-page-id",
			ProjectID:      "project-page-id",
			ProjectName:    "Project name",
			Due:            "2026-05-08",
			CreatedTime:    "2026-05-08T00:00:00.000Z",
			LastEditedTime: "2026-05-08T01:00:00.000Z",
			Raw:            map[string]any{"object": "page"},
		},
	}, nil
}

func (m *mockTaskRepo) UpdateTask(ctx context.Context, req model.UpdateTaskRequest) (model.Task, error) {
	return model.Task{ID: req.TaskID}, nil
}

type mockProjectRepo struct{}

func (m *mockProjectRepo) ListActiveProjects(ctx context.Context) ([]model.Project, error) {
	return []model.Project{}, nil
}

func (m *mockProjectRepo) ListProjects(ctx context.Context, req model.ListProjectsRequest) ([]model.Project, error) {
	return []model.Project{
		{
			ID:             "project-page-id",
			Name:           "Project name",
			Status:         "In progress",
			URL:            "https://www.notion.so/project-page-id",
			CreatedTime:    "2026-05-08T00:00:00.000Z",
			LastEditedTime: "2026-05-08T01:00:00.000Z",
			IsActive:       true,
			Raw:            map[string]any{"object": "page"},
		},
	}, nil
}

type mockReviewRepo struct{}

func (m *mockReviewRepo) CreateReview(ctx context.Context, review model.Review) (model.Review, error) {
	return review, nil
}

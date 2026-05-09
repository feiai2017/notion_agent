package service

import (
	"context"
	"testing"

	"notion_agent/internal/model"
)

type mockTaskRepo struct {
	createCalled bool
}

func (m *mockTaskRepo) CreateTask(ctx context.Context, req model.TaskRequest) (model.Task, error) {
	m.createCalled = true
	return model.Task{Title: req.Title}, nil
}

func (m *mockTaskRepo) ListTodayTasks(ctx context.Context, date string) ([]model.Task, error) {
	return nil, nil
}

func (m *mockTaskRepo) ListTasks(ctx context.Context, req model.ListTasksRequest) ([]model.Task, error) {
	return nil, nil
}

func (m *mockTaskRepo) UpdateTask(ctx context.Context, req model.UpdateTaskRequest) (model.Task, error) {
	return model.Task{ID: req.TaskID}, nil
}

func TestTaskServiceDryRunDoesNotCallRepository(t *testing.T) {
	repo := &mockTaskRepo{}
	svc := NewTaskService(repo, true, "Asia/Taipei")

	task, dryRun, err := svc.CreateTask(context.Background(), model.TaskRequest{Title: "dry run task"})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}
	if !dryRun {
		t.Fatal("expected dry_run true")
	}
	if repo.createCalled {
		t.Fatal("repository should not be called in dry_run mode")
	}
	if task.Title != "dry run task" || task.Status != "Not started" {
		t.Fatalf("unexpected preview task: %+v", task)
	}
}

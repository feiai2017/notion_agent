package service

import (
	"context"

	"notion_agent/internal/model"
)

type ProjectRepository interface {
	ListActiveProjects(ctx context.Context) ([]model.Project, error)
	ListProjects(ctx context.Context, req model.ListProjectsRequest) ([]model.Project, error)
}

type ProjectService struct {
	repo ProjectRepository
}

func NewProjectService(repo ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) ListActiveProjects(ctx context.Context) ([]model.Project, error) {
	return s.repo.ListActiveProjects(ctx)
}

func (s *ProjectService) ListProjects(ctx context.Context, req model.ListProjectsRequest) ([]model.Project, error) {
	return s.repo.ListProjects(ctx, req)
}

package notion

import (
	"context"
	"fmt"
	"strings"

	"notion_agent/internal/model"
)

const (
	ProjectFieldName     = "Name"
	ProjectFieldStatus   = "Status"
	ProjectFieldIsActive = "主要推进项目"
)

var (
	projectNameCandidates   = []string{"Name", "Project name", "项目名称", "名称"}
	projectStatusCandidates = []string{"Status", "状态"}
)

type ProjectRepository struct {
	client     DatabaseClient
	databaseID string
}

func NewProjectRepository(client DatabaseClient, databaseID string) *ProjectRepository {
	return &ProjectRepository{client: client, databaseID: databaseID}
}

func (r *ProjectRepository) ListActiveProjects(ctx context.Context) ([]model.Project, error) {
	if strings.TrimSpace(r.databaseID) == "" {
		return nil, fmt.Errorf("%w: missing notion.projects_db_id in config", ErrNotionNotConfigured)
	}

	filter := map[string]any{
		"property": ProjectFieldIsActive,
		"checkbox": map[string]any{"equals": true},
	}
	resp, err := r.client.QueryDatabase(ctx, r.databaseID, map[string]any{"filter": filter})
	if err != nil {
		return nil, err
	}

	projects := make([]model.Project, 0, len(resp.Results))
	for _, raw := range resp.Results {
		projects = append(projects, projectFromNotion(raw))
	}
	return projects, nil
}

func (r *ProjectRepository) ListProjects(ctx context.Context, req model.ListProjectsRequest) ([]model.Project, error) {
	if strings.TrimSpace(r.databaseID) == "" {
		return nil, fmt.Errorf("%w: missing notion.projects_db_id in config", ErrNotionNotConfigured)
	}

	payload := map[string]any{"page_size": normalizeLimit(req.Limit)}
	if strings.TrimSpace(req.Status) != "" {
		payload["filter"] = map[string]any{
			"property": ProjectFieldStatus,
			"status":   map[string]any{"equals": strings.TrimSpace(req.Status)},
		}
	}

	resp, err := r.client.QueryDatabase(ctx, r.databaseID, payload)
	if err != nil {
		return nil, err
	}

	projects := make([]model.Project, 0, len(resp.Results))
	for _, raw := range resp.Results {
		projects = append(projects, projectFromNotion(raw))
	}
	return projects, nil
}

func projectFromNotion(raw map[string]any) model.Project {
	project := model.Project{
		ID:             stringValue(raw["id"]),
		URL:            stringValue(raw["url"]),
		CreatedTime:    stringValue(raw["created_time"]),
		LastEditedTime: stringValue(raw["last_edited_time"]),
		Raw:            raw,
	}
	props, _ := raw["properties"].(map[string]any)
	project.Name = GetTitle(props, projectNameCandidates)
	project.Status = GetStatusOrSelect(props, projectStatusCandidates)
	project.IsActive = readCheckbox(props[ProjectFieldIsActive])
	return project
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

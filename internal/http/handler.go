package http

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	nethttp "net/http"

	"notion_agent/internal/agent"
	"notion_agent/internal/model"
	"notion_agent/internal/notion"
	"notion_agent/internal/service"
)

type Handler struct {
	logger         *slog.Logger
	taskService    *service.TaskService
	projectService *service.ProjectService
	reviewService  *service.ReviewService
	agentExecutor  *agent.Executor
}

func NewHandler(deps Dependencies) *Handler {
	return &Handler{
		logger:         deps.Logger,
		taskService:    deps.TaskService,
		projectService: deps.ProjectService,
		reviewService:  deps.ReviewService,
		agentExecutor:  deps.AgentExecutor,
	}
}

func (h *Handler) Health(w nethttp.ResponseWriter, r *nethttp.Request) {
	writeJSON(w, nethttp.StatusOK, map[string]any{
		"ok":      true,
		"service": "notion-agent-server",
		"version": "dev",
	})
}

func (h *Handler) ListTodayTasks(w nethttp.ResponseWriter, r *nethttp.Request) {
	date, tasks, err := h.taskService.ListTodayTasks(r.Context())
	if err != nil {
		writeError(w, nethttp.StatusBadGateway, "notion_error", err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.TodayTasksResponse{Date: date, Tasks: tasks})
}

func (h *Handler) CreateTask(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req model.TaskRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	task, dryRun, err := h.taskService.CreateTask(r.Context(), req)
	if err != nil {
		writeError(w, statusForError(err), codeForStatus(statusForError(err)), err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.CreateTaskResponse{OK: true, DryRun: dryRun, Task: task})
}

func (h *Handler) CreateTasksBatch(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req model.BatchCreateTasksRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	results, dryRun, err := h.taskService.CreateTasksBatch(r.Context(), req.Tasks)
	if err != nil {
		writeError(w, nethttp.StatusBadRequest, "bad_request", err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.BatchCreateTasksResponse{OK: true, DryRun: dryRun, Results: results})
}

func (h *Handler) ListActiveProjects(w nethttp.ResponseWriter, r *nethttp.Request) {
	projects, err := h.projectService.ListActiveProjects(r.Context())
	if err != nil {
		writeError(w, nethttp.StatusBadGateway, "notion_error", err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.ActiveProjectsResponse{Projects: projects})
}

func (h *Handler) CreateDailyReview(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req model.DailyReviewRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	review, dryRun, err := h.reviewService.CreateDailyReview(r.Context(), req)
	if err != nil {
		writeError(w, statusForError(err), codeForStatus(statusForError(err)), err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.CreateReviewResponse{OK: true, DryRun: dryRun, Review: review})
}

func (h *Handler) CreateWeeklyReview(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req model.WeeklyReviewRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	review, dryRun, err := h.reviewService.CreateWeeklyReview(r.Context(), req)
	if err != nil {
		writeError(w, statusForError(err), codeForStatus(statusForError(err)), err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.CreateReviewResponse{OK: true, DryRun: dryRun, Review: review})
}

func (h *Handler) AgentCommand(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req struct {
		Text string `json:"text"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	resp, err := h.agentExecutor.Execute(r.Context(), req.Text)
	if err != nil {
		writeError(w, statusForError(err), codeForStatus(statusForError(err)), err.Error())
		return
	}
	if !resp.OK {
		writeJSON(w, nethttp.StatusBadRequest, resp)
		return
	}
	writeJSON(w, nethttp.StatusOK, resp)
}

func (h *Handler) ProjectsList(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req model.ListProjectsRequest
	if !decodeOptionalJSON(w, r, &req) {
		return
	}
	projects, err := h.projectService.ListProjects(r.Context(), req)
	if err != nil {
		h.logEndpointError("/projects/list", err)
		writeError(w, statusForError(err), codeForStatus(statusForError(err)), err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.DataResponse{
		OK:   true,
		Data: map[string]any{"projects": projectActionDTOs(projects, req.IncludeRaw)},
	})
}

func (h *Handler) TasksList(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req model.ListTasksRequest
	if !decodeOptionalJSON(w, r, &req) {
		return
	}
	tasks, err := h.taskService.ListTasks(r.Context(), req)
	if err != nil {
		h.logEndpointError("/tasks/list", err)
		writeError(w, statusForError(err), codeForStatus(statusForError(err)), err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.DataResponse{
		OK:   true,
		Data: map[string]any{"tasks": taskActionDTOs(tasks, req.IncludeRaw)},
	})
}

func (h *Handler) TasksCreate(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req model.TaskRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	task, err := h.taskService.CreateActionTask(r.Context(), req)
	if err != nil {
		h.logEndpointError("/tasks/create", err)
		writeError(w, statusForError(err), codeForStatus(statusForError(err)), err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.DataResponse{
		OK:   true,
		Data: map[string]any{"task": task},
	})
}

func (h *Handler) TasksUpdate(w nethttp.ResponseWriter, r *nethttp.Request) {
	var req model.UpdateTaskRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	task, err := h.taskService.UpdateTask(r.Context(), req)
	if err != nil {
		h.logEndpointError("/tasks/update", err)
		writeError(w, statusForError(err), codeForStatus(statusForError(err)), err.Error())
		return
	}
	writeJSON(w, nethttp.StatusOK, model.DataResponse{
		OK:   true,
		Data: map[string]any{"task": task},
	})
}

func decodeJSON(w nethttp.ResponseWriter, r *nethttp.Request, out any) bool {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		writeError(w, nethttp.StatusBadRequest, "bad_request", "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func decodeOptionalJSON(w nethttp.ResponseWriter, r *nethttp.Request, out any) bool {
	if err := decodeJSONBodyOptional(r, out); err != nil {
		writeError(w, nethttp.StatusBadRequest, "bad_request", "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func decodeJSONBodyOptional(r *nethttp.Request, out any) error {
	if r.Body == nil {
		return nil
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	return nil
}

func writeJSON(w nethttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w nethttp.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, model.ErrorResponse{
		OK: false,
		Error: model.ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}

func (h *Handler) logEndpointError(endpoint string, err error) {
	if h.logger == nil || err == nil {
		return
	}
	attrs := []any{
		slog.String("endpoint", endpoint),
		slog.String("error", err.Error()),
	}
	var notionErr notion.APIError
	if errors.As(err, &notionErr) {
		attrs = append(attrs,
			slog.Int("notion_status_code", notionErr.StatusCode),
			slog.String("notion_response_body", notionErr.Body),
		)
	}
	h.logger.Error("request failed", attrs...)
}

func statusForError(err error) int {
	if err == nil {
		return nethttp.StatusOK
	}
	msg := err.Error()
	if errors.Is(err, agent.ErrUnsupportedCommand) || msg == "title is required" || msg == "summary is required" || msg == "date must be YYYY-MM-DD" || msg == "task_id is required" || msg == "at least one update field is required" {
		return nethttp.StatusBadRequest
	}
	return nethttp.StatusBadGateway
}

func codeForStatus(status int) string {
	if status >= 500 {
		return "notion_error"
	}
	return "bad_request"
}

type projectActionDTO struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Status         string         `json:"status"`
	URL            string         `json:"url"`
	CreatedTime    string         `json:"created_time"`
	LastEditedTime string         `json:"last_edited_time"`
	IsActive       bool           `json:"is_active"`
	Raw            map[string]any `json:"raw,omitempty"`
}

type taskActionDTO struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Status         string         `json:"status"`
	Priority       string         `json:"priority"`
	URL            string         `json:"url"`
	ProjectID      string         `json:"project_id"`
	ProjectName    string         `json:"project_name"`
	Due            string         `json:"due"`
	CreatedTime    string         `json:"created_time"`
	LastEditedTime string         `json:"last_edited_time"`
	Raw            map[string]any `json:"raw,omitempty"`
}

func projectActionDTOs(projects []model.Project, includeRaw bool) []projectActionDTO {
	out := make([]projectActionDTO, 0, len(projects))
	for _, project := range projects {
		dto := projectActionDTO{
			ID:             project.ID,
			Name:           project.Name,
			Status:         project.Status,
			URL:            project.URL,
			CreatedTime:    project.CreatedTime,
			LastEditedTime: project.LastEditedTime,
			IsActive:       project.IsActive,
		}
		if includeRaw {
			dto.Raw = project.Raw
		}
		out = append(out, dto)
	}
	return out
}

func taskActionDTOs(tasks []model.Task, includeRaw bool) []taskActionDTO {
	out := make([]taskActionDTO, 0, len(tasks))
	for _, task := range tasks {
		dto := taskActionDTO{
			ID:             task.ID,
			Name:           task.Title,
			Status:         task.Status,
			Priority:       task.Priority,
			URL:            task.URL,
			ProjectID:      task.ProjectID,
			ProjectName:    task.ProjectName,
			Due:            task.Due,
			CreatedTime:    task.CreatedTime,
			LastEditedTime: task.LastEditedTime,
		}
		if includeRaw {
			dto.Raw = task.Raw
		}
		out = append(out, dto)
	}
	return out
}

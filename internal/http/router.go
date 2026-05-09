package http

import (
	"log/slog"
	nethttp "net/http"

	"notion_agent/internal/agent"
	"notion_agent/internal/service"
)

type Dependencies struct {
	Logger         *slog.Logger
	TaskService    *service.TaskService
	ProjectService *service.ProjectService
	ReviewService  *service.ReviewService
	AgentExecutor  *agent.Executor
}

func NewRouter(deps Dependencies) nethttp.Handler {
	handler := NewHandler(deps)
	mux := nethttp.NewServeMux()

	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /api/tasks/today", handler.ListTodayTasks)
	mux.HandleFunc("POST /api/tasks", handler.CreateTask)
	mux.HandleFunc("POST /api/tasks/batch", handler.CreateTasksBatch)
	mux.HandleFunc("GET /api/projects/active", handler.ListActiveProjects)
	mux.HandleFunc("POST /api/reviews/daily", handler.CreateDailyReview)
	mux.HandleFunc("POST /api/reviews/weekly", handler.CreateWeeklyReview)
	mux.HandleFunc("POST /api/agent/command", handler.AgentCommand)
	mux.HandleFunc("POST /projects/list", handler.ProjectsList)
	mux.HandleFunc("POST /tasks/list", handler.TasksList)
	mux.HandleFunc("POST /tasks/create", handler.TasksCreate)
	mux.HandleFunc("POST /tasks/update", handler.TasksUpdate)

	return RecoverMiddleware(deps.Logger)(LoggingMiddleware(deps.Logger)(CORSMiddleware(mux)))
}

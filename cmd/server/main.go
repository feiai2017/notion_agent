package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notion_agent/internal/agent"
	"notion_agent/internal/config"
	apphttp "notion_agent/internal/http"
	"notion_agent/internal/logging"
	"notion_agent/internal/notion"
	"notion_agent/internal/service"
)

func main() {
	configPath := flag.String("config", "config/config.yaml", "path to config file")
	flag.Parse()

	logger := logging.New()

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Error("failed to load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	addr := fmt.Sprintf(":%d", cfg.Server.Port)

	logger.Info("config loaded", slog.String("path", *configPath))
	logger.Info("dry_run status", slog.Bool("dry_run", cfg.App.DryRun))
	logger.Info("notion databases configured",
		slog.Bool("tasks_db_id", cfg.Notion.TasksDBID != ""),
		slog.Bool("projects_db_id", cfg.Notion.ProjectsDBID != ""),
		slog.Bool("review_db_id", cfg.Notion.ReviewDBID != ""),
	)

	httpClient := &http.Client{Timeout: 15 * time.Second}
	notionClient := notion.NewClient(cfg.Notion.Token, httpClient)

	taskRepo := notion.NewTaskRepository(notionClient, cfg.Notion.TasksDBID)
	projectRepo := notion.NewProjectRepository(notionClient, cfg.Notion.ProjectsDBID)
	reviewRepo := notion.NewReviewRepository(notionClient, cfg.Notion.ReviewDBID)

	taskSvc := service.NewTaskService(taskRepo, cfg.App.DryRun, cfg.App.Timezone)
	projectSvc := service.NewProjectService(projectRepo)
	reviewSvc := service.NewReviewService(reviewRepo, cfg.App.DryRun, cfg.App.Timezone)
	_ = service.NewPlanningService()

	parser := agent.NewRuleBasedParser(cfg.App.Timezone)
	executor := agent.NewExecutor(parser, taskSvc)

	router := apphttp.NewRouter(apphttp.Dependencies{
		Logger:         logger,
		TaskService:    taskSvc,
		ProjectService: projectSvc,
		ReviewService:  reviewSvc,
		AgentExecutor:  executor,
	})

	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeoutSeconds) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeoutSeconds) * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server starting", slog.String("addr", addr))
		errCh <- server.ListenAndServe()
	}()

	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-stopCh:
		logger.Info("shutdown signal received", slog.String("signal", sig.String()))
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("server shutdown failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	logger.Info("server stopped")
}

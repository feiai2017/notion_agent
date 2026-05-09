package config

import (
	"strings"
	"testing"
)

func TestLoadDefaultsPortAndAppSettings(t *testing.T) {
	cfg, err := Load("testdata/config.yaml")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.Port != 8080 {
		t.Fatalf("expected default port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeoutSeconds != 10 {
		t.Fatalf("expected default read timeout 10, got %d", cfg.Server.ReadTimeoutSeconds)
	}
	if cfg.Server.WriteTimeoutSeconds != 20 {
		t.Fatalf("expected default write timeout 20, got %d", cfg.Server.WriteTimeoutSeconds)
	}
	if cfg.App.Timezone != "Asia/Shanghai" {
		t.Fatalf("expected default timezone, got %s", cfg.App.Timezone)
	}
}

func TestLoadParsesNotionConfig(t *testing.T) {
	cfg, err := Load("testdata/config.yaml")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Notion.Token != "yaml-token" {
		t.Fatalf("expected yaml token, got %s", cfg.Notion.Token)
	}
	if cfg.Notion.ProjectsDBID != "yaml-projects-db" {
		t.Fatalf("expected yaml projects database id, got %s", cfg.Notion.ProjectsDBID)
	}
	if cfg.Notion.TasksDBID != "yaml-tasks-db" {
		t.Fatalf("expected yaml tasks database id, got %s", cfg.Notion.TasksDBID)
	}
}

func TestLoadMissingRequiredConfig(t *testing.T) {
	_, err := Load("testdata/missing-token.yaml")
	if err == nil {
		t.Fatal("expected missing token error")
	}
	if !strings.Contains(err.Error(), "missing notion.token in config") {
		t.Fatalf("expected clear missing token error, got %v", err)
	}
}

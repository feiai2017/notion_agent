package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server ServerConfig `yaml:"server" json:"server"`
	Notion NotionConfig `yaml:"notion" json:"notion"`
	App    AppConfig    `yaml:"app" json:"app"`
}

type ServerConfig struct {
	Port                int    `yaml:"port" json:"port"`
	BaseURL             string `yaml:"base_url" json:"base_url"`
	ReadTimeoutSeconds  int    `yaml:"read_timeout_seconds" json:"read_timeout_seconds"`
	WriteTimeoutSeconds int    `yaml:"write_timeout_seconds" json:"write_timeout_seconds"`
}

type NotionConfig struct {
	Token        string `yaml:"token" json:"token"`
	ProjectsDBID string `yaml:"projects_db_id" json:"projects_db_id"`
	TasksDBID    string `yaml:"tasks_db_id" json:"tasks_db_id"`
	ReviewDBID   string `yaml:"review_db_id" json:"review_db_id"`
}

type AppConfig struct {
	Timezone string `yaml:"timezone" json:"timezone"`
	DryRun   bool   `yaml:"dry_run" json:"dry_run"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file %q failed: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config file %q failed: %w", path, err)
	}

	applyDefaults(&cfg)
	if err := validate(cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.ReadTimeoutSeconds == 0 {
		cfg.Server.ReadTimeoutSeconds = 10
	}
	if cfg.Server.WriteTimeoutSeconds == 0 {
		cfg.Server.WriteTimeoutSeconds = 20
	}
	if cfg.App.Timezone == "" {
		cfg.App.Timezone = "Asia/Shanghai"
	}
}

func validate(cfg Config) error {
	if cfg.Notion.Token == "" {
		return fmt.Errorf("missing notion.token in config")
	}
	if cfg.Notion.ProjectsDBID == "" {
		return fmt.Errorf("missing notion.projects_db_id in config")
	}
	if cfg.Notion.TasksDBID == "" {
		return fmt.Errorf("missing notion.tasks_db_id in config")
	}
	return nil
}

package agent

import (
	"context"
	"errors"
	"strings"
	"time"

	"notion_agent/internal/model"
)

var ErrUnsupportedCommand = errors.New("unsupported command")

type Parser interface {
	Parse(ctx context.Context, text string, now time.Time) (Command, error)
}

type RuleBasedParser struct {
	timezone string
}

func NewRuleBasedParser(timezone string) *RuleBasedParser {
	return &RuleBasedParser{timezone: timezone}
}

func (p *RuleBasedParser) Parse(ctx context.Context, text string, now time.Time) (Command, error) {
	_ = ctx
	normalized := strings.TrimSpace(text)
	if normalized == "" || !isCreateTaskCommand(normalized) {
		return Command{}, ErrUnsupportedCommand
	}

	loc, err := time.LoadLocation(p.timezone)
	if err == nil {
		now = now.In(loc)
	}

	task := model.TaskRequest{
		Title:    extractTitle(normalized),
		Due:      extractDue(normalized, now),
		Priority: extractPriority(normalized),
	}
	if task.Title == "" {
		return Command{}, ErrUnsupportedCommand
	}
	return Command{Intent: IntentCreateTask, Task: &task}, nil
}

func extractTitle(text string) string {
	for _, sep := range []string{"：", ":"} {
		if idx := strings.Index(text, sep); idx >= 0 && idx+len(sep) < len(text) {
			title := text[idx+len(sep):]
			for _, end := range []string{"，", ",", "。", "\n"} {
				if endIdx := strings.Index(title, end); endIdx >= 0 {
					title = title[:endIdx]
				}
			}
			return strings.TrimSpace(title)
		}
	}
	return ""
}

func extractDue(text string, now time.Time) string {
	switch {
	case strings.Contains(text, "后天"):
		return now.AddDate(0, 0, 2).Format(model.DateLayout)
	case strings.Contains(text, "明天"):
		return now.AddDate(0, 0, 1).Format(model.DateLayout)
	case strings.Contains(text, "今天"):
		return now.Format(model.DateLayout)
	default:
		return ""
	}
}

func extractPriority(text string) string {
	switch {
	case strings.Contains(text, "优先级高") || strings.Contains(text, "优先级 高"):
		return "High"
	case strings.Contains(text, "优先级中") || strings.Contains(text, "优先级 中"):
		return "Medium"
	case strings.Contains(text, "优先级低") || strings.Contains(text, "优先级 低"):
		return "Low"
	default:
		return ""
	}
}

func containsAny(text string, values []string) bool {
	for _, value := range values {
		if strings.Contains(text, value) {
			return true
		}
	}
	return false
}

func isCreateTaskCommand(text string) bool {
	if containsAny(text, []string{"添加任务", "新增任务", "创建任务"}) {
		return true
	}
	return strings.Contains(text, "任务") && containsAny(text, []string{"添加", "新增", "创建"})
}

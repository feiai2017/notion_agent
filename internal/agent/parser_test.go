package agent

import (
	"context"
	"testing"
	"time"
)

func TestRuleBasedParserCreateTask(t *testing.T) {
	parser := NewRuleBasedParser("Asia/Taipei")
	now := time.Date(2026, 4, 27, 9, 0, 0, 0, time.FixedZone("test", 8*60*60))

	cmd, err := parser.Parse(context.Background(), "明天帮我添加一个任务：完成 Notion Task 查询接口，优先级高", now)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if cmd.Intent != IntentCreateTask {
		t.Fatalf("expected intent create_task, got %s", cmd.Intent)
	}
	if cmd.Task == nil {
		t.Fatal("expected task")
	}
	if cmd.Task.Title != "完成 Notion Task 查询接口" {
		t.Fatalf("unexpected title: %s", cmd.Task.Title)
	}
	if cmd.Task.Due != "2026-04-28" {
		t.Fatalf("unexpected due: %s", cmd.Task.Due)
	}
	if cmd.Task.Priority != "High" {
		t.Fatalf("unexpected priority: %s", cmd.Task.Priority)
	}
}

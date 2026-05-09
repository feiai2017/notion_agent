package agent

import (
	"context"
	"errors"
	"time"

	"notion_agent/internal/model"
)

type TaskCreator interface {
	CreateTask(ctx context.Context, req model.TaskRequest) (model.Task, bool, error)
}

type Executor struct {
	parser Parser
	tasks  TaskCreator
}

func NewExecutor(parser Parser, tasks TaskCreator) *Executor {
	return &Executor{parser: parser, tasks: tasks}
}

func (e *Executor) Execute(ctx context.Context, text string) (CommandResponse, error) {
	cmd, err := e.parser.Parse(ctx, text, time.Now())
	if err != nil {
		if errors.Is(err, ErrUnsupportedCommand) {
			return CommandResponse{OK: false, Error: "unsupported command"}, nil
		}
		return CommandResponse{}, err
	}

	switch cmd.Intent {
	case IntentCreateTask:
		task, dryRun, err := e.tasks.CreateTask(ctx, *cmd.Task)
		if err != nil {
			return CommandResponse{}, err
		}
		return CommandResponse{
			OK:     true,
			Intent: cmd.Intent,
			Parsed: cmd,
			Result: model.CreateTaskResponse{OK: true, DryRun: dryRun, Task: task},
		}, nil
	default:
		return CommandResponse{OK: false, Error: "unsupported command"}, nil
	}
}

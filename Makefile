PORT ?= 8080

.PHONY: run test fmt vet health create-task-dry-run notion-projects-list notion-tasks-list docker-build docker-up docker-logs docker-down docker-restart

run:
	go run ./cmd/server -config config/config.yaml

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

health:
	curl http://localhost:$(PORT)/health

notion-projects-list:
	curl -X POST http://localhost:$(PORT)/projects/list \
		-H "Content-Type: application/json" \
		-d '{"limit":20}'

notion-tasks-list:
	curl -X POST http://localhost:$(PORT)/tasks/list \
		-H "Content-Type: application/json" \
		-d '{"status":"Todo","limit":20}'

create-task-dry-run:
	curl -X POST http://localhost:$(PORT)/api/tasks \
		-H "Content-Type: application/json" \
		-d '{"title":"Dry run task from Makefile","due":"2026-04-27","priority":"High","status":"Not started","notes":"created by make create-task-dry-run"}'

docker-build:
	docker compose build

docker-up:
	docker compose up -d

docker-logs:
	docker compose logs -f notion-agent

docker-down:
	docker compose down

docker-restart:
	docker compose restart notion-agent

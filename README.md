# Notion Agent Go Server

本项目是个人 Notion Agent 的本地 Go 中间服务 MVP。它接收 ChatGPT、前端或本地脚本发来的任务请求，把请求转换成对 Notion Project、Task、Review 数据库的结构化操作。

当前版本只实现 Go 服务框架、配置、Notion API 封装、任务/项目/复盘接口、简单中文规则 parser、日志、中间件、测试和文档。不包含真实 LLM 推理和复杂前端。

## 当前能力

- HTTP 服务和健康检查。
- 查询今日任务、创建任务、批量创建任务。
- 查询主要推进项目。
- 创建每日复盘、每周复盘。
- 简单自然语言入口，支持“添加/新增/创建任务”、今天/明天/后天、优先级高/中/低、冒号后的标题提取。
- `dry_run=true` 时不写入 Notion，只返回 preview。

## 目录结构

```text
cmd/server/main.go
internal/config
internal/http
internal/model
internal/notion
internal/service
internal/agent
internal/logging
config/config.example.yaml
```

## Configuration

服务默认读取：

```text
config/config.yaml
```

首次运行可以复制示例配置：

```bash
cp config/config.example.yaml config/config.yaml
```

然后编辑 `config/config.yaml`，填入真实 Notion Integration Token、Projects DB ID 和 Tasks DB ID。不要把真实 token 提交进仓库，`config/config.yaml` 已加入 `.gitignore`。

配置缺失时服务会启动失败，并输出类似 `missing notion.token in config` 的错误。

## 启动

```bash
go run ./cmd/server -config config/config.yaml
```

或：

```bash
make run
```

编译后启动：

```bash
go build -o notion-agent-server ./cmd/server
./notion-agent-server -config config/config.yaml
```

## Dry Run 配置

如需 dry run，可在 `config/config.yaml` 中增加：

```yaml
app:
  dry_run: true
```

## API 示例

```bash
curl http://localhost:8080/health
```

## Custom GPT Actions API

查询项目：

```bash
curl -X POST http://localhost:8080/projects/list \
  -H "Content-Type: application/json" \
  -d '{"limit":20}'
```

查询任务：

```bash
curl -X POST http://localhost:8080/tasks/list \
  -H "Content-Type: application/json" \
  -d '{"status":"Todo","limit":20}'
```

创建任务：

```bash
curl -X POST http://localhost:8080/tasks/create \
  -H "Content-Type: application/json" \
  -d '{"title":"测试任务","status":"Todo","priority":"High","due":"2026-05-08"}'
```

更新任务：

```bash
curl -X POST http://localhost:8080/tasks/update \
  -H "Content-Type: application/json" \
  -d '{"task_id":"replace_with_task_page_id","status":"Done"}'
```

默认字段映射在 `internal/notion/task_repository.go` 和 `internal/notion/project_repository.go`。如果你的 Notion 数据库字段名不同，优先调整这些文件中的候选字段名和字段常量。

## 旧 API 示例

```bash
curl http://localhost:8080/api/tasks/today
```

```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"完成 Go 服务基础框架","due":"2026-04-27","priority":"High","status":"Not started","notes":"optional"}'
```

```bash
curl -X POST http://localhost:8080/api/tasks/batch \
  -H "Content-Type: application/json" \
  -d '{"tasks":[{"title":"任务1","due":"2026-04-27","priority":"High"}]}'
```

```bash
curl http://localhost:8080/api/projects/active
```

```bash
curl -X POST http://localhost:8080/api/reviews/daily \
  -H "Content-Type: application/json" \
  -d '{"date":"2026-04-27","summary":"今天完成了 Go 服务框架","done":["完成配置读取"],"problems":["字段还没完全对齐"],"tomorrow":["补齐查询"],"mood":"正常"}'
```

```bash
curl -X POST http://localhost:8080/api/reviews/weekly \
  -H "Content-Type: application/json" \
  -d '{"week_start":"2026-04-27","week_end":"2026-05-03","summary":"本周完成 Go 服务 MVP","wins":["接口打通"],"problems":["字段映射需要确认"],"next_week_focus":["接入 LLM parser"]}'
```

```bash
curl -X POST http://localhost:8080/api/agent/command \
  -H "Content-Type: application/json" \
  -d '{"text":"明天帮我添加一个任务：完成 Notion Task 查询接口，优先级高"}'
```

## Notion 字段映射

字段映射集中在 repository 层，后续字段名不一致时优先修改这些文件：

- Task: `internal/notion/task_repository.go`
  - `Name`，title 类型
  - `Status`，status 类型
  - `Priority`，select 类型
  - `Due`，date 类型
  - `Project`，relation 类型
  - `Notes`，rich_text 类型
- Project: `internal/notion/project_repository.go`
  - `Name`，title 类型
  - `Status`，status 或 select 类型
  - `主要推进项目`，checkbox 类型
- Review: `internal/notion/review_repository.go`
  - `Name`，title 类型
  - `Type`，select 类型，值为 `Daily` 或 `Weekly`
  - `Date`，date 类型
  - `Summary`，rich_text 类型
  - `Content`，rich_text 类型

今日任务查询当前使用 `Due == 今天` 或 `Status != Done 且 Due <= 今天` 的基础 filter。若你的 Task 数据库有“今日关注”等字段，需要在 `TaskRepository.ListTodayTasks` 中调整 filter。

## 测试

```bash
go fmt ./...
go test ./...
make test
```

## 常见问题

- 缺少 Notion token：服务启动失败，并返回 `missing notion.token in config`。
- database id 配错：Notion API 会返回原始响应摘要，检查 `config/config.yaml`。
- 字段名和 Notion 不一致：修改 `internal/notion/*_repository.go` 中的字段常量。
- Windows 端口占用：修改 `config/config.yaml` 中的 `server.port`。

## 后续路线

- 接入 LLM parser，把自然语言稳定转成结构化操作。
- 接入 ChatGPT Actions 或 MCP。
- 每周计划自动生成。
- 每日/每周复盘自动写入和聚合。
- 项目进度 rollup 和状态同步。

## Docker 部署

项目入口是 `./cmd/server`，Docker 镜像内编译产物为 `/app/notion-agent-server`。Compose 会把本机 `config/config.yaml` 挂载到容器内。

构建和启动：

```bash
docker compose build
docker compose up -d
```

查看日志：

```bash
docker compose logs -f notion-agent
```

健康检查：

```bash
curl http://127.0.0.1:8080/health
```

详细说明见 `docs/deploy-docker.md`。

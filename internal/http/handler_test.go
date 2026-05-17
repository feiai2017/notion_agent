package http

import (
	"bytes"
	"encoding/json"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"notion_agent/internal/agent"
	"notion_agent/internal/service"
)

func TestHealthHandler(t *testing.T) {
	taskRepo := &mockTaskRepo{}
	taskSvc := service.NewTaskService(taskRepo, true, "Asia/Taipei")
	router := NewRouter(Dependencies{
		Logger:         slog.Default(),
		TaskService:    taskSvc,
		ProjectService: service.NewProjectService(&mockProjectRepo{}),
		ReviewService:  service.NewReviewService(&mockReviewRepo{}, true, "Asia/Taipei"),
		AgentExecutor:  agent.NewExecutor(agent.NewRuleBasedParser("Asia/Taipei"), taskSvc),
	})

	req := httptest.NewRequest(nethttp.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != nethttp.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body["ok"] != true {
		t.Fatalf("expected ok=true, got %v", body["ok"])
	}
}

func TestTasksCreateAction(t *testing.T) {
	taskRepo := &mockTaskRepo{}
	taskSvc := service.NewTaskService(taskRepo, false, "Asia/Shanghai")
	router := NewRouter(Dependencies{
		Logger:         slog.Default(),
		TaskService:    taskSvc,
		ProjectService: service.NewProjectService(&mockProjectRepo{}),
		ReviewService:  service.NewReviewService(&mockReviewRepo{}, true, "Asia/Shanghai"),
		AgentExecutor:  agent.NewExecutor(agent.NewRuleBasedParser("Asia/Shanghai"), taskSvc),
	})

	req := httptest.NewRequest(nethttp.MethodPost, "/tasks/create", bytes.NewBufferString(`{"title":"action task"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != nethttp.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body["ok"] != true {
		t.Fatalf("expected ok=true, got %v", body["ok"])
	}
}

func TestActionRoutesRequirePOST(t *testing.T) {
	taskRepo := &mockTaskRepo{}
	taskSvc := service.NewTaskService(taskRepo, false, "Asia/Shanghai")
	router := NewRouter(Dependencies{
		Logger:         slog.Default(),
		TaskService:    taskSvc,
		ProjectService: service.NewProjectService(&mockProjectRepo{}),
		ReviewService:  service.NewReviewService(&mockReviewRepo{}, true, "Asia/Shanghai"),
		AgentExecutor:  agent.NewExecutor(agent.NewRuleBasedParser("Asia/Shanghai"), taskSvc),
	})

	req := httptest.NewRequest(nethttp.MethodGet, "/tasks/list", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != nethttp.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", rec.Code)
	}
}

func TestProjectsListAcceptsOptionalJSONBody(t *testing.T) {
	router := testRouter()

	for _, tc := range []struct {
		name string
		body *bytes.Buffer
	}{
		{name: "no body", body: nil},
		{name: "empty object", body: bytes.NewBufferString(`{}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var req *nethttp.Request
			if tc.body == nil {
				req = httptest.NewRequest(nethttp.MethodPost, "/projects/list", nil)
			} else {
				req = httptest.NewRequest(nethttp.MethodPost, "/projects/list", tc.body)
			}
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			items := assertOKListResponse(t, rec, "projects")
			assertRawPresence(t, items, false)
		})
	}
}

func TestTasksListAcceptsOptionalJSONBody(t *testing.T) {
	router := testRouter()

	for _, tc := range []struct {
		name string
		body *bytes.Buffer
	}{
		{name: "no body", body: nil},
		{name: "empty object", body: bytes.NewBufferString(`{}`)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var req *nethttp.Request
			if tc.body == nil {
				req = httptest.NewRequest(nethttp.MethodPost, "/tasks/list", nil)
			} else {
				req = httptest.NewRequest(nethttp.MethodPost, "/tasks/list", tc.body)
			}
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			items := assertOKListResponse(t, rec, "tasks")
			assertRawPresence(t, items, false)
		})
	}
}

func TestActionListEndpointsIgnoreIncludeRaw(t *testing.T) {
	router := testRouter()

	for _, tc := range []struct {
		path string
		key  string
	}{
		{path: "/projects/list", key: "projects"},
		{path: "/tasks/list", key: "tasks"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(nethttp.MethodPost, tc.path, bytes.NewBufferString(`{"include_raw":true}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			items := assertOKListResponse(t, rec, tc.key)
			assertRawPresence(t, items, false)
		})
	}
}

func TestListEndpointsRejectInvalidJSON(t *testing.T) {
	router := testRouter()

	for _, path := range []string{"/projects/list", "/tasks/list"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(nethttp.MethodPost, path, bytes.NewBufferString(`{`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != nethttp.StatusBadRequest {
				t.Fatalf("expected status 400, got %d body=%s", rec.Code, rec.Body.String())
			}
			assertJSONContentType(t, rec)
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			if body["ok"] != false {
				t.Fatalf("expected ok=false, got %v", body["ok"])
			}
			if _, ok := body["error"].(map[string]any); !ok {
				t.Fatalf("expected error object, got %v", body["error"])
			}
		})
	}
}

func testRouter() nethttp.Handler {
	taskRepo := &mockTaskRepo{}
	taskSvc := service.NewTaskService(taskRepo, false, "Asia/Shanghai")
	return NewRouter(Dependencies{
		Logger:         slog.Default(),
		TaskService:    taskSvc,
		ProjectService: service.NewProjectService(&mockProjectRepo{}),
		ReviewService:  service.NewReviewService(&mockReviewRepo{}, true, "Asia/Shanghai"),
		AgentExecutor:  agent.NewExecutor(agent.NewRuleBasedParser("Asia/Shanghai"), taskSvc),
	})
}

func assertOKListResponse(t *testing.T, rec *httptest.ResponseRecorder, dataKey string) []any {
	t.Helper()
	if rec.Code != nethttp.StatusOK {
		t.Fatalf("expected status 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	assertJSONContentType(t, rec)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body["ok"] != true {
		t.Fatalf("expected ok=true, got %v", body["ok"])
	}
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected data object, got %v", body["data"])
	}
	items, ok := data[dataKey].([]any)
	if !ok {
		t.Fatalf("expected data.%s, got %v", dataKey, data)
	}
	return items
}

func assertJSONContentType(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}
}

func assertRawPresence(t *testing.T, items []any, wantRaw bool) {
	t.Helper()
	if len(items) == 0 {
		t.Fatal("expected at least one item")
	}
	item, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("expected object item, got %v", items[0])
	}
	_, hasRaw := item["raw"]
	if hasRaw != wantRaw {
		t.Fatalf("raw presence mismatch: got %v want %v item=%v", hasRaw, wantRaw, item)
	}
}

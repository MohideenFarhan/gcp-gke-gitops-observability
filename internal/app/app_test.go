package app

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	s := New("test-1.0.0", slog.New(slog.NewTextHandler(io.Discard, nil)))
	// Skip the brief readiness warm-up window.
	s.started = time.Now().Add(-time.Second)
	return s.Handler()
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealthReadyVersion(t *testing.T) {
	h := newTestServer(t)
	for _, path := range []string{"/healthz", "/readyz"} {
		if rec := do(t, h, http.MethodGet, path, ""); rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", path, rec.Code)
		}
	}
	rec := do(t, h, http.MethodGet, "/version", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /version = %d, want 200", rec.Code)
	}
	var v map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode /version: %v", err)
	}
	if v["version"] != "test-1.0.0" {
		t.Errorf("version = %q, want test-1.0.0", v["version"])
	}
}

func TestTaskLifecycle(t *testing.T) {
	h := newTestServer(t)

	rec := do(t, h, http.MethodPost, "/api/tasks", `{"title":"ship it"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/tasks = %d, want 201 (%s)", rec.Code, rec.Body)
	}
	var created Task
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created task: %v", err)
	}
	if created.ID != 1 || created.Title != "ship it" || created.Done {
		t.Errorf("unexpected created task: %+v", created)
	}

	rec = do(t, h, http.MethodGet, "/api/tasks", "")
	var list struct {
		Tasks []Task `json:"tasks"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Tasks) != 1 {
		t.Fatalf("list has %d tasks, want 1", len(list.Tasks))
	}

	rec = do(t, h, http.MethodPatch, "/api/tasks/1", `{"done":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH = %d, want 200", rec.Code)
	}
	var updated Task
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if !updated.Done {
		t.Error("task should be done after PATCH")
	}

	if rec := do(t, h, http.MethodDelete, "/api/tasks/1", ""); rec.Code != http.StatusNoContent {
		t.Errorf("DELETE = %d, want 204", rec.Code)
	}
	if rec := do(t, h, http.MethodGet, "/api/tasks/1", ""); rec.Code != http.StatusNotFound {
		t.Errorf("GET deleted task = %d, want 404", rec.Code)
	}
}

func TestCreateTaskValidation(t *testing.T) {
	h := newTestServer(t)
	for _, body := range []string{`{}`, `{"title":"  "}`, `not json`, `{"title":"x","bogus":1}`} {
		if rec := do(t, h, http.MethodPost, "/api/tasks", body); rec.Code != http.StatusBadRequest {
			t.Errorf("POST %s = %d, want 400", body, rec.Code)
		}
	}
}

func TestMetricsFormat(t *testing.T) {
	h := newTestServer(t)
	_ = do(t, h, http.MethodPost, "/api/tasks", `{"title":"measure me"}`)

	rec := do(t, h, http.MethodGet, "/metrics", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /metrics = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"# TYPE http_requests_total counter",
		"tasks_created_total 1",
		"tasks_open 1",
		"process_uptime_seconds",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics missing %q\n%s", want, body)
		}
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("Content-Type = %q, want text/plain", ct)
	}
}

// Package app implements a small, dependency-free HTTP service used to
// demonstrate a production-style GKE deployment: health and readiness
// probes, a version endpoint, Prometheus-format metrics, and an in-memory
// tasks API. Only the Go standard library is used.
package app

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Task is a single to-do item stored in memory.
type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// Server holds the service state. It is safe for concurrent use.
type Server struct {
	version string
	logger  *slog.Logger
	started time.Time

	mu     sync.Mutex
	tasks  map[int64]*Task
	nextID int64

	requestsTotal   atomic.Int64
	errorsTotal     atomic.Int64
	tasksCreated    atomic.Int64
	requestDuration atomic.Int64 // cumulative nanoseconds
}

// New returns a Server reporting the given build version.
func New(version string, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		version: version,
		logger:  logger,
		started: time.Now(),
		tasks:   make(map[int64]*Task),
		nextID:  1,
	}
}

// Handler returns the HTTP handler with all routes registered.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("GET /version", s.handleVersion)
	mux.HandleFunc("GET /metrics", s.handleMetrics)
	mux.HandleFunc("GET /api/tasks", s.handleListTasks)
	mux.HandleFunc("POST /api/tasks", s.handleCreateTask)
	mux.HandleFunc("GET /api/tasks/{id}", s.handleGetTask)
	mux.HandleFunc("PATCH /api/tasks/{id}", s.handleUpdateTask)
	mux.HandleFunc("DELETE /api/tasks/{id}", s.handleDeleteTask)
	return s.observe(mux)
}

// observe records request metrics and emits a structured access log line.
func (s *Server) observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		elapsed := time.Since(start)

		s.requestsTotal.Add(1)
		s.requestDuration.Add(elapsed.Nanoseconds())
		if rec.status >= 500 {
			s.errorsTotal.Add(1)
		}
		s.logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", elapsed.Milliseconds(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleReady(w http.ResponseWriter, _ *http.Request) {
	// The service has no external dependencies, so readiness only fails
	// during the first moments after start-up while the process warms up.
	if time.Since(s.started) < 100*time.Millisecond {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "starting"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) handleVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"service": "tasks-api",
		"version": s.version,
	})
}

// handleMetrics renders metrics in the Prometheus text exposition format,
// so the service can be scraped by Prometheus or Google Cloud Managed
// Service for Prometheus without any client library.
func (s *Server) handleMetrics(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	openTasks := 0
	for _, t := range s.tasks {
		if !t.Done {
			openTasks++
		}
	}
	totalTasks := len(s.tasks)
	s.mu.Unlock()

	var b strings.Builder
	b.WriteString("# HELP http_requests_total Total HTTP requests served.\n")
	b.WriteString("# TYPE http_requests_total counter\n")
	fmt.Fprintf(&b, "http_requests_total %d\n", s.requestsTotal.Load())

	b.WriteString("# HELP http_errors_total Total HTTP 5xx responses.\n")
	b.WriteString("# TYPE http_errors_total counter\n")
	fmt.Fprintf(&b, "http_errors_total %d\n", s.errorsTotal.Load())

	b.WriteString("# HELP http_request_duration_seconds_sum Cumulative request duration in seconds.\n")
	b.WriteString("# TYPE http_request_duration_seconds_sum counter\n")
	fmt.Fprintf(&b, "http_request_duration_seconds_sum %f\n",
		float64(s.requestDuration.Load())/float64(time.Second))

	b.WriteString("# HELP tasks_created_total Total tasks created since start.\n")
	b.WriteString("# TYPE tasks_created_total counter\n")
	fmt.Fprintf(&b, "tasks_created_total %d\n", s.tasksCreated.Load())

	b.WriteString("# HELP tasks_open Current number of unfinished tasks.\n")
	b.WriteString("# TYPE tasks_open gauge\n")
	fmt.Fprintf(&b, "tasks_open %d\n", openTasks)

	b.WriteString("# HELP tasks_total Current number of stored tasks.\n")
	b.WriteString("# TYPE tasks_total gauge\n")
	fmt.Fprintf(&b, "tasks_total %d\n", totalTasks)

	b.WriteString("# HELP process_uptime_seconds Seconds since the process started.\n")
	b.WriteString("# TYPE process_uptime_seconds gauge\n")
	fmt.Fprintf(&b, "process_uptime_seconds %f\n", time.Since(s.started).Seconds())

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

func (s *Server) handleListTasks(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, *t)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	writeJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

type taskInput struct {
	Title string `json:"title"`
	Done  *bool  `json:"done"`
}

func decodeInput(w http.ResponseWriter, r *http.Request) (taskInput, bool) {
	var in taskInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return in, false
	}
	return in, true
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeInput(w, r)
	if !ok {
		return
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if len(title) > 200 {
		writeError(w, http.StatusBadRequest, "title must be at most 200 characters")
		return
	}

	s.mu.Lock()
	task := &Task{ID: s.nextID, Title: title, CreatedAt: time.Now().UTC()}
	s.nextID++
	s.tasks[task.ID] = task
	created := *task
	s.mu.Unlock()

	s.tasksCreated.Add(1)
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) taskFromPath(w http.ResponseWriter, r *http.Request) (*Task, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	task, exists := s.tasks[id]
	if !exists {
		writeError(w, http.StatusNotFound, "task not found")
		return nil, false
	}
	// Return a copy so callers never mutate shared state outside the lock.
	copied := *task
	return &copied, true
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	task, ok := s.taskFromPath(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	existing, ok := s.taskFromPath(w, r)
	if !ok {
		return
	}
	in, ok := decodeInput(w, r)
	if !ok {
		return
	}

	s.mu.Lock()
	task := s.tasks[existing.ID]
	if title := strings.TrimSpace(in.Title); title != "" {
		if len(title) > 200 {
			s.mu.Unlock()
			writeError(w, http.StatusBadRequest, "title must be at most 200 characters")
			return
		}
		task.Title = title
	}
	if in.Done != nil {
		task.Done = *in.Done
	}
	updated := *task
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	task, ok := s.taskFromPath(w, r)
	if !ok {
		return
	}
	s.mu.Lock()
	delete(s.tasks, task.ID)
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

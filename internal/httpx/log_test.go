package httpx

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoggingDecoratorLevelByStatus(t *testing.T) {
	t.Parallel()

	decorator := NewLoggingDecorator(slog.New(slog.NewTextHandler(io.Discard, nil)))

	for _, tt := range []struct {
		name   string
		status int
		want   slog.Level
	}{
		{name: "success", status: http.StatusOK, want: slog.LevelDebug},
		{name: "client error", status: http.StatusBadRequest, want: slog.LevelWarn},
		{name: "server error", status: http.StatusInternalServerError, want: slog.LevelError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := decorator.getLevelByCode(tt.status); got != tt.want {
				t.Errorf("getLevelByCode(%d) = %s, want %s", tt.status, got, tt.want)
			}
		})
	}
}

func TestLoggingDecoratorLogsResponseMetrics(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	decorator := NewLoggingDecorator(slog.New(slog.NewJSONHandler(&output, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})))

	const body = "created"
	h := decorator.Decorate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, body)
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/tasks?limit=10", nil))

	var record struct {
		Level   string `json:"level"`
		Msg     string `json:"msg"`
		Method  string `json:"method"`
		URL     string `json:"url"`
		Status  int    `json:"status"`
		Written int64  `json:"written"`
	}
	if err := json.Unmarshal(output.Bytes(), &record); err != nil {
		t.Fatalf("Unmarshal() error = %v; log = %q", err, output.String())
	}

	if record.Level != "DEBUG" {
		t.Errorf("level = %q, want DEBUG", record.Level)
	}
	if record.Msg != "http request" {
		t.Errorf("msg = %q, want http request", record.Msg)
	}
	if record.Method != http.MethodPost {
		t.Errorf("method = %q, want %q", record.Method, http.MethodPost)
	}
	if record.URL != "/tasks" {
		t.Errorf("url = %q, want /tasks", record.URL)
	}
	if record.Status != http.StatusCreated {
		t.Errorf("status = %d, want %d", record.Status, http.StatusCreated)
	}
	if record.Written != int64(len(body)) {
		t.Errorf("written = %d, want %d", record.Written, len(body))
	}
}

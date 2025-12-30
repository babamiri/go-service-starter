package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccessLog_StatusAndRequestID(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
	old := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(old) })

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	req.Header.Set(requestIDHeader, "req-404")
	rr := httptest.NewRecorder()

	WithRequestID(WithAccessLog(handler)).ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusNotFound)
	}

	line := strings.TrimSpace(buf.String())
	if line == "" {
		t.Fatalf("expected log output")
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(line), &payload); err != nil {
		t.Fatalf("failed to parse log JSON: %v", err)
	}

	if payload["request_id"] != "req-404" {
		t.Fatalf("request_id = %v, want %q", payload["request_id"], "req-404")
	}

	statusVal, ok := payload["status"].(float64)
	if !ok {
		t.Fatalf("status field missing or not numeric")
	}
	if int(statusVal) != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", int(statusVal), http.StatusNotFound)
	}
}

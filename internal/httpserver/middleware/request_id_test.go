package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestID_PreservesProvidedID(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(requestIDHeader, "req-123")
	rr := httptest.NewRecorder()

	WithRequestID(handler).ServeHTTP(rr, req)

	if rr.Header().Get(requestIDHeader) != "req-123" {
		t.Fatalf("request id = %q, want %q", rr.Header().Get(requestIDHeader), "req-123")
	}
}

func TestRequestID_GeneratesWhenMissing(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()

	WithRequestID(handler).ServeHTTP(rr, req)

	if rr.Header().Get(requestIDHeader) == "" {
		t.Fatalf("request id = empty, want non-empty")
	}
}

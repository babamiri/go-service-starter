package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloHandler_StatusCodes(t *testing.T) {
	tests := []struct {
		name   string
		method string
		want   int
	}{
		{
			name:   "GET",
			method: http.MethodGet,
			want:   http.StatusOK,
		},
		{
			name:   "POST",
			method: http.MethodPost,
			want:   http.StatusMethodNotAllowed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/hello", nil)
			rr := httptest.NewRecorder()

			helloHandler(rr, req)

			if rr.Code != tc.want {
				t.Fatalf("status = %d, want %d", rr.Code, tc.want)
			}
		})
	}
}

func TestHelloHandler_BodyAndContentType(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/hello", nil)
	rr := httptest.NewRecorder()

	helloHandler(rr, req)

	expectedBody := "Hello LIVE s3p\u0646\u0646\n"
	if rr.Body.String() != expectedBody {
		t.Fatalf("body = %q, want %q", rr.Body.String(), expectedBody)
	}

	contentType := rr.Header().Get("Content-Type")
	if contentType != "text/plain; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want %q", contentType, "text/plain; charset=utf-8")
	}
}

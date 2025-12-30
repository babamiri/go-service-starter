package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func TestMetricsEndpoint_Returns200(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
	}
}

func TestMetricsEndpoint_ContainsHttpRequestsTotal(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/test", handler)
	mux.Handle("/metrics", promhttp.Handler())

	wrapped := WithMetrics(mux)

	// Make a request to /test to generate metrics
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr1 := httptest.NewRecorder()
	wrapped.ServeHTTP(rr1, req1)

	// Now get metrics
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)

	body := rr.Body.String()
	if !strings.Contains(body, "http_requests_total") {
		t.Fatalf("metrics output does not contain 'http_requests_total', got: %s", body)
	}
}

func TestMetrics_IncrementsCounterOnRequest(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", handler)
	mux.Handle("/metrics", promhttp.Handler())

	wrapped := WithMetrics(mux)

	// Make a request to /hello
	req1 := httptest.NewRequest(http.MethodGet, "/hello", nil)
	rr1 := httptest.NewRecorder()
	wrapped.ServeHTTP(rr1, req1)

	if rr1.Code != http.StatusOK {
		t.Fatalf("first request status = %d, want %d", rr1.Code, http.StatusOK)
	}

	// Get metrics
	req2 := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rr2 := httptest.NewRecorder()
	wrapped.ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusOK {
		t.Fatalf("metrics endpoint status = %d, want %d", rr2.Code, http.StatusOK)
	}

	body := rr2.Body.String()
	// Check that the metric line for /hello appears
	expected := `http_requests_total{method="GET",path="/hello",status="200"}`
	if !strings.Contains(body, expected) {
		t.Fatalf("metrics output does not contain expected metric line. Expected to find: %s\nGot: %s", expected, body)
	}
}

func TestMetrics_ExcludesMetricsPath(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/test", handler)
	mux.Handle("/metrics", promhttp.Handler())

	wrapped := WithMetrics(mux)

	// Make a request to /metrics - should not be instrumented
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("metrics endpoint status = %d, want %d", rr.Code, http.StatusOK)
	}

	// Get metrics output
	req2 := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rr2 := httptest.NewRecorder()
	wrapped.ServeHTTP(rr2, req2)

	body := rr2.Body.String()
	// Should not have a metric for /metrics path itself from our middleware
	// Verify that http_requests_total does NOT contain path="/metrics" from our instrumentation
	lines := strings.Split(body, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "http_requests_total") && strings.Contains(line, `path="/metrics"`) {
			t.Fatalf("metrics output should not contain http_requests_total with path=\"/metrics\" from our middleware. Got: %s", line)
		}
	}
}

func TestMetrics_NormalizesUnknownPaths(t *testing.T) {
	mux := http.NewServeMux()
	// Don't register /does-not-exist, so it will return 404
	mux.Handle("/metrics", promhttp.Handler())

	wrapped := WithMetrics(mux)

	// Make a request to /does-not-exist - should return 404
	req1 := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
	rr1 := httptest.NewRecorder()
	wrapped.ServeHTTP(rr1, req1)

	if rr1.Code != http.StatusNotFound {
		t.Fatalf("request status = %d, want %d", rr1.Code, http.StatusNotFound)
	}

	// Get metrics
	req2 := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rr2 := httptest.NewRecorder()
	wrapped.ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusOK {
		t.Fatalf("metrics endpoint status = %d, want %d", rr2.Code, http.StatusOK)
	}

	body := rr2.Body.String()
	// Check that the metric line for unknown path appears as __other__
	expected := `http_requests_total{method="GET",path="__other__",status="404"}`
	if !strings.Contains(body, expected) {
		t.Fatalf("metrics output does not contain expected metric line. Expected to find: %s\nGot: %s", expected, body)
	}
}


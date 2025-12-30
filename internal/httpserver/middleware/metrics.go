package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const metricsPath = "/metrics"

var (
	allowedPaths = map[string]bool{
		"/hello":   true,
		"/healthz": true,
		"/readyz":  true,
		"/metrics": true,
	}
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"method", "path", "status"},
	)

	httpResponseSizeBytes = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "HTTP response size in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 10, 7), // 100, 1K, 10K, 100K, 1M, 10M, 100M
		},
		[]string{"method", "path", "status"},
	)

	httpInFlightRequests = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "http_in_flight_requests",
			Help: "Number of HTTP requests currently being processed",
		},
	)
)

type metricsRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (mr *metricsRecorder) WriteHeader(status int) {
	mr.status = status
	mr.ResponseWriter.WriteHeader(status)
}

func (mr *metricsRecorder) Write(p []byte) (int, error) {
	if mr.status == 0 {
		mr.status = http.StatusOK
	}
	n, err := mr.ResponseWriter.Write(p)
	mr.bytes += n
	return n, err
}

func normalizePath(path string) string {
	if allowedPaths[path] {
		return path
	}
	return "__other__"
}

func WithMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip metrics collection for /metrics endpoint to avoid recursion/noise
		if r.URL.Path == metricsPath {
			next.ServeHTTP(w, r)
			return
		}

		// Increment in-flight requests
		httpInFlightRequests.Inc()
		defer httpInFlightRequests.Dec()

		start := time.Now()
		recorder := &metricsRecorder{ResponseWriter: w}

		next.ServeHTTP(recorder, r)

		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}

		duration := time.Since(start).Seconds()
		statusStr := strconv.Itoa(status)

		labels := prometheus.Labels{
			"method": r.Method,
			"path":   normalizePath(r.URL.Path),
			"status": statusStr,
		}

		httpRequestsTotal.With(labels).Inc()
		httpRequestDurationSeconds.With(labels).Observe(duration)
		httpResponseSizeBytes.With(labels).Observe(float64(recorder.bytes))
	})
}


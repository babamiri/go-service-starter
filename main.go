package main

import (
	"log/slog"
	"net/http"
	"os"

	"backen_go/internal/httpserver/handlers"
	"backen_go/internal/httpserver/middleware"
	"backen_go/internal/observability"
)

func main() {
	logger := observability.NewLogger()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", handlers.Hello)
	mux.HandleFunc("/healthz", handlers.Healthz)
	mux.HandleFunc("/readyz", handlers.Readyz)

	handler := middleware.WithRequestID(middleware.WithAccessLog(mux))

	logger.Info("listening", slog.String("addr", ":"+port))
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		logger.Error("server error", slog.String("error", err.Error()))
	}
}

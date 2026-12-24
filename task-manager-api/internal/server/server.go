package server

import (
	"net/http"
	"task-manager-api/internal/handlers"
)

func NewServer(addr string) *http.Server {
	// Your implementation

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", handlers.HomeHandler)
	mux.HandleFunc("GET /health", handlers.HealthHandler)

	serverConfig := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	return serverConfig
}

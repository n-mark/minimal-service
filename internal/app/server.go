package app

import (
	"database/sql"
	"log"
	"net/http"

	"minimal-service/internal/handler"
	"minimal-service/internal/prometheus"
	"minimal-service/internal/repository"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewServer wires together all dependencies and returns a configured http.Handler.
func NewServer(db *sql.DB) http.Handler {
	userRepo := repository.NewUserRepository(db)
	userHandler := handler.NewUserHandler(userRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.HealthHandler)
	mux.HandleFunc("/health/", handler.HealthHandler)
	mux.HandleFunc("/user", userHandler.Handle)
	mux.HandleFunc("/user/", userHandler.Handle)
	mux.HandleFunc("/metrics", promhttp.Handler().ServeHTTP)

	return prometheus.MetricsMiddleware(mux)
}

// Run starts the HTTP server and blocks.
func Run(addr string, db *sql.DB) {
	srv := &http.Server{
		Addr:    addr,
		Handler: NewServer(db),
	}
	log.Printf("Server listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}

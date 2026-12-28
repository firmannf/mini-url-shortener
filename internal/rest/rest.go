// Package rest builds the HTTP server from the application's modules.
package rest

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/firmannf/mini-url-shortener/internal/config"
	"github.com/firmannf/mini-url-shortener/internal/database"
	"github.com/firmannf/mini-url-shortener/internal/metrics"
	"github.com/firmannf/mini-url-shortener/modules/shortener"
)

// Server is the HTTP server and the database it owns.
type Server struct {
	HTTP *http.Server
	db   *sql.DB
}

// NewServer opens the database and registers every module's routes.
func NewServer(ctx context.Context, cfg config.Config, logger *slog.Logger, version string) (*Server, error) {
	db, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, `SELECT 1 FROM links LIMIT 1`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database is not ready, run `make setup`: %w", err)
	}

	redirects := metrics.NewRedirects()
	mux := http.NewServeMux()
	mux.Handle("GET /-/metrics", redirects)
	mux.HandleFunc("GET /-/health", health(version))
	shortener.RegisterRoutes(mux, shortener.Dependencies{
		DB:           db,
		Logger:       logger,
		BaseURL:      cfg.BaseURL,
		WrapRedirect: redirects.Wrap,
	})

	return &Server{
		HTTP: &http.Server{Addr: cfg.Addr, Handler: mux, ReadHeaderTimeout: cfg.ReadHeaderTimeout},
		db:   db,
	}, nil
}

// Close releases the database.
func (s *Server) Close() error {
	return s.db.Close()
}

// health also reports the process ID, so the deploy tool can be sure it is
// talking to the process it started.
func health(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "version": version, "pid": os.Getpid()})
	}
}

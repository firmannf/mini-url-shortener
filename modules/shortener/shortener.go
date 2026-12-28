// Package shortener is the URL shortener module: it creates short links,
// redirects visitors and counts clicks. Everything outside this file is
// private to the module.
package shortener

import (
	"database/sql"
	"embed"
	"log/slog"
	"net/http"

	shortenerhttp "github.com/firmannf/mini-url-shortener/modules/shortener/internal/http"
	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/repository"
	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/urlsafety"
	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/usecase"
)

// Migrations holds the module's schema.
//
//go:embed migrations/*.up.sql
var Migrations embed.FS

// Dependencies is what the module needs from the application.
type Dependencies struct {
	DB      *sql.DB
	Logger  *slog.Logger
	BaseURL string
	// WrapRedirect decorates the redirect route, for example with metrics.
	WrapRedirect func(http.Handler) http.Handler
}

// RegisterRoutes adds the module's routes to mux.
func RegisterRoutes(mux *http.ServeMux, deps Dependencies) {
	links := repository.NewLinks(deps.DB)
	clicks := repository.NewClicks(deps.DB)

	create := usecase.NewCreate(links, urlsafety.Check)
	redirect := usecase.NewRedirect(links, clicks, deps.Logger)
	stats := usecase.NewStats(links, clicks)

	mux.Handle("POST /links", shortenerhttp.NewCreateHandler(create, deps.Logger, deps.BaseURL))
	mux.Handle("GET /links/{code}", shortenerhttp.NewStatsHandler(stats, deps.Logger))
	mux.Handle("GET /{code}", deps.WrapRedirect(shortenerhttp.NewRedirectHandler(redirect, deps.Logger)))
}

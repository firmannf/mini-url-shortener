package http

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/usecase"
)

type statsResponse struct {
	Code      string     `json:"code"`
	URL       string     `json:"url"`
	Clicks    int64      `json:"clicks"`
	CreatedAt time.Time  `json:"created_at"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// StatsHandler serves GET /links/{code}.
type StatsHandler struct {
	stats  usecase.Stats
	logger *slog.Logger
}

// NewStatsHandler returns a StatsHandler.
func NewStatsHandler(stats usecase.Stats, logger *slog.Logger) StatsHandler {
	return StatsHandler{stats: stats, logger: logger}
}

func (h StatsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	link, clicks, err := h.stats.Execute(r.Context(), code)
	switch {
	case errors.Is(err, usecase.ErrLinkNotFound):
		writeError(w, http.StatusNotFound, "link_not_found")
		return
	case err != nil:
		h.logger.ErrorContext(r.Context(), "read stats failed", "code", code, "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}
	writeJSON(w, http.StatusOK, statsResponse{
		Code: link.Code, URL: link.URL, Clicks: clicks, CreatedAt: link.CreatedAt, ExpiresAt: link.ExpiresAt,
	})
}

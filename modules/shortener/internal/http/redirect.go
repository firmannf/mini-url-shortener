package http

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/usecase"
)

// RedirectHandler serves GET /{code}.
type RedirectHandler struct {
	redirect usecase.Redirect
	logger   *slog.Logger
}

// NewRedirectHandler returns a RedirectHandler.
func NewRedirectHandler(redirect usecase.Redirect, logger *slog.Logger) RedirectHandler {
	return RedirectHandler{redirect: redirect, logger: logger}
}

func (h RedirectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	// Browsers must come back for every visit, or clicks go uncounted.
	w.Header().Set("Cache-Control", "no-store")

	target, err := h.redirect.Execute(r.Context(), code, r.Referer())
	switch {
	case errors.Is(err, usecase.ErrLinkNotFound):
		writeError(w, http.StatusNotFound, "link_not_found")
		return
	case errors.Is(err, usecase.ErrLinkExpired):
		writeError(w, http.StatusGone, "link_expired")
		return
	case err != nil:
		h.logger.ErrorContext(r.Context(), "redirect failed", "code", code, "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	w.Header().Set("Location", target)
	w.WriteHeader(http.StatusFound)
}

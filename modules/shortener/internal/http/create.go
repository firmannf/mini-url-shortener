package http

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/usecase"
)

const maxBodyBytes = 8 << 10

type createRequest struct {
	URL string `json:"url"`
}

type createResponse struct {
	Code      string    `json:"code"`
	ShortURL  string    `json:"short_url"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateHandler serves POST /links.
type CreateHandler struct {
	create  usecase.Create
	logger  *slog.Logger
	baseURL string
}

// NewCreateHandler returns a CreateHandler. baseURL prefixes short URLs.
func NewCreateHandler(create usecase.Create, logger *slog.Logger, baseURL string) CreateHandler {
	return CreateHandler{create: create, logger: logger, baseURL: baseURL}
}

func (h CreateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var request createRequest
	if err := decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &request); err != nil || request.URL == "" {
		writeError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	link, err := h.create.Execute(r.Context(), request.URL)
	switch {
	case errors.Is(err, usecase.ErrUnsafeURL):
		writeError(w, http.StatusUnprocessableEntity, "url_not_allowed")
		return
	case err != nil:
		h.logger.ErrorContext(r.Context(), "create link failed", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error")
		return
	}

	writeJSON(w, http.StatusCreated, createResponse{
		Code:      link.Code,
		ShortURL:  h.baseURL + "/" + link.Code,
		URL:       link.URL,
		CreatedAt: link.CreatedAt,
	})
}

// decode reads exactly one JSON object and rejects unknown fields.
func decode(body io.Reader, target any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after the JSON object")
	}
	return nil
}

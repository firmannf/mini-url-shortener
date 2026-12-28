package shortener

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/firmannf/mini-url-shortener/internal/database"
)

func newTestServer(t *testing.T) (*http.ServeMux, *sql.DB) {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := database.Migrate(t.Context(), db, "shortener", Migrations); err != nil {
		t.Fatal(err)
	}

	return testMux(db), db
}

func testMux(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()
	RegisterRoutes(mux, Dependencies{
		DB:           db,
		Logger:       slog.New(slog.DiscardHandler),
		BaseURL:      "http://short.test",
		WrapRedirect: func(next http.Handler) http.Handler { return next },
	})
	return mux
}

func send(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
	return response
}

func createLink(t *testing.T, handler http.Handler, body string) string {
	t.Helper()
	response := send(t, handler, http.MethodPost, "/links", body)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", response.Code, response.Body)
	}
	var created struct {
		Code     string `json:"code"`
		ShortURL string `json:"short_url"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ShortURL != "http://short.test/"+created.Code {
		t.Fatalf("short_url = %q, code = %q", created.ShortURL, created.Code)
	}
	return created.Code
}

func TestCreateThenRedirect(t *testing.T) {
	server, _ := newTestServer(t)
	code := createLink(t, server, `{"url":"https://example.com/page?q=1"}`)

	response := send(t, server, http.MethodGet, "/"+code, "")
	if response.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", response.Code)
	}
	if got := response.Header().Get("Location"); got != "https://example.com/page?q=1" {
		t.Fatalf("Location = %q", got)
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
}

func TestRedirectCountsClicks(t *testing.T) {
	server, _ := newTestServer(t)
	code := createLink(t, server, `{"url":"https://example.com"}`)
	for range 3 {
		send(t, server, http.MethodGet, "/"+code, "")
	}

	response := send(t, server, http.MethodGet, "/links/"+code, "")
	var stats struct {
		Clicks int64 `json:"clicks"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &stats); err != nil {
		t.Fatal(err)
	}
	if stats.Clicks != 3 {
		t.Fatalf("clicks = %d, want 3", stats.Clicks)
	}
}

func TestUnknownCodeReturnsNotFound(t *testing.T) {
	server, _ := newTestServer(t)
	for _, path := range []string{"/missing", "/links/missing"} {
		response := send(t, server, http.MethodGet, path, "")
		if response.Code != http.StatusNotFound || strings.TrimSpace(response.Body.String()) != `{"error":"link_not_found"}` {
			t.Fatalf("%s: status = %d, body = %s", path, response.Code, response.Body)
		}
		if response.Header().Get("Location") != "" {
			t.Fatalf("%s: has a Location header", path)
		}
	}
}

func TestCreateRefusesBadRequests(t *testing.T) {
	tests := []struct {
		name, body string
		status     int
		code       string
	}{
		{"empty body", ``, http.StatusBadRequest, "invalid_request"},
		{"missing url", `{}`, http.StatusBadRequest, "invalid_request"},
		{"unknown field", `{"url":"https://example.com","x":1}`, http.StatusBadRequest, "invalid_request"},
		{"two objects", `{"url":"https://example.com"}{}`, http.StatusBadRequest, "invalid_request"},
		{"other scheme", `{"url":"ftp://example.com"}`, http.StatusUnprocessableEntity, "url_not_allowed"},
		{"localhost", `{"url":"http://localhost:8080"}`, http.StatusUnprocessableEntity, "url_not_allowed"},
		{"private address", `{"url":"http://192.168.0.1"}`, http.StatusUnprocessableEntity, "url_not_allowed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := newTestServer(t)
			response := send(t, server, http.MethodPost, "/links", tt.body)
			want := `{"error":"` + tt.code + `"}`
			if response.Code != tt.status || strings.TrimSpace(response.Body.String()) != want {
				t.Fatalf("status = %d, body = %s; want %d, %s", response.Code, response.Body, tt.status, want)
			}
		})
	}
}

func TestRedirectAcceptsALongReferrer(t *testing.T) {
	server, db := newTestServer(t)
	code := createLink(t, server, `{"url":"https://example.com"}`)
	for _, referrer := range []string{
		"https://news.example.com/?utm=" + strings.Repeat("a", 300),
		"https://news.example.com/" + strings.Repeat("é", 300),
	} {
		request := httptest.NewRequest(http.MethodGet, "/"+code, nil)
		request.Header.Set("Referer", referrer)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != http.StatusFound {
			t.Fatalf("status = %d, body = %s", response.Code, response.Body)
		}
	}

	var stored int
	if err := db.QueryRow(`SELECT COUNT(*) FROM clicks WHERE referrer LIKE 'https://news.example.com/%'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != 2 {
		t.Fatalf("stored clicks = %d, want 2", stored)
	}
}

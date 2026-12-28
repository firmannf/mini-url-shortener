package shortener

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/firmannf/mini-url-shortener/internal/database"
)

func TestCreateWithExpiry(t *testing.T) {
	future := time.Now().Add(time.Hour).UTC().Truncate(time.Second).Format(time.RFC3339)
	past := time.Now().Add(-time.Second).UTC().Format(time.RFC3339Nano)
	tests := []struct {
		name, expiry string
		status       int
		want         string
	}{
		{"future", `"` + future + `"`, http.StatusCreated, `"expires_at":"` + future + `"`},
		{"null", `null`, http.StatusCreated, `"expires_at":null`},
		{"past", `"` + past + `"`, http.StatusUnprocessableEntity, `{"error":"invalid_expiry"}`},
		{"not a time", `"tomorrow"`, http.StatusBadRequest, `{"error":"invalid_request"}`},
		{"no time zone", `"2099-01-01T00:00:00"`, http.StatusBadRequest, `{"error":"invalid_request"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := newTestServer(t)
			response := send(t, server, http.MethodPost, "/links", `{"url":"https://example.com","expires_at":`+tt.expiry+`}`)
			if response.Code != tt.status || !strings.Contains(response.Body.String(), tt.want) {
				t.Fatalf("status = %d, body = %s; want %d, %s", response.Code, response.Body, tt.status, tt.want)
			}
		})
	}
}

func TestExpiredLinkIsGone(t *testing.T) {
	server, db := newTestServer(t)
	code := createLink(t, server, `{"url":"https://example.com/private"}`)
	send(t, server, http.MethodGet, "/"+code, "")
	if _, err := db.Exec(`UPDATE links SET expires_at = ? WHERE code = ?`, time.Now().UnixMilli(), code); err != nil {
		t.Fatal(err)
	}

	response := send(t, server, http.MethodGet, "/"+code, "")
	if response.Code != http.StatusGone || strings.TrimSpace(response.Body.String()) != `{"error":"link_expired"}` {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
	if location, present := response.Header()["Location"]; present {
		t.Fatalf("Location = %q on a 410", location)
	}
	if got := response.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}

	var stats struct {
		Clicks    int64      `json:"clicks"`
		ExpiresAt *time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(send(t, server, http.MethodGet, "/links/"+code, "").Body.Bytes(), &stats); err != nil {
		t.Fatal(err)
	}
	if stats.Clicks != 1 || stats.ExpiresAt == nil {
		t.Fatalf("stats = %+v, want 1 click and an expiry", stats)
	}
}

func TestLinksFromBeforeExpiryStillWork(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := database.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	before := fstest.MapFS{}
	for _, name := range []string{"migrations/001_create_links.up.sql", "migrations/002_create_clicks.up.sql"} {
		data, err := fs.ReadFile(Migrations, name)
		if err != nil {
			t.Fatal(err)
		}
		before[name] = &fstest.MapFile{Data: data}
	}
	if _, err := database.Migrate(t.Context(), db, "shortener", before); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO links (code, url, created_at) VALUES ('oldlink', 'https://example.com/old', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), db, "shortener", Migrations); err != nil {
		t.Fatal(err)
	}

	response := send(t, testMux(db), http.MethodGet, "/oldlink", "")
	if response.Code != http.StatusFound || response.Header().Get("Location") != "https://example.com/old" {
		t.Fatalf("status = %d, Location = %q", response.Code, response.Header().Get("Location"))
	}
}

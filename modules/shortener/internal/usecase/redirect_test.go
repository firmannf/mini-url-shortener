package usecase

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/entity"
)

type fakeFinder struct{ link entity.Link }

func (f fakeFinder) FindByCode(context.Context, string) (entity.Link, error) { return f.link, nil }

type fakeRecorder struct {
	calls int
	err   error
}

func (f *fakeRecorder) Record(context.Context, string, string, time.Time) error {
	f.calls++
	return f.err
}

func TestRedirectHonorsExpiry(t *testing.T) {
	expiry := time.Date(2027, 1, 31, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		expires *time.Time
		now     time.Time
		want    error
	}{
		{"no expiry", nil, expiry, nil},
		{"just before", &expiry, expiry.Add(-time.Millisecond), nil},
		{"exact moment", &expiry, expiry, ErrLinkExpired},
		{"after", &expiry, expiry.Add(time.Hour), ErrLinkExpired},
		{"after, in another time zone", &expiry, expiry.Add(time.Hour).In(time.FixedZone("west", -8*3600)), ErrLinkExpired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clicks := &fakeRecorder{}
			redirect := NewRedirect(fakeFinder{entity.Link{Code: "abc", URL: "https://example.com", ExpiresAt: tt.expires}}, clicks, slog.New(slog.DiscardHandler))
			redirect.now = func() time.Time { return tt.now }

			target, err := redirect.Execute(t.Context(), "abc", "")
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			wantTarget, wantClicks := "https://example.com", 1
			if tt.want != nil {
				wantTarget, wantClicks = "", 0
			}
			if target != wantTarget || clicks.calls != wantClicks {
				t.Fatalf("target = %q, clicks = %d; want %q, %d", target, clicks.calls, wantTarget, wantClicks)
			}
		})
	}
}

func TestRedirectWorksWhenTheClickCannotBeStored(t *testing.T) {
	clicks := &fakeRecorder{err: errors.New("disk full")}
	redirect := NewRedirect(fakeFinder{entity.Link{Code: "abc", URL: "https://example.com"}}, clicks, slog.New(slog.DiscardHandler))

	target, err := redirect.Execute(t.Context(), "abc", "")
	if err != nil || target != "https://example.com" {
		t.Fatalf("target = %q, error = %v", target, err)
	}
}

package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/entity"
)

var (
	// ErrLinkNotFound means no link has the code.
	ErrLinkNotFound = errors.New("link not found")
	// ErrLinkExpired means the link has reached its expiry.
	ErrLinkExpired = errors.New("link expired")
)

// maxReferrer matches the limit on clicks.referrer.
const maxReferrer = 200

// LinkFinder looks links up. It returns ErrLinkNotFound for an unknown code.
type LinkFinder interface {
	FindByCode(ctx context.Context, code string) (entity.Link, error)
}

// ClickRecorder stores one visit to a link.
type ClickRecorder interface {
	Record(ctx context.Context, code, referrer string, at time.Time) error
}

// Redirect decides where a visitor goes.
type Redirect struct {
	links  LinkFinder
	clicks ClickRecorder
	logger *slog.Logger
	now    func() time.Time
}

// NewRedirect returns a Redirect that counts each visit.
func NewRedirect(links LinkFinder, clicks ClickRecorder, logger *slog.Logger) Redirect {
	return Redirect{links: links, clicks: clicks, logger: logger, now: time.Now}
}

// Execute returns the URL for code and counts the click. It returns
// ErrLinkExpired, and counts nothing, once the link has expired. A click that
// cannot be stored is logged and never stops the visitor.
func (r Redirect) Execute(ctx context.Context, code, referrer string) (string, error) {
	link, err := r.links.FindByCode(ctx, code)
	if err != nil {
		return "", fmt.Errorf("find link: %w", err)
	}
	now := r.now().UTC()
	if link.Expired(now) {
		return "", ErrLinkExpired
	}
	if err := r.clicks.Record(ctx, link.Code, shorten(referrer, maxReferrer), now); err != nil {
		r.logger.ErrorContext(ctx, "click not counted", "code", link.Code, "error", err)
	}
	return link.URL, nil
}

// shorten keeps the first limit characters of text.
func shorten(text string, limit int) string {
	if characters := []rune(text); len(characters) > limit {
		return string(characters[:limit])
	}
	return text
}

// Package usecase holds the module's business rules.
package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/entity"
)

var (
	// ErrUnsafeURL means the URL failed the safety check.
	ErrUnsafeURL = errors.New("unsafe url")
	// ErrInvalidExpiry means the expiry is not in the future.
	ErrInvalidExpiry = errors.New("expiry is not in the future")
	// ErrCodeTaken means another link already uses the code.
	ErrCodeTaken = errors.New("code taken")
)

const (
	codeLength   = 7
	codeAlphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	codeAttempts = 5
)

// LinkCreator stores new links. It returns ErrCodeTaken for a used code.
type LinkCreator interface {
	Create(ctx context.Context, link entity.Link) error
}

// Create makes short links.
type Create struct {
	links    LinkCreator
	checkURL func(string) (string, error)
	newCode  func() string
	now      func() time.Time
}

// NewCreate returns a Create that validates URLs with checkURL.
func NewCreate(links LinkCreator, checkURL func(string) (string, error)) Create {
	return Create{links: links, checkURL: checkURL, newCode: randomCode, now: time.Now}
}

// Execute stores rawURL under a new code. A nil expiresAt means never.
func (c Create) Execute(ctx context.Context, rawURL string, expiresAt *time.Time) (entity.Link, error) {
	target, err := c.checkURL(rawURL)
	if err != nil {
		return entity.Link{}, fmt.Errorf("%w: %w", ErrUnsafeURL, err)
	}

	link := entity.Link{URL: target, CreatedAt: c.now().UTC()}
	if expiresAt != nil {
		at := expiresAt.UTC().Truncate(time.Millisecond) // what the database keeps
		link.ExpiresAt = &at
		if link.Expired(link.CreatedAt) {
			return entity.Link{}, ErrInvalidExpiry
		}
	}
	for range codeAttempts {
		link.Code = c.newCode()
		err := c.links.Create(ctx, link)
		if errors.Is(err, ErrCodeTaken) {
			continue
		}
		if err != nil {
			return entity.Link{}, fmt.Errorf("store link: %w", err)
		}
		return link, nil
	}
	return entity.Link{}, fmt.Errorf("no free code after %d attempts: %w", codeAttempts, ErrCodeTaken)
}

// randomCode leaves out characters that are easy to confuse, such as 0 and O.
func randomCode() string {
	random := make([]byte, 0, codeLength)
	buffer := make([]byte, 1)
	limit := byte(256 - 256%len(codeAlphabet)) // avoids favouring some letters
	for len(random) < codeLength {
		_, _ = rand.Read(buffer) // never fails: see crypto/rand
		if buffer[0] < limit {
			random = append(random, codeAlphabet[int(buffer[0])%len(codeAlphabet)])
		}
	}
	return string(random)
}

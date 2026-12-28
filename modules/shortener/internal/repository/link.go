// Package repository stores the module's data in SQLite.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/entity"
	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/usecase"
)

// Links stores links.
type Links struct {
	db *sql.DB
}

// NewLinks returns a Links backed by db.
func NewLinks(db *sql.DB) Links {
	return Links{db: db}
}

// Create stores link, or returns usecase.ErrCodeTaken.
func (l Links) Create(ctx context.Context, link entity.Link) error {
	var expiresAt sql.NullInt64
	if link.ExpiresAt != nil {
		expiresAt = sql.NullInt64{Int64: link.ExpiresAt.UnixMilli(), Valid: true}
	}
	result, err := l.db.ExecContext(ctx,
		`INSERT INTO links (code, url, created_at, expires_at) VALUES (?, ?, ?, ?) ON CONFLICT (code) DO NOTHING`,
		link.Code, link.URL, link.CreatedAt.UnixMilli(), expiresAt)
	if err != nil {
		return fmt.Errorf("insert link: %w", err)
	}
	added, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("insert link: %w", err)
	}
	if added == 0 {
		return usecase.ErrCodeTaken
	}
	return nil
}

// FindByCode returns the link, or usecase.ErrLinkNotFound.
func (l Links) FindByCode(ctx context.Context, code string) (entity.Link, error) {
	var (
		link      entity.Link
		createdAt int64
		expiresAt sql.NullInt64
	)
	err := l.db.QueryRowContext(ctx, `SELECT code, url, created_at, expires_at FROM links WHERE code = ?`, code).
		Scan(&link.Code, &link.URL, &createdAt, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return entity.Link{}, usecase.ErrLinkNotFound
	}
	if err != nil {
		return entity.Link{}, fmt.Errorf("select link: %w", err)
	}
	link.CreatedAt = time.UnixMilli(createdAt).UTC()
	if expiresAt.Valid {
		at := time.UnixMilli(expiresAt.Int64).UTC()
		link.ExpiresAt = &at
	}
	return link, nil
}

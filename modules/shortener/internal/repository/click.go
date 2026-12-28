package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Clicks stores visits to links.
type Clicks struct {
	db *sql.DB
}

// NewClicks returns a Clicks backed by db.
func NewClicks(db *sql.DB) Clicks {
	return Clicks{db: db}
}

// Record stores one visit.
func (c Clicks) Record(ctx context.Context, code, referrer string, at time.Time) error {
	if _, err := c.db.ExecContext(ctx,
		`INSERT INTO clicks (link_code, referrer, clicked_at) VALUES (?, ?, ?)`,
		code, referrer, at.UnixMilli()); err != nil {
		return fmt.Errorf("insert click: %w", err)
	}
	return nil
}

// Count returns the number of visits to code.
func (c Clicks) Count(ctx context.Context, code string) (int64, error) {
	var count int64
	if err := c.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM clicks WHERE link_code = ?`, code).Scan(&count); err != nil {
		return 0, fmt.Errorf("count clicks: %w", err)
	}
	return count, nil
}

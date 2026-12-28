// Package entity holds the module's core types.
package entity

import "time"

// Link maps a short code to the URL a visitor is sent to.
type Link struct {
	Code      string
	URL       string
	CreatedAt time.Time
	ExpiresAt *time.Time // nil means never
}

// Expired reports whether the link has reached its expiry. A link is already
// expired at the exact moment in ExpiresAt.
func (l Link) Expired(now time.Time) bool {
	return l.ExpiresAt != nil && !now.Before(*l.ExpiresAt)
}

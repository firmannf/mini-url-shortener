// Package entity holds the module's core types.
package entity

import "time"

// Link maps a short code to the URL a visitor is sent to.
type Link struct {
	Code      string
	URL       string
	CreatedAt time.Time
}

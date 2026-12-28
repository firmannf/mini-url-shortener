package usecase

import (
	"context"
	"fmt"

	"github.com/firmannf/mini-url-shortener/modules/shortener/internal/entity"
)

// ClickCounter counts visits to a link.
type ClickCounter interface {
	Count(ctx context.Context, code string) (int64, error)
}

// Stats reports on a link.
type Stats struct {
	links  LinkFinder
	clicks ClickCounter
}

// NewStats returns a Stats.
func NewStats(links LinkFinder, clicks ClickCounter) Stats {
	return Stats{links: links, clicks: clicks}
}

// Execute returns the link and how many times it was visited.
func (s Stats) Execute(ctx context.Context, code string) (entity.Link, int64, error) {
	link, err := s.links.FindByCode(ctx, code)
	if err != nil {
		return entity.Link{}, 0, fmt.Errorf("find link: %w", err)
	}
	count, err := s.clicks.Count(ctx, link.Code)
	if err != nil {
		return entity.Link{}, 0, fmt.Errorf("count clicks: %w", err)
	}
	return link, count, nil
}

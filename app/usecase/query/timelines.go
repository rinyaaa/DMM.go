package query

import (
	"context"
	"time"
)

type PublicTimelineYweet struct {
	ID            uint64
	UserID        uint64
	Content       string
	CreatedAt     time.Time
	Username      string
	UserCreatedAt time.Time
}

type TimelinesQueryService interface {
	FetchPublicTimeline(ctx context.Context, limit, offset int) ([]PublicTimelineYweet, error)
}

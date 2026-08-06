package query

import (
	"context"
	"time"
)

type Yweet struct {
	ID            uint64
	UserID        uint64
	Content       string
	CreatedAt     time.Time
	UserName      string
	UserCreatedAt time.Time
}

type YweetQueryService interface {
	FetchYweet(ctx context.Context, yweetID uint64) (*Yweet, error)
}

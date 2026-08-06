package query

import (
	"context"
	"time"
)

type User struct {
	ID        uint64
	Username  string
	CreatedAt time.Time
}

type UserQueryService interface {
	FetchUserByUsername(ctx context.Context, username string) (*User, error)
}

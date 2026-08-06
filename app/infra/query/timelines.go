package query

import (
	"context"
	"time"
	"yatter-backend-go/app/usecase/query"

	"github.com/jmoiron/sqlx"
)

var _ query.TimelinesQueryService = (*TimelinesQueryServiceImpl)(nil)

type TimelinesQueryServiceImpl struct {
	db *sqlx.DB
}

func NewTimelinesQueryService(db *sqlx.DB) *TimelinesQueryServiceImpl {
	return &TimelinesQueryServiceImpl{db: db}
}

type FetchPublicTimelineDTO struct {
	ID            uint64    `db:"id"`
	UserID        uint64    `db:"user_id"`
	Content       string    `db:"content"`
	CreatedAt     time.Time `db:"created_at"`
	Username      string    `db:"username"`
	UserCreatedAt time.Time `db:"user_created_at"`
}

func (s *TimelinesQueryServiceImpl) FetchPublicTimeline(
	ctx context.Context,
	limit, offset int,
) ([]query.PublicTimelineYweet, error) {
	var dtos []FetchPublicTimelineDTO
	err := s.db.SelectContext(ctx, &dtos,
		`SELECT y.id, y.user_id, y.content, y.created_at, u.username, u.created_at as user_created_at FROM yweet y JOIN user u ON y.user_id = u.id ORDER BY y.created_at DESC LIMIT ? OFFSET ?`,
		limit,
		offset,
	)

	if err != nil {
		return nil, err
	}

	timeline := make([]query.PublicTimelineYweet, 0, len(dtos))
	for _, dto := range dtos {
		timeline = append(timeline, query.PublicTimelineYweet{
			ID:            dto.ID,
			UserID:        dto.UserID,
			Content:       dto.Content,
			CreatedAt:     dto.CreatedAt,
			Username:      dto.Username,
			UserCreatedAt: dto.UserCreatedAt,
		})
	}

	return timeline, nil
}

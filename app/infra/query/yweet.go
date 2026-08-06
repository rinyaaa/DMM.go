package query

import (
	"context"
	"time"
	"yatter-backend-go/app/usecase/query"

	"github.com/jmoiron/sqlx"
)

var _ query.YweetQueryService = (*YweetQueryServiceImpl)(nil)

type YweetQueryServiceImpl struct {
	db *sqlx.DB
}

func NewYweetQueryService(db *sqlx.DB) *YweetQueryServiceImpl {
	return &YweetQueryServiceImpl{
		db: db,
	}
}

type FetchYweetDTO struct {
	ID        uint64    `db:"id"`
	UserID    uint64    `db:"user_id"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
}

func (s *YweetQueryServiceImpl) FetchYweet(
	ctx context.Context,
	yweetID uint64,
) (*query.Yweet, error) {
	var dto FetchYweetDTO
	err := s.db.GetContext(ctx, &dto, `SELECT id, user_id, content, created_at FROM yweet WHERE id = ?`, yweetID)
	if err != nil {
		return nil, err
	}

	return &query.Yweet{
		ID:        dto.ID,
		UserID:    dto.UserID,
		Content:   dto.Content,
		CreatedAt: dto.CreatedAt,
	}, nil
}

package query

import (
	"context"
	"time"
	"yatter-backend-go/app/usecase/query"

	"github.com/jmoiron/sqlx"
)

var _ query.UserQueryService = (*UserQueryServiceImpl)(nil)

type UserQueryServiceImpl struct {
	db *sqlx.DB
}

func NewUserQueryService(db *sqlx.DB) *UserQueryServiceImpl {
	return &UserQueryServiceImpl{
		db: db,
	}
}

type FetchUserDTO struct {
	ID        uint64    `db:"id"`
	Username  string    `db:"username"`
	CreatedAt time.Time `db:"created_at"`
}

func (s *UserQueryServiceImpl) FetchUserByUsername(ctx context.Context, username string) (*query.User, error) {
	var dto FetchUserDTO
	err := s.db.GetContext(ctx, &dto, `SELECT id, username, created_at FROM user WHERE username = ?`, username)
	if err != nil {
		return nil, err
	}

	return &query.User{
		ID:        dto.ID,
		Username:  dto.Username,
		CreatedAt: dto.CreatedAt,
	}, nil
}

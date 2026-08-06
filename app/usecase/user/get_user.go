package user

import (
	"context"
	"yatter-backend-go/app/usecase/query"
	"yatter-backend-go/pkg/errors"
)

type GetUserUseCase interface {
	FetchUserByUsername(ctx context.Context, username string) (*query.User, error)
}

var _ GetUserUseCase = (*GetUserUseCaseImpl)(nil)

type GetUserUseCaseImpl struct {
	UserQueryService query.UserQueryService
}

func NewGetUserUseCase(
	userQueryService query.UserQueryService,
) *GetUserUseCaseImpl {
	return &GetUserUseCaseImpl{
		UserQueryService: userQueryService,
	}
}

// FetchUserByUsername implements [GetUserUseCase].
func (u *GetUserUseCaseImpl) FetchUserByUsername(ctx context.Context, username string) (*query.User, error) {
	user, err := u.UserQueryService.FetchUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	// NOTE: 該当のuserが存在しない場合は404を返す
	if user == nil {
		return nil, errors.ErrNotFound
	}
	return user, nil
}

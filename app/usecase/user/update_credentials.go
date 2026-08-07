package user

import (
	"context"
	"yatter-backend-go/app/domain/object/user"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/usecase/transactor"
	"yatter-backend-go/pkg/errors"
)

type UpdateUserUseCase interface {
	UpdateCredentials(ctx context.Context, username, displayName, note, avatar, header string) (*user.User, error)
}

var _ UpdateUserUseCase = (*UpdateUserUseCaseImpl)(nil)

type UpdateUserUseCaseImpl struct {
	UserRepository repository.User
	transactor     transactor.Transactor
}

func NewUpdateUserUseCase(
	userRepository repository.User,
	transactor transactor.Transactor,
) *UpdateUserUseCaseImpl {
	return &UpdateUserUseCaseImpl{
		UserRepository: userRepository,
		transactor:     transactor,
	}
}

func (uc *UpdateUserUseCaseImpl) UpdateCredentials(ctx context.Context, username, displayName, note, avatar, header string) (*user.User, error) {
	result, err := uc.transactor.TransactionWithValue(ctx, func(ctx context.Context) (any, error) {
		// ユーザーを取得
		user, err := uc.UserRepository.FindByUsername(ctx, username)
		if err != nil {
			return nil, err
		}
		// ユーザーが存在しない場合はエラーを返す
		if user == nil {
			return nil, errors.ErrNotFound
		}
		if err := user.SetDisplayName(displayName); err != nil {
			return nil, err
		}
		if err := user.SetNote(note); err != nil {
			return nil, err
		}
		if err := user.SetAvatar(avatar); err != nil {
			return nil, err
		}
		if err := user.SetHeader(header); err != nil {
			return nil, err
		}

		// ユーザー情報を保存
		updatedUser, err := uc.UserRepository.Update(ctx, user)
		if err != nil {
			return nil, err
		}

		return updatedUser, nil
	})

	if err != nil {
		return nil, err
	}

	updatedUser, ok := result.(*user.User)
	if !ok {
		return nil, errors.ErrInternal.WithDevMessage("failed to cast result to user.User")
	}

	return updatedUser, nil
}

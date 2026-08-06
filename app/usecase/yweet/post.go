package yweet

import (
	"context"
	"yatter-backend-go/app/domain/object/user"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/usecase/transactor"
	"yatter-backend-go/pkg/errors"
)

// PostYweetResult: yweet新規投稿の結果
// レスポンスに投稿者の情報が必要なため、投稿したyweetと投稿者をまとめて返す
type PostYweetResult struct {
	Yweet *yweet.Yweet
	User  *user.User
}

type PostYweetUseCase interface {
	PostYweet(ctx context.Context, username, content string) (*PostYweetResult, error)
}

var _ PostYweetUseCase = (*PostYweetUseCaseImpl)(nil)

type PostYweetUseCaseImpl struct {
	yweetRepo  repository.Yweet
	userRepo   repository.User
	transactor transactor.Transactor
}

func NewPostYweetUseCase(
	yweetRepo repository.Yweet,
	userRepo repository.User,
	transactor transactor.Transactor,
) *PostYweetUseCaseImpl {
	return &PostYweetUseCaseImpl{
		yweetRepo:  yweetRepo,
		userRepo:   userRepo,
		transactor: transactor,
	}
}

func (uc *PostYweetUseCaseImpl) PostYweet(ctx context.Context, username, content string) (*PostYweetResult, error) {
	result, err := uc.transactor.TransactionWithValue(ctx, func(ctx context.Context) (any, error) {
		// 投稿者をユーザー名から取得
		usr, err := uc.userRepo.FindByUsername(ctx, username)
		if err != nil {
			return nil, err
		}
		if usr == nil {
			return nil, errors.ErrUnauthorized.WithDevMessage("user not found")
		}

		// 仮登録yweetを生成
		pendingYweet, err := yweet.NewPendingYweet(usr.ID(), content)
		if err != nil {
			return nil, err
		}

		// 仮登録yweetを保存
		ywt, err := uc.yweetRepo.Insert(ctx, pendingYweet)
		if err != nil {
			return nil, err
		}

		return &PostYweetResult{Yweet: ywt, User: usr}, nil
	})
	if err != nil {
		return nil, err
	}

	postYweetResult, ok := result.(*PostYweetResult)
	if !ok {
		return nil, errors.ErrInternal.WithDevMessage("failed to cast result to yweet.PostYweetResult")
	}

	return postYweetResult, nil
}

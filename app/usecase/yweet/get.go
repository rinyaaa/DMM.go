package yweet

import (
	"context"
	"yatter-backend-go/app/usecase/query"
	"yatter-backend-go/pkg/errors"
)

type GetYweetUseCase interface {
	FetchYweet(ctx context.Context, yweetID uint64) (*query.Yweet, error)
}

var _ GetYweetUseCase = (*GetYweetUseCaseImpl)(nil)

type GetYweetUseCaseImpl struct {
	YweetQueryService query.YweetQueryService
}

func NewGetYweetUseCase(
	yweetQueryService query.YweetQueryService,
) *GetYweetUseCaseImpl {
	return &GetYweetUseCaseImpl{
		YweetQueryService: yweetQueryService,
	}
}

// FetchYweet implements [YweetUseCase].
func (y *GetYweetUseCaseImpl) FetchYweet(ctx context.Context, yweetID uint64) (*query.Yweet, error) {
	ywt, err := y.YweetQueryService.FetchYweet(ctx, yweetID)
	if err != nil {
		return nil, err
	}
	// NOTE: 該当のyweetが存在しない場合は404を返す
	if ywt == nil {
		return nil, errors.ErrNotFound
	}

	return ywt, nil
}

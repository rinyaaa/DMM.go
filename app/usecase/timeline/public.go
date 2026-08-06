package timeline

import (
	"context"
	"yatter-backend-go/app/usecase/query"
)

type PublicTimelineUseCase interface {
	FetchPublicTimeline(ctx context.Context, limit, offset int) ([]query.PublicTimelineYweet, error)
}

var _ PublicTimelineUseCase = (*PublicTimelineUseCaseImpl)(nil)

type PublicTimelineUseCaseImpl struct {
	timelinesQueryService query.TimelinesQueryService
}

func NewPublicTimelineUseCase(timelinesQueryService query.TimelinesQueryService) *PublicTimelineUseCaseImpl {
	return &PublicTimelineUseCaseImpl{
		timelinesQueryService: timelinesQueryService,
	}
}

func (uc *PublicTimelineUseCaseImpl) FetchPublicTimeline(ctx context.Context, limit, offset int) ([]query.PublicTimelineYweet, error) {
	return uc.timelinesQueryService.FetchPublicTimeline(ctx, limit, offset)
}

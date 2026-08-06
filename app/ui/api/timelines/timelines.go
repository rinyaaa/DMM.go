package timelines

import (
	"encoding/json"
	"net/http"
	"yatter-backend-go/app/usecase/timeline"
)

type Handler interface {
	GetPublicTimeline(w http.ResponseWriter, r *http.Request)
}

func NewTimelinesHandler(publicTimelineUseCase timeline.PublicTimelineUseCase) Handler {
	return &timelinesHandlerImpl{
		publicTimelineUseCase: publicTimelineUseCase,
	}
}

var _ Handler = (*timelinesHandlerImpl)(nil)

type timelinesHandlerImpl struct {
	publicTimelineUseCase timeline.PublicTimelineUseCase
}

func (h *timelinesHandlerImpl) GetPublicTimeline(w http.ResponseWriter, r *http.Request) {

	req, err := newGetPublicTimelineRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ctx := r.Context()

	timelines, err := h.publicTimelineUseCase.FetchPublicTimeline(ctx, req.Limit, req.Offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(timelines); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

package timelines

import (
	"net/http"
	"strconv"
	"yatter-backend-go/pkg/errors"
)

const (
	defaultLimit = 40
	maxLimit     = 80
)

type GetPublicTimelineRequest struct {
	Limit  int `form:"limit" binding:"omitempty,min=1,max=80"`
	Offset int `form:"offset" binding:"omitempty,min=0"`
}

func newGetPublicTimelineRequest(r *http.Request) (*GetPublicTimelineRequest, error) {
	limit, err := parseIntQuery(r, "limit", defaultLimit)
	if err != nil {
		return nil, err
	}
	if limit < 1 || limit > maxLimit {
		return nil, errors.ErrBadRequest.WithDevMessage("limit must be between 1 and 80")
	}

	offset, err := parseIntQuery(r, "offset", 0)
	if err != nil {
		return nil, err
	}
	if offset < 0 {
		return nil, errors.ErrBadRequest.WithDevMessage("offset must be greater than or equal to 0")
	}

	return &GetPublicTimelineRequest{
		Limit:  limit,
		Offset: offset,
	}, nil
}

// parseIntQuery: クエリパラメータを数値に変換する
// 指定がない場合はデフォルト値を返す
func parseIntQuery(r *http.Request, key string, defaultValue int) (int, error) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return defaultValue, nil
	}

	num, err := strconv.Atoi(v)
	if err != nil {
		return 0, errors.ErrBadRequest.WithDevMessage(key + " must be a number")
	}

	return num, nil
}

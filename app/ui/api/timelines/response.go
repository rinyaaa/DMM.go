package timelines

import "yatter-backend-go/app/usecase/query"

type UserResponse struct {
	ID             uint64 `json:"id"`
	Username       string `json:"username"`
	DisplayName    string `json:"display_name"`
	CreatedAt      string `json:"created_at"`
	FollowersCount int    `json:"followers_count"`
	FollowingCount int    `json:"following_count"`
	Note           string `json:"note"`
	Avatar         string `json:"avatar"`
	Header         string `json:"header"`
}

type YweetResponse struct {
	ID        uint64        `json:"id"`
	User      *UserResponse `json:"user"`
	Content   string        `json:"content"`
	CreatedAt string        `json:"created_at"`
}

func toUserResponse(t query.PublicTimelineYweet) *UserResponse {
	return &UserResponse{
		ID:             t.ID,
		Username:       t.Username,
		DisplayName:    "",
		CreatedAt:      t.UserCreatedAt.Format("2006-01-02T15:04:05.000Z"),
		FollowersCount: 0,
		FollowingCount: 0,
		Note:           "",
		Avatar:         "",
		Header:         "",
	}
}

func toYweetResponse(timeline []query.PublicTimelineYweet) []*YweetResponse {
	resp := make([]*YweetResponse, 0, len(timeline))
	for _, t := range timeline {
		resp = append(resp, &YweetResponse{
			ID:        t.ID,
			User:      toUserResponse(t),
			Content:   t.Content,
			CreatedAt: t.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
		})
	}
	return resp
}

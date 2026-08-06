package yweet

import (
	"yatter-backend-go/app/domain/object/user"
	"yatter-backend-go/app/usecase/query"
	"yatter-backend-go/app/usecase/yweet"
)

// （研修用の説明）
// ui/api/yweet/response.go
// yweetに関するエンドポイントのレスポンスを定義
// XxxResponse のような命名にする

// UserResponse: レスポンスに含まれるユーザー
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

// PostYweetResponse: yweet新規投稿のレスポンス
type PostYweetResponse struct {
	ID        uint64        `json:"id"`
	User      *UserResponse `json:"user"`
	Content   string        `json:"content"`
	CreatedAt string        `json:"created_at"`
}

// toUserResponse: レスポンスに含まれるユーザーに変換
func toUserResponse(usr *user.User) *UserResponse {
	return &UserResponse{
		ID:             usr.ID(),
		Username:       usr.Username(),
		DisplayName:    "",
		CreatedAt:      usr.CreatedAt().Format("2006-01-02T15:04:05.000Z"),
		FollowersCount: 0,
		FollowingCount: 0,
		Note:           "",
		Avatar:         "",
		Header:         "",
	}
}

// toPostYweetResponse: yweet新規投稿のレスポンスに変換
func toPostYweetResponse(result *yweet.PostYweetResult) *PostYweetResponse {
	return &PostYweetResponse{
		ID:        result.Yweet.ID(),
		User:      toUserResponse(result.User),
		Content:   result.Yweet.Content(),
		CreatedAt: result.Yweet.CreatedAt().Format("2006-01-02T15:04:05.000Z"),
	}
}

type GetYweetResponse struct {
	ID        uint64        `json:"id"`
	User      *UserResponse `json:"user"`
	Content   string        `json:"content"`
	CreatedAt string        `json:"created_at"`
}

func toGetYweetResponse(result *query.Yweet) *GetYweetResponse {
	return &GetYweetResponse{
		ID: result.ID,
		User: &UserResponse{
			ID:             result.UserID,
			Username:       result.UserName,
			DisplayName:    "",
			CreatedAt:      result.UserCreatedAt.Format("2006-01-02T15:04:05.000Z"),
			FollowersCount: 0,
			FollowingCount: 0,
			Note:           "",
			Avatar:         "",
			Header:         "",
		},
		Content:   result.Content,
		CreatedAt: result.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
	}
}

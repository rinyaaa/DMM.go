package yweet

// （研修用の説明）
// ui/api/yweet/request.go
// yweetに関するエンドポイントのリクエストを定義
// XxxRequest のような命名にする

// PostYweetRequest: yweet新規投稿のリクエスト
// NOTE: 投稿者は Authentication ヘッダから決まるため、リクエストボディでは受け取らない
type PostYweetRequest struct {
	Content string `json:"yweet"`
}

type GetYweetRequest struct {
	YweetID uint64 `json:"yweet_id"`
}

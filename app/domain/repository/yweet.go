package repository

import (
	"context"
	"yatter-backend-go/app/domain/object/yweet"
)

// aggregate 単位で更新を行う
// Find系の引数には値オブジェクトなどを使ってもよい
type Yweet interface {

	// yweetを新規作成して保存する
	// 保存に成功した場合は保存したyweetを返す
	Insert(ctx context.Context, pendingYweet *yweet.PendingYweet) (*yweet.Yweet, error)
}

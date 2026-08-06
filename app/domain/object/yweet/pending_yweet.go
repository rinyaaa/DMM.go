package yweet

import (
	"unicode/utf8"
	"yatter-backend-go/pkg/errors"
)

type PendingYweet struct {
	userID  uint64
	content string
}

// NewPendingYweet で 仮登録yweet を新規作成する
// yweetを新規投稿する場合こちらのファクトリメソッドを使うこと

func NewPendingYweet(userID uint64, content string) (*PendingYweet, error) {
	yweet := &PendingYweet{}

	if err := yweet.SetUserID(userID); err != nil {
		return nil, err
	}

	if err := yweet.SetContent(content); err != nil {
		return nil, err
	}

	return yweet, nil
}

func (y *PendingYweet) SetUserID(userID uint64) error {
	// ユーザーIDは1以上の整数であること
	if userID < 1 {
		return errors.ErrBadRequest
	}

	y.userID = userID
	return nil
}

func (y *PendingYweet) SetContent(content string) error {
	// yweetの内容は1文字以上であること
	if utf8.RuneCountInString(content) < 1 {
		return errors.ErrBadRequest
	}

	// yweetの内容は140文字以下であること
	if utf8.RuneCountInString(content) > 140 {
		return errors.ErrBadRequest
	}

	y.content = content
	return nil
}

func (y *PendingYweet) UserID() uint64 {
	return y.userID
}

func (y *PendingYweet) Content() string {
	return y.content
}

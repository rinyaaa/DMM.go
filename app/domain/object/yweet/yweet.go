package yweet

import (
	"time"
	"yatter-backend-go/pkg/errors"
)

type Yweet struct {
	id        uint64
	userID    uint64
	content   string
	createdAt time.Time
}

// ReconstructYweet で Yweet を再構築する
// RepositoryでDBからロードする場合にこちらのファクトリメソッドを使うこと
func ReconstructYweet(id, userID uint64, content string, createdAt time.Time) (*Yweet, error) {
	yweet := &Yweet{}

	if err := yweet.SetID(id); err != nil {
		return nil, err
	}

	if err := yweet.SetUserID(userID); err != nil {
		return nil, err
	}

	if err := yweet.SetContent(content); err != nil {
		return nil, err
	}

	if err := yweet.SetCreatedAt(createdAt); err != nil {
		return nil, err
	}

	return yweet, nil
}

func (y *Yweet) SetID(id uint64) error {
	y.id = id
	return nil
}

func (y *Yweet) SetUserID(userID uint64) error {
	y.userID = userID
	return nil
}

func (y *Yweet) SetContent(content string) error {
	// yweetの内容は1文字以上であること
	if len(content) < 1 {
		return errors.ErrInternal.WithDevMessage("content must be more than 1 character")
	}

	// yweetの内容は140文字以下であること
	if len(content) > 140 {
		return errors.ErrInternal.WithDevMessage("content must be less than 140 characters")
	}

	y.content = content
	return nil
}

func (y *Yweet) SetCreatedAt(createdAt time.Time) error {
	y.createdAt = createdAt
	return nil
}

func (y *Yweet) ID() uint64 {
	return y.id
}

func (y *Yweet) UserID() uint64 {
	return y.userID
}

func (y *Yweet) Content() string {
	return y.content
}

func (y *Yweet) CreatedAt() time.Time {
	return y.createdAt
}

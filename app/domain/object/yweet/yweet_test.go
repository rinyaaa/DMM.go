package yweet_test

import (
	"strings"
	"testing"
	"time"
	"yatter-backend-go/app/domain/object/yweet"
	yatter_errors "yatter-backend-go/pkg/errors"
)

func Test_Yweet_SetID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		id      uint64
		wantErr error
	}{
		{
			name:    "正常系: idが1以上の整数の場合、IDがセットされ何も返されない",
			id:      1,
			wantErr: nil,
		},
		{
			name:    "正常系: idが2^64-1の場合、IDがセットされ何も返されない",
			id:      ^uint64(0),
			wantErr: nil,
		},
		{
			name:    "異常系: idが0の場合、エラーが返される",
			id:      0,
			wantErr: yatter_errors.ErrInternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			y := &yweet.Yweet{}

			err := y.SetID(tt.id)

			if !yatter_errors.Is(err, tt.wantErr) {
				t.Errorf("SetID() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 正常系の場合は、IDがセットされていることを確認
			if tt.wantErr == nil {
				if y.ID() != tt.id {
					t.Errorf("ID() = %v, want %v", y.ID(), tt.id)
				}
			}
		})
	}
}

func Test_Yweet_SetUserID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		userID  uint64
		wantErr error
	}{
		{
			name:    "正常系: userIDが1以上の整数の場合、ユーザーIDがセットされ何も返されない",
			userID:  1,
			wantErr: nil,
		},
		{
			name:    "異常系: userIDが0の場合、エラーが返される",
			userID:  0,
			wantErr: yatter_errors.ErrInternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			y := &yweet.Yweet{}

			err := y.SetUserID(tt.userID)

			if !yatter_errors.Is(err, tt.wantErr) {
				t.Errorf("SetUserID() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 正常系の場合は、ユーザーIDがセットされていることを確認
			if tt.wantErr == nil {
				if y.UserID() != tt.userID {
					t.Errorf("UserID() = %v, want %v", y.UserID(), tt.userID)
				}
			}
		})
	}
}

func Test_Yweet_SetContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
		wantErr error
	}{
		{
			name:    "正常系: yweetの内容が1文字の半角英数字の場合、yweetの内容がセットされ何も返されない",
			content: "a",
			wantErr: nil,
		},
		{
			name:    "正常系: yweetの内容が140文字の場合、yweetの内容がセットされ何も返されない",
			content: strings.Repeat("a", 140),
			wantErr: nil,
		},
		{
			name:    "異常系: yweetの内容が0文字の場合、エラーが返される",
			content: "",
			wantErr: yatter_errors.ErrInternal,
		},
		{
			name:    "異常系: yweetの内容が140文字を超える場合、エラーが返される",
			content: strings.Repeat("a", 141),
			wantErr: yatter_errors.ErrInternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			y := &yweet.Yweet{}

			err := y.SetContent(tt.content)

			if !yatter_errors.Is(err, tt.wantErr) {
				t.Errorf("SetContent() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 正常系の場合は、yweetの内容がセットされていることを確認
			if tt.wantErr == nil {
				if y.Content() != tt.content {
					t.Errorf("Content() = %v, want %v", y.Content(), tt.content)
				}
			}
		})
	}
}

func Test_Yweet_SetCreatedAt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		createdAt time.Time
		wantErr   error
	}{
		{
			name:      "正常系: createdAtが過去の日時の場合、作成日時がセットされ何も返されない",
			createdAt: time.Now().Add(-1 * time.Hour),
			wantErr:   nil,
		},
		{
			name:      "異常系: createdAtが未来の日時の場合、エラーが返される",
			createdAt: time.Now().Add(1 * time.Hour),
			wantErr:   yatter_errors.ErrInternal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			y := &yweet.Yweet{}

			err := y.SetCreatedAt(tt.createdAt)

			if !yatter_errors.Is(err, tt.wantErr) {
				t.Errorf("SetCreatedAt() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 正常系の場合は、作成日時がセットされていることを確認
			if tt.wantErr == nil {
				if !y.CreatedAt().Equal(tt.createdAt) {
					t.Errorf("CreatedAt() = %v, want %v", y.CreatedAt(), tt.createdAt)
				}
			}
		})
	}
}

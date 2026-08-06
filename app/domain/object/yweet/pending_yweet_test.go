package yweet_test

import (
	"strings"
	"testing"
	"yatter-backend-go/app/domain/object/yweet"
	yatter_errors "yatter-backend-go/pkg/errors"
)

func Test_PendingYweet_SetContent(t *testing.T) {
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
			name:    "正常系: yweetの内容が140文字の半角英数字とアンダースコアの場合、yweetの内容がセットされ何も返されない",
			content: strings.Repeat("a", 140),
			wantErr: nil,
		},
		{
			name:    "正常系: yweetの内容に大文字、小文字、数字、アンダースコアが含まれる場合、yweetの内容がセットされ何も返されない",
			content: "Test_User123",
			wantErr: nil,
		},
		{
			name:    "異常系: yweetの内容が空文字列の場合、エラーが返される",
			content: "",
			wantErr: yatter_errors.ErrBadRequest,
		},
		{
			name:    "異常系: yweetの内容が141文字の場合、エラーが返される",
			content: strings.Repeat("a", 141),
			wantErr: yatter_errors.ErrBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u := &yweet.PendingYweet{}

			err := u.SetContent(tt.content)

			if !yatter_errors.Is(err, tt.wantErr) {
				t.Errorf("SetContent() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 正常系の場合は、yweetの内容が正しくセットされているか確認
			if tt.wantErr == nil {
				if u.Content() != tt.content {
					t.Errorf("Content() = %v, want %v", u.Content(), tt.content)
				}
			}
		})
	}
}

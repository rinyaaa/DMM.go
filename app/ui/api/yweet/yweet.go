package yweet

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	ui_errors "yatter-backend-go/app/ui/api/pkg/errors"
	"yatter-backend-go/app/usecase/yweet"
	"yatter-backend-go/pkg/errors"

	"github.com/go-chi/chi/v5"
)

// テストしやすいように、ハンドラーのインターフェースを定義
type Handler interface {
	PostYweet(w http.ResponseWriter, r *http.Request)
	GetYweet(w http.ResponseWriter, r *http.Request)
}

func NewYweetHandler(yweetPostUseCase yweet.PostYweetUseCase, yweetGetUseCase yweet.GetYweetUseCase) Handler {
	return &yweetHandlerImpl{
		yweetPostUseCase: yweetPostUseCase,
		yweetGetUseCase:  yweetGetUseCase,
	}
}

var _ Handler = (*yweetHandlerImpl)(nil)

// yweetHandler はyweet関連の API を管理
type yweetHandlerImpl struct {
	yweetPostUseCase yweet.PostYweetUseCase
	yweetGetUseCase  yweet.GetYweetUseCase
}

func (h *yweetHandlerImpl) GetYweet(w http.ResponseWriter, r *http.Request) {
	// パスパラメータから yweet の ID を取得
	yweetID, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		ui_errors.Handle(w, errors.ErrBadRequest.WithDevMessage("invalid yweet id"))
		return
	}

	ctx := r.Context()

	// yweet取得ユースケースを呼び出し
	ywt, err := h.yweetGetUseCase.FetchYweet(ctx, yweetID)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}

	// レスポンスに変換
	resp := toGetYweetResponse(ywt)

	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}

// PostYweet: yweet新規投稿
func (h *yweetHandlerImpl) PostYweet(w http.ResponseWriter, r *http.Request) {
	// Authentication ヘッダから `username ${ユーザー名}` を取り出す
	username, ok := strings.CutPrefix(r.Header.Get("Authentication"), "username ")
	if !ok || username == "" {
		ui_errors.Handle(w, errors.ErrUnauthorized.WithDevMessage("Authentication header must be username"))
		return
	}

	// リクエストをデコード
	var req PostYweetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ui_errors.Handle(w, errors.ErrBadRequest)
		return
	}

	ctx := r.Context()

	// 新規投稿ユースケースを呼び出し
	postedYweet, err := h.yweetPostUseCase.PostYweet(ctx, username, req.Content)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}

	// レスポンスに変換
	resp := toPostYweetResponse(postedYweet)

	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}

package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	ui_errors "yatter-backend-go/app/ui/api/pkg/errors"
	"yatter-backend-go/app/usecase/user"
	"yatter-backend-go/pkg/errors"

	"github.com/go-chi/chi/v5"
)

// テストしやすいように、ハンドラーのインターフェースを定義
type Handler interface {
	SignUp(w http.ResponseWriter, r *http.Request)
	GetUser(w http.ResponseWriter, r *http.Request)
	UpdateUser(w http.ResponseWriter, r *http.Request)
}

func NewUserHandler(userCreateUseCase user.SignUpUseCase, getUserUseCase user.GetUserUseCase, updateUserUseCase user.UpdateUserUseCase) Handler {
	return &userHandlerImpl{
		userCreateUseCase: userCreateUseCase,
		getUserUseCase:    getUserUseCase,
		updateUserUseCase: updateUserUseCase,
	}
}

var _ Handler = (*userHandlerImpl)(nil)

// userHandler はユーザー関連の API を管理
type userHandlerImpl struct {
	userCreateUseCase user.SignUpUseCase
	getUserUseCase    user.GetUserUseCase
	updateUserUseCase user.UpdateUserUseCase
}

func (h *userHandlerImpl) GetUser(w http.ResponseWriter, r *http.Request) {

	username := chi.URLParam(r, "username")

	ctx := r.Context()

	// ユーザー取得ユースケースを呼び出し
	user, err := h.getUserUseCase.FetchUserByUsername(ctx, username)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}

	// レスポンスに変換
	resp := toGetUserResponse(user)

	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}

// SignUpUser: ユーザー新規登録
func (h *userHandlerImpl) SignUp(w http.ResponseWriter, r *http.Request) {
	// リクエストをデコード
	var req PostUsersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ui_errors.Handle(w, errors.ErrBadRequest)
		return
	}

	ctx := r.Context()

	// 新規登録ユースケースを呼び出し
	signedUpUser, err := h.userCreateUseCase.SignUp(ctx, req.Username, req.Password)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}

	// レスポンスに変換
	resp := toPostUsersResponse(signedUpUser)

	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}
func (h *userHandlerImpl) UpdateUser(w http.ResponseWriter, r *http.Request) {
	username, ok := strings.CutPrefix(r.Header.Get("Authentication"), "username ")
	if !ok || username == "" {
		ui_errors.Handle(w, errors.ErrUnauthorized.WithDevMessage("Authentication header must be username"))
		return
	}

	// リクエストをデコード
	req := UpdateUserRequest{
		DisplayName: r.FormValue("display_name"),
		Note:        r.FormValue("note"),
		Avatar:      r.FormValue("avatar"),
		Header:      r.FormValue("header"),
	}

	ctx := r.Context()

	// ユーザー更新ユースケースを呼び出し
	updatedUser, err := h.updateUserUseCase.UpdateCredentials(ctx, username, req.DisplayName, req.Note, req.Avatar, req.Header)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}

	// レスポンスに変換
	resp := toUpdateUserResponse(updatedUser)

	// レスポンスをエンコードして返す
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}

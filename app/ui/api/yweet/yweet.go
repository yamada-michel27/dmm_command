package yweet

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	ui_errors "yatter-backend-go/app/ui/api/pkg/errors"
	"yatter-backend-go/app/usecase/yweet"
	"yatter-backend-go/pkg/errors"

	"github.com/go-chi/chi/v5"
)

// テストしやすいように、ハンドラーのインターフェースを定義
type Handler interface {
	PostYweet(w http.ResponseWriter, r *http.Request)
	GetYweetByID(w http.ResponseWriter, r *http.Request)
}

func NewYweetHandler(
	yweetUseCase yweet.YweetUsseCase,
) Handler {
	return &yweetHandlerImpl{
		yweetUseCase: yweetUseCase,
	}
}

var _ Handler = (*yweetHandlerImpl)(nil)

type yweetHandlerImpl struct {
	yweetUseCase yweet.YweetUsseCase
}

// TODO: リクエストをデコードとは？
func (h *yweetHandlerImpl) PostYweet(w http.ResponseWriter, r *http.Request) {

	var req PostYweetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ui_errors.Handle(w, errors.ErrBadRequest)
		return
	}

	ctx := r.Context()

	// TODO: 認証機能実装後は認証されたユーザーIDを取得する
	// 現在はダミーユーザーIDを使用（テスト目的）
	userID := uint64(3)

	// 新規登録ユースケースを呼び出し
	yweet, err := h.yweetUseCase.PostYweet(ctx, req.Yweet, userID)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}

	// ユーザー情報を取得
	user, err := h.yweetUseCase.FindUserByID(ctx, userID)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}
	if user == nil {
		ui_errors.Handle(w, errors.ErrNotFound.WithDevMessage("user not found"))
		return
	}

	// レスポンスに変換
	resp := toPostYweetResponse(yweet, user, req.Images)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}

func (h *yweetHandlerImpl) GetYweetByID (w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// URLパラメータからyweetIDを取得
	yweetIDStr := chi.URLParam(r, "yweetID")
	if yweetIDStr == "" {
		ui_errors.Handle(w, errors.ErrBadRequest.WithDevMessage("yweetID is required"))
		return
	}

	// 文字列を数値に変換
	yweetID, err := strconv.ParseUint(yweetIDStr, 10, 64)
	if err != nil {
		ui_errors.Handle(w, errors.ErrBadRequest.WithDevMessage("invalid yweetID"))
		return
	}

	//  ユースケースの呼び出し
	yweet, err := h.yweetUseCase.FindYweetByID(ctx, yweetID)
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}
	if yweet == nil {
		ui_errors.Handle(w, errors.ErrNotFound.WithDevMessage("yweet not found"))
		return
	}

	// ユーザー情報を取得
	user, err := h.yweetUseCase.FindUserByID(ctx, yweet.UserID())
	if err != nil {
		ui_errors.Handle(w, err)
		return
	}
	if user == nil {
		ui_errors.Handle(w, errors.ErrNotFound.WithDevMessage("user not found"))
		return
	}

	// レスポンスに変換
	resp := toGetYweetResponse(yweet, user)

	// JSONレスポンスに変換
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed encode response: %s", err.Error())))
		return
	}

}
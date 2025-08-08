package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	ui_errors "yatter-backend-go/app/ui/api/pkg/errors"
	"yatter-backend-go/app/usecase/user"
	"yatter-backend-go/pkg/errors"

	"github.com/go-chi/chi/v5"
)

//

// テストしやすいように、ハンドラーのインターフェースを定義
type Handler interface {
	SignUp(w http.ResponseWriter, r *http.Request)
	FindByUsername(w http.ResponseWriter, r *http.Request)
}

func NewUserHandler(
	userCreateUseCase user.SignUpUseCase,
	userFindUseCase user.FindUseCase,
	) Handler {
	return &userHandlerImpl{
		userCreateUseCase: userCreateUseCase,
		userFindUseCase:   userFindUseCase,
	}
}

var _ Handler = (*userHandlerImpl)(nil)

// userHandler はユーザー関連の API を管理
type userHandlerImpl struct {
	userCreateUseCase user.SignUpUseCase
	userFindUseCase user.FindUseCase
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

// GET /users/findUserByUsername?username=xxx
func (h *userHandlerImpl) FindByUsername(w http.ResponseWriter, r *http.Request) () {
	ctx := r.Context()


	// usernameのバリデーション
	username := chi.URLParam(r, "username")
	if username == "" {
		ui_errors.Handle(w, errors.ErrBadRequest.WithDevMessage("username is required"))
		return
	}

	fmt.Printf("----------------%v", username)

	// ユースケースの呼び出し
	userinfo, err := h.userFindUseCase.GetSingleUserByUsername(ctx, username)
	if err != nil {
		fmt.Printf("----------------%v", err)
		ui_errors.Handle(w, err)
		return
	}

	fmt.Printf("----------------%v", userinfo)

	// レスポンスに変換
	resp := toGetUsersResponse(userinfo)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		ui_errors.Handle(w, errors.ErrInternal.WithDevMessage(fmt.Sprintf("failed to encode response: %s", err.Error())))
		return
	}
}

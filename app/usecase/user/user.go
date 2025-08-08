package user

import (
	"context"
	"yatter-backend-go/app/domain/object/user"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/usecase/transactor"
	"yatter-backend-go/pkg/errors"
)

// ユーザー検索ユースケースのインターフェース
type FindUseCase interface {
	GetSingleUserByUsername(ctx context.Context, username string) (*user.User, error)
}

// 実装構造体
type FindUseCaseImple struct {
	userRepo repository.User
	transactor transactor.Transactor
}

// コンストラクタ
func NewFindUseCase(
	userRepo repository.User,
	transactor transactor.Transactor,
) *FindUseCaseImple {
	return &FindUseCaseImple{
		userRepo: userRepo,
		transactor: transactor,
	}
}

func (uc *FindUseCaseImple) GetSingleUserByUsername(ctx context.Context, username string) (*user.User, error) {

	result, err := uc.transactor.TransactionWithValue(ctx, func(ctx context.Context) (any, error) {
		if username == "" {
			return nil, errors.ErrBadRequest.WithDevMessage("username is required")
		}

		// リポジトリ経由でDBから検索
		u, err := uc.userRepo.FindByUsername(ctx, username)
		if err != nil {
			return nil, err
		}
		if u == nil {
			return nil, errors.ErrNotFound.WithDevMessage("user not found")
		}

		// 見つかったユーザーを返す
		return u, nil
	})
	if err != nil {
		return nil, err
	}

	user, ok := result.(*user.User)
	if !ok {
		return nil, errors.ErrInternal.WithDevMessage("failed to cast result to user.User")
	}

	return user, nil
}

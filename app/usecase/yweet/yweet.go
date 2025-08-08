package yweet

import (
	"context"
	"yatter-backend-go/app/domain/object/user"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/usecase/query"
	"yatter-backend-go/app/usecase/transactor"
	"yatter-backend-go/pkg/errors"
)

// yweetユースケースのインタフェース
type YweetUsseCase interface {
	PostYweet(ctx context.Context, content string, userID uint64) (*yweet.Yweet, error)
	FindYweetByID(ctx context.Context, yweetID uint64) (*yweet.Yweet, error)
	FindUserByID(ctx context.Context, userID uint64) (*user.User, error)
}

// 実装構造体
type PostYweetCaseImple struct {
	yweetRepo  repository.Yweet
	yweetQueryRepo query.YweetQuery
	userRepo   repository.User
	transactor transactor.Transactor
}

// コンストラクタ
func NewYweetPostUseCase(
	yweetRepo repository.Yweet,
	yweetQueryRepo query.YweetQuery,
	userRepo repository.User,
	transactor transactor.Transactor,
) *PostYweetCaseImple {
	return &PostYweetCaseImple{
		yweetRepo: yweetRepo,
		yweetQueryRepo: yweetQueryRepo,
		userRepo: userRepo,
		transactor: transactor,
	}
}


// PostYweetCaseImpleがYweetUseCaseインターフェースを実装することを確認
var _ YweetUsseCase = (*PostYweetCaseImple)(nil)

// メソッド
func (pc *PostYweetCaseImple) PostYweet(ctx context.Context, content string, userID uint64) (*yweet.Yweet, error) {
	// バリデーション
	if len(content) == 0 {
		return nil, errors.ErrBadRequest.WithDevMessage("content must not be empty")
	}
	if len(content) > 280 {
		return nil, errors.ErrBadRequest.WithDevMessage("content must be less than 280 characters")
	}
	if userID < 1 {
		return nil, errors.ErrBadRequest.WithDevMessage("userID must be more than 0")
	}

	result, err := pc.transactor.TransactionWithValue(ctx, func(ctx context.Context) (any, error) {
		// レポジトリ経由でDBにPOSTし、returnで受け取る
		yweetObj, err := pc.yweetRepo.PostYweet(ctx, content, userID)
		if err != nil {
			return nil, err
		}
		return yweetObj, nil
	})

	if err != nil {
		return nil, err
	}

	return result.(*yweet.Yweet), nil
}


// yweets/findYweetByID
func (pc *PostYweetCaseImple) FindYweetByID(ctx context.Context, yweetID uint64) (*yweet.Yweet, error) {
	// ここってanyにしかならないの？
	result, err := pc.transactor.TransactionWithValue(ctx, func(ctx context.Context) (any, error) {

		// バリデーション
		if yweetID < 1 {
			return nil, errors.ErrBadRequest.WithDevMessage("yweetID must be more than 0")
		}

		// リポジトリ経由でYweetを取得
		y, err := pc.yweetQueryRepo.FindYweetByID(ctx, yweetID) 
		if err != nil {
			return nil, err
		}
		if y == nil {
			return nil, errors.ErrNotFound.WithDevMessage("yweet not found")
		}
		// 見つかったユーザーを返す
		return y, nil
	})
	if err != nil {
		return nil, err
	}
	
	yweet, ok := result.(*yweet.Yweet)
	if !ok {
		return nil, errors.ErrInternal.WithDevMessage("failed to cast result to ")
	}

	return yweet, nil
}

// FindUserByID メソッド
func (pc *PostYweetCaseImple) FindUserByID(ctx context.Context, userID uint64) (*user.User, error) {
	result, err := pc.transactor.TransactionWithValue(ctx, func(ctx context.Context) (any, error) {
		// バリデーション
		if userID < 1 {
			return nil, errors.ErrBadRequest.WithDevMessage("userID must be more than 0")
		}

		// リポジトリ経由でユーザーを取得
		u, err := pc.userRepo.FindByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		if u == nil {
			return nil, errors.ErrNotFound.WithDevMessage("user not found")
		}
		return u, nil
	})
	if err != nil {
		return nil, err
	}

	user, ok := result.(*user.User)
	if !ok {
		return nil, errors.ErrInternal.WithDevMessage("failed to cast result to user")
	}

	return user, nil
}

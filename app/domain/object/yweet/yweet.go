package yweet

import (
	"time"
	"yatter-backend-go/pkg/errors"
)

type Yweet struct {
	id        uint64
	content   string
	userID    uint64
	createdAt time.Time
}

// データベースから読み込んだ生のデータを、
// ドメインモデルであるYweetに変換して再構築
func ReconstructYweet(id uint64, content string, userId uint64, createdAt time.Time) (*Yweet, error) {
	yweet := &Yweet{}

	if err := yweet.SetID(id); err != nil {
		return nil, err
	}
	if err := yweet.SetContent(content); err != nil {
		return nil, err
	}
	if err := yweet.SetUserID(userId); err != nil {
		return nil, err
	}
	if err := yweet.SetCreatedAt(createdAt); err != nil {
		return nil, err
	}
	return yweet, nil
}

func (y *Yweet) SetID(id uint64) error {
	// idは1以上の整数であること
	if !(id >= 1) {
		return errors.ErrInternal.WithDevMessage("id must be more than 0")
	}
	y.id = id
	return nil
}

func (y *Yweet) SetContent(content string) error {
	// 0文字以上か
	if len(content) == 0 {
		return errors.ErrInternal.WithDevMessage("content must not be empty")
	}
	// 最大文字数（例：280文字）を超えていないか
	if len(content) > 280 {
		return errors.ErrInternal.WithDevMessage("content must be less than 280 characters")
	}
	y.content = content
	return nil
}

func (y *Yweet) SetUserID(userID uint64) error {
	if userID < 1 {
		return errors.ErrInternal.WithDevMessage("userID must be more than 0")
	}
	y.userID = userID
	return nil
}

func (y *Yweet) UserID() uint64 {
	return y.userID
}


func (y *Yweet) SetCreatedAt(createdAt time.Time) error {
	// createdAtが未来になっていないか
	if createdAt.After(time.Now()) {
		return errors.ErrInternal.WithDevMessage("createdAt must not be in the future")
	}
	y.createdAt = createdAt
	return nil
}

func (y *Yweet) ID() uint64 {
	return y.id
}

func (y *Yweet) Content() string {
	return y.content
}

func (y *Yweet) CreatedAt() time.Time {
	return y.createdAt
}

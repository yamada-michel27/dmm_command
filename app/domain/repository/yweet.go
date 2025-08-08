package repository

import (
	"context"
	"yatter-backend-go/app/domain/object/yweet"
)


type Yweet interface {
	PostYweet(ctx context.Context, content string, userID uint64) (*yweet.Yweet, error)
}
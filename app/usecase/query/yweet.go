package query

import (
	"context"
	"yatter-backend-go/app/domain/object/yweet"
)


type YweetQuery interface {
	FindYweetByID(ctx context.Context, yweetID uint64) (*yweet.Yweet, error)
}
package query

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/usecase/query"
	"yatter-backend-go/app/infra/transaction"
)

var _ query.YweetQuery = (*YweetQueryRepoImpl)(nil)

type YweetQueryRepoImpl struct {}

func NewYweetQueryRepository() *YweetQueryRepoImpl {
	return &YweetQueryRepoImpl{}
}

type GetYweetDTO struct {
	ID        uint64 `db:"id"`
	Content   string `db:"content"`
	UserID  uint64 `db:"user_id"`
	CreatedAt time.Time `db:"created_at"`
}

func(yr *YweetQueryRepoImpl) FindYweetByID(ctx context.Context, yweetID uint64) (*yweet.Yweet, error) {
	// contextからトランザクションを取得
	tx, err := transaction.FetchTransaction(ctx)
	if err != nil {
		return nil, err
	}

	var dto GetYweetDTO
	err = tx.GetContext(ctx, &dto, "SELECT id, content, user_id, created_at FROM yweet WHERE id = ?", yweetID)
	if err != nil {
		//nolint: nilnil // Yweetが存在しない場合は nil, nil を返す
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	// domain objectに変換
	return yweet.ReconstructYweet(dto.ID, dto.Content, dto.UserID, dto.CreatedAt)
}

	// バリデーション

	// responseとして返す値
	// {
	//   "id": 123,
	//   "user": {
	//     "id": 0,
	//     "username": "john",
	//     "display_name": "John Doe",
	//     "created_at": "2025-08-08T00:54:37.008Z",
	//     "followers_count": 52,
	//     "following_count": 128,
	//     "note": "string",
	//     "avatar": "string",
	//     "header": "string"
	//   },
	//   "content": "this is example text",
	//   "created_at": "2025-08-08T00:54:37.008Z",
	//   "image_attachments": [
	//     {
	//       "id": 123,
	//       "type": "image",
	//       "url": "string",
	//       "description": "string"
	//     }
	//   ]
	// }

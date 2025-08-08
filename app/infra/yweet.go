package infra

import (
	"context"
	"time"
	"yatter-backend-go/app/domain/object/yweet"
	"yatter-backend-go/app/domain/repository"
	"yatter-backend-go/app/infra/transaction"
)

var _ repository.Yweet = (*YweetRepoImpl)(nil)

type YweetRepoImpl struct {}

func NewYweetRepository() *YweetRepoImpl {
	return &YweetRepoImpl{}
}

type PostYweetDTO struct {
	ID        uint64 `db:"id"`
	Content   string `db:"content"`
	UserID  uint64 `db:"user_id"`
	CreatedAt time.Time `db:"created_at"`
}

func (yr *YweetRepoImpl) PostYweet(
	ctx context.Context, content string, userID uint64) (*yweet.Yweet, error) {
	tx, err := transaction.FetchTransaction(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()

	insertResult, err := tx.ExecContext(
		ctx,
		`INSERT INTO yweet (content, user_id, created_at) VALUES (?, ?, ?)`,
		content, userID, now,
	)
	if err != nil {
		return nil, err
	}

	// insertされた行のidを取得
	insertedID, err := insertResult.LastInsertId()
	if err != nil {
		return nil, err
	}

	// 挿入されたYweetレコードを取得する
	var insertedYweetDTO PostYweetDTO
	err = tx.GetContext(ctx, &insertedYweetDTO, `SELECT id, content, user_id, created_at from yweet WHERE id = ?`, insertedID)
	if err != nil {
		return nil, err
	}

	// ドメインオブジェクト変換
	yweetObj, err := yweet.ReconstructYweet(insertedYweetDTO.ID, insertedYweetDTO.Content, insertedYweetDTO.UserID, insertedYweetDTO.CreatedAt)
	if err != nil {
		return nil, err
	}

	return yweetObj, nil
}





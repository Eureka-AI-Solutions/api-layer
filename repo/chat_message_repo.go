package repo

import (
	"context"

	"github.com/dimmig/api/models"
	"github.com/uptrace/bun"
)

type ChatMessageRepo struct {
	db *bun.DB
}

func NewChatMessageRepo(db *bun.DB) *ChatMessageRepo {
	return &ChatMessageRepo{db: db}
}

func (r *ChatMessageRepo) CreateInTx(ctx context.Context, tx bun.Tx, chatMessage *models.Message) error {
	_, err := tx.NewInsert().
		Model(chatMessage).
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *ChatMessageRepo) GetByChatSessionID(ctx context.Context, chatSessionID string) ([]*models.Message, error) {
	var messages []*models.Message
	err := r.db.NewSelect().
		Model(&messages).
		Relation("Sources").
		Relation("AttachedDocuments").
		Where("session_id = ?", chatSessionID).
		Order("created_at ASC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return messages, nil
}

func (r *ChatMessageRepo) DeleteByChatSessionIDInTx(ctx context.Context, tx bun.Tx, chatSessionID string) error {
	_, err := tx.NewDelete().
		Model(&models.Message{}).
		Where("session_id = ?", chatSessionID).
		Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}

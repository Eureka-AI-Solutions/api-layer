package repo

import (
	"context"

	"github.com/dimmig/api/models"
	"github.com/uptrace/bun"
)

type MessageDocumentRelRepo struct {
	db *bun.DB
}

func NewMessageDocumentRelRepo(db *bun.DB) *MessageDocumentRelRepo {
	return &MessageDocumentRelRepo{db: db}
}

func (r *MessageDocumentRelRepo) CreateInTx(ctx context.Context, tx bun.Tx, rels []*models.MessageDocumentRel) error {
	_, err := tx.NewInsert().
		Model(&rels).
		Exec(ctx)

	return err
}

func (r *MessageDocumentRelRepo) DeleteBySessionIdInTx(ctx context.Context, tx bun.Tx, sessionId string) error {
	_, err := tx.NewDelete().
		Model(&models.MessageDocumentRel{}).
		Where("session_id = ?", sessionId).
		Exec(ctx)

	return err
}

func (r *MessageDocumentRelRepo) DeleteByDocumentIdInTx(ctx context.Context, tx bun.Tx, documentId string) error {
	_, err := tx.NewDelete().
		Model(&models.MessageDocumentRel{}).
		Where("document_id = ?", documentId).
		Exec(ctx)

	return err
}

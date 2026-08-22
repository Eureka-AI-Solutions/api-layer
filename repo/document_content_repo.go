package repo

import (
	"context"

	"github.com/dimmig/api/models"
	"github.com/uptrace/bun"
)

type DocumentContentRepo struct {
	db *bun.DB
}

func NewDocumentContentRepo(db *bun.DB) *DocumentContentRepo {
	return &DocumentContentRepo{db: db}
}

// Upsert stores the extracted text for a document, replacing any previous
// version so re-ingestion stays consistent with the offsets in fresh citations.
func (r *DocumentContentRepo) Upsert(ctx context.Context, content *models.DocumentContent) error {
	_, err := r.db.NewInsert().
		Model(content).
		On("CONFLICT (document_id) DO UPDATE").
		Set("content = EXCLUDED.content").
		Set("updated_at = EXCLUDED.updated_at").
		Exec(ctx)
	return err
}

func (r *DocumentContentRepo) GetByDocumentID(ctx context.Context, documentID string) (*models.DocumentContent, error) {
	var content models.DocumentContent
	err := r.db.NewSelect().
		Model(&content).
		Where("document_id = ?", documentID).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return &content, nil
}

func (r *DocumentContentRepo) DeleteInTx(ctx context.Context, tx bun.Tx, documentID string) error {
	_, err := tx.NewDelete().
		Model((*models.DocumentContent)(nil)).
		Where("document_id = ?", documentID).
		Exec(ctx)
	return err
}

package repo

import (
	"context"
	"github.com/dimmig/api/models"
	"github.com/uptrace/bun"
)

type ProcessedDocumentsRepo struct {
	db *bun.DB
}

func NewProcessedDocumentsRepo(db *bun.DB) *ProcessedDocumentsRepo {
	return &ProcessedDocumentsRepo{db: db}
}

func (r *ProcessedDocumentsRepo) Create(ctx context.Context, processedDocument *models.ProcessedDocument) error {
	_, err := r.db.NewInsert().
		Model(processedDocument).
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *ProcessedDocumentsRepo) Get(ctx context.Context, documentID string, sessionID string) ([]*models.ProcessedDocument, error) {
	var processedDocuments []*models.ProcessedDocument
	err := r.db.NewSelect().
		Model(&processedDocuments).
		Where("document_id = ? AND session_id = ?", documentID, sessionID).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return processedDocuments, nil
}

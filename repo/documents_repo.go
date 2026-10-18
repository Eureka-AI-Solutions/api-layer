package repo

import (
	"context"

	"github.com/dimmig/api/models"
	"github.com/uptrace/bun"
)

type DocumentsRepo struct {
	db *bun.DB
}

func NewDocumentsRepo(db *bun.DB) *DocumentsRepo {
	return &DocumentsRepo{db: db}
}

func (r *DocumentsRepo) Create(ctx context.Context, document *models.Document) error {
	_, err := r.db.NewInsert().
		Model(document).
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *DocumentsRepo) Update(ctx context.Context, document *models.Document) error {
	_, err := r.db.NewUpdate().
		Model(document).
		WherePK().
		Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *DocumentsRepo) GetByID(ctx context.Context, id string) (*models.Document, error) {
	var document models.Document
	err := r.db.NewSelect().
		Model(&document).
		Where("id = ?", id).
		Scan(ctx, &document)
	if err != nil {
		return nil, err
	}
	return &document, nil
}

func (r *DocumentsRepo) GetByUserID(ctx context.Context, userID string) ([]*models.Document, error) {
	var documents []*models.Document
	err := r.db.NewSelect().
		Model(&documents).
		Where("user_id = ?", userID).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return documents, nil
}

func (r *DocumentsRepo) GetByStatus(ctx context.Context, status models.DocumentStatus) ([]*models.Document, error) {
	var documents []*models.Document
	err := r.db.NewSelect().
		Model(&documents).
		Where("status = ?", status).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return documents, nil
}

func (r *DocumentsRepo) DeleteInTx(ctx context.Context, tx bun.Tx, id string) error {
	_, err := tx.NewDelete().
		Model((*models.Document)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}

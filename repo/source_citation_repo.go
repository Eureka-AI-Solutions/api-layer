package repo

import (
	"context"
	"github.com/dimmig/api/models"
	"github.com/uptrace/bun"
)

type SourceCitationRepo struct {
	db *bun.DB
}

func NewSourceCitationRepo(db *bun.DB) *SourceCitationRepo {
	return &SourceCitationRepo{db: db}
}

func (r *SourceCitationRepo) CreateBatch(ctx context.Context, sources []*models.SourceCitation) error {
	if len(sources) == 0 {
		return nil
	}
	_, err := r.db.NewInsert().Model(&sources).Exec(ctx)
	return err
}

func (r *SourceCitationRepo) SetAssistantTrace(ctx context.Context, messageID string, trace []byte) error {
	_, err := r.db.NewUpdate().
		Model((*models.Message)(nil)).
		Set("trace = ?", string(trace)).
		Where("id = ?", messageID).
		Where("sender = ?", models.SenderAssistant).
		Exec(ctx)
	return err
}

func (r *SourceCitationRepo) GetByMessageID(ctx context.Context, messageID string) ([]*models.SourceCitation, error) {
	var sources []*models.SourceCitation
	err := r.db.NewSelect().
		Model(&sources).
		Where("message_id = ?", messageID).
		Order("position ASC").
		Scan(ctx)
	return sources, err
}

func (r *SourceCitationRepo) GetDocumentUsageStats(ctx context.Context) ([]map[string]interface{}, error) {
	type DocumentStat struct {
		DocumentID   string `bun:"document_id"`
		DocumentName string `bun:"document_name"`
		UseCount     int    `bun:"use_count"`
	}

	var stats []DocumentStat
	err := r.db.NewSelect().
		Model((*models.SourceCitation)(nil)).
		Column("document_id", "document_name").
		ColumnExpr("COUNT(*) as use_count").
		Group("document_id", "document_name").
		Order("use_count DESC").
		Limit(10).
		Scan(ctx, &stats)

	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, len(stats))
	for i, stat := range stats {
		result[i] = map[string]interface{}{
			"documentId":   stat.DocumentID,
			"documentName": stat.DocumentName,
			"useCount":     stat.UseCount,
		}
	}

	return result, nil
}

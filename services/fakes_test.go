package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

// in-memory repo fakes, the real sql is tested in repo/

type fakeDocumentsRepo struct {
	docs       map[string]*models.Document
	getErr     error
	updated    []*models.Document
	deletedIDs []string
}

func newFakeDocumentsRepo(docs ...*models.Document) *fakeDocumentsRepo {
	r := &fakeDocumentsRepo{docs: map[string]*models.Document{}}
	for _, d := range docs {
		r.docs[d.ID.String()] = d
	}
	return r
}

func (r *fakeDocumentsRepo) Create(_ context.Context, d *models.Document) error {
	r.docs[d.ID.String()] = d
	return nil
}

func (r *fakeDocumentsRepo) Update(_ context.Context, d *models.Document) error {
	r.updated = append(r.updated, d)
	r.docs[d.ID.String()] = d
	return nil
}

func (r *fakeDocumentsRepo) GetByID(_ context.Context, id string) (*models.Document, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	doc, ok := r.docs[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return doc, nil
}

func (r *fakeDocumentsRepo) GetByUserID(_ context.Context, userID string) ([]*models.Document, error) {
	var out []*models.Document
	for _, d := range r.docs {
		if d.UserID.String() == userID {
			out = append(out, d)
		}
	}
	return out, nil
}

func (r *fakeDocumentsRepo) DeleteInTx(_ context.Context, _ bun.Tx, id string) error {
	r.deletedIDs = append(r.deletedIDs, id)
	delete(r.docs, id)
	return nil
}

type fakeDocumentContentRepo struct {
	contents  map[string]*models.DocumentContent
	getErr    error
	upsertErr error
	upserts   []*models.DocumentContent
}

func newFakeDocumentContentRepo() *fakeDocumentContentRepo {
	return &fakeDocumentContentRepo{contents: map[string]*models.DocumentContent{}}
}

func (r *fakeDocumentContentRepo) Upsert(_ context.Context, c *models.DocumentContent) error {
	if r.upsertErr != nil {
		return r.upsertErr
	}
	r.upserts = append(r.upserts, c)
	r.contents[c.DocumentID.String()] = c
	return nil
}

func (r *fakeDocumentContentRepo) GetByDocumentID(_ context.Context, id string) (*models.DocumentContent, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	c, ok := r.contents[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return c, nil
}

func (r *fakeDocumentContentRepo) DeleteInTx(_ context.Context, _ bun.Tx, id string) error {
	delete(r.contents, id)
	return nil
}

type fakeCitationRepo struct {
	batches   [][]*models.SourceCitation
	createErr error
}

func (r *fakeCitationRepo) CreateBatch(_ context.Context, s []*models.SourceCitation) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.batches = append(r.batches, s)
	return nil
}

func (r *fakeCitationRepo) GetByMessageID(_ context.Context, messageID string) ([]*models.SourceCitation, error) {
	for _, batch := range r.batches {
		if len(batch) > 0 && batch[0].MessageID.String() == messageID {
			return batch, nil
		}
	}
	return nil, nil
}

func (r *fakeCitationRepo) GetDocumentUsageStats(_ context.Context) ([]map[string]interface{}, error) {
	return nil, errors.New("not used in these tests")
}

// last returns the most recently created batch.
func (r *fakeCitationRepo) last() []*models.SourceCitation {
	if len(r.batches) == 0 {
		return nil
	}
	return r.batches[len(r.batches)-1]
}

func mustUUID(s string) uuid.UUID {
	return uuid.MustParse(s)
}

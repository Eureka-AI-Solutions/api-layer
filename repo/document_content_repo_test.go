package repo

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

func uuidV4(t *testing.T) uuid.UUID {
	t.Helper()
	return uuid.New()
}

func parseUUID(t *testing.T, s string) uuid.UUID {
	t.Helper()
	id, err := uuid.Parse(s)
	if err != nil {
		t.Fatalf("parse uuid %q: %v", s, err)
	}
	return id
}

func newContent(docID uuid.UUID, body string) *models.DocumentContent {
	now := time.Now()
	return &models.DocumentContent{
		Base:       models.Base{CreatedAt: now, UpdatedAt: now},
		ID:         uuid.New(),
		DocumentID: docID,
		Content:    body,
	}
}

func TestDocumentContentRoundTrip(t *testing.T) {
	truncate(t, "document_contents", "documents", "users")
	user := seedUser(t, "roundtrip@example.com")
	doc := seedDocument(t, user.ID.String())

	r := NewDocumentContentRepo(testDB)
	ctx := context.Background()

	if err := r.Upsert(ctx, newContent(doc.ID, "extracted markdown")); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	got, err := r.GetByDocumentID(ctx, doc.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Content != "extracted markdown" {
		t.Errorf("want %q, got %q", "extracted markdown", got.Content)
	}
}

func TestUpsertReplacesExistingContent(t *testing.T) {
	truncate(t, "document_contents", "documents", "users")
	user := seedUser(t, "upsert@example.com")
	doc := seedDocument(t, user.ID.String())

	r := NewDocumentContentRepo(testDB)
	ctx := context.Background()

	if err := r.Upsert(ctx, newContent(doc.ID, "first extraction")); err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	if err := r.Upsert(ctx, newContent(doc.ID, "second extraction")); err != nil {
		t.Fatalf("second upsert (this is the ON CONFLICT path): %v", err)
	}

	got, err := r.GetByDocumentID(ctx, doc.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Content != "second extraction" {
		t.Errorf("want the newer text, got %q", got.Content)
	}

	count, err := testDB.NewSelect().Model((*models.DocumentContent)(nil)).
		Where("document_id = ?", doc.ID).Count(ctx)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Errorf("want exactly 1 row per document, got %d", count)
	}
}

func TestGetByDocumentIDReturnsNoRowsWhenAbsent(t *testing.T) {
	truncate(t, "document_contents", "documents", "users")
	r := NewDocumentContentRepo(testDB)

	_, err := r.GetByDocumentID(context.Background(), uuid.New().String())

	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("want sql.ErrNoRows so the service can map it to 404, got %v", err)
	}
}

// The column must be TEXT, not VARCHAR(255): a novel is ~900k characters.
func TestContentColumnHoldsAWholeBook(t *testing.T) {
	truncate(t, "document_contents", "documents", "users")
	user := seedUser(t, "big@example.com")
	doc := seedDocument(t, user.ID.String())

	body := strings.Repeat("Доки світло не згасне назавжди. ", 30_000) // ~960k chars
	r := NewDocumentContentRepo(testDB)
	ctx := context.Background()

	if err := r.Upsert(ctx, newContent(doc.ID, body)); err != nil {
		t.Fatalf("storing a large document failed: %v", err)
	}

	got, err := r.GetByDocumentID(ctx, doc.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Content != body {
		t.Errorf("content was altered: stored %d chars, read back %d", len(body), len(got.Content))
	}
}

func TestUnicodeSurvivesTheRoundTrip(t *testing.T) {
	truncate(t, "document_contents", "documents", "users")
	user := seedUser(t, "unicode@example.com")
	doc := seedDocument(t, user.ID.String())

	body := "Рута — сестра Інді. «Цитата» — тире… 😀"
	r := NewDocumentContentRepo(testDB)
	ctx := context.Background()

	if err := r.Upsert(ctx, newContent(doc.ID, body)); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	got, _ := r.GetByDocumentID(ctx, doc.ID.String())
	if got.Content != body {
		t.Errorf("want %q, got %q", body, got.Content)
	}
}

func TestDeleteInTxRemovesContent(t *testing.T) {
	truncate(t, "document_contents", "documents", "users")
	user := seedUser(t, "delete@example.com")
	doc := seedDocument(t, user.ID.String())

	r := NewDocumentContentRepo(testDB)
	ctx := context.Background()
	if err := r.Upsert(ctx, newContent(doc.ID, "body")); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	tx, err := testDB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	if err := r.DeleteInTx(ctx, tx, doc.ID.String()); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	if _, err := r.GetByDocumentID(ctx, doc.ID.String()); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("content survived deletion: %v", err)
	}
}

func TestDeleteInTxIsRolledBackWithTheTransaction(t *testing.T) {
	truncate(t, "document_contents", "documents", "users")
	user := seedUser(t, "rollback@example.com")
	doc := seedDocument(t, user.ID.String())

	r := NewDocumentContentRepo(testDB)
	ctx := context.Background()
	_ = r.Upsert(ctx, newContent(doc.ID, "body"))

	tx, _ := testDB.BeginTx(ctx, nil)
	_ = r.DeleteInTx(ctx, tx, doc.ID.String())
	_ = tx.Rollback()

	if _, err := r.GetByDocumentID(ctx, doc.ID.String()); err != nil {
		t.Errorf("rollback should have preserved the content, got %v", err)
	}
}

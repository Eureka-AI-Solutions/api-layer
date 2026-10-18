package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/google/uuid"
)

var (
	ownerID     = mustUUID("22222222-2222-2222-2222-222222222222")
	strangerID  = mustUUID("33333333-3333-3333-3333-333333333333")
	documentID  = mustUUID("44444444-4444-4444-4444-444444444444")
	documentStr = documentID.String()
)

func ownedDocument() *models.Document {
	return &models.Document{
		Base:   models.Base{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		ID:     documentID,
		UserID: ownerID,
		Name:   "Book.pdf",
		Ext:    "application/pdf",
		Status: models.DocumentStatusReady,
	}
}

// serviceWithContent wires only what the content endpoints use
func serviceWithContent(docs *fakeDocumentsRepo, contents *fakeDocumentContentRepo) *DocumentsService {
	return &DocumentsService{documentsRepo: docs, documentContentRepo: contents}
}

func TestGetDocumentContentReturnsTextToTheOwner(t *testing.T) {
	docs := newFakeDocumentsRepo(ownedDocument())
	contents := newFakeDocumentContentRepo()
	contents.contents[documentStr] = &models.DocumentContent{
		DocumentID: documentID,
		Content:    "the extracted markdown",
	}
	svc := serviceWithContent(docs, contents)

	got, err := svc.GetDocumentContent(context.Background(), documentStr, ownerID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Content != "the extracted markdown" {
		t.Errorf("want the stored text, got %q", got.Content)
	}
	if got.Name != "Book.pdf" || got.Ext != "application/pdf" {
		t.Errorf("document metadata not carried through: %+v", got)
	}
}

// ownership is checked in the service, not assumed from the url
func TestGetDocumentContentRefusesAnotherUsersDocument(t *testing.T) {
	docs := newFakeDocumentsRepo(ownedDocument())
	contents := newFakeDocumentContentRepo()
	contents.contents[documentStr] = &models.DocumentContent{DocumentID: documentID, Content: "secret"}
	svc := serviceWithContent(docs, contents)

	got, err := svc.GetDocumentContent(context.Background(), documentStr, strangerID)

	if !errors.Is(err, ErrDocumentNotFound) {
		t.Fatalf("want ErrDocumentNotFound, got %v", err)
	}
	if got != nil {
		t.Error("no content may be returned when ownership fails")
	}
}

func TestGetDocumentContentDistinguishesMissingTextFromMissingDocument(t *testing.T) {
	cases := []struct {
		name    string
		docs    *fakeDocumentsRepo
		content *models.DocumentContent
		wantErr error
	}{
		{
			name:    "document exists but was never extracted",
			docs:    newFakeDocumentsRepo(ownedDocument()),
			wantErr: ErrDocumentContentMissing,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			svc := serviceWithContent(tt.docs, newFakeDocumentContentRepo())
			_, err := svc.GetDocumentContent(context.Background(), documentStr, ownerID)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("want %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestGetDocumentContentPropagatesLookupFailure(t *testing.T) {
	docs := newFakeDocumentsRepo()
	docs.getErr = errors.New("connection refused")
	svc := serviceWithContent(docs, newFakeDocumentContentRepo())

	if _, err := svc.GetDocumentContent(context.Background(), documentStr, ownerID); err == nil {
		t.Fatal("expected the repository error to surface")
	}
}

func TestSaveDocumentContentStoresAgainstTheDocument(t *testing.T) {
	contents := newFakeDocumentContentRepo()
	svc := serviceWithContent(newFakeDocumentsRepo(), contents)

	if err := svc.SaveDocumentContent(context.Background(), documentStr, "extracted body"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(contents.upserts) != 1 {
		t.Fatalf("want 1 upsert, got %d", len(contents.upserts))
	}
	saved := contents.upserts[0]
	if saved.DocumentID != documentID {
		t.Errorf("want document %s, got %s", documentID, saved.DocumentID)
	}
	if saved.Content != "extracted body" {
		t.Errorf("content not stored verbatim: %q", saved.Content)
	}
	if saved.ID == uuid.Nil {
		t.Error("expected a generated primary key")
	}
}

// re-ingestion replaces the text, new citation offsets index into it
func TestSaveDocumentContentOverwritesOnReingest(t *testing.T) {
	contents := newFakeDocumentContentRepo()
	svc := serviceWithContent(newFakeDocumentsRepo(), contents)
	ctx := context.Background()

	_ = svc.SaveDocumentContent(ctx, documentStr, "first extraction")
	_ = svc.SaveDocumentContent(ctx, documentStr, "second extraction")

	if got := contents.contents[documentStr].Content; got != "second extraction" {
		t.Errorf("want the latest extraction, got %q", got)
	}
}

func TestSaveDocumentContentRejectsMalformedID(t *testing.T) {
	contents := newFakeDocumentContentRepo()
	svc := serviceWithContent(newFakeDocumentsRepo(), contents)

	if err := svc.SaveDocumentContent(context.Background(), "not-a-uuid", "body"); err == nil {
		t.Fatal("expected an error for a malformed document id")
	}
	if len(contents.upserts) != 0 {
		t.Error("nothing should be written for a malformed id")
	}
}

func TestOwnedDocumentOperationsHideOtherUsersAndMissingDocuments(t *testing.T) {
	missing := uuid.NewString()
	ops := map[string]func(svc *DocumentsService, id string, user uuid.UUID) error{
		"content": func(svc *DocumentsService, id string, user uuid.UUID) error {
			_, err := svc.GetDocumentContent(context.Background(), id, user)
			return err
		},
		"details": func(svc *DocumentsService, id string, user uuid.UUID) error {
			_, err := svc.GetOwnedDocumentDetails(context.Background(), id, user)
			return err
		},
		"signed url": func(svc *DocumentsService, id string, user uuid.UUID) error {
			_, err := svc.GetDocumentSignedURL(context.Background(), id, user)
			return err
		},
		"rename": func(svc *DocumentsService, id string, user uuid.UUID) error {
			return svc.UpdateDocument(context.Background(), id, user, &requests.UpdateDocumentRequest{Name: "hijacked"})
		},
		"retry": func(svc *DocumentsService, id string, user uuid.UUID) error {
			return svc.TriggerDocumentProcessing(context.Background(), id, user)
		},
		"delete": func(svc *DocumentsService, id string, user uuid.UUID) error {
			return svc.DeleteDocument(context.Background(), id, user)
		},
	}

	for name, op := range ops {
		t.Run(name, func(t *testing.T) {
			docs := newFakeDocumentsRepo(ownedDocument())
			svc := serviceWithContent(docs, newFakeDocumentContentRepo())

			for label, id := range map[string]string{"other user": documentStr, "nonexistent": missing, "malformed": "not-a-uuid"} {
				user := strangerID
				if label != "other user" {
					user = ownerID
				}
				if err := op(svc, id, user); !errors.Is(err, ErrDocumentNotFound) {
					t.Errorf("%s: want ErrDocumentNotFound, got %v", label, err)
				}
			}

			if len(docs.updated) != 0 || len(docs.deletedIDs) != 0 {
				t.Error("a rejected operation must not modify the document")
			}
			if docs.docs[documentStr].Name != "Book.pdf" {
				t.Error("document was modified by a non-owner")
			}
		})
	}
}

func TestUpdateDocumentRenamesForTheOwner(t *testing.T) {
	docs := newFakeDocumentsRepo(ownedDocument())
	svc := serviceWithContent(docs, newFakeDocumentContentRepo())

	if err := svc.UpdateDocument(context.Background(), documentStr, ownerID, &requests.UpdateDocumentRequest{Name: "Renamed.pdf"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if docs.docs[documentStr].Name != "Renamed.pdf" {
		t.Errorf("want the document renamed, got %q", docs.docs[documentStr].Name)
	}

	got, err := svc.GetOwnedDocumentDetails(context.Background(), documentStr, ownerID)
	if err != nil || got.ID != documentID {
		t.Errorf("owner details: got %v, err %v", got, err)
	}
}

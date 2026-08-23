package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func init() { gin.SetMode(gin.TestMode) }

// stubDocumentService returns whatever the test sets
type stubDocumentService struct {
	content    *responses.DocumentContentResponse
	contentErr error
	gotDocID   string
	gotUserID  uuid.UUID
}

func (s *stubDocumentService) GetDocumentContent(_ context.Context, documentID string, userID uuid.UUID) (*responses.DocumentContentResponse, error) {
	s.gotDocID = documentID
	s.gotUserID = userID
	return s.content, s.contentErr
}

func (s *stubDocumentService) SaveDocumentContent(context.Context, string, string) error { return nil }
func (s *stubDocumentService) UploadDocument(context.Context, *multipart.FileHeader, uuid.UUID) error {
	return nil
}
func (s *stubDocumentService) UpdateDocument(context.Context, string, *requests.UpdateDocumentRequest) error {
	return nil
}
func (s *stubDocumentService) UpdateDocumentStatus(context.Context, string, models.DocumentStatus, int) error {
	return nil
}
func (s *stubDocumentService) DeleteDocument(context.Context, string) error            { return nil }
func (s *stubDocumentService) TriggerDocumentProcessing(context.Context, string) error { return nil }
func (s *stubDocumentService) GetDocumentsByUserID(context.Context, uuid.UUID) ([]*models.Document, error) {
	return nil, nil
}
func (s *stubDocumentService) GetDocumentSignedURL(context.Context, string) (*string, error) {
	return nil, nil
}
func (s *stubDocumentService) GetDocumentDetails(context.Context, string) (*models.Document, error) {
	return nil, nil
}

// getContent calls GET /documents/:document_id/content with user_id set like AuthMiddleware does
func getContent(t *testing.T, svc *stubDocumentService, documentID, userID string) *httptest.ResponseRecorder {
	t.Helper()
	handler := NewDocumentsHandler(svc)

	router := gin.New()
	router.GET("/documents/:document_id/content", func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
		}
		handler.GetContent(c)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/documents/"+documentID+"/content", nil))
	return rec
}

func TestGetContentReturnsTheDocumentText(t *testing.T) {
	svc := &stubDocumentService{content: &responses.DocumentContentResponse{
		DocumentID: "doc-1", Name: "Book.pdf", Ext: "application/pdf", Content: "body text",
	}}

	rec := getContent(t, svc, "doc-1", ownerUUID)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body responses.DocumentContentResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if body.Content != "body text" {
		t.Errorf("want the stored text, got %q", body.Content)
	}
}

func TestGetContentPassesTheAuthenticatedUserToTheService(t *testing.T) {
	svc := &stubDocumentService{content: &responses.DocumentContentResponse{}}

	getContent(t, svc, "doc-1", ownerUUID)

	if svc.gotDocID != "doc-1" {
		t.Errorf("want document id doc-1, got %q", svc.gotDocID)
	}
	if svc.gotUserID.String() != ownerUUID {
		t.Errorf("want user %s, got %s", ownerUUID, svc.gotUserID)
	}
}

func TestGetContentStatusMapping(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		userID   string
		wantCode int
	}{
		{"another user's document is forbidden", services.ErrDocumentForbidden, ownerUUID, http.StatusForbidden},
		{"no extracted text yet", services.ErrDocumentContentMissing, ownerUUID, http.StatusNotFound},
		{"unexpected failure", errors.New("boom"), ownerUUID, http.StatusInternalServerError},
		{"missing user id", nil, "", http.StatusUnauthorized},
		{"malformed user id", nil, "not-a-uuid", http.StatusBadRequest},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubDocumentService{contentErr: tt.err}
			if tt.err == nil {
				svc.content = &responses.DocumentContentResponse{}
			}

			rec := getContent(t, svc, "doc-1", tt.userID)

			if rec.Code != tt.wantCode {
				t.Errorf("want %d, got %d: %s", tt.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
}

// A 403 must not leak the document body in the error path.
func TestGetContentDoesNotLeakContentOnForbidden(t *testing.T) {
	svc := &stubDocumentService{contentErr: services.ErrDocumentForbidden}

	rec := getContent(t, svc, "doc-1", ownerUUID)

	if body := rec.Body.String(); len(body) > 200 {
		t.Errorf("error response looks like it carries a payload: %s", body)
	}
}

const ownerUUID = "22222222-2222-2222-2222-222222222222"

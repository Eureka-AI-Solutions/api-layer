package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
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
	err        error
	gotDocID   string
	gotUserID  uuid.UUID
}

func (s *stubDocumentService) record(documentID string, userID uuid.UUID) error {
	s.gotDocID = documentID
	s.gotUserID = userID
	return s.err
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
func (s *stubDocumentService) UpdateDocument(_ context.Context, id string, userID uuid.UUID, _ *requests.UpdateDocumentRequest) error {
	return s.record(id, userID)
}
func (s *stubDocumentService) UpdateDocumentStatus(context.Context, string, models.DocumentStatus, int) error {
	return nil
}
func (s *stubDocumentService) DeleteDocument(_ context.Context, id string, userID uuid.UUID) error {
	return s.record(id, userID)
}
func (s *stubDocumentService) TriggerDocumentProcessing(_ context.Context, id string, userID uuid.UUID) error {
	return s.record(id, userID)
}
func (s *stubDocumentService) GetDocumentsByStatus(context.Context, models.DocumentStatus) ([]*models.Document, error) {
	return nil, nil
}

func (s *stubDocumentService) GetDocumentsByUserID(context.Context, uuid.UUID) ([]*models.Document, error) {
	return nil, nil
}
func (s *stubDocumentService) GetDocumentSignedURL(_ context.Context, id string, userID uuid.UUID) (*string, error) {
	url := "https://signed.example/doc"
	return &url, s.record(id, userID)
}
func (s *stubDocumentService) GetDocumentDetails(context.Context, string) (*models.Document, error) {
	return nil, nil
}
func (s *stubDocumentService) GetOwnedDocumentDetails(_ context.Context, id string, userID uuid.UUID) (*models.Document, error) {
	return &models.Document{ID: uuid.New(), UserID: userID}, s.record(id, userID)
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
		{"another user's or missing document is not found", services.ErrDocumentNotFound, ownerUUID, http.StatusNotFound},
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

func TestGetContentDoesNotLeakContentOnNotFound(t *testing.T) {
	svc := &stubDocumentService{contentErr: services.ErrDocumentNotFound}

	rec := getContent(t, svc, "doc-1", ownerUUID)

	if body := rec.Body.String(); len(body) > 200 {
		t.Errorf("error response looks like it carries a payload: %s", body)
	}
}

const ownerUUID = "22222222-2222-2222-2222-222222222222"

func documentRouter(svc *stubDocumentService, userID string) *gin.Engine {
	h := NewDocumentsHandler(svc)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
		}
	})
	router.GET("/documents/:document_id", h.Get)
	router.GET("/documents/:document_id/details", h.GetDetails)
	router.POST("/documents/:document_id/retry-processing", h.RetryProcessing)
	router.PATCH("/documents/:document_id", h.Update)
	router.DELETE("/documents/:document_id", h.Delete)
	return router
}

func TestDocumentEndpointsScopeToTheAuthenticatedUser(t *testing.T) {
	cases := []struct {
		name, method, path, body string
	}{
		{"signed url", http.MethodGet, "/documents/doc-1", ""},
		{"details", http.MethodGet, "/documents/doc-1/details", ""},
		{"retry", http.MethodPost, "/documents/doc-1/retry-processing", ""},
		{"rename", http.MethodPatch, "/documents/doc-1", `{"name":"x"}`},
		{"delete", http.MethodDelete, "/documents/doc-1", ""},
	}

	for _, tt := range cases {
		t.Run(tt.name+" owner", func(t *testing.T) {
			svc := &stubDocumentService{}
			rec := httptest.NewRecorder()
			documentRouter(svc, ownerUUID).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != http.StatusOK {
				t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
			}
			if svc.gotDocID != "doc-1" || svc.gotUserID.String() != ownerUUID {
				t.Errorf("service called with doc=%q user=%s", svc.gotDocID, svc.gotUserID)
			}
		})
		t.Run(tt.name+" not found", func(t *testing.T) {
			svc := &stubDocumentService{err: services.ErrDocumentNotFound}
			rec := httptest.NewRecorder()
			documentRouter(svc, ownerUUID).ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != http.StatusNotFound {
				t.Errorf("want 404, got %d: %s", rec.Code, rec.Body.String())
			}
		})
		t.Run(tt.name+" unauthenticated", func(t *testing.T) {
			svc := &stubDocumentService{}
			rec := httptest.NewRecorder()
			documentRouter(svc, "").ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("want 401, got %d", rec.Code)
			}
			if svc.gotDocID != "" {
				t.Error("service must not be reached without a user")
			}
		})
	}
}

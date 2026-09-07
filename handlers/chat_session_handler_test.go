package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/services"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
)

type stubChatSessionService struct {
	setModeErr  error
	gotID       string
	gotUserID   string
	gotSocratic bool
}

func (s *stubChatSessionService) CreateChatSession(context.Context, *requests.CreateChatSessionRequest) error {
	return nil
}
func (s *stubChatSessionService) GetChatSession(context.Context, string) (*models.ChatSession, error) {
	return nil, nil
}
func (s *stubChatSessionService) DeleteChatSessionAndMessages(context.Context, string) error {
	return nil
}
func (s *stubChatSessionService) ListChatSessionsByUserID(context.Context, string) ([]*models.ChatSession, error) {
	return nil, nil
}
func (s *stubChatSessionService) UpdateChatSessionTitle(context.Context, string, string) error {
	return nil
}
func (s *stubChatSessionService) SetSocraticMode(_ context.Context, id, userID string, socratic bool) error {
	s.gotID, s.gotUserID, s.gotSocratic = id, userID, socratic
	return s.setModeErr
}

func patchMode(t *testing.T, svc service_interfaces.ChatSessionServiceInterface, id, userID, body string) *httptest.ResponseRecorder {
	t.Helper()
	h := NewChatSessionHandler(svc, nil)
	router := gin.New()
	router.PATCH("/chat/:chat_session_id/mode", func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
		}
		h.UpdateMode(c)
	})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/chat/"+id+"/mode", strings.NewReader(body)))
	return rec
}

func TestUpdateModeOwnerSucceeds(t *testing.T) {
	svc := &stubChatSessionService{}
	rec := patchMode(t, svc, "sess-1", ownerUUID, `{"socraticMode":true}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if svc.gotID != "sess-1" || svc.gotUserID != ownerUUID || !svc.gotSocratic {
		t.Errorf("service called with id=%q user=%q socratic=%v", svc.gotID, svc.gotUserID, svc.gotSocratic)
	}
}

func TestUpdateModeStatusMapping(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		userID   string
		body     string
		wantCode int
	}{
		{"non-owner is forbidden", services.ErrChatSessionForbidden, ownerUUID, `{"socraticMode":true}`, http.StatusForbidden},
		{"missing session", services.ErrChatSessionNotFound, ownerUUID, `{"socraticMode":true}`, http.StatusNotFound},
		{"missing user id", nil, "", `{"socraticMode":true}`, http.StatusUnauthorized},
		{"malformed body", nil, ownerUUID, `not json`, http.StatusBadRequest},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubChatSessionService{setModeErr: tt.err}
			rec := patchMode(t, svc, "sess-1", tt.userID, tt.body)
			if rec.Code != tt.wantCode {
				t.Errorf("want %d, got %d: %s", tt.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
}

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
	"github.com/google/uuid"
)

type stubChatSessionService struct {
	err         error
	session     *models.ChatSession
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
func (s *stubChatSessionService) GetOwnedChatSession(_ context.Context, id, userID string) (*models.ChatSession, error) {
	s.gotID, s.gotUserID = id, userID
	if s.session != nil {
		return s.session, s.err
	}
	return &models.ChatSession{}, s.err
}
func (s *stubChatSessionService) DeleteChatSessionAndMessages(_ context.Context, id, userID string) error {
	s.gotID, s.gotUserID = id, userID
	return s.err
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
		{"non-owner or missing session", services.ErrChatSessionNotFound, ownerUUID, `{"socraticMode":true}`, http.StatusNotFound},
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

func TestGetAndDeleteChatSessionScopeToTheUser(t *testing.T) {
	cases := []struct{ name, method string }{
		{"get", http.MethodGet},
		{"delete", http.MethodDelete},
	}

	for _, tt := range cases {
		run := func(svc *stubChatSessionService, userID string) *httptest.ResponseRecorder {
			h := NewChatSessionHandler(svc, nil)
			router := gin.New()
			router.Use(func(c *gin.Context) {
				if userID != "" {
					c.Set("user_id", userID)
				}
			})
			router.GET("/chat/:chat_session_id", h.Get)
			router.DELETE("/chat/:chat_session_id", h.Delete)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(tt.method, "/chat/sess-1", nil))
			return rec
		}

		t.Run(tt.name+" owner", func(t *testing.T) {
			svc := &stubChatSessionService{}
			if rec := run(svc, ownerUUID); rec.Code != http.StatusOK {
				t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
			}
			if svc.gotID != "sess-1" || svc.gotUserID != ownerUUID {
				t.Errorf("service called with id=%q user=%q", svc.gotID, svc.gotUserID)
			}
		})
		t.Run(tt.name+" not found", func(t *testing.T) {
			if rec := run(&stubChatSessionService{err: services.ErrChatSessionNotFound}, ownerUUID); rec.Code != http.StatusNotFound {
				t.Errorf("want 404, got %d", rec.Code)
			}
		})
		t.Run(tt.name+" unauthenticated", func(t *testing.T) {
			if rec := run(&stubChatSessionService{}, ""); rec.Code != http.StatusUnauthorized {
				t.Errorf("want 401, got %d", rec.Code)
			}
		})
	}
}

func TestListMessagesScopesToTheUser(t *testing.T) {
	run := func(svc *stubChatMessageService, userID string) *httptest.ResponseRecorder {
		h := NewChatSessionHandler(nil, svc)
		router := gin.New()
		router.GET("/chat/:chat_session_id/messages", func(c *gin.Context) {
			if userID != "" {
				c.Set("user_id", userID)
			}
			h.ListMessages(c)
		})
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chat/sess-1/messages", nil))
		return rec
	}

	svc := &stubChatMessageService{}
	if rec := run(svc, ownerUUID); rec.Code != http.StatusOK {
		t.Fatalf("owner: want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if svc.gotListID != "sess-1" || svc.gotListBy != ownerUUID {
		t.Errorf("service called with id=%q user=%q", svc.gotListID, svc.gotListBy)
	}
	if rec := run(&stubChatMessageService{listErr: services.ErrChatSessionNotFound}, ownerUUID); rec.Code != http.StatusNotFound {
		t.Errorf("not found: want 404, got %d", rec.Code)
	}
	if rec := run(&stubChatMessageService{}, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("unauthenticated: want 401, got %d", rec.Code)
	}
}

func streamRouter(svc *stubChatSessionService, userID string) *gin.Engine {
	h := NewChatSessionHandler(svc, nil)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
		}
	})
	router.GET("/chat/stream", h.StreamChatResponse)
	router.GET("/chat/stream/:chat_session_id/title", h.StreamTitleUpdates)
	return router
}

func streamStatus(router *gin.Engine, target string) int {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil).WithContext(ctx))
	return rec.Code
}

func TestStreamChatResponseRequiresAnOwnedSessionAndItsMessage(t *testing.T) {
	messageID := uuid.NewString()
	session := &models.ChatSession{Messages: []models.Message{{ID: uuid.MustParse(messageID)}}}
	target := "/chat/stream?session_id=sess-1&message_id="

	if code := streamStatus(streamRouter(&stubChatSessionService{session: session}, ownerUUID), target+messageID); code != http.StatusOK {
		t.Errorf("owner with own message: want 200, got %d", code)
	}
	if code := streamStatus(streamRouter(&stubChatSessionService{err: services.ErrChatSessionNotFound}, ownerUUID), target+messageID); code != http.StatusNotFound {
		t.Errorf("other user's session: want 404, got %d", code)
	}
	if code := streamStatus(streamRouter(&stubChatSessionService{session: session}, ownerUUID), target+uuid.NewString()); code != http.StatusNotFound {
		t.Errorf("message from another session: want 404, got %d", code)
	}
	if code := streamStatus(streamRouter(&stubChatSessionService{session: session}, ownerUUID), target+"not-a-uuid"); code != http.StatusNotFound {
		t.Errorf("malformed message id: want 404, got %d", code)
	}
	if code := streamStatus(streamRouter(&stubChatSessionService{session: session}, ""), target+messageID); code != http.StatusUnauthorized {
		t.Errorf("unauthenticated: want 401, got %d", code)
	}
}

func TestStreamTitleUpdatesRequiresAnOwnedSession(t *testing.T) {
	target := "/chat/stream/sess-1/title"

	if code := streamStatus(streamRouter(&stubChatSessionService{}, ownerUUID), target); code != http.StatusOK {
		t.Errorf("owner: want 200, got %d", code)
	}
	if code := streamStatus(streamRouter(&stubChatSessionService{err: services.ErrChatSessionNotFound}, ownerUUID), target); code != http.StatusNotFound {
		t.Errorf("other user's session: want 404, got %d", code)
	}
	if code := streamStatus(streamRouter(&stubChatSessionService{}, ""), target); code != http.StatusUnauthorized {
		t.Errorf("unauthenticated: want 401, got %d", code)
	}
}

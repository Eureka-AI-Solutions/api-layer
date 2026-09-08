package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/gin-gonic/gin"
)

type stubChatMessageService struct {
	called bool
	gotReq *requests.AddChatMessageRequest
}

func (s *stubChatMessageService) CreateChatMessage(_ context.Context, req *requests.AddChatMessageRequest) (*responses.AddChatMessageResponse, error) {
	s.called = true
	s.gotReq = req
	return &responses.AddChatMessageResponse{}, nil
}

func (s *stubChatMessageService) GetMessagesByChatSessionID(context.Context, string) ([]*models.Message, error) {
	return nil, nil
}

func (s *stubChatMessageService) FormatMessagesForAI([]*models.Message) ([]responses.FormattedMessage, error) {
	return nil, nil
}

func TestAnswerControlsReturnsBothOrderedLists(t *testing.T) {
	h := NewChatSessionHandler(nil, nil)
	router := gin.New()
	router.GET("/chat/answer-controls", h.AnswerControls)
	// Proves the discovery route and the wildcard GET can coexist without a panic.
	router.GET("/chat/:chat_session_id", h.Get)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chat/answer-controls", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var body struct {
		RetrievalFocus []models.AnswerControlOption `json:"retrievalFocus"`
		AnswerStyle    []models.AnswerControlOption `json:"answerStyle"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.RetrievalFocus) != len(models.RetrievalFocusOptions) || body.RetrievalFocus[0].Value != "auto" {
		t.Fatalf("retrievalFocus list wrong: %+v", body.RetrievalFocus)
	}
	if len(body.AnswerStyle) != len(models.AnswerStyleOptions) || body.AnswerStyle[0].Value != "standard" {
		t.Fatalf("answerStyle list wrong: %+v", body.AnswerStyle)
	}
	if body.RetrievalFocus[1].Label != "Pinpoint a fact" || body.AnswerStyle[1].Value != "socratic" {
		t.Fatalf("list contents diverge from the contract: %+v / %+v", body.RetrievalFocus, body.AnswerStyle)
	}
}

func postMessage(t *testing.T, svc *stubChatMessageService, userID, body string) *httptest.ResponseRecorder {
	t.Helper()
	h := NewChatSessionHandler(nil, svc)
	router := gin.New()
	router.POST("/chat/message", func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
		}
		h.AddMessage(c)
	})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/chat/message", strings.NewReader(body)))
	return rec
}

func TestAddMessageRejectsUnknownAnswerStyle(t *testing.T) {
	svc := &stubChatMessageService{}
	rec := postMessage(t, svc, ownerUUID,
		`{"sender":"user","content":"hi","userId":"`+ownerUUID+`","answerStyle":"bogus"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body.String())
	}
	if svc.called {
		t.Fatal("service must not be invoked for an invalid answer control")
	}
}

func TestAddMessageRejectsUnknownRetrievalFocus(t *testing.T) {
	svc := &stubChatMessageService{}
	rec := postMessage(t, svc, ownerUUID,
		`{"sender":"user","content":"hi","userId":"`+ownerUUID+`","retrievalFocus":"sideways"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAddMessageAcceptsKnownAnswerControls(t *testing.T) {
	svc := &stubChatMessageService{}
	rec := postMessage(t, svc, ownerUUID,
		`{"sender":"user","content":"hi","userId":"`+ownerUUID+`","retrievalFocus":"pinpoint","answerStyle":"brief"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if !svc.called || svc.gotReq.RetrievalFocus != "pinpoint" || svc.gotReq.AnswerStyle != "brief" {
		t.Fatalf("service got %+v", svc.gotReq)
	}
}

func TestAddMessageAcceptsEmptyAnswerControls(t *testing.T) {
	svc := &stubChatMessageService{}
	rec := postMessage(t, svc, ownerUUID,
		`{"sender":"user","content":"hi","userId":"`+ownerUUID+`"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
	}
}

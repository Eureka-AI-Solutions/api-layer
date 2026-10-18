package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/services"
	"github.com/gin-gonic/gin"
)

type stubChatMessageService struct {
	called    bool
	gotReq    *requests.AddChatMessageRequest
	listErr   error
	createErr error
	gotUserID string
	gotListID string
	gotListBy string
}

func (s *stubChatMessageService) CreateChatMessage(_ context.Context, req *requests.AddChatMessageRequest) (*responses.AddChatMessageResponse, error) {
	s.called = true
	s.gotReq = req
	return &responses.AddChatMessageResponse{}, nil
}

func (s *stubChatMessageService) CreateUserChatMessage(ctx context.Context, userID string, req *requests.AddChatMessageRequest) (*responses.AddChatMessageResponse, error) {
	s.gotUserID = userID
	if s.createErr != nil {
		return nil, s.createErr
	}
	return s.CreateChatMessage(ctx, req)
}

func (s *stubChatMessageService) GetMessagesByChatSessionID(_ context.Context, id, userID string) ([]*models.Message, error) {
	s.gotListID, s.gotListBy = id, userID
	return nil, s.listErr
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

func TestAnswerControlsListsExactAfterPinpointAndBounds(t *testing.T) {
	h := NewChatSessionHandler(nil, nil)
	router := gin.New()
	router.GET("/chat/answer-controls", h.AnswerControls)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chat/answer-controls", nil))

	var body struct {
		RetrievalFocus    []models.AnswerControlOption  `json:"retrievalFocus"`
		RetrievalSettings map[string]map[string]float64 `json:"retrievalSettings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.RetrievalFocus[1].Value != "pinpoint" || body.RetrievalFocus[2].Value != "exact" {
		t.Fatalf("focus list wrong: %+v", body.RetrievalFocus)
	}
	bounds := body.RetrievalSettings
	if len(bounds) != 3 || bounds["candidates"]["min"] != 6 || bounds["candidates"]["max"] != 100 ||
		bounds["topN"]["min"] != 3 || bounds["topN"]["max"] != 30 ||
		bounds["temperature"]["min"] != 0 || bounds["temperature"]["max"] != 1 {
		t.Fatalf("bounds wrong: %+v", bounds)
	}
}

func TestAddMessageAcceptsExactRetrievalFocus(t *testing.T) {
	svc := &stubChatMessageService{}
	rec := postMessage(t, svc, ownerUUID,
		`{"sender":"user","content":"hi","userId":"`+ownerUUID+`","retrievalFocus":"exact"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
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

func TestAddMessageRejectsInvalidRetrievalSettings(t *testing.T) {
	for name, settings := range map[string]string{
		"candidates low":    `{"candidates":5}`,
		"topN high":         `{"topN":31}`,
		"temperature high":  `{"temperature":1.5}`,
		"topN > candidates": `{"candidates":8,"topN":10}`,
	} {
		t.Run(name, func(t *testing.T) {
			svc := &stubChatMessageService{}
			rec := postMessage(t, svc, ownerUUID,
				`{"sender":"user","content":"hi","userId":"`+ownerUUID+`","retrievalSettings":`+settings+`}`)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("want 400, got %d: %s", rec.Code, rec.Body.String())
			}
			if svc.called {
				t.Fatal("service must not be invoked for invalid retrieval settings")
			}
		})
	}
}

func TestAddMessageAcceptsRetrievalSettings(t *testing.T) {
	svc := &stubChatMessageService{}
	rec := postMessage(t, svc, ownerUUID,
		`{"sender":"user","content":"hi","userId":"`+ownerUUID+`","retrievalSettings":{"candidates":30,"topN":6,"rerank":false,"temperature":0}}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d: %s", rec.Code, rec.Body.String())
	}
	got := svc.gotReq.RetrievalSettings
	if got == nil || *got.Candidates != 30 || *got.TopN != 6 || *got.Rerank || *got.Temperature != 0 || got.RelevanceCheck != nil {
		t.Fatalf("service got %+v", got)
	}
}

func TestAddMessageStatusMapping(t *testing.T) {
	body := `{"sender":"user","content":"hi","userId":"` + ownerUUID + `"}`
	cases := []struct {
		name     string
		err      error
		wantCode int
	}{
		{"foreign or missing session", services.ErrChatSessionNotFound, http.StatusNotFound},
		{"foreign or missing document", services.ErrDocumentNotFound, http.StatusNotFound},
		{"unattributable payload", services.ErrChatMessageInvalid, http.StatusBadRequest},
		{"unexpected failure", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubChatMessageService{createErr: tt.err}
			rec := postMessage(t, svc, ownerUUID, body)
			if rec.Code != tt.wantCode {
				t.Errorf("want %d, got %d: %s", tt.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAddMessagePassesTheAuthenticatedUserToTheService(t *testing.T) {
	svc := &stubChatMessageService{}
	postMessage(t, svc, ownerUUID, `{"sender":"user","content":"hi","userId":"`+ownerUUID+`"}`)

	if svc.gotUserID != ownerUUID {
		t.Errorf("want user %s, got %q", ownerUUID, svc.gotUserID)
	}
}

func TestAddMessageForcesTheUserSender(t *testing.T) {
	for _, sender := range []string{"assistant", "system", "user"} {
		svc := &stubChatMessageService{}
		rec := postMessage(t, svc, ownerUUID, `{"sender":"`+sender+`","content":"hi","userId":"`+ownerUUID+`"}`)

		if rec.Code != http.StatusCreated {
			t.Fatalf("sender %q: want 201, got %d: %s", sender, rec.Code, rec.Body.String())
		}
		if svc.gotReq.Sender != models.SenderUser {
			t.Errorf("sender %q: stored as %q, want %q", sender, svc.gotReq.Sender, models.SenderUser)
		}
	}
}

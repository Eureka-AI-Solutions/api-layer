package handlers

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dimmig/api/internal/sse"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type stubQuizService struct {
	quiz          *models.Quiz
	hasAttempt    bool
	createErr     error
	getErr        error
	submitErr     error
	result        *responses.QuizSubmitResult
	gotAnswers    []int
	addErr        error
	markFailedErr error
	gotQuestions  []requests.QuizQuestionInput
	gotFailReason string
}

func (s *stubQuizService) Create(_ context.Context, _ string, _ *requests.CreateQuizRequest) (*models.Quiz, error) {
	if s.createErr != nil {
		return nil, s.createErr
	}
	return s.quiz, nil
}
func (s *stubQuizService) List(context.Context, string) ([]*models.Quiz, error) {
	return []*models.Quiz{s.quiz}, nil
}
func (s *stubQuizService) Get(_ context.Context, _, _ string) (*models.Quiz, bool, error) {
	if s.getErr != nil {
		return nil, false, s.getErr
	}
	return s.quiz, s.hasAttempt, nil
}
func (s *stubQuizService) Submit(_ context.Context, _, _ string, answers []int) (*responses.QuizSubmitResult, error) {
	s.gotAnswers = answers
	if s.submitErr != nil {
		return nil, s.submitErr
	}
	return s.result, nil
}
func (s *stubQuizService) Attempts(context.Context, string, string) ([]*models.QuizAttempt, error) {
	return nil, nil
}
func (s *stubQuizService) Delete(context.Context, string, string) error { return nil }
func (s *stubQuizService) AddQuestions(_ context.Context, _ string, q []requests.QuizQuestionInput) error {
	s.gotQuestions = q
	return s.addErr
}
func (s *stubQuizService) MarkFailed(_ context.Context, _, reason string) error {
	s.gotFailReason = reason
	return s.markFailedErr
}

func quizRouter(svc *stubQuizService, userID string) *gin.Engine {
	h := NewQuizHandler(svc)
	r := gin.New()
	inject := func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
		}
	}
	r.POST("/quizzes", inject, h.Create)
	r.GET("/quizzes/:quiz_id", inject, h.Get)
	r.POST("/quizzes/:quiz_id/submit", inject, h.Submit)
	r.DELETE("/quizzes/:quiz_id", inject, h.Delete)
	return r
}

func do(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestCreateQuizStatusCodes(t *testing.T) {
	quiz := &models.Quiz{ID: uuid.New(), Status: models.QuizStatusGenerating}
	valid := `{"documentIds":["` + uuid.New().String() + `"],"numQuestions":5}`

	cases := []struct {
		name     string
		userID   string
		body     string
		err      error
		wantCode int
	}{
		{"created", ownerUUID, valid, nil, http.StatusCreated},
		{"bad json", ownerUUID, `{`, nil, http.StatusBadRequest},
		{"bad numQuestions", ownerUUID, `{"documentIds":["` + uuid.New().String() + `"],"numQuestions":1}`, nil, http.StatusBadRequest},
		{"service validation", ownerUUID, valid, services.ErrQuizValidation, http.StatusBadRequest},
		{"unowned doc", ownerUUID, valid, services.ErrQuizDocumentForbidden, http.StatusForbidden},
		{"missing doc", ownerUUID, valid, services.ErrQuizDocumentNotFound, http.StatusNotFound},
		{"not-ready doc", ownerUUID, valid, services.ErrQuizDocumentNotReady, http.StatusBadRequest},
		{"no auth", "", valid, nil, http.StatusUnauthorized},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubQuizService{quiz: quiz, createErr: tt.err}
			rec := do(quizRouter(svc, tt.userID), http.MethodPost, "/quizzes", tt.body)
			if rec.Code != tt.wantCode {
				t.Fatalf("want %d, got %d: %s", tt.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
}

func revealQuiz() *models.Quiz {
	return &models.Quiz{
		ID: uuid.New(), Title: "T", Status: models.QuizStatusReady, Difficulty: "medium", NumQuestions: 1,
		Questions: []*models.QuizQuestion{
			{Position: 0, Stem: "q0", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 2, Explanation: "because", SourceChunkID: "c1", SourceStartChar: 5, SourceEndChar: 9},
		},
	}
}

func TestGetQuizHidesAnswersUntilSubmitted(t *testing.T) {
	svc := &stubQuizService{quiz: revealQuiz(), hasAttempt: false}
	rec := do(quizRouter(svc, ownerUUID), http.MethodGet, "/quizzes/x", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}

	var detail responses.QuizDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	q := detail.Questions[0]
	if q.CorrectIndex != nil || q.Source != nil || q.Explanation != "" {
		t.Errorf("pre-submit must not leak answers: %+v", q)
	}
	if len(q.Options) != 4 || q.Stem == "" {
		t.Errorf("stem and options must be present: %+v", q)
	}
}

func TestGetQuizRevealsAnswersAfterAttempt(t *testing.T) {
	svc := &stubQuizService{quiz: revealQuiz(), hasAttempt: true}
	rec := do(quizRouter(svc, ownerUUID), http.MethodGet, "/quizzes/x", "")

	var detail responses.QuizDetail
	_ = json.Unmarshal(rec.Body.Bytes(), &detail)
	q := detail.Questions[0]
	if q.CorrectIndex == nil || *q.CorrectIndex != 2 {
		t.Errorf("want correctIndex 2, got %v", q.CorrectIndex)
	}
	if q.Source == nil || q.Source.StartChar != 5 || q.Source.ChunkID != "c1" {
		t.Errorf("want source anchor revealed, got %+v", q.Source)
	}
}

func TestGetQuizRevealsWithReviewQuery(t *testing.T) {
	svc := &stubQuizService{quiz: revealQuiz(), hasAttempt: false}
	rec := do(quizRouter(svc, ownerUUID), http.MethodGet, "/quizzes/x?review=true", "")

	var detail responses.QuizDetail
	_ = json.Unmarshal(rec.Body.Bytes(), &detail)
	if detail.Questions[0].CorrectIndex == nil {
		t.Error("review=true must reveal the answer key")
	}
}

func TestGetQuizStatusMapping(t *testing.T) {
	for _, tt := range []struct {
		err      error
		wantCode int
	}{
		{services.ErrQuizForbidden, http.StatusForbidden},
		{services.ErrQuizNotFound, http.StatusNotFound},
	} {
		svc := &stubQuizService{getErr: tt.err}
		rec := do(quizRouter(svc, ownerUUID), http.MethodGet, "/quizzes/x", "")
		if rec.Code != tt.wantCode {
			t.Errorf("want %d, got %d", tt.wantCode, rec.Code)
		}
	}
}

func TestSubmitQuizStatusMapping(t *testing.T) {
	result := &responses.QuizSubmitResult{Score: 1, Total: 1}
	cases := []struct {
		name     string
		err      error
		wantCode int
	}{
		{"ok", nil, http.StatusOK},
		{"wrong length", services.ErrQuizAnswerCount, http.StatusBadRequest},
		{"not ready", services.ErrQuizNotReady, http.StatusBadRequest},
		{"forbidden", services.ErrQuizForbidden, http.StatusForbidden},
		{"missing", services.ErrQuizNotFound, http.StatusNotFound},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubQuizService{result: result, submitErr: tt.err}
			rec := do(quizRouter(svc, ownerUUID), http.MethodPost, "/quizzes/x/submit", `{"answers":[0]}`)
			if rec.Code != tt.wantCode {
				t.Fatalf("want %d, got %d: %s", tt.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
}

func readSSEEvent(r *bufio.Reader) (event, data string, err error) {
	for {
		var line string
		line, err = r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			if event != "" || data != "" {
				return
			}
			continue
		}
		switch {
		case strings.HasPrefix(line, "event:"):
			event = strings.TrimSpace(line[len("event:"):])
		case strings.HasPrefix(line, "data:"):
			data = strings.TrimSpace(line[len("data:"):])
		}
	}
}

func TestStreamQuizEmitsStatusThenCloses(t *testing.T) {
	quizID := uuid.New()
	svc := &stubQuizService{quiz: &models.Quiz{ID: quizID, UserID: uuid.MustParse(ownerUUID), Status: models.QuizStatusGenerating}}

	h := NewQuizHandler(svc)
	engine := gin.New()
	engine.GET("/quizzes/:quiz_id/stream", func(c *gin.Context) {
		c.Set("user_id", ownerUUID)
		h.Stream(c)
	})
	srv := httptest.NewServer(engine)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/quizzes/"+quizID.String()+"/stream", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	reader := bufio.NewReader(resp.Body)
	if ev, _, err := readSSEEvent(reader); err != nil || ev != "connected" {
		t.Fatalf("want connected handshake, got %q err=%v", ev, err)
	}

	sse.Manager.Broadcast("quiz:"+quizID.String(), sse.StreamMessage{Type: "status", Content: "ready"})

	ev, data, err := readSSEEvent(reader)
	if err != nil {
		t.Fatalf("read status event: %v", err)
	}
	if ev != "status" || data != "ready" {
		t.Fatalf("want status/ready, got %q/%q", ev, data)
	}

	if _, _, err := readSSEEvent(reader); err == nil {
		t.Error("stream should close after emitting the status event")
	}
}

func TestStreamQuizForbiddenForNonOwner(t *testing.T) {
	svc := &stubQuizService{getErr: services.ErrQuizForbidden}
	h := NewQuizHandler(svc)
	engine := gin.New()
	engine.GET("/quizzes/:quiz_id/stream", func(c *gin.Context) {
		c.Set("user_id", ownerUUID)
		h.Stream(c)
	})
	rec := do(engine, http.MethodGet, "/quizzes/x/stream", "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d", rec.Code)
	}
}

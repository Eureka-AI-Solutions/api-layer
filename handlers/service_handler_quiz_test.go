package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dimmig/api/services"
	"github.com/gin-gonic/gin"
)

func postQuizCallback(t *testing.T, svc *stubQuizService, service, body string) *httptest.ResponseRecorder {
	t.Helper()
	h := NewServiceHandler(nil, nil, nil, nil, svc)
	r := gin.New()
	r.POST("/service/quizzes/:id/questions", func(c *gin.Context) {
		if service != "" {
			c.Set("service", service)
		}
		h.ReceiveQuizQuestions(c)
	})
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/service/quizzes/quiz-1/questions", strings.NewReader(body)))
	return rec
}

func TestReceiveQuizQuestionsSuccess(t *testing.T) {
	svc := &stubQuizService{}
	body := `{"questions":[{"stem":"q?","options":["a","b","c","d"],"correctIndex":1,"explanation":"e","sourceStartChar":-1,"sourceEndChar":-1}]}`

	rec := postQuizCallback(t, svc, "ai-layer", body)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(svc.gotQuestions) != 1 || svc.gotQuestions[0].CorrectIndex != 1 {
		t.Fatalf("questions not forwarded: %+v", svc.gotQuestions)
	}
}

func TestReceiveQuizQuestionsFailurePayload(t *testing.T) {
	svc := &stubQuizService{}
	rec := postQuizCallback(t, svc, "ai-layer", `{"error":"llm timeout"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	if svc.gotFailReason != "llm timeout" {
		t.Errorf("want failure reason forwarded, got %q", svc.gotFailReason)
	}
}

func TestReceiveQuizQuestionsAuthAndErrors(t *testing.T) {
	cases := []struct {
		name     string
		service  string
		body     string
		addErr   error
		wantCode int
	}{
		{"no service token", "", `{"questions":[]}`, nil, http.StatusUnauthorized},
		{"bad json", "ai-layer", `{`, nil, http.StatusBadRequest},
		{"validation error", "ai-layer", `{"questions":[{"stem":"","options":[],"correctIndex":0}]}`, services.ErrQuizValidation, http.StatusBadRequest},
		{"unknown quiz", "ai-layer", `{"questions":[{"stem":"q","options":["a","b","c","d"],"correctIndex":0}]}`, services.ErrQuizNotFound, http.StatusNotFound},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubQuizService{addErr: tt.addErr}
			rec := postQuizCallback(t, svc, tt.service, tt.body)
			if rec.Code != tt.wantCode {
				t.Fatalf("want %d, got %d: %s", tt.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
}

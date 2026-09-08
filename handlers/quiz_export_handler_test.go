package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/dimmig/api/services"
	"github.com/gin-gonic/gin"
)

type stubExportService struct {
	pdf           []byte
	filename      string
	renderErr     error
	sent          int
	emailErr      error
	gotVariant    string
	gotMessage    string
	gotRecipients []string
}

func (s *stubExportService) RenderPDF(_ context.Context, _, _, variant string) ([]byte, string, error) {
	s.gotVariant = variant
	if s.renderErr != nil {
		return nil, "", s.renderErr
	}
	return s.pdf, s.filename, nil
}

func (s *stubExportService) EmailPDF(_ context.Context, _, _, variant, message string, recipients []string) (int, error) {
	s.gotVariant, s.gotMessage, s.gotRecipients = variant, message, recipients
	if s.emailErr != nil {
		return 0, s.emailErr
	}
	return s.sent, nil
}

func exportRouter(svc *stubExportService, userID string) *gin.Engine {
	h := NewQuizExportHandler(svc)
	r := gin.New()
	inject := func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
		}
	}
	r.GET("/quizzes/:quiz_id/export", inject, h.Download)
	r.POST("/quizzes/:quiz_id/export/email", inject, h.Email)
	return r
}

func TestExportDownloadOK(t *testing.T) {
	for _, variant := range []string{"student", "key", "both"} {
		svc := &stubExportService{pdf: []byte("%PDF-1.7 body"), filename: "broker-" + variant + ".pdf"}
		rec := do(exportRouter(svc, ownerUUID), http.MethodGet, "/quizzes/x/export?variant="+variant, "")

		if rec.Code != http.StatusOK {
			t.Fatalf("%s: want 200, got %d", variant, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/pdf") {
			t.Errorf("%s: Content-Type = %q", variant, ct)
		}
		if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "broker-"+variant+".pdf") {
			t.Errorf("%s: Content-Disposition = %q", variant, cd)
		}
		if rec.Body.String() != "%PDF-1.7 body" {
			t.Errorf("%s: body not the PDF bytes", variant)
		}
		if svc.gotVariant != variant {
			t.Errorf("variant not passed through: %q", svc.gotVariant)
		}
	}
}

func TestExportDownloadErrorMapping(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"non-owner", services.ErrQuizForbidden, http.StatusForbidden},
		{"missing", services.ErrQuizNotFound, http.StatusNotFound},
		{"bad variant", services.ErrQuizExportBadVariant, http.StatusBadRequest},
		{"not ready", services.ErrQuizExportNotReady, http.StatusConflict},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubExportService{renderErr: tt.err}
			rec := do(exportRouter(svc, ownerUUID), http.MethodGet, "/quizzes/x/export?variant=key", "")
			if rec.Code != tt.want {
				t.Fatalf("want %d, got %d: %s", tt.want, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestExportDownloadNoAuth(t *testing.T) {
	rec := do(exportRouter(&stubExportService{}, ""), http.MethodGet, "/quizzes/x/export?variant=key", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}

func TestExportEmailOK(t *testing.T) {
	svc := &stubExportService{sent: 3}
	rec := do(exportRouter(svc, ownerUUID), http.MethodPost, "/quizzes/x/export/email",
		`{"variant":"both","recipients":["a@x.com","b@x.com","c@x.com"],"message":"hello class"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Sent int `json:"sent"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Sent != 3 {
		t.Errorf("want sent=3, got %d", out.Sent)
	}
	if svc.gotMessage != "hello class" || len(svc.gotRecipients) != 3 {
		t.Errorf("payload not passed through: msg=%q recipients=%v", svc.gotMessage, svc.gotRecipients)
	}
}

func TestExportEmailErrorMapping(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"recipients disabled", services.ErrQuizExportRecipientsDisabled, http.StatusForbidden},
		{"rate limited", services.ErrQuizExportRateLimited, http.StatusTooManyRequests},
		{"message too long", services.ErrQuizExportMessageTooLong, http.StatusBadRequest},
		{"too many recipients", services.ErrQuizExportTooManyRecipients, http.StatusBadRequest},
		{"all failed", services.ErrQuizExportSendFailed, http.StatusBadGateway},
		{"invalid recipient", &services.RecipientError{Addr: "nope"}, http.StatusBadRequest},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			svc := &stubExportService{emailErr: tt.err}
			rec := do(exportRouter(svc, ownerUUID), http.MethodPost, "/quizzes/x/export/email", `{"variant":"key"}`)
			if rec.Code != tt.want {
				t.Fatalf("want %d, got %d: %s", tt.want, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestExportEmailInvalidRecipientBody(t *testing.T) {
	svc := &stubExportService{emailErr: &services.RecipientError{Addr: "bad addr"}}
	rec := do(exportRouter(svc, ownerUUID), http.MethodPost, "/quizzes/x/export/email", `{"variant":"key","recipients":["bad addr"]}`)
	if !strings.Contains(rec.Body.String(), "invalid recipient: bad addr") {
		t.Errorf("body should carry the offending address: %s", rec.Body.String())
	}
}

// The export "not ready" path is 409; Submit's "not ready" path must stay 400.
func TestSubmitNotReadyStaysBadRequest(t *testing.T) {
	svc := &stubQuizService{submitErr: services.ErrQuizNotReady}
	rec := do(quizRouter(svc, ownerUUID), http.MethodPost, "/quizzes/x/submit", `{"answers":[0]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

package services

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/dimmig/api/services/service_interfaces"
)

func TestSendEmailWithAttachmentBuildsRequest(t *testing.T) {
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"email_123"}`))
	}))
	defer srv.Close()

	s := NewEmailService("test-key")
	u, _ := url.Parse(srv.URL + "/")
	s.client.BaseURL = u

	err := s.SendEmailWithAttachment("teacher@school.edu", "A quiz", "<p>hi</p>", service_interfaces.Attachment{
		Filename:    "quiz-key.pdf",
		Content:     []byte("%PDF-1.7 fake"),
		ContentType: "application/pdf",
	})
	if err != nil {
		t.Fatalf("send: %v", err)
	}

	var req struct {
		From        string `json:"from"`
		To          []string
		Subject     string
		Attachments []struct {
			Filename    string `json:"filename"`
			ContentType string `json:"content_type"`
			Content     []int  `json:"content"`
		} `json:"attachments"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("payload not JSON: %v (%s)", err, body)
	}
	if len(req.Attachments) != 1 {
		t.Fatalf("want 1 attachment, got %d", len(req.Attachments))
	}
	a := req.Attachments[0]
	if a.Filename != "quiz-key.pdf" || a.ContentType != "application/pdf" || len(a.Content) == 0 {
		t.Errorf("attachment not wired through: %+v", a)
	}
	if req.From != "onboarding@resend.dev" || req.Subject != "A quiz" {
		t.Errorf("envelope fields wrong: from=%q subject=%q", req.From, req.Subject)
	}
}

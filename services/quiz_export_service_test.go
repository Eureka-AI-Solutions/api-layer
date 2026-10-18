package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/google/uuid"
)

type emailCall struct {
	to      string
	subject string
	body    string
	attach  service_interfaces.Attachment
}

type fakeEmailService struct {
	attempts int
	calls    []emailCall
	failAll  bool
	failFor  map[string]bool
}

func (f *fakeEmailService) SendEmail(string, string, string) error { return nil }

func (f *fakeEmailService) SendEmailWithAttachment(to, subject, body string, a service_interfaces.Attachment) error {
	f.attempts++
	if f.failAll || f.failFor[to] {
		return errors.New("send failed")
	}
	f.calls = append(f.calls, emailCall{to: to, subject: subject, body: body, attach: a})
	return nil
}

type fakeUserService struct {
	user *models.User
	err  error
}

func (f *fakeUserService) GetUserByEmail(context.Context, string) (*models.User, error) {
	return f.user, f.err
}
func (f *fakeUserService) GetUserByID(context.Context, uuid.UUID) (*models.User, error) {
	return f.user, f.err
}

func exportServiceFixture(flag bool, email *fakeEmailService) (*QuizExportService, *models.Quiz, uuid.UUID) {
	owner := uuid.New()
	docID := uuid.New()
	quiz := &models.Quiz{
		ID: uuid.New(), UserID: owner, Title: "Broker Topology", Difficulty: "hard",
		DocumentIDs: []uuid.UUID{docID}, Status: models.QuizStatusReady,
		Questions: []*models.QuizQuestion{
			{Position: 0, Stem: "Питання одне", Options: []string{"а", "б", "в", "г"}, CorrectIndex: 1, Explanation: "бо так"},
			{Position: 1, Stem: "Q2", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 0, Explanation: "x"},
			{Position: 2, Stem: "Q3", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 3, Explanation: "y", SourceDocumentID: docID, SourceStartChar: 1, SourceEndChar: 9},
		},
	}
	doc := &models.Document{ID: docID, UserID: owner, Name: "Notes.pdf", Status: models.DocumentStatusReady}
	caller := &models.User{ID: owner, FullName: "Dana Teacher", Email: "dana@school.edu"}
	svc := NewQuizExportService(newFakeQuizRepo(quiz), newFakeDocumentsRepo(doc), &fakeUserService{user: caller}, email, flag)
	return svc, quiz, owner
}

func TestExportRenderPDF(t *testing.T) {
	svc, quiz, owner := exportServiceFixture(false, &fakeEmailService{})

	data, filename, err := svc.RenderPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantBoth)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Error("not a PDF")
	}
	if filename != "broker-topology-both.pdf" {
		t.Errorf("filename = %q", filename)
	}
}

func TestExportRenderPDFErrors(t *testing.T) {
	svc, quiz, owner := exportServiceFixture(false, &fakeEmailService{})

	if _, _, err := svc.RenderPDF(context.Background(), quiz.ID.String(), uuid.New().String(), QuizExportVariantKey); !errors.Is(err, ErrQuizNotFound) {
		t.Errorf("non-owner: got %v", err)
	}
	if _, _, err := svc.RenderPDF(context.Background(), uuid.New().String(), owner.String(), QuizExportVariantKey); !errors.Is(err, ErrQuizNotFound) {
		t.Errorf("missing: got %v", err)
	}
	if _, _, err := svc.RenderPDF(context.Background(), quiz.ID.String(), owner.String(), "nope"); !errors.Is(err, ErrQuizExportBadVariant) {
		t.Errorf("bad variant: got %v", err)
	}

	quiz.Status = models.QuizStatusGenerating
	if _, _, err := svc.RenderPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantKey); !errors.Is(err, ErrQuizExportNotReady) {
		t.Errorf("not ready: got %v", err)
	}
}

func TestExportEmailToSelf(t *testing.T) {
	for _, flag := range []bool{false, true} {
		email := &fakeEmailService{}
		svc, quiz, owner := exportServiceFixture(flag, email)

		sent, err := svc.EmailPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantStudent, "", nil)
		if err != nil {
			t.Fatalf("flag=%v: %v", flag, err)
		}
		if sent != 1 || len(email.calls) != 1 {
			t.Fatalf("flag=%v: want 1 send, got %d", flag, sent)
		}
		c := email.calls[0]
		if c.to != "dana@school.edu" {
			t.Errorf("flag=%v: sent to %q, want the caller's own address", flag, c.to)
		}
		if c.attach.Filename != "broker-topology-student.pdf" || c.attach.ContentType != "application/pdf" {
			t.Errorf("flag=%v: attachment metadata wrong: %+v", flag, c.attach)
		}
		if !bytes.HasPrefix(c.attach.Content, []byte("%PDF")) {
			t.Errorf("flag=%v: attachment is not a PDF", flag)
		}
	}
}

func TestExportEmailExternalRecipientsGated(t *testing.T) {
	email := &fakeEmailService{}
	svc, quiz, owner := exportServiceFixture(false, email)

	sent, err := svc.EmailPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantKey, "", []string{"a@x.com"})
	if !errors.Is(err, ErrQuizExportRecipientsDisabled) {
		t.Fatalf("flag off: want ErrQuizExportRecipientsDisabled, got %v", err)
	}
	if sent != 0 || email.attempts != 0 {
		t.Errorf("flag off: nothing should be sent, got sent=%d attempts=%d", sent, email.attempts)
	}
}

func TestExportEmailRecipientValidation(t *testing.T) {
	email := &fakeEmailService{}
	svc, quiz, owner := exportServiceFixture(true, email)

	var badRecipient *RecipientError
	_, err := svc.EmailPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantKey, "", []string{"good@x.com", "not-an-email"})
	if !errors.As(err, &badRecipient) {
		t.Fatalf("want RecipientError, got %v", err)
	}
	if email.attempts != 0 {
		t.Errorf("no sends on a bad address, got %d", email.attempts)
	}

	many := make([]string, 41)
	for i := range many {
		many[i] = fmt.Sprintf("user%d@x.com", i)
	}
	if _, err := svc.EmailPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantKey, "", many); !errors.Is(err, ErrQuizExportTooManyRecipients) {
		t.Errorf("41 recipients: want ErrQuizExportTooManyRecipients, got %v", err)
	}
}

func TestExportEmailMessageTooLong(t *testing.T) {
	email := &fakeEmailService{}
	svc, quiz, owner := exportServiceFixture(false, email)

	long := strings.Repeat("x", 2001)
	if _, err := svc.EmailPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantKey, long, nil); !errors.Is(err, ErrQuizExportMessageTooLong) {
		t.Errorf("want ErrQuizExportMessageTooLong, got %v", err)
	}
	if email.attempts != 0 {
		t.Error("over-long message must be rejected before sending")
	}
}

func TestExportEmailMessageEscaped(t *testing.T) {
	email := &fakeEmailService{}
	svc, quiz, owner := exportServiceFixture(false, email)

	_, err := svc.EmailPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantKey, `<script>alert('x')</script> & co`, nil)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	body := email.calls[0].body
	if strings.Contains(body, "<script>") {
		t.Error("raw HTML from the message leaked into the body")
	}
	if !strings.Contains(body, "&lt;script&gt;") || !strings.Contains(body, "&amp; co") {
		t.Errorf("message was not HTML-escaped: %s", body)
	}
}

func TestExportEmailAllFail(t *testing.T) {
	email := &fakeEmailService{failAll: true}
	svc, quiz, owner := exportServiceFixture(false, email)

	if _, err := svc.EmailPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantKey, "", nil); !errors.Is(err, ErrQuizExportSendFailed) {
		t.Errorf("want ErrQuizExportSendFailed, got %v", err)
	}
}

func TestExportEmailRateLimit(t *testing.T) {
	email := &fakeEmailService{}
	svc, quiz, owner := exportServiceFixture(false, email)

	for i := 0; i < quizExportMaxRequests; i++ {
		if _, err := svc.EmailPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantStudent, "", nil); err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
	}
	if _, err := svc.EmailPDF(context.Background(), quiz.ID.String(), owner.String(), QuizExportVariantStudent, "", nil); !errors.Is(err, ErrQuizExportRateLimited) {
		t.Errorf("request %d: want ErrQuizExportRateLimited, got %v", quizExportMaxRequests+1, err)
	}
}

func TestExportHidesOtherUsersAndMalformedIDs(t *testing.T) {
	svc, quiz, owner := exportServiceFixture(false, &fakeEmailService{})
	ctx := context.Background()

	for name, tt := range map[string]struct{ id, user string }{
		"other user":  {quiz.ID.String(), uuid.NewString()},
		"nonexistent": {uuid.NewString(), owner.String()},
		"malformed":   {"not-a-uuid", owner.String()},
	} {
		if _, _, err := svc.RenderPDF(ctx, tt.id, tt.user, QuizExportVariantKey); !errors.Is(err, ErrQuizNotFound) {
			t.Errorf("render %s: got %v", name, err)
		}
		if _, err := svc.EmailPDF(ctx, tt.id, tt.user, QuizExportVariantKey, "", nil); !errors.Is(err, ErrQuizNotFound) {
			t.Errorf("email %s: got %v", name, err)
		}
	}
}

package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

var (
	ErrQuizExportNotReady           = errors.New("quiz is not ready")
	ErrQuizExportRecipientsDisabled = errors.New("emailing external recipients is disabled")
	ErrQuizExportTooManyRecipients  = errors.New("too many recipients (max 40)")
	ErrQuizExportRateLimited        = errors.New("export email rate limit reached")
	ErrQuizExportMessageTooLong     = errors.New("message exceeds 2000 characters")
	ErrQuizExportSendFailed         = errors.New("failed to send")
)

// RecipientError carries the offending address so the handler can surface
// {"error":"invalid recipient: <addr>"} verbatim.
type RecipientError struct{ Addr string }

func (e *RecipientError) Error() string { return "invalid recipient: " + e.Addr }

const (
	quizExportMaxRecipients = 40
	quizExportMaxMessageLen = 2000
	quizExportMaxRequests   = 10
	quizExportMaxSends      = 100
	quizExportRateWindow    = 24 * time.Hour
)

var exportEmailRegex = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

type QuizExportService struct {
	quizRepo                  repo_interfaces.QuizInterface
	documentsRepo             repo_interfaces.DocumentsInterface
	userService               service_interfaces.UserServiceInterface
	emailService              service_interfaces.EmailServiceInterface
	externalRecipientsEnabled bool
	limiter                   *exportEmailLimiter
}

func NewQuizExportService(
	quizRepo repo_interfaces.QuizInterface,
	documentsRepo repo_interfaces.DocumentsInterface,
	userService service_interfaces.UserServiceInterface,
	emailService service_interfaces.EmailServiceInterface,
	externalRecipientsEnabled bool,
) *QuizExportService {
	return &QuizExportService{
		quizRepo:                  quizRepo,
		documentsRepo:             documentsRepo,
		userService:               userService,
		emailService:              emailService,
		externalRecipientsEnabled: externalRecipientsEnabled,
		limiter:                   newExportEmailLimiter(),
	}
}

// RenderPDF builds the worksheet PDF for an owned, ready quiz and returns it with
// a download filename.
func (s *QuizExportService) RenderPDF(ctx context.Context, quizID, callerID, variant string) ([]byte, string, error) {
	if err := ValidateQuizExportVariant(variant); err != nil {
		return nil, "", err
	}
	quiz, err := s.loadReadyQuiz(ctx, quizID, callerID)
	if err != nil {
		return nil, "", err
	}
	docNames, err := s.resolveDocNames(ctx, callerID)
	if err != nil {
		return nil, "", err
	}
	data, err := RenderQuizPDF(quiz, docNames, variant)
	if err != nil {
		return nil, "", err
	}
	return data, exportFilename(quiz.Title, variant), nil
}

// EmailPDF renders the worksheet once and sends it as an attachment. An empty
// recipient list mails the caller's own account; a non-empty list requires the
// external-recipients flag. Best-effort per recipient; all-fail yields
// ErrQuizExportSendFailed.
func (s *QuizExportService) EmailPDF(ctx context.Context, quizID, callerID, variant, message string, recipients []string) (int, error) {
	if err := ValidateQuizExportVariant(variant); err != nil {
		return 0, err
	}
	if utf8.RuneCountInString(message) > quizExportMaxMessageLen {
		return 0, ErrQuizExportMessageTooLong
	}

	callerUUID, err := uuid.Parse(callerID)
	if err != nil {
		return 0, ErrQuizNotFound
	}

	quiz, err := s.loadReadyQuiz(ctx, quizID, callerID)
	if err != nil {
		return 0, err
	}

	caller, err := s.userService.GetUserByID(ctx, callerUUID)
	if err != nil {
		return 0, err
	}

	var targets []string
	if len(recipients) == 0 {
		targets = []string{caller.Email}
	} else {
		if !s.externalRecipientsEnabled {
			return 0, ErrQuizExportRecipientsDisabled
		}
		targets, err = normalizeExportRecipients(recipients)
		if err != nil {
			return 0, err
		}
	}

	if err := s.limiter.reserve(callerID, len(targets)); err != nil {
		return 0, err
	}

	docNames, err := s.resolveDocNames(ctx, callerID)
	if err != nil {
		return 0, err
	}
	data, err := RenderQuizPDF(quiz, docNames, variant)
	if err != nil {
		return 0, err
	}

	attach := service_interfaces.Attachment{
		Filename:    exportFilename(quiz.Title, variant),
		Content:     data,
		ContentType: "application/pdf",
	}
	subject := fmt.Sprintf("%s shared a quiz with you on Eureka AI", displayName(caller))
	body := buildExportEmailBody(displayName(caller), message)

	sent := 0
	for _, to := range targets {
		if err := s.emailService.SendEmailWithAttachment(to, subject, body, attach); err != nil {
			log.Warn().Err(err).Str("quizId", quizID).Msg("quiz export email: recipient send failed")
			continue
		}
		sent++
	}

	log.Info().
		Str("event", "quiz_export_email").
		Str("callerId", callerID).
		Int("recipientCount", len(targets)).
		Str("quizId", quizID).
		Str("variant", variant).
		Int("sent", sent).
		Msg("quiz export email")

	if sent == 0 {
		return 0, ErrQuizExportSendFailed
	}
	return sent, nil
}

func (s *QuizExportService) loadReadyQuiz(ctx context.Context, quizID, callerID string) (*models.Quiz, error) {
	if _, err := uuid.Parse(quizID); err != nil {
		return nil, ErrQuizNotFound
	}

	quiz, err := s.quizRepo.GetByID(ctx, quizID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrQuizNotFound
		}
		return nil, err
	}
	if quiz.UserID.String() != callerID {
		return nil, ErrQuizNotFound
	}
	if quiz.Status != models.QuizStatusReady {
		return nil, ErrQuizExportNotReady
	}
	return quiz, nil
}

// resolveDocNames indexes the caller's documents in memory (one query). A source
// document the caller no longer owns won't resolve, which drops its Source line by design.
func (s *QuizExportService) resolveDocNames(ctx context.Context, callerID string) (map[uuid.UUID]string, error) {
	docs, err := s.documentsRepo.GetByUserID(ctx, callerID)
	if err != nil {
		return nil, err
	}
	names := make(map[uuid.UUID]string, len(docs))
	for _, d := range docs {
		names[d.ID] = d.Name
	}
	return names, nil
}

func normalizeExportRecipients(in []string) ([]string, error) {
	if len(in) > quizExportMaxRecipients {
		return nil, ErrQuizExportTooManyRecipients
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, raw := range in {
		addr := strings.TrimSpace(raw)
		if !exportEmailRegex.MatchString(addr) {
			return nil, &RecipientError{Addr: raw}
		}
		key := strings.ToLower(addr)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, addr)
	}
	if len(out) == 0 {
		return nil, &RecipientError{Addr: ""}
	}
	return out, nil
}

func displayName(u *models.User) string {
	if u == nil {
		return "A teacher"
	}
	if strings.TrimSpace(u.FullName) != "" {
		return u.FullName
	}
	return u.Email
}

func buildExportEmailBody(callerName, message string) string {
	var b strings.Builder
	b.WriteString(`<div style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#0e0f14">`)
	if strings.TrimSpace(message) != "" {
		b.WriteString(`<p style="white-space:pre-wrap">`)
		b.WriteString(html.EscapeString(message))
		b.WriteString(`</p>`)
	}
	b.WriteString(`<p>`)
	b.WriteString(html.EscapeString(callerName))
	b.WriteString(` shared a quiz with you from Eureka AI.</p>`)
	b.WriteString(`<p>The worksheet is attached as a PDF.</p></div>`)
	return b.String()
}

func exportFilename(title, variant string) string {
	slug := slugify(title)
	if slug == "" {
		slug = "quiz"
	}
	return fmt.Sprintf("%s-%s.pdf", slug, variant)
}

func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// exportEmailLimiter is a per-user in-process throttle for the email route,
// local rather than middleware.
type exportEmailLimiter struct {
	mu      sync.Mutex
	windows map[string]*exportEmailWindow
}

type exportEmailWindow struct {
	requests []time.Time
	sends    []time.Time
}

func newExportEmailLimiter() *exportEmailLimiter {
	return &exportEmailLimiter{windows: map[string]*exportEmailWindow{}}
}

func (l *exportEmailLimiter) reserve(userID string, sends int) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-quizExportRateWindow)
	w := l.windows[userID]
	if w == nil {
		w = &exportEmailWindow{}
		l.windows[userID] = w
	}
	w.requests = pruneBefore(w.requests, cutoff)
	w.sends = pruneBefore(w.sends, cutoff)

	if len(w.requests) >= quizExportMaxRequests {
		return ErrQuizExportRateLimited
	}
	if len(w.sends)+sends > quizExportMaxSends {
		return ErrQuizExportRateLimited
	}

	w.requests = append(w.requests, now)
	for i := 0; i < sends; i++ {
		w.sends = append(w.sends, now)
	}
	return nil
}

func pruneBefore(ts []time.Time, cutoff time.Time) []time.Time {
	out := ts[:0]
	for _, t := range ts {
		if t.After(cutoff) {
			out = append(out, t)
		}
	}
	return out
}

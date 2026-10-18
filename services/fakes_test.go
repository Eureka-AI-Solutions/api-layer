package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dimmig/api/clients/rabbitmq_client"
	"github.com/dimmig/api/models"
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

// in-memory repo fakes, the real sql is tested in repo/

type fakeDocumentsRepo struct {
	docs       map[string]*models.Document
	getErr     error
	updated    []*models.Document
	deletedIDs []string
}

func newFakeDocumentsRepo(docs ...*models.Document) *fakeDocumentsRepo {
	r := &fakeDocumentsRepo{docs: map[string]*models.Document{}}
	for _, d := range docs {
		r.docs[d.ID.String()] = d
	}
	return r
}

func (r *fakeDocumentsRepo) Create(_ context.Context, d *models.Document) error {
	r.docs[d.ID.String()] = d
	return nil
}

func (r *fakeDocumentsRepo) Update(_ context.Context, d *models.Document) error {
	r.updated = append(r.updated, d)
	r.docs[d.ID.String()] = d
	return nil
}

func (r *fakeDocumentsRepo) GetByID(_ context.Context, id string) (*models.Document, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	doc, ok := r.docs[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return doc, nil
}

func (r *fakeDocumentsRepo) GetByStatus(_ context.Context, status models.DocumentStatus) ([]*models.Document, error) {
	var out []*models.Document
	for _, d := range r.docs {
		if d.Status == status {
			out = append(out, d)
		}
	}
	return out, nil
}

func (r *fakeDocumentsRepo) GetByUserID(_ context.Context, userID string) ([]*models.Document, error) {
	var out []*models.Document
	for _, d := range r.docs {
		if d.UserID.String() == userID {
			out = append(out, d)
		}
	}
	return out, nil
}

func (r *fakeDocumentsRepo) DeleteInTx(_ context.Context, _ bun.Tx, id string) error {
	r.deletedIDs = append(r.deletedIDs, id)
	delete(r.docs, id)
	return nil
}

type fakeDocumentContentRepo struct {
	contents  map[string]*models.DocumentContent
	getErr    error
	upsertErr error
	upserts   []*models.DocumentContent
}

func newFakeDocumentContentRepo() *fakeDocumentContentRepo {
	return &fakeDocumentContentRepo{contents: map[string]*models.DocumentContent{}}
}

func (r *fakeDocumentContentRepo) Upsert(_ context.Context, c *models.DocumentContent) error {
	if r.upsertErr != nil {
		return r.upsertErr
	}
	r.upserts = append(r.upserts, c)
	r.contents[c.DocumentID.String()] = c
	return nil
}

func (r *fakeDocumentContentRepo) GetByDocumentID(_ context.Context, id string) (*models.DocumentContent, error) {
	if r.getErr != nil {
		return nil, r.getErr
	}
	c, ok := r.contents[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return c, nil
}

func (r *fakeDocumentContentRepo) DeleteInTx(_ context.Context, _ bun.Tx, id string) error {
	delete(r.contents, id)
	return nil
}

type fakeCitationRepo struct {
	batches   [][]*models.SourceCitation
	createErr error
	traces    []string
	traceErr  error
}

func (r *fakeCitationRepo) CreateBatch(_ context.Context, s []*models.SourceCitation) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.batches = append(r.batches, s)
	return nil
}

func (r *fakeCitationRepo) GetByMessageID(_ context.Context, messageID string) ([]*models.SourceCitation, error) {
	for _, batch := range r.batches {
		if len(batch) > 0 && batch[0].MessageID.String() == messageID {
			return batch, nil
		}
	}
	return nil, nil
}

func (r *fakeCitationRepo) GetDocumentUsageStats(_ context.Context) ([]map[string]interface{}, error) {
	return nil, errors.New("not used in these tests")
}

func (r *fakeCitationRepo) SetAssistantTrace(_ context.Context, messageID string, trace []byte) error {
	if r.traceErr != nil {
		return r.traceErr
	}
	r.traces = append(r.traces, string(trace))
	return nil
}

// last returns the most recently created batch.
func (r *fakeCitationRepo) last() []*models.SourceCitation {
	if len(r.batches) == 0 {
		return nil
	}
	return r.batches[len(r.batches)-1]
}

func mustUUID(s string) uuid.UUID {
	return uuid.MustParse(s)
}

type fakeChatSessionRepo struct {
	sessions map[string]*models.ChatSession
	updated  []*models.ChatSession
}

func newFakeChatSessionRepo(sessions ...*models.ChatSession) *fakeChatSessionRepo {
	r := &fakeChatSessionRepo{sessions: map[string]*models.ChatSession{}}
	for _, s := range sessions {
		r.sessions[s.ID.String()] = s
	}
	return r
}

func (r *fakeChatSessionRepo) Create(_ context.Context, s *models.ChatSession) error {
	r.sessions[s.ID.String()] = s
	return nil
}

func (r *fakeChatSessionRepo) GetByID(_ context.Context, id string) (*models.ChatSession, error) {
	s, ok := r.sessions[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return s, nil
}

func (r *fakeChatSessionRepo) Update(_ context.Context, s *models.ChatSession) error {
	r.updated = append(r.updated, s)
	r.sessions[s.ID.String()] = s
	return nil
}

func (r *fakeChatSessionRepo) DeleteInTx(_ context.Context, _ bun.Tx, id string) error {
	delete(r.sessions, id)
	return nil
}

func (r *fakeChatSessionRepo) GetByUserID(_ context.Context, userID string) ([]*models.ChatSession, error) {
	var out []*models.ChatSession
	for _, s := range r.sessions {
		if s.UserID.String() == userID {
			out = append(out, s)
		}
	}
	return out, nil
}

type fakePublisher struct {
	published []publishedMessage
	err       error
}

type publishedMessage struct {
	key  rabbitmq_client.MessageRoutingKey
	data any
}

func (p *fakePublisher) PublishMessage(_ context.Context, key rabbitmq_client.MessageRoutingKey, data any) error {
	if p.err != nil {
		return p.err
	}
	p.published = append(p.published, publishedMessage{key: key, data: data})
	return nil
}

type fakeQuizRepo struct {
	quizzes   map[string]*models.Quiz
	createErr error
	deleted   []string
}

func newFakeQuizRepo(quizzes ...*models.Quiz) *fakeQuizRepo {
	r := &fakeQuizRepo{quizzes: map[string]*models.Quiz{}}
	for _, q := range quizzes {
		r.quizzes[q.ID.String()] = q
	}
	return r
}

func (r *fakeQuizRepo) Create(_ context.Context, quiz *models.Quiz) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.quizzes[quiz.ID.String()] = quiz
	return nil
}

func (r *fakeQuizRepo) GetByID(_ context.Context, id string) (*models.Quiz, error) {
	q, ok := r.quizzes[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return q, nil
}

func (r *fakeQuizRepo) GetByUserID(_ context.Context, userID string) ([]*models.Quiz, error) {
	var out []*models.Quiz
	for _, q := range r.quizzes {
		if q.UserID.String() == userID {
			out = append(out, q)
		}
	}
	return out, nil
}

func (r *fakeQuizRepo) UpdateStatus(_ context.Context, id string, status models.QuizStatus, errMsg string) error {
	q, ok := r.quizzes[id]
	if !ok {
		return sql.ErrNoRows
	}
	q.Status = status
	q.Error = errMsg
	return nil
}

func (r *fakeQuizRepo) Delete(_ context.Context, id string) error {
	r.deleted = append(r.deleted, id)
	delete(r.quizzes, id)
	return nil
}

type fakeQuizQuestionRepo struct {
	byQuiz map[string][]*models.QuizQuestion
}

func newFakeQuizQuestionRepo() *fakeQuizQuestionRepo {
	return &fakeQuizQuestionRepo{byQuiz: map[string][]*models.QuizQuestion{}}
}

func (r *fakeQuizQuestionRepo) CreateBatch(_ context.Context, questions []*models.QuizQuestion) error {
	for _, q := range questions {
		r.byQuiz[q.QuizID.String()] = append(r.byQuiz[q.QuizID.String()], q)
	}
	return nil
}

func (r *fakeQuizQuestionRepo) GetByQuizID(_ context.Context, quizID string) ([]*models.QuizQuestion, error) {
	return r.byQuiz[quizID], nil
}

type fakeQuizAttemptRepo struct {
	attempts []*models.QuizAttempt
}

func (r *fakeQuizAttemptRepo) Create(_ context.Context, attempt *models.QuizAttempt) error {
	r.attempts = append(r.attempts, attempt)
	return nil
}

func (r *fakeQuizAttemptRepo) GetByQuizAndUser(_ context.Context, quizID, userID string) ([]*models.QuizAttempt, error) {
	var out []*models.QuizAttempt
	for _, a := range r.attempts {
		if a.QuizID.String() == quizID && a.UserID.String() == userID {
			out = append(out, a)
		}
	}
	return out, nil
}

func (r *fakeQuizAttemptRepo) ExistsForQuizAndUser(_ context.Context, quizID, userID string) (bool, error) {
	got, _ := r.GetByQuizAndUser(context.Background(), quizID, userID)
	return len(got) > 0, nil
}

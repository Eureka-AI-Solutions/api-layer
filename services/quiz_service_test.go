package services

import (
	"context"
	"errors"
	"testing"

	"github.com/dimmig/api/clients/rabbitmq_client"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/google/uuid"
)

func readyDoc(t *testing.T, owner uuid.UUID) *models.Document {
	t.Helper()
	return &models.Document{ID: uuid.New(), UserID: owner, Name: "Book.pdf", Status: models.DocumentStatusReady}
}

func newQuizService(docs *fakeDocumentsRepo, pub *fakePublisher) (*QuizService, *fakeQuizRepo, *fakeQuizQuestionRepo, *fakeQuizAttemptRepo) {
	qr := newFakeQuizRepo()
	qqr := newFakeQuizQuestionRepo()
	qar := &fakeQuizAttemptRepo{}
	return NewQuizService(qr, qqr, qar, docs, pub), qr, qqr, qar
}

func TestCreateQuizHappyPath(t *testing.T) {
	owner := uuid.New()
	doc := readyDoc(t, owner)
	pub := &fakePublisher{}
	svc, qr, _, _ := newQuizService(newFakeDocumentsRepo(doc), pub)

	quiz, err := svc.Create(context.Background(), owner.String(), &requests.CreateQuizRequest{
		DocumentIDs:  []string{doc.ID.String()},
		NumQuestions: 5,
		Topic:        "chapter 4",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quiz.Status != models.QuizStatusGenerating {
		t.Errorf("want status generating, got %q", quiz.Status)
	}
	if quiz.Difficulty != "medium" {
		t.Errorf("want default difficulty medium, got %q", quiz.Difficulty)
	}
	if _, ok := qr.quizzes[quiz.ID.String()]; !ok {
		t.Error("quiz was not persisted")
	}
	if len(pub.published) != 1 || pub.published[0].key != rabbitmq_client.QuizRequested {
		t.Fatalf("want one quiz_requested publish, got %+v", pub.published)
	}
	ev, ok := pub.published[0].data.(rabbitmq_client.QuizRequestedEvent)
	if !ok {
		t.Fatalf("published payload is not a QuizRequestedEvent: %T", pub.published[0].data)
	}
	if ev.QuizID != quiz.ID.String() || ev.NumQuestions != 5 || ev.Topic != "chapter 4" {
		t.Errorf("event fields wrong: %+v", ev)
	}
}

func TestCreateQuizValidation(t *testing.T) {
	owner := uuid.New()
	other := uuid.New()
	readyD := readyDoc(t, owner)
	pendingD := &models.Document{ID: uuid.New(), UserID: owner, Name: "x", Status: models.DocumentStatusProcessing}
	foreignD := readyDoc(t, other)

	cases := []struct {
		name string
		req  *requests.CreateQuizRequest
		want error
	}{
		{"too few questions", &requests.CreateQuizRequest{DocumentIDs: []string{readyD.ID.String()}, NumQuestions: 2}, ErrQuizValidation},
		{"too many questions", &requests.CreateQuizRequest{DocumentIDs: []string{readyD.ID.String()}, NumQuestions: 21}, ErrQuizValidation},
		{"unknown difficulty", &requests.CreateQuizRequest{DocumentIDs: []string{readyD.ID.String()}, NumQuestions: 5, Difficulty: "brutal"}, ErrQuizValidation},
		{"no documents", &requests.CreateQuizRequest{DocumentIDs: []string{}, NumQuestions: 5}, ErrQuizValidation},
		{"missing document", &requests.CreateQuizRequest{DocumentIDs: []string{uuid.New().String()}, NumQuestions: 5}, ErrQuizDocumentNotFound},
		{"not owned", &requests.CreateQuizRequest{DocumentIDs: []string{foreignD.ID.String()}, NumQuestions: 5}, ErrQuizDocumentNotFound},
		{"not ready", &requests.CreateQuizRequest{DocumentIDs: []string{pendingD.ID.String()}, NumQuestions: 5}, ErrQuizDocumentNotReady},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			pub := &fakePublisher{}
			svc, _, _, _ := newQuizService(newFakeDocumentsRepo(readyD, pendingD, foreignD), pub)
			_, err := svc.Create(context.Background(), owner.String(), tt.req)
			if !errors.Is(err, tt.want) {
				t.Fatalf("want %v, got %v", tt.want, err)
			}
			if len(pub.published) != 0 {
				t.Error("nothing should be published on a rejected create")
			}
		})
	}
}

func seedReadyQuiz(t *testing.T, svc *QuizService, qr *fakeQuizRepo, qqr *fakeQuizQuestionRepo, owner uuid.UUID) *models.Quiz {
	t.Helper()
	quiz := &models.Quiz{ID: uuid.New(), UserID: owner, NumQuestions: 3, Difficulty: "medium", Status: models.QuizStatusReady}
	qr.quizzes[quiz.ID.String()] = quiz
	qqr.byQuiz[quiz.ID.String()] = []*models.QuizQuestion{
		{ID: uuid.New(), QuizID: quiz.ID, Position: 0, Stem: "q0", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 1},
		{ID: uuid.New(), QuizID: quiz.ID, Position: 1, Stem: "q1", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 2},
		{ID: uuid.New(), QuizID: quiz.ID, Position: 2, Stem: "q2", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 3},
	}
	return quiz
}

func TestSubmitQuizScoresAndPersists(t *testing.T) {
	owner := uuid.New()
	svc, qr, qqr, qar := newQuizService(newFakeDocumentsRepo(), &fakePublisher{})
	quiz := seedReadyQuiz(t, svc, qr, qqr, owner)

	res, err := svc.Submit(context.Background(), quiz.ID.String(), owner.String(), []int{1, 0, 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Score != 2 || res.Total != 3 {
		t.Errorf("want 2/3, got %d/%d", res.Score, res.Total)
	}
	if len(qar.attempts) != 1 || qar.attempts[0].Score != 2 {
		t.Fatalf("attempt not persisted: %+v", qar.attempts)
	}
}

func TestSubmitQuizErrors(t *testing.T) {
	owner := uuid.New()
	svc, qr, qqr, _ := newQuizService(newFakeDocumentsRepo(), &fakePublisher{})
	quiz := seedReadyQuiz(t, svc, qr, qqr, owner)

	if _, err := svc.Submit(context.Background(), quiz.ID.String(), uuid.New().String(), []int{1, 2, 3}); !errors.Is(err, ErrQuizNotFound) {
		t.Errorf("non-owner: want ErrQuizNotFound, got %v", err)
	}
	if _, err := svc.Submit(context.Background(), quiz.ID.String(), owner.String(), []int{1, 2}); !errors.Is(err, ErrQuizAnswerCount) {
		t.Errorf("wrong length: want ErrQuizAnswerCount, got %v", err)
	}
	if _, err := svc.Submit(context.Background(), uuid.New().String(), owner.String(), []int{1, 2, 3}); !errors.Is(err, ErrQuizNotFound) {
		t.Errorf("missing: want ErrQuizNotFound, got %v", err)
	}

	quiz.Status = models.QuizStatusGenerating
	if _, err := svc.Submit(context.Background(), quiz.ID.String(), owner.String(), []int{1, 2, 3}); !errors.Is(err, ErrQuizNotReady) {
		t.Errorf("generating: want ErrQuizNotReady, got %v", err)
	}
}

func TestGetQuizAttemptFlag(t *testing.T) {
	owner := uuid.New()
	svc, qr, qqr, _ := newQuizService(newFakeDocumentsRepo(), &fakePublisher{})
	quiz := seedReadyQuiz(t, svc, qr, qqr, owner)

	_, hasAttempt, err := svc.Get(context.Background(), quiz.ID.String(), owner.String())
	if err != nil || hasAttempt {
		t.Fatalf("pre-submit: want no attempt, got hasAttempt=%v err=%v", hasAttempt, err)
	}

	if _, err := svc.Submit(context.Background(), quiz.ID.String(), owner.String(), []int{1, 2, 3}); err != nil {
		t.Fatalf("submit: %v", err)
	}

	_, hasAttempt, _ = svc.Get(context.Background(), quiz.ID.String(), owner.String())
	if !hasAttempt {
		t.Error("post-submit: want hasAttempt true")
	}

	if _, _, err := svc.Get(context.Background(), quiz.ID.String(), uuid.New().String()); !errors.Is(err, ErrQuizNotFound) {
		t.Errorf("non-owner: want ErrQuizNotFound, got %v", err)
	}
}

func TestAddQuestionsFlipsToReady(t *testing.T) {
	owner := uuid.New()
	svc, qr, qqr, _ := newQuizService(newFakeDocumentsRepo(), &fakePublisher{})
	quiz := &models.Quiz{ID: uuid.New(), UserID: owner, NumQuestions: 2, Status: models.QuizStatusGenerating}
	qr.quizzes[quiz.ID.String()] = quiz

	err := svc.AddQuestions(context.Background(), quiz.ID.String(), []requests.QuizQuestionInput{
		{Stem: "s0", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 0, SourceStartChar: -1, SourceEndChar: -1},
		{Stem: "s1", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 3, SourceStartChar: -1, SourceEndChar: -1},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if qr.quizzes[quiz.ID.String()].Status != models.QuizStatusReady {
		t.Error("quiz was not flipped to ready")
	}
	got := qqr.byQuiz[quiz.ID.String()]
	if len(got) != 2 || got[0].Position != 0 || got[1].Position != 1 {
		t.Fatalf("questions not stored in order: %+v", got)
	}
}

func TestAddQuestionsValidation(t *testing.T) {
	owner := uuid.New()
	svc, qr, _, _ := newQuizService(newFakeDocumentsRepo(), &fakePublisher{})
	quiz := &models.Quiz{ID: uuid.New(), UserID: owner, Status: models.QuizStatusGenerating}
	qr.quizzes[quiz.ID.String()] = quiz

	cases := [][]requests.QuizQuestionInput{
		{{Stem: "", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 0}},
		{{Stem: "s", Options: []string{"a", "b", "c"}, CorrectIndex: 0}},
		{{Stem: "s", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 4}},
		{{Stem: "s", Options: []string{"a", "b", "c", "d"}, CorrectIndex: -1}},
	}
	for i, in := range cases {
		if err := svc.AddQuestions(context.Background(), quiz.ID.String(), in); !errors.Is(err, ErrQuizValidation) {
			t.Errorf("case %d: want ErrQuizValidation, got %v", i, err)
		}
	}

	if err := svc.AddQuestions(context.Background(), uuid.New().String(), cases[0]); !errors.Is(err, ErrQuizNotFound) {
		t.Errorf("missing quiz: want ErrQuizNotFound, got %v", err)
	}
}

func TestMarkFailed(t *testing.T) {
	owner := uuid.New()
	svc, qr, _, _ := newQuizService(newFakeDocumentsRepo(), &fakePublisher{})
	quiz := &models.Quiz{ID: uuid.New(), UserID: owner, Status: models.QuizStatusGenerating}
	qr.quizzes[quiz.ID.String()] = quiz

	if err := svc.MarkFailed(context.Background(), quiz.ID.String(), "llm exploded"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if quiz.Status != models.QuizStatusFailed || quiz.Error != "llm exploded" {
		t.Errorf("want failed/llm exploded, got %q/%q", quiz.Status, quiz.Error)
	}

	if err := svc.MarkFailed(context.Background(), uuid.New().String(), "x"); !errors.Is(err, ErrQuizNotFound) {
		t.Errorf("want ErrQuizNotFound, got %v", err)
	}
}

func TestDeleteQuizOwnerOnly(t *testing.T) {
	owner := uuid.New()
	svc, qr, _, _ := newQuizService(newFakeDocumentsRepo(), &fakePublisher{})
	quiz := &models.Quiz{ID: uuid.New(), UserID: owner, Status: models.QuizStatusReady}
	qr.quizzes[quiz.ID.String()] = quiz

	if err := svc.Delete(context.Background(), quiz.ID.String(), uuid.New().String()); !errors.Is(err, ErrQuizNotFound) {
		t.Fatalf("want ErrQuizNotFound, got %v", err)
	}
	if err := svc.Delete(context.Background(), quiz.ID.String(), owner.String()); err != nil {
		t.Fatalf("owner delete: %v", err)
	}
	if _, ok := qr.quizzes[quiz.ID.String()]; ok {
		t.Error("quiz was not deleted")
	}
}

func TestQuizOperationsHideOtherUsersAndMalformedIDs(t *testing.T) {
	owner := uuid.New()
	svc, qr, qqr, _ := newQuizService(newFakeDocumentsRepo(), &fakePublisher{})
	quiz := seedReadyQuiz(t, svc, qr, qqr, owner)
	ctx := context.Background()

	for name, tt := range map[string]struct{ id, user string }{
		"other user":  {quiz.ID.String(), uuid.NewString()},
		"nonexistent": {uuid.NewString(), owner.String()},
		"malformed":   {"not-a-uuid", owner.String()},
	} {
		if _, _, err := svc.Get(ctx, tt.id, tt.user); !errors.Is(err, ErrQuizNotFound) {
			t.Errorf("get %s: got %v", name, err)
		}
		if _, err := svc.Submit(ctx, tt.id, tt.user, []int{1, 2, 3}); !errors.Is(err, ErrQuizNotFound) {
			t.Errorf("submit %s: got %v", name, err)
		}
		if _, err := svc.Attempts(ctx, tt.id, tt.user); !errors.Is(err, ErrQuizNotFound) {
			t.Errorf("attempts %s: got %v", name, err)
		}
		if err := svc.Delete(ctx, tt.id, tt.user); !errors.Is(err, ErrQuizNotFound) {
			t.Errorf("delete %s: got %v", name, err)
		}
	}
	if len(qr.deleted) != 0 {
		t.Error("a rejected delete must not remove the quiz")
	}
}

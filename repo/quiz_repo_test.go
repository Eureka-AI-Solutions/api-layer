package repo

import (
	"context"
	"testing"
	"time"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

func clearQuiz(t *testing.T) {
	truncate(t, "quiz_attempts", "quiz_questions", "quizzes", "document_contents", "documents", "messages", "chat_sessions", "users")
}

func seedQuiz(t *testing.T, userID uuid.UUID, docIDs []uuid.UUID, status models.QuizStatus) *models.Quiz {
	t.Helper()
	now := time.Now()
	q := &models.Quiz{
		Base:         models.Base{CreatedAt: now, UpdatedAt: now},
		ID:           uuid.New(),
		UserID:       userID,
		Title:        "Chapter 4",
		DocumentIDs:  docIDs,
		NumQuestions: 3,
		Difficulty:   "medium",
		Topic:        "broker topology",
		Status:       status,
	}
	if _, err := testDB.NewInsert().Model(q).Exec(context.Background()); err != nil {
		t.Fatalf("seed quiz: %v", err)
	}
	return q
}

func TestQuizRoundTrip(t *testing.T) {
	//hello
	clearQuiz(t)
	ctx := context.Background()
	user := seedUser(t, "quiz-rt@example.com")
	doc := seedDocument(t, user.ID.String())

	r := NewQuizRepo(testDB)
	q := seedQuiz(t, user.ID, []uuid.UUID{doc.ID}, models.QuizStatusGenerating)

	got, err := r.GetByID(ctx, q.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Title != "Chapter 4" || got.NumQuestions != 3 || got.Difficulty != "medium" || got.Topic != "broker topology" {
		t.Errorf("scalar fields not preserved: %+v", got)
	}
	if len(got.DocumentIDs) != 1 || got.DocumentIDs[0] != doc.ID {
		t.Errorf("document_ids array not preserved: %v", got.DocumentIDs)
	}
	if got.Status != models.QuizStatusGenerating {
		t.Errorf("want status generating, got %q", got.Status)
	}
}

func TestQuizUpdateStatus(t *testing.T) {
	clearQuiz(t)
	ctx := context.Background()
	user := seedUser(t, "quiz-status@example.com")
	r := NewQuizRepo(testDB)
	q := seedQuiz(t, user.ID, nil, models.QuizStatusGenerating)

	if err := r.UpdateStatus(ctx, q.ID.String(), models.QuizStatusFailed, "llm timeout"); err != nil {
		t.Fatalf("update status: %v", err)
	}
	got, _ := r.GetByID(ctx, q.ID.String())
	if got.Status != models.QuizStatusFailed || got.Error != "llm timeout" {
		t.Errorf("want failed/llm timeout, got %q/%q", got.Status, got.Error)
	}
}

func TestQuizListNewestFirst(t *testing.T) {
	clearQuiz(t)
	ctx := context.Background()
	user := seedUser(t, "quiz-list@example.com")
	r := NewQuizRepo(testDB)

	older := seedQuiz(t, user.ID, nil, models.QuizStatusReady)
	if _, err := testDB.NewUpdate().Model((*models.Quiz)(nil)).
		Set("created_at = ?", time.Now().Add(-1*time.Hour)).
		Where("id = ?", older.ID).Exec(ctx); err != nil {
		t.Fatalf("backdate: %v", err)
	}
	newer := seedQuiz(t, user.ID, nil, models.QuizStatusReady)

	list, err := r.GetByUserID(ctx, user.ID.String())
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 || list[0].ID != newer.ID {
		t.Fatalf("want newest first, got %v", list)
	}
}

func TestQuizQuestionsRoundTripOrdered(t *testing.T) {
	clearQuiz(t)
	ctx := context.Background()
	user := seedUser(t, "quiz-q@example.com")
	quiz := seedQuiz(t, user.ID, nil, models.QuizStatusGenerating)

	qr := NewQuizQuestionRepo(testDB)
	now := time.Now()
	questions := []*models.QuizQuestion{
		{Base: models.Base{CreatedAt: now, UpdatedAt: now}, ID: uuid.New(), QuizID: quiz.ID, Position: 1,
			Stem: "Q2?", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 2, Explanation: "because", SourceStartChar: -1, SourceEndChar: -1},
		{Base: models.Base{CreatedAt: now, UpdatedAt: now}, ID: uuid.New(), QuizID: quiz.ID, Position: 0,
			Stem: "Q1?", Options: []string{"w", "x", "y", "z"}, CorrectIndex: 0, Explanation: "why", SourceStartChar: 10, SourceEndChar: 42},
	}
	if err := qr.CreateBatch(ctx, questions); err != nil {
		t.Fatalf("create batch: %v", err)
	}

	got, err := qr.GetByQuizID(ctx, quiz.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got) != 2 || got[0].Position != 0 || got[1].Position != 1 {
		t.Fatalf("want position-ordered, got %+v", got)
	}
	if len(got[0].Options) != 4 || got[0].Options[3] != "z" {
		t.Errorf("options array not preserved: %v", got[0].Options)
	}
	if got[1].CorrectIndex != 2 {
		t.Errorf("want correct_index 2, got %d", got[1].CorrectIndex)
	}

	viaQuiz, err := NewQuizRepo(testDB).GetByID(ctx, quiz.ID.String())
	if err != nil {
		t.Fatalf("get quiz: %v", err)
	}
	if len(viaQuiz.Questions) != 2 || viaQuiz.Questions[0].Position != 0 {
		t.Fatalf("quiz relation not ordered: %+v", viaQuiz.Questions)
	}
}

// offset 0 (the first chunk) must survive insert, bun turns a zero value into DEFAULT
func TestQuizQuestionZeroStartCharSurvivesInsert(t *testing.T) {
	clearQuiz(t)
	ctx := context.Background()
	user := seedUser(t, "quiz-zero@example.com")
	quiz := seedQuiz(t, user.ID, nil, models.QuizStatusGenerating)

	qr := NewQuizQuestionRepo(testDB)
	now := time.Now()
	questions := []*models.QuizQuestion{
		{Base: models.Base{CreatedAt: now, UpdatedAt: now}, ID: uuid.New(), QuizID: quiz.ID, Position: 0,
			Stem: "First chunk?", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 0,
			SourceStartChar: 0, SourceEndChar: 4548},
	}
	if err := qr.CreateBatch(ctx, questions); err != nil {
		t.Fatalf("create batch: %v", err)
	}

	got, err := qr.GetByQuizID(ctx, quiz.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 question, got %d", len(got))
	}
	if got[0].SourceStartChar != 0 {
		t.Errorf("want source_start_char 0, got %d", got[0].SourceStartChar)
	}
	if got[0].SourceEndChar != 4548 {
		t.Errorf("want source_end_char 4548, got %d", got[0].SourceEndChar)
	}
}

func TestQuizAttemptRoundTrip(t *testing.T) {
	clearQuiz(t)
	ctx := context.Background()
	user := seedUser(t, "quiz-attempt@example.com")
	quiz := seedQuiz(t, user.ID, nil, models.QuizStatusReady)

	ar := NewQuizAttemptRepo(testDB)
	exists, err := ar.ExistsForQuizAndUser(ctx, quiz.ID.String(), user.ID.String())
	if err != nil {
		t.Fatalf("exists: %v", err)
	}
	if exists {
		t.Fatal("no attempt should exist yet")
	}

	attempt := &models.QuizAttempt{
		Base: models.Base{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		ID:   uuid.New(), QuizID: quiz.ID, UserID: user.ID,
		Answers: []int{0, -1, 3}, Score: 1, Total: 3, SubmittedAt: time.Now(),
	}
	if err := ar.Create(ctx, attempt); err != nil {
		t.Fatalf("create attempt: %v", err)
	}

	got, err := ar.GetByQuizAndUser(ctx, quiz.ID.String(), user.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got) != 1 || got[0].Score != 1 || got[0].Total != 3 {
		t.Fatalf("attempt not preserved: %+v", got)
	}
	if len(got[0].Answers) != 3 || got[0].Answers[1] != -1 {
		t.Errorf("answers array not preserved: %v", got[0].Answers)
	}

	exists, _ = ar.ExistsForQuizAndUser(ctx, quiz.ID.String(), user.ID.String())
	if !exists {
		t.Fatal("attempt should exist now")
	}
}

func TestDeleteQuizCascadesQuestionsAndAttempts(t *testing.T) {
	clearQuiz(t)
	ctx := context.Background()
	user := seedUser(t, "quiz-cascade@example.com")
	quiz := seedQuiz(t, user.ID, nil, models.QuizStatusReady)

	now := time.Now()
	_ = NewQuizQuestionRepo(testDB).CreateBatch(ctx, []*models.QuizQuestion{
		{Base: models.Base{CreatedAt: now, UpdatedAt: now}, ID: uuid.New(), QuizID: quiz.ID, Position: 0,
			Stem: "Q?", Options: []string{"a", "b", "c", "d"}, CorrectIndex: 1, SourceStartChar: -1, SourceEndChar: -1},
	})
	_ = NewQuizAttemptRepo(testDB).Create(ctx, &models.QuizAttempt{
		Base: models.Base{CreatedAt: now, UpdatedAt: now}, ID: uuid.New(), QuizID: quiz.ID, UserID: user.ID,
		Answers: []int{1}, Score: 1, Total: 1, SubmittedAt: now,
	})

	if err := NewQuizRepo(testDB).Delete(ctx, quiz.ID.String()); err != nil {
		t.Fatalf("delete quiz: %v", err)
	}

	qCount, _ := testDB.NewSelect().Model((*models.QuizQuestion)(nil)).Where("quiz_id = ?", quiz.ID).Count(ctx)
	aCount, _ := testDB.NewSelect().Model((*models.QuizAttempt)(nil)).Where("quiz_id = ?", quiz.ID).Count(ctx)
	if qCount != 0 || aCount != 0 {
		t.Fatalf("cascade failed: %d questions, %d attempts remain", qCount, aCount)
	}
}

func TestDeleteUserCascadesQuizzes(t *testing.T) {
	clearQuiz(t)
	ctx := context.Background()
	user := seedUser(t, "quiz-user-cascade@example.com")
	quiz := seedQuiz(t, user.ID, nil, models.QuizStatusReady)
	_ = NewQuizAttemptRepo(testDB).Create(ctx, &models.QuizAttempt{
		Base: models.Base{CreatedAt: time.Now(), UpdatedAt: time.Now()}, ID: uuid.New(), QuizID: quiz.ID, UserID: user.ID,
		Answers: []int{0}, Score: 0, Total: 1, SubmittedAt: time.Now(),
	})

	if _, err := testDB.NewDelete().Model((*models.User)(nil)).Where("id = ?", user.ID).Exec(ctx); err != nil {
		t.Fatalf("delete user: %v", err)
	}

	count, _ := testDB.NewSelect().Model((*models.Quiz)(nil)).Where("user_id = ?", user.ID).Count(ctx)
	if count != 0 {
		t.Fatalf("deleting the user left %d quizzes", count)
	}
}

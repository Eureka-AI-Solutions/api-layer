package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dimmig/api/clients/rabbitmq_client"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/google/uuid"
)

var (
	ErrQuizNotFound          = errors.New("quiz not found")
	ErrQuizForbidden         = errors.New("quiz does not belong to user")
	ErrQuizNotReady          = errors.New("quiz is not ready")
	ErrQuizAnswerCount       = errors.New("answer count does not match question count")
	ErrQuizValidation        = errors.New("invalid quiz payload")
	ErrQuizDocumentNotFound  = errors.New("source document not found")
	ErrQuizDocumentForbidden = errors.New("source document does not belong to user")
	ErrQuizDocumentNotReady  = errors.New("source document is not ready")
)

type messagePublisher interface {
	PublishMessage(ctx context.Context, routingKey rabbitmq_client.MessageRoutingKey, data any) error
}

type QuizService struct {
	quizRepo         repo_interfaces.QuizInterface
	quizQuestionRepo repo_interfaces.QuizQuestionInterface
	quizAttemptRepo  repo_interfaces.QuizAttemptInterface
	documentsRepo    repo_interfaces.DocumentsInterface
	publisher        messagePublisher
}

func NewQuizService(
	quizRepo repo_interfaces.QuizInterface,
	quizQuestionRepo repo_interfaces.QuizQuestionInterface,
	quizAttemptRepo repo_interfaces.QuizAttemptInterface,
	documentsRepo repo_interfaces.DocumentsInterface,
	publisher messagePublisher,
) *QuizService {
	return &QuizService{
		quizRepo:         quizRepo,
		quizQuestionRepo: quizQuestionRepo,
		quizAttemptRepo:  quizAttemptRepo,
		documentsRepo:    documentsRepo,
		publisher:        publisher,
	}
}

func (s *QuizService) Create(ctx context.Context, userID string, req *requests.CreateQuizRequest) (*models.Quiz, error) {
	if req.NumQuestions < 3 || req.NumQuestions > 20 {
		return nil, ErrQuizValidation
	}

	difficulty := req.Difficulty
	if difficulty == "" {
		difficulty = string(models.QuizDifficultyMedium)
	}
	switch models.QuizDifficulty(difficulty) {
	case models.QuizDifficultyEasy, models.QuizDifficultyMedium, models.QuizDifficultyHard:
	default:
		return nil, ErrQuizValidation
	}

	if len(req.DocumentIDs) == 0 {
		return nil, ErrQuizValidation
	}

	docIDs := make([]uuid.UUID, 0, len(req.DocumentIDs))
	title := ""
	for _, raw := range req.DocumentIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			return nil, ErrQuizValidation
		}

		doc, err := s.documentsRepo.GetByID(ctx, id.String())
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrQuizDocumentNotFound
			}
			return nil, err
		}
		if doc.UserID.String() != userID {
			return nil, ErrQuizDocumentForbidden
		}
		if doc.Status != models.DocumentStatusReady {
			return nil, ErrQuizDocumentNotReady
		}

		docIDs = append(docIDs, id)
		if title == "" {
			title = doc.Name
		}
	}

	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrQuizValidation
	}

	quiz := &models.Quiz{
		ID:           uuid.New(),
		UserID:       uid,
		Title:        title,
		DocumentIDs:  docIDs,
		NumQuestions: req.NumQuestions,
		Difficulty:   difficulty,
		Topic:        req.Topic,
		Status:       models.QuizStatusGenerating,
	}
	if err := s.quizRepo.Create(ctx, quiz); err != nil {
		return nil, err
	}

	event := rabbitmq_client.QuizRequestedEvent{
		BaseEvent:    rabbitmq_client.BaseEvent{EventType: rabbitmq_client.QuizRequested},
		QuizID:       quiz.ID.String(),
		UserID:       userID,
		DocumentIDs:  req.DocumentIDs,
		NumQuestions: req.NumQuestions,
		Difficulty:   difficulty,
		Topic:        req.Topic,
	}
	if err := s.publisher.PublishMessage(ctx, rabbitmq_client.QuizRequested, event); err != nil {
		_ = s.quizRepo.UpdateStatus(ctx, quiz.ID.String(), models.QuizStatusFailed, "failed to enqueue generation")
		return nil, err
	}

	return quiz, nil
}

func (s *QuizService) List(ctx context.Context, userID string) ([]*models.Quiz, error) {
	return s.quizRepo.GetByUserID(ctx, userID)
}

func (s *QuizService) Get(ctx context.Context, quizID, userID string) (*models.Quiz, bool, error) {
	quiz, err := s.getOwned(ctx, quizID, userID)
	if err != nil {
		return nil, false, err
	}

	hasAttempt, err := s.quizAttemptRepo.ExistsForQuizAndUser(ctx, quizID, userID)
	if err != nil {
		return nil, false, err
	}
	return quiz, hasAttempt, nil
}

func (s *QuizService) Submit(ctx context.Context, quizID, userID string, answers []int) (*responses.QuizSubmitResult, error) {
	quiz, err := s.getOwned(ctx, quizID, userID)
	if err != nil {
		return nil, err
	}
	if quiz.Status != models.QuizStatusReady {
		return nil, ErrQuizNotReady
	}

	questions, err := s.quizQuestionRepo.GetByQuizID(ctx, quizID)
	if err != nil {
		return nil, err
	}
	if len(answers) != len(questions) {
		return nil, ErrQuizAnswerCount
	}

	score, results := GradeQuiz(questions, answers)

	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrQuizValidation
	}
	attempt := &models.QuizAttempt{
		ID:      uuid.New(),
		QuizID:  quiz.ID,
		UserID:  uid,
		Answers: answers,
		Score:   score,
		Total:   len(questions),
	}
	if err := s.quizAttemptRepo.Create(ctx, attempt); err != nil {
		return nil, err
	}

	return &responses.QuizSubmitResult{Score: score, Total: len(questions), Results: results}, nil
}

func (s *QuizService) Attempts(ctx context.Context, quizID, userID string) ([]*models.QuizAttempt, error) {
	if _, err := s.getOwned(ctx, quizID, userID); err != nil {
		return nil, err
	}
	return s.quizAttemptRepo.GetByQuizAndUser(ctx, quizID, userID)
}

func (s *QuizService) Delete(ctx context.Context, quizID, userID string) error {
	if _, err := s.getOwned(ctx, quizID, userID); err != nil {
		return err
	}
	return s.quizRepo.Delete(ctx, quizID)
}

// AddQuestions applies a successful generation callback: validate, insert in
// array order, flip the quiz to ready.
func (s *QuizService) AddQuestions(ctx context.Context, quizID string, inputs []requests.QuizQuestionInput) error {
	quiz, err := s.quizRepo.GetByID(ctx, quizID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrQuizNotFound
		}
		return err
	}

	if len(inputs) == 0 {
		return ErrQuizValidation
	}

	questions := make([]*models.QuizQuestion, len(inputs))
	for i, in := range inputs {
		if in.Stem == "" || len(in.Options) != 4 || in.CorrectIndex < 0 || in.CorrectIndex > 3 {
			return ErrQuizValidation
		}

		var sourceDoc uuid.UUID
		if in.SourceDocumentID != "" {
			parsed, err := uuid.Parse(in.SourceDocumentID)
			if err != nil {
				return ErrQuizValidation
			}
			sourceDoc = parsed
		}

		questions[i] = &models.QuizQuestion{
			ID:               uuid.New(),
			QuizID:           quiz.ID,
			Position:         i,
			Stem:             in.Stem,
			Options:          in.Options,
			CorrectIndex:     in.CorrectIndex,
			Explanation:      in.Explanation,
			SourceDocumentID: sourceDoc,
			SourceChunkID:    in.SourceChunkID,
			SourceStartChar:  in.SourceStartChar,
			SourceEndChar:    in.SourceEndChar,
		}
	}

	if err := s.quizQuestionRepo.CreateBatch(ctx, questions); err != nil {
		return err
	}
	return s.quizRepo.UpdateStatus(ctx, quizID, models.QuizStatusReady, "")
}

func (s *QuizService) MarkFailed(ctx context.Context, quizID, reason string) error {
	if _, err := s.quizRepo.GetByID(ctx, quizID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrQuizNotFound
		}
		return err
	}
	return s.quizRepo.UpdateStatus(ctx, quizID, models.QuizStatusFailed, reason)
}

func (s *QuizService) getOwned(ctx context.Context, quizID, userID string) (*models.Quiz, error) {
	quiz, err := s.quizRepo.GetByID(ctx, quizID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrQuizNotFound
		}
		return nil, err
	}
	if quiz.UserID.String() != userID {
		return nil, ErrQuizForbidden
	}
	return quiz, nil
}

func uuidOrEmpty(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

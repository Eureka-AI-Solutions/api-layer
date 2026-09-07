package repo

import (
	"context"

	"github.com/dimmig/api/models"
	"github.com/uptrace/bun"
)

type QuizRepo struct {
	db *bun.DB
}

func NewQuizRepo(db *bun.DB) *QuizRepo {
	return &QuizRepo{db: db}
}

func (r *QuizRepo) Create(ctx context.Context, quiz *models.Quiz) error {
	_, err := r.db.NewInsert().Model(quiz).Exec(ctx)
	return err
}

func (r *QuizRepo) GetByID(ctx context.Context, id string) (*models.Quiz, error) {
	var quiz models.Quiz
	err := r.db.NewSelect().
		Model(&quiz).
		Where("id = ?", id).
		Relation("Questions", func(sq *bun.SelectQuery) *bun.SelectQuery {
			return sq.Order("position ASC")
		}).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return &quiz, nil
}

func (r *QuizRepo) GetByUserID(ctx context.Context, userID string) ([]*models.Quiz, error) {
	var quizzes []*models.Quiz
	err := r.db.NewSelect().
		Model(&quizzes).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return quizzes, nil
}

func (r *QuizRepo) UpdateStatus(ctx context.Context, id string, status models.QuizStatus, errMsg string) error {
	_, err := r.db.NewUpdate().
		Model((*models.Quiz)(nil)).
		Set("status = ?", status).
		Set("error = ?", errMsg).
		Set("updated_at = current_timestamp").
		Where("id = ?", id).
		Exec(ctx)
	return err
}

func (r *QuizRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.NewDelete().
		Model((*models.Quiz)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

type QuizQuestionRepo struct {
	db *bun.DB
}

func NewQuizQuestionRepo(db *bun.DB) *QuizQuestionRepo {
	return &QuizQuestionRepo{db: db}
}

func (r *QuizQuestionRepo) CreateBatch(ctx context.Context, questions []*models.QuizQuestion) error {
	if len(questions) == 0 {
		return nil
	}
	_, err := r.db.NewInsert().Model(&questions).Exec(ctx)
	return err
}

func (r *QuizQuestionRepo) GetByQuizID(ctx context.Context, quizID string) ([]*models.QuizQuestion, error) {
	var questions []*models.QuizQuestion
	err := r.db.NewSelect().
		Model(&questions).
		Where("quiz_id = ?", quizID).
		Order("position ASC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return questions, nil
}

type QuizAttemptRepo struct {
	db *bun.DB
}

func NewQuizAttemptRepo(db *bun.DB) *QuizAttemptRepo {
	return &QuizAttemptRepo{db: db}
}

func (r *QuizAttemptRepo) Create(ctx context.Context, attempt *models.QuizAttempt) error {
	_, err := r.db.NewInsert().Model(attempt).Exec(ctx)
	return err
}

func (r *QuizAttemptRepo) GetByQuizAndUser(ctx context.Context, quizID, userID string) ([]*models.QuizAttempt, error) {
	var attempts []*models.QuizAttempt
	err := r.db.NewSelect().
		Model(&attempts).
		Where("quiz_id = ?", quizID).
		Where("user_id = ?", userID).
		Order("submitted_at DESC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return attempts, nil
}

func (r *QuizAttemptRepo) ExistsForQuizAndUser(ctx context.Context, quizID, userID string) (bool, error) {
	return r.db.NewSelect().
		Model((*models.QuizAttempt)(nil)).
		Where("quiz_id = ?", quizID).
		Where("user_id = ?", userID).
		Exists(ctx)
}

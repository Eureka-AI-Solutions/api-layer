package repo_interfaces

import (
	"context"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type UserInterface interface {
	CreateUser(ctx context.Context, user *models.User) error
	UpdateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
}

type DocumentsInterface interface {
	Create(ctx context.Context, document *models.Document) error
	Update(ctx context.Context, document *models.Document) error
	GetByID(ctx context.Context, id string) (*models.Document, error)
	GetByUserID(ctx context.Context, userID string) ([]*models.Document, error)
	GetByStatus(ctx context.Context, status models.DocumentStatus) ([]*models.Document, error)
	DeleteInTx(ctx context.Context, tx bun.Tx, id string) error
}

type DocumentContentInterface interface {
	Upsert(ctx context.Context, content *models.DocumentContent) error
	GetByDocumentID(ctx context.Context, documentID string) (*models.DocumentContent, error)
	DeleteInTx(ctx context.Context, tx bun.Tx, documentID string) error
}

type ChatSessionInterface interface {
	Create(ctx context.Context, chat *models.ChatSession) error
	GetByID(ctx context.Context, id string) (*models.ChatSession, error)
	Update(ctx context.Context, chat *models.ChatSession) error
	DeleteInTx(ctx context.Context, tx bun.Tx, id string) error
	GetByUserID(ctx context.Context, userID string, opts models.ChatSessionListOptions) ([]*models.ChatSession, error)
}

type ChatMessageInterface interface {
	CreateInTx(ctx context.Context, tx bun.Tx, chatMessage *models.Message) error
	GetByChatSessionID(ctx context.Context, chatSessionID string) ([]*models.Message, error)
	DeleteByChatSessionIDInTx(ctx context.Context, tx bun.Tx, chatSessionID string) error
}

type SourceCitationInterface interface {
	CreateBatch(ctx context.Context, sources []*models.SourceCitation) error
	GetByMessageID(ctx context.Context, messageID string) ([]*models.SourceCitation, error)
	GetDocumentUsageStats(ctx context.Context) ([]map[string]interface{}, error)
	SetAssistantTrace(ctx context.Context, messageID string, trace []byte) error
}

type MessageDocumentRelInterface interface {
	CreateInTx(ctx context.Context, tx bun.Tx, rels []*models.MessageDocumentRel) error
	DeleteBySessionIdInTx(ctx context.Context, tx bun.Tx, sessionId string) error
	DeleteByDocumentIdInTx(ctx context.Context, tx bun.Tx, documentId string) error
}

type QuizInterface interface {
	Create(ctx context.Context, quiz *models.Quiz) error
	GetByID(ctx context.Context, id string) (*models.Quiz, error)
	GetByUserID(ctx context.Context, userID string) ([]*models.Quiz, error)
	UpdateStatus(ctx context.Context, id string, status models.QuizStatus, errMsg string) error
	Delete(ctx context.Context, id string) error
}

type QuizQuestionInterface interface {
	CreateBatch(ctx context.Context, questions []*models.QuizQuestion) error
	GetByQuizID(ctx context.Context, quizID string) ([]*models.QuizQuestion, error)
}

type QuizAttemptInterface interface {
	Create(ctx context.Context, attempt *models.QuizAttempt) error
	GetByQuizAndUser(ctx context.Context, quizID, userID string) ([]*models.QuizAttempt, error)
	ExistsForQuizAndUser(ctx context.Context, quizID, userID string) (bool, error)
}

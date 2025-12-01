package repo_interfaces

import (
	"context"
	"github.com/dimmig/api/models"
	"github.com/google/uuid"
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
	Delete(ctx context.Context, id string) error
}

type ProcessedDocumentsInterface interface {
	Create(ctx context.Context, processedDocument *models.ProcessedDocument) error
	Get(ctx context.Context, documentID, sessionID string) ([]*models.ProcessedDocument, error)
}

type ChatSessionInterface interface {
	Create(ctx context.Context, chat *models.ChatSession) error
	GetByID(ctx context.Context, id string) (*models.ChatSession, error)
	Update(ctx context.Context, chat *models.ChatSession) error
	Delete(ctx context.Context, id string) error
	GetByUserID(ctx context.Context, userID string) ([]*models.ChatSession, error)
}

type ChatMessageInterface interface {
	Create(ctx context.Context, chatMessage *models.Message) error
	GetByChatSessionID(ctx context.Context, chatSessionID string) ([]*models.Message, error)
	DeleteByChatSessionID(ctx context.Context, chatSessionID string) error
}

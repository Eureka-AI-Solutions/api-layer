package service_interfaces

import (
	"context"
	"mime/multipart"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthInterface interface {
	Login(ctx context.Context, req *requests.LoginRequest) (*responses.LoginResponse, error)
	GoogleLogin(ctx context.Context, req *requests.GoogleLoginRequest) (*responses.LoginResponse, error)
	SignUp(ctx context.Context, req *requests.SignUpRequest) (*responses.LoginResponse, error)
	SendVerificationEmail(req *requests.SignUpRequest) error
	Refresh(ctx context.Context, refreshToken string) (*responses.LoginResponse, error)
	ResetPassword(ctx context.Context, req *requests.ResetPasswordRequest) error
	ValidateToken(tokenString string) (*jwt.Token, error)
	SendResetPasswordEmail(email, fullName string) error
}

type Attachment struct {
	Filename    string
	Content     []byte
	ContentType string
}

type EmailServiceInterface interface {
	SendEmail(to, subject, htmlBody string) error
	SendEmailWithAttachment(to, subject, htmlBody string, attach Attachment) error
}

type UserServiceInterface interface {
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
}

type DocumentServiceInterface interface {
	UploadDocument(ctx context.Context, formData *multipart.FileHeader, userID uuid.UUID) error
	UpdateDocument(ctx context.Context, id string, userID uuid.UUID, req *requests.UpdateDocumentRequest) error
	UpdateDocumentStatus(ctx context.Context, id string, status models.DocumentStatus, progress int) error
	DeleteDocument(ctx context.Context, documentID string, userID uuid.UUID) error
	TriggerDocumentProcessing(ctx context.Context, documentID string, userID uuid.UUID) error
	GetDocumentsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Document, error)
	GetDocumentsByStatus(ctx context.Context, status models.DocumentStatus) ([]*models.Document, error)
	GetDocumentSignedURL(ctx context.Context, documentID string, userID uuid.UUID) (*string, error)
	GetDocumentDetails(ctx context.Context, documentID string) (*models.Document, error)
	GetOwnedDocumentDetails(ctx context.Context, documentID string, userID uuid.UUID) (*models.Document, error)
	SaveDocumentContent(ctx context.Context, documentID string, content string) error
	GetDocumentContent(ctx context.Context, documentID string, userID uuid.UUID) (*responses.DocumentContentResponse, error)
}

type ChatSessionServiceInterface interface {
	CreateChatSession(ctx context.Context, req *requests.CreateChatSessionRequest) error
	GetChatSession(ctx context.Context, id string) (*models.ChatSession, error)
	GetOwnedChatSession(ctx context.Context, id, userID string) (*models.ChatSession, error)
	DeleteChatSessionAndMessages(ctx context.Context, id, userID string) error
	ListChatSessionsByUserID(ctx context.Context, userID string, opts models.ChatSessionListOptions) ([]*models.ChatSession, error)
	UpdateChatSessionTitle(ctx context.Context, id string, title string) error
	SetSocraticMode(ctx context.Context, id, userID string, socratic bool) error
}

type ChatMessageServiceInterface interface {
	CreateChatMessage(ctx context.Context, chatMessage *requests.AddChatMessageRequest) (*responses.AddChatMessageResponse, error)
	CreateUserChatMessage(ctx context.Context, userID string, chatMessage *requests.AddChatMessageRequest) (*responses.AddChatMessageResponse, error)
	GetMessagesByChatSessionID(ctx context.Context, chatSessionID, userID string) ([]*models.Message, error)
	FormatMessagesForAI(messages []*models.Message) ([]responses.FormattedMessage, error)
}

type SourceCitationServiceInterface interface {
	CreateCitations(ctx context.Context, req *requests.CreateCitationsRequest) error
	GetByMessageID(ctx context.Context, messageID string) ([]*models.SourceCitation, error)
}

type QuizServiceInterface interface {
	Create(ctx context.Context, userID string, req *requests.CreateQuizRequest) (*models.Quiz, error)
	List(ctx context.Context, userID string) ([]*models.Quiz, error)
	Get(ctx context.Context, quizID, userID string) (*models.Quiz, bool, error)
	Submit(ctx context.Context, quizID, userID string, answers []int) (*responses.QuizSubmitResult, error)
	Attempts(ctx context.Context, quizID, userID string) ([]*models.QuizAttempt, error)
	Delete(ctx context.Context, quizID, userID string) error
	AddQuestions(ctx context.Context, quizID string, inputs []requests.QuizQuestionInput) error
	MarkFailed(ctx context.Context, quizID, reason string) error
}

type QuizExportServiceInterface interface {
	RenderPDF(ctx context.Context, quizID, callerID, variant string) ([]byte, string, error)
	EmailPDF(ctx context.Context, quizID, callerID, variant, message string, recipients []string) (int, error)
}

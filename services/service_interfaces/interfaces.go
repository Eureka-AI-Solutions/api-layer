package service_interfaces

import (
	"context"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"mime/multipart"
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

type EmailServiceInterface interface {
	SendEmail(to, subject, htmlBody string) error
}

type UserServiceInterface interface {
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error)
}

type DocumentServiceInterface interface {
	UploadDocument(ctx context.Context, formData *multipart.FileHeader, userID uuid.UUID) error
	UpdateDocument(ctx context.Context, id string, req *requests.UpdateDocumentRequest) error
	DeleteDocument(ctx context.Context, documentID string) error
	GetDocumentsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Document, error)
	GetDocumentSignedURL(ctx context.Context, documentID string) (*string, error)
	GetDocumentDetails(ctx context.Context, documentID string) (*models.Document, error)
}

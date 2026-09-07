package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

var (
	ErrChatSessionNotFound  = errors.New("chat session not found")
	ErrChatSessionForbidden = errors.New("chat session does not belong to user")
)

type ChatSessionService struct {
	db                     *bun.DB
	chatSessionRepo        repo_interfaces.ChatSessionInterface
	chatMessageRepo        repo_interfaces.ChatMessageInterface
	messageDocumentRelRepo repo_interfaces.MessageDocumentRelInterface
}

func NewChatSessionService(
	db *bun.DB,
	chatSessionRepo repo_interfaces.ChatSessionInterface,
	chatMessageRepo repo_interfaces.ChatMessageInterface,
	messageDocumentRelRepo repo_interfaces.MessageDocumentRelInterface,
) *ChatSessionService {
	return &ChatSessionService{
		db:                     db,
		chatSessionRepo:        chatSessionRepo,
		chatMessageRepo:        chatMessageRepo,
		messageDocumentRelRepo: messageDocumentRelRepo,
	}
}

func (s *ChatSessionService) CreateChatSession(ctx context.Context, req *requests.CreateChatSessionRequest) error {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return err
	}

	chatSession := &models.ChatSession{
		ID:           uuid.New(),
		UserID:       userID,
		Title:        req.Title,
		SocraticMode: req.SocraticMode,
	}

	return s.chatSessionRepo.Create(ctx, chatSession)
}

// SetSocraticMode toggles Socratic answering for a session; owner-only.
func (s *ChatSessionService) SetSocraticMode(ctx context.Context, id, userID string, socratic bool) error {
	chatSession, err := s.chatSessionRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrChatSessionNotFound
		}
		return err
	}

	if chatSession.UserID.String() != userID {
		return ErrChatSessionForbidden
	}

	chatSession.SocraticMode = socratic
	return s.chatSessionRepo.Update(ctx, chatSession)
}

func (s *ChatSessionService) GetChatSession(ctx context.Context, id string) (*models.ChatSession, error) {
	return s.chatSessionRepo.GetByID(ctx, id)
}

func (s *ChatSessionService) DeleteChatSessionAndMessages(ctx context.Context, id string) error {
	return s.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		err := s.chatSessionRepo.DeleteInTx(ctx, tx, id)
		if err != nil {
			return err
		}

		err = s.chatMessageRepo.DeleteByChatSessionIDInTx(ctx, tx, id)
		if err != nil {
			return err
		}

		return s.messageDocumentRelRepo.DeleteBySessionIdInTx(ctx, tx, id)
	})
}

func (s *ChatSessionService) ListChatSessionsByUserID(ctx context.Context, userID string) ([]*models.ChatSession, error) {
	return s.chatSessionRepo.GetByUserID(ctx, userID)
}

func (s *ChatSessionService) UpdateChatSessionTitle(ctx context.Context, id string, title string) error {
	chatSession, err := s.chatSessionRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	chatSession.Title = title
	return s.chatSessionRepo.Update(ctx, chatSession)
}

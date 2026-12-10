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

// ErrChatSessionNotFound covers both a missing session and one owned by someone else, so ids cannot be enumerated.
var ErrChatSessionNotFound = errors.New("chat session not found")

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
	chatSession, err := loadOwnedSession(ctx, s.chatSessionRepo, id, userID)
	if err != nil {
		return err
	}

	chatSession.SocraticMode = socratic
	return s.chatSessionRepo.Update(ctx, chatSession)
}

func (s *ChatSessionService) GetChatSession(ctx context.Context, id string) (*models.ChatSession, error) {
	return s.chatSessionRepo.GetByID(ctx, id)
}

func (s *ChatSessionService) GetOwnedChatSession(ctx context.Context, id, userID string) (*models.ChatSession, error) {
	return loadOwnedSession(ctx, s.chatSessionRepo, id, userID)
}

func (s *ChatSessionService) DeleteChatSessionAndMessages(ctx context.Context, id, userID string) error {
	if _, err := loadOwnedSession(ctx, s.chatSessionRepo, id, userID); err != nil {
		return err
	}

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

func (s *ChatSessionService) ListChatSessionsByUserID(ctx context.Context, userID string, opts models.ChatSessionListOptions) ([]*models.ChatSession, error) {
	return s.chatSessionRepo.GetByUserID(ctx, userID, opts)
}

func (s *ChatSessionService) UpdateChatSessionTitle(ctx context.Context, id string, title string) error {
	chatSession, err := s.chatSessionRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	chatSession.Title = title
	return s.chatSessionRepo.Update(ctx, chatSession)
}

func loadOwnedSession(ctx context.Context, repo repo_interfaces.ChatSessionInterface, id, userID string) (*models.ChatSession, error) {
	sessionID, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrChatSessionNotFound
	}

	session, err := repo.GetByID(ctx, sessionID.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrChatSessionNotFound
		}
		return nil, err
	}
	if session.UserID.String() != userID {
		return nil, ErrChatSessionNotFound
	}
	return session, nil
}

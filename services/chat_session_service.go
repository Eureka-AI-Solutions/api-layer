package services

import (
	"context"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/google/uuid"
)

type ChatSessionService struct {
	chatSessionRepo repo_interfaces.ChatSessionInterface
	chatMessageRepo repo_interfaces.ChatMessageInterface
}

func NewChatSessionService(
	chatSessionRepo repo_interfaces.ChatSessionInterface,
	chatMessageRepo repo_interfaces.ChatMessageInterface,
) *ChatSessionService {
	return &ChatSessionService{
		chatSessionRepo: chatSessionRepo,
		chatMessageRepo: chatMessageRepo,
	}
}

func (s *ChatSessionService) CreateChatSession(ctx context.Context, req *requests.CreateChatSessionRequest) error {
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		return err
	}

	chatSession := &models.ChatSession{
		ID:     uuid.New(),
		UserID: userID,
		Title:  req.Title,
	}

	return s.chatSessionRepo.Create(ctx, chatSession)
}

func (s *ChatSessionService) GetChatSession(ctx context.Context, id string) (*models.ChatSession, error) {
	return s.chatSessionRepo.GetByID(ctx, id)
}

func (s *ChatSessionService) DeleteChatSessionAndMessages(ctx context.Context, id string) error {
	err := s.chatSessionRepo.Delete(ctx, id)
	if err != nil {
		return nil
	}

	return s.chatMessageRepo.DeleteByChatSessionID(ctx, id)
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

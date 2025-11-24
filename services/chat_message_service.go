package services

import (
	"context"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/google/uuid"
)

type ChatMessageService struct {
	chatMessageRepo repo_interfaces.ChatMessageInterface
	chatSessionRepo repo_interfaces.ChatSessionInterface
}

func NewChatMessageService(chatMessageRepo repo_interfaces.ChatMessageInterface, chatSessionRepo repo_interfaces.ChatSessionInterface) *ChatMessageService {
	return &ChatMessageService{chatMessageRepo: chatMessageRepo, chatSessionRepo: chatSessionRepo}
}

func (s *ChatMessageService) CreateChatMessage(ctx context.Context, chatMessage *requests.AddChatMessageRequest) (*responses.AddChatMessageResponse, error) {
	if chatMessage.SessionID == "" {
		// assume new chat started
		userID, err := uuid.Parse(chatMessage.UserID)
		if err != nil {
			return nil, err
		}
		chatSession := &models.ChatSession{
			ID:     uuid.New(),
			UserID: userID,
			Title:  "New Chat",
		}
		err = s.chatSessionRepo.Create(ctx, chatSession)
		if err != nil {
			return nil, err
		}
		chatMessage.SessionID = chatSession.ID.String()
	}

	sessionID, err := uuid.Parse(chatMessage.SessionID)
	if err != nil {
		return nil, err
	}

	message := &models.Message{
		ID:        uuid.New(),
		SessionID: sessionID,
		Sender:    chatMessage.Sender,
		Content:   chatMessage.Content,
	}

	err = s.chatMessageRepo.Create(ctx, message)
	if err != nil {
		return nil, err
	}

	chatSession, err := s.chatSessionRepo.GetByID(ctx, chatMessage.SessionID)
	if err != nil {
		return nil, err
	}

	return &responses.AddChatMessageResponse{
		Message: *message,
		Session: *chatSession,
	}, nil
}

func (s *ChatMessageService) GetMessagesByChatSessionID(ctx context.Context, chatSessionID string) ([]*models.Message, error) {
	return s.chatMessageRepo.GetByChatSessionID(ctx, chatSessionID)
}

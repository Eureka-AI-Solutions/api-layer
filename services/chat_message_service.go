package services

import (
	"context"
	"database/sql"

	"github.com/dimmig/api/clients/rabbitmq_client"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type ChatMessageService struct {
	db                     *bun.DB
	chatMessageRepo        repo_interfaces.ChatMessageInterface
	chatSessionRepo        repo_interfaces.ChatSessionInterface
	sourceCitationRepo     repo_interfaces.SourceCitationInterface
	messageDocumentRelRepo repo_interfaces.MessageDocumentRelInterface
	documentsService       service_interfaces.DocumentServiceInterface
	rabbitMQClient         messagePublisher
}

func NewChatMessageService(
	db *bun.DB,
	chatMessageRepo repo_interfaces.ChatMessageInterface,
	chatSessionRepo repo_interfaces.ChatSessionInterface,
	sourceCitationRepo repo_interfaces.SourceCitationInterface,
	documentsService service_interfaces.DocumentServiceInterface,
	messageDocumentRelRepo repo_interfaces.MessageDocumentRelInterface,
	rabbitMQClient messagePublisher,
) *ChatMessageService {
	return &ChatMessageService{
		chatMessageRepo:        chatMessageRepo,
		chatSessionRepo:        chatSessionRepo,
		sourceCitationRepo:     sourceCitationRepo,
		documentsService:       documentsService,
		rabbitMQClient:         rabbitMQClient,
		messageDocumentRelRepo: messageDocumentRelRepo,
		db:                     db,
	}
}

func (s *ChatMessageService) CreateChatMessage(ctx context.Context, chatMessage *requests.AddChatMessageRequest) (*responses.AddChatMessageResponse, error) {
	if chatMessage.SessionID == "" {
		// assume new chat started
		userID, err := uuid.Parse(chatMessage.UserID)
		if err != nil {
			return nil, err
		}
		chatSession := &models.ChatSession{
			ID:           uuid.New(),
			UserID:       userID,
			Title:        "New Chat",
			SocraticMode: chatMessage.SocraticMode,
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
		ID:             uuid.New(),
		SessionID:      sessionID,
		Sender:         chatMessage.Sender,
		Content:        chatMessage.Content,
		RetrievalFocus: models.NormalizeRetrievalFocus(chatMessage.RetrievalFocus),
		AnswerStyle:    models.NormalizeAnswerStyle(chatMessage.AnswerStyle),
	}

	err = s.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		err = s.chatMessageRepo.CreateInTx(ctx, tx, message)
		if err != nil {
			return err
		}

		var rels []*models.MessageDocumentRel
		for _, docID := range chatMessage.DocumentIDs {
			if docID == nil {
				continue
			}

			rels = append(rels, &models.MessageDocumentRel{
				SessionID:  sessionID,
				MessageID:  message.ID,
				DocumentID: *docID,
			})
		}

		if len(rels) == 0 {
			return nil
		}

		return s.messageDocumentRelRepo.CreateInTx(ctx, tx, rels)
	})

	if err != nil {
		return nil, err
	}

	chatSession, err := s.chatSessionRepo.GetByID(ctx, chatMessage.SessionID)
	if err != nil {
		return nil, err
	}

	history := make([]rabbitmq_client.ChatMessage, 0)
	for _, msg := range chatSession.Messages[max(0, len(chatSession.Messages)-6):] {
		history = append(history, rabbitmq_client.ChatMessage{
			Role:    msg.Sender, // already "user" or "assistant"
			Content: msg.Content,
		})
	}

	if chatMessage.UserID != "" {
		err = s.rabbitMQClient.PublishMessage(ctx, rabbitmq_client.ChatMessageCreated, rabbitmq_client.CreateChatMessageEvent{
			BaseEvent: rabbitmq_client.BaseEvent{
				EventType: rabbitmq_client.ChatMessageCreated,
			},
			UserID:       chatMessage.UserID,
			SessionID:    chatMessage.SessionID,
			SessionTitle: chatSession.Title,
			MessageID:    message.ID.String(),
			Content:      chatMessage.Content,
			History:      history,
			DocumentIDs:  chatMessage.DocumentIDs,
			SocraticMode: chatSession.SocraticMode,
			// Raw request values: the worker resolves the answer_style / socratic_mode precedence.
			RetrievalFocus: chatMessage.RetrievalFocus,
			AnswerStyle:    chatMessage.AnswerStyle,
		})
		if err != nil {
			return nil, err
		}
	}

	return &responses.AddChatMessageResponse{
		Message: *message,
		Session: *chatSession,
	}, nil
}

func (s *ChatMessageService) GetMessagesByChatSessionID(ctx context.Context, chatSessionID string) ([]*models.Message, error) {
	messages, err := s.chatMessageRepo.GetByChatSessionID(ctx, chatSessionID)
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (s *ChatMessageService) FormatMessagesForAI(messages []*models.Message) ([]responses.FormattedMessage, error) {
	var formattedMessages []responses.FormattedMessage
	for _, msg := range messages {
		formattedMessages = append(formattedMessages, responses.FormattedMessage{
			Role:    string(msg.Sender),
			Content: msg.Content,
		})
	}

	return formattedMessages, nil
}

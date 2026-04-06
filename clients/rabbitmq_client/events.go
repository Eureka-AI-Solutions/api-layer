package rabbitmq_client

import (
	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

type MessageRoutingKey string

const (
	ChatMessageCreated MessageRoutingKey = "chat_message_created"
	ChatMessageDeleted MessageRoutingKey = "chat_message_deleted"
	DocumentCreated    MessageRoutingKey = "document_created"
	DocumentDeleted    MessageRoutingKey = "document_deleted"
)

type BaseEvent struct {
	EventType MessageRoutingKey `json:"event_type"`
}

type ChatMessage struct {
	Role    models.Sender `json:"role"`
	Content string        `json:"content"`
}

type CreateDocumentEvent struct {
	BaseEvent
	DocumentID string `json:"id"`
	Name       string `json:"name"`
	Ext        string `json:"ext"`
	Url        string `json:"url"`
}

type DeleteDocumentEvent struct {
	BaseEvent
	DocumentID string `json:"id"`
}

type CreateChatMessageEvent struct {
	BaseEvent
	SessionID    string        `json:"session_id"`
	SessionTitle string        `json:"session_title"`
	MessageID    string        `json:"message_id"`
	UserID       string        `json:"user_id"`
	Content      string        `json:"content"`
	History      []ChatMessage `json:"history,omitempty"`
	DocumentIDs  []*uuid.UUID  `json:"document_ids,omitempty"`
}

type DeleteChatMessageEvent struct {
	BaseEvent
	SessionID string `json:"session_id"`
	MessageID string `json:"message_id"`
}

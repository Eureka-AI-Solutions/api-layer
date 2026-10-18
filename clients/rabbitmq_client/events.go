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
	QuizRequested      MessageRoutingKey = "quiz_requested"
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

type RetrievalSettingsEvent struct {
	Candidates      *int     `json:"candidates"`
	TopN            *int     `json:"top_n"`
	Rerank          *bool    `json:"rerank"`
	RelevanceCheck  *bool    `json:"relevance_check"`
	Temperature     *float64 `json:"temperature"`
	GenerationModel *string  `json:"generation_model"`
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
	SocraticMode bool          `json:"socratic_mode"`

	RetrievalFocus string `json:"retrieval_focus"`
	AnswerStyle    string `json:"answer_style"`

	RetrievalSettings RetrievalSettingsEvent `json:"retrieval_settings"`
}

type DeleteChatMessageEvent struct {
	BaseEvent
	SessionID string `json:"session_id"`
	MessageID string `json:"message_id"`
}

type QuizRequestedEvent struct {
	BaseEvent
	QuizID       string   `json:"quiz_id"`
	UserID       string   `json:"user_id"`
	DocumentIDs  []string `json:"document_ids"`
	NumQuestions int      `json:"num_questions"`
	Difficulty   string   `json:"difficulty"`
	Topic        string   `json:"topic"`
}

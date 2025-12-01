package requests

import (
	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

type CreateChatSessionRequest struct {
	UserID string `json:"userId" binding:"required,uuid4"`
	Title  string `json:"title" binding:"required"`
}

type AddChatMessageRequest struct {
	Sender      models.Sender `json:"sender" binding:"required"`
	Content     string        `json:"content" binding:"required"`
	Title       string        `json:"title"`
	SessionID   string        `json:"sessionId"`
	MessageID   string        `json:"messageId"`
	UserID      string        `json:"userId"`
	DocumentIDs []*uuid.UUID  `json:"documentIds"`
}

type StreamChunkPayload struct {
	MessageID string `json:"message_id"`
	SessionID string `json:"session_id"`
	Chunk     string `json:"chunk"`
	Done      bool   `json:"done"`
}

type UpdateChatSessionTitleRequest struct {
	Title string `json:"title" binding:"required"`
}

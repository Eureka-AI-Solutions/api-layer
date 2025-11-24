package requests

import "github.com/dimmig/api/models"

type CreateChatSessionRequest struct {
	UserID string `json:"userId" binding:"required,uuid4"`
	Title  string `json:"title" binding:"required"`
}

type AddChatMessageRequest struct {
	Sender    models.Sender `json:"sender" binding:"required"`
	Content   string        `json:"content" binding:"required"`
	SessionID string        `json:"sessionId"`
	UserID    string        `json:"userId" binding:"required,uuid4"`
}

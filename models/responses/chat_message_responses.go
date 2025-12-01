package responses

import "github.com/dimmig/api/models"

type AddChatMessageResponse struct {
	Message models.Message     `json:"message"`
	Session models.ChatSession `json:"session"`
}

type FormattedMessage struct {
	Content string `json:"content"`
	Role    string `json:"role"`
}

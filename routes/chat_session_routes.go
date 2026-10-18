package routes

import (
	"github.com/dimmig/api/handlers"
	"github.com/gin-gonic/gin"
)

func ChatSessionRoutes(rg *gin.RouterGroup, chatHandler *handlers.ChatSessionHandler) {
	rg.POST("", chatHandler.Create)
	rg.GET("", chatHandler.ListByUser)
	rg.GET("/:chat_session_id", chatHandler.Get)
	rg.DELETE("/:chat_session_id", chatHandler.Delete)
	rg.PATCH("/:chat_session_id/mode", chatHandler.UpdateMode)
	rg.GET("/answer-controls", chatHandler.AnswerControls)

	// MESSAGES
	rg.POST("/message", chatHandler.AddMessage)
	rg.GET("/stream", chatHandler.StreamChatResponse)
	rg.GET("/stream/:chat_session_id/title", chatHandler.StreamTitleUpdates)
	rg.GET("/:chat_session_id/messages", chatHandler.ListMessages)
	rg.GET("/:chat_session_id/pending", chatHandler.PendingMessage)
}

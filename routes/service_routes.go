package routes

import (
	"github.com/dimmig/api/handlers"
	"github.com/gin-gonic/gin"
)

func ServiceRoutes(rg *gin.RouterGroup, serviceHandler *handlers.ServiceHandler) {
	rg.POST("/stream/chunk", serviceHandler.ReceiveStreamChunk)
	rg.POST("/message/complete", serviceHandler.ReceiveCompleteMessage)
	rg.POST("/citations", serviceHandler.CreateCitations)
	rg.PATCH("/chat/:chat_session_id/update-title", serviceHandler.UpdateChatTitle)
	rg.PATCH("/document/status", serviceHandler.UpdateDocumentStatus)
	rg.POST("/document/content", serviceHandler.SaveDocumentContent)
	rg.GET("/chat/:chat_session_id", serviceHandler.GetChatSession)
	rg.GET("/user/:user_id/documents", serviceHandler.GetUserDocuments)
	rg.GET("/documents", serviceHandler.GetDocumentsByStatus)
	rg.POST("/quizzes/:id/questions", serviceHandler.ReceiveQuizQuestions)
}

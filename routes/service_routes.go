package routes

import (
	"github.com/dimmig/api/handlers"
	"github.com/gin-gonic/gin"
)

func ServiceRoutes(rg *gin.RouterGroup, serviceHandler *handlers.ServiceHandler) {
	rg.POST("/stream/chunk", serviceHandler.ReceiveStreamChunk)
	rg.POST("/message/complete", serviceHandler.ReceiveCompleteMessage)
	rg.PATCH("/chat/:chat_session_id/update-title", serviceHandler.UpdateChatTitle)
	rg.GET("/chat/:chat_session_id", serviceHandler.GetChatSession)

	rg.GET("/processed-document", serviceHandler.GetProcessedDocument)
	rg.POST("/processed-document", serviceHandler.CreateProcessedDocument)
}

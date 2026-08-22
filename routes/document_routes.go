package routes

import (
	"github.com/dimmig/api/handlers"
	"github.com/gin-gonic/gin"
)

func DocumentRoutes(rg *gin.RouterGroup, documentsHandler *handlers.DocumentsHandler) {
	rg.GET("", documentsHandler.GetByUser)
	rg.GET("/stream/status", documentsHandler.StreamStatus)
	rg.GET("/:document_id", documentsHandler.Get)
	rg.GET("/:document_id/details", documentsHandler.GetDetails)
	rg.GET("/:document_id/content", documentsHandler.GetContent)
	rg.POST("/upload", documentsHandler.Upload)
	rg.POST("/:document_id/retry-processing", documentsHandler.RetryProcessing)
	rg.PATCH("/:document_id", documentsHandler.Update)
	rg.DELETE("/:document_id", documentsHandler.Delete)
}

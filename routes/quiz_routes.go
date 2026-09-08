package routes

import (
	"github.com/dimmig/api/handlers"
	"github.com/gin-gonic/gin"
)

func QuizRoutes(rg *gin.RouterGroup, quizHandler *handlers.QuizHandler, quizExportHandler *handlers.QuizExportHandler) {
	rg.POST("", quizHandler.Create)
	rg.GET("", quizHandler.List)
	rg.GET("/:quiz_id", quizHandler.Get)
	rg.GET("/:quiz_id/stream", quizHandler.Stream)
	rg.POST("/:quiz_id/submit", quizHandler.Submit)
	rg.GET("/:quiz_id/attempts", quizHandler.Attempts)
	rg.DELETE("/:quiz_id", quizHandler.Delete)
	rg.GET("/:quiz_id/export", quizExportHandler.Download)
	rg.POST("/:quiz_id/export/email", quizExportHandler.Email)
}

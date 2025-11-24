package routes

import (
	"github.com/dimmig/api/handlers"
	"github.com/gin-gonic/gin"
)

func UserRoutes(rg *gin.RouterGroup, userHandler *handlers.UserHandler) {
	rg.GET("me", userHandler.GetCurrentUser)
}

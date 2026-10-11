package routes

import (
	"github.com/dimmig/api/handlers"
	"github.com/gin-gonic/gin"
)

func AdminRoutes(rg *gin.RouterGroup, adminHandler *handlers.AdminHandler) {
	rg.GET("/stats", adminHandler.Stats)
	rg.GET("/users", adminHandler.ListUsers)
	rg.GET("/users/:user_id", adminHandler.UserDetail)
	rg.PATCH("/users/:user_id/role", adminHandler.UpdateRole)
	rg.PATCH("/users/:user_id/block", adminHandler.BlockUser)
}

package routes

import (
	"github.com/dimmig/api/handlers"
	"github.com/gin-gonic/gin"
)

func AuthRoutes(rg *gin.RouterGroup, authHandler *handlers.AuthHandler) {
	rg.POST("/login", authHandler.Login)
	rg.POST("/google-login", authHandler.GoogleLogin)
	rg.POST("/signup", authHandler.SignUp)
	rg.POST("/refresh", authHandler.Refresh)
	rg.POST("/logout", authHandler.Logout)
	rg.POST("/send-verification-email", authHandler.SendVerificationEmail)
	rg.POST("/forgot-password", authHandler.ForgotPassword) // sends password reset email
	rg.PATCH("/reset-password", authHandler.ResetPassword)  // resets password using token
	rg.GET("/validate-token", authHandler.ValidateToken)
}

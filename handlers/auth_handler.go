package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/services"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	authService service_interfaces.AuthInterface
	userService service_interfaces.UserServiceInterface
}

func NewAuthHandler(authService service_interfaces.AuthInterface, userService service_interfaces.UserServiceInterface) *AuthHandler {
	return &AuthHandler{authService: authService, userService: userService}
}

func (h *AuthHandler) Login(g *gin.Context) {
	var payload requests.LoginRequest

	err := g.BindJSON(&payload)
	if err != nil {
		g.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	if payload.Email == "" || payload.Password == "" {
		g.JSON(400, gin.H{"error": "Email and password are required"})
		return
	}

	response, err := h.authService.Login(g.Request.Context(), &payload)
	if err != nil {
		if err == services.ErrUserBlocked {
			g.JSON(403, gin.H{"error": "This account has been blocked"})
			return
		}
		g.JSON(401, gin.H{"error": "Invalid email or password"})
		return
	}

	g.SetCookie("refresh_token", response.RefreshToken, 3600, "/", "", false, true)
	g.Set("token", response.Token)
	g.Set("user_id", response.User.ID)
	g.JSON(200, responses.LoginResponse{
		Token:     response.Token,
		User:      response.User,
		ExpiresIn: response.ExpiresIn,
	})
}

func (h *AuthHandler) GoogleLogin(g *gin.Context) {
	var payload requests.GoogleLoginRequest

	err := g.BindJSON(&payload)
	if err != nil {
		g.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	if payload.IdToken == "" {
		g.JSON(400, gin.H{"error": "ID token is required"})
		return
	}

	response, err := h.authService.GoogleLogin(g.Request.Context(), &payload)
	if err != nil {
		g.JSON(401, gin.H{"error": "Invalid Google token"})
		return
	}

	g.SetCookie("refresh_token", response.RefreshToken, 3600, "/", "", false, true)
	g.Set("token", response.Token)
	g.Set("user_id", response.User.ID)
	g.JSON(200, responses.LoginResponse{
		Token:     response.Token,
		User:      response.User,
		ExpiresIn: response.ExpiresIn,
	})
}

func (h *AuthHandler) SignUp(g *gin.Context) {
	reqToken := g.Request.URL.Query().Get("token")
	if reqToken == "" {
		g.JSON(400, gin.H{"error": "Verification token is required"})
		return
	}

	token, err := h.authService.ValidateToken(reqToken)
	if err != nil {
		g.JSON(400, gin.H{"error": "Invalid or expired verification token"})
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		g.JSON(400, gin.H{"error": "invalid token claims"})
		return
	}

	claimsBytes, err := json.Marshal(claims)
	if err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var payload requests.SignUpRequest
	err = json.Unmarshal(claimsBytes, &payload)
	if err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if payload.Email == "" || payload.Password == "" {
		g.JSON(400, gin.H{"error": "Email and password are required"})
		return
	}

	response, err := h.authService.SignUp(g.Request.Context(), &payload)
	if err != nil {
		g.JSON(500, gin.H{"error": err.Error()})
		return
	}

	g.SetCookie("refresh_token", response.RefreshToken, 3600, "/", "", false, true)
	g.Set("token", response.Token)
	g.Set("user_id", response.User.ID)
	g.JSON(201, responses.LoginResponse{
		Token:     response.Token,
		User:      response.User,
		ExpiresIn: response.ExpiresIn,
	})
}

func (h *AuthHandler) Logout(g *gin.Context) {
	g.SetCookie("refresh_token", "", -1, "/", "", false, true)
	g.JSON(200, gin.H{"message": "Logged out successfully"})
}

func (h *AuthHandler) Refresh(g *gin.Context) {
	refreshToken, err := g.Cookie("refresh_token")
	if err != nil || refreshToken == "" {
		g.JSON(401, gin.H{"error": "Refresh token is required"})
		return
	}

	response, err := h.authService.Refresh(g.Request.Context(), refreshToken)
	if err != nil {
		if errors.Is(err, services.ErrUserBlocked) {
			g.JSON(403, gin.H{"error": "This account has been blocked"})
			return
		}
		g.JSON(401, gin.H{"error": "Invalid refresh token"})
		return
	}

	g.SetCookie("refresh_token", response.RefreshToken, 3600, "/", "", false, true)
	g.Set("token", response.Token)
	g.Set("user_id", response.User.ID)
	g.JSON(200, responses.LoginResponse{
		Token:     response.Token,
		User:      response.User,
		ExpiresIn: response.ExpiresIn,
	})
}

func (h *AuthHandler) ForgotPassword(g *gin.Context) {
	var payload requests.ForgotPasswordRequest
	err := g.BindJSON(&payload)
	if err != nil {
		g.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	if payload.Email == "" {
		g.JSON(400, gin.H{"error": "Email is required"})
		return
	}

	user, err := h.userService.GetUserByEmail(g.Request.Context(), payload.Email)
	if err != nil && errors.Is(err, sql.ErrNoRows) {
		g.JSON(404, gin.H{"message": "User with email provided not found"})
		return
	}

	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to process request"})
		return
	}

	err = h.authService.SendResetPasswordEmail(payload.Email, user.FullName)
	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to send reset password email"})
		return
	}
}

func (h *AuthHandler) ResetPassword(g *gin.Context) {
	var payload requests.ResetPasswordRequest
	err := g.BindJSON(&payload)
	if err != nil {
		g.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}

	if payload.ResetToken == "" || payload.NewPassword == "" {
		g.JSON(400, gin.H{"error": "Reset Token and new password are required"})
		return
	}

	err = h.authService.ResetPassword(g.Request.Context(), &payload)
	if err != nil {
		if errors.Is(err, models.ErrPasswordSame) {
			g.JSON(409, gin.H{"error": "New password cannot be the same as the old password"})
			return
		}

		g.JSON(500, gin.H{"error": "Failed to reset password"})
		return
	}

	g.JSON(200, gin.H{"message": "Password reset successful"})
}

func (h *AuthHandler) SendVerificationEmail(g *gin.Context) {
	var payload requests.SignUpRequest

	err := g.BindJSON(&payload)
	if err != nil {
		g.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if payload.Email == "" || payload.Password == "" {
		g.JSON(400, gin.H{"error": "Email and password are required"})
		return
	}

	user, err := h.userService.GetUserByEmail(g.Request.Context(), payload.Email)
	if user != nil {
		g.JSON(409, gin.H{"error": "User with this email already exists"})
		return
	}

	err = h.authService.SendVerificationEmail(&payload)
	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to send verification email"})
		return
	}

	g.JSON(200, gin.H{"message": "Verification email sent"})
}

func (h *AuthHandler) ValidateToken(g *gin.Context) {
	token := g.Request.URL.Query().Get("token")
	if token == "" {
		g.JSON(400, responses.ValidateTokenResponse{IsValid: false})
		return
	}

	_, err := h.authService.ValidateToken(token)
	if err != nil {
		g.JSON(400, responses.ValidateTokenResponse{IsValid: false})
		return
	}

	g.JSON(200, responses.ValidateTokenResponse{IsValid: true})
}

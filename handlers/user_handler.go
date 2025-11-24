package handlers

import (
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	userService service_interfaces.UserServiceInterface
}

func NewUserHandler(userService service_interfaces.UserServiceInterface) *UserHandler {
	return &UserHandler{userService: userService}
}

func (u *UserHandler) GetCurrentUser(g *gin.Context) {
	userID, exists := g.Get("user_id")
	if !exists {
		g.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	token, exists := g.Get("token")
	if !exists || token == "" {
		g.JSON(401, gin.H{"error": "Unauthorized"})
		return
	}

	id, err := uuid.Parse(userID.(string))
	if err != nil {
		g.JSON(400, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := u.userService.GetUserByID(g.Request.Context(), id)
	if err != nil {
		g.JSON(500, gin.H{"error": "Failed to retrieve user"})
		return
	}

	response := responses.LoginResponse{
		Token: token.(string),
		User:  user,
	}

	g.JSON(200, response)
}

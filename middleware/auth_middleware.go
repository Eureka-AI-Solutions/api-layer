package middleware

import (
	"crypto/subtle"
	"database/sql"
	"errors"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

func AdminMiddleware(userService service_interfaces.UserServiceInterface) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
			return
		}

		id, err := uuid.Parse(userID.(string))
		if err != nil {
			c.AbortWithStatusJSON(400, gin.H{"error": "Invalid user ID"})
			return
		}

		user, err := userService.GetUserByID(c.Request.Context(), id)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
			return
		}

		if user.Blocked || user.Role != models.RoleAdmin {
			c.AbortWithStatusJSON(403, gin.H{"error": "Admin access required"})
			return
		}

		c.Next()
	}
}

func AuthMiddleware(userService service_interfaces.UserServiceInterface) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			// Skip auth check for preflight
			c.Next()
			return
		}

		tokenString := c.GetHeader("Authorization")
		tokenReqString := c.Query("token") // for SSE
		if tokenString == "" && tokenReqString == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "Missing token"})
			return
		}

		if tokenString == "" {
			tokenString = tokenReqString
		}

		if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
			tokenString = tokenString[7:]
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(viper.GetString("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "Invalid token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || claims["user_id"] == nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "Invalid token claims"})
			return
		}

		userID, ok := claims["user_id"].(string)
		id, err := uuid.Parse(userID)
		if !ok || err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "Invalid token claims"})
			return
		}

		user, err := userService.GetUserByID(c.Request.Context(), id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized"})
				return
			}
			c.AbortWithStatusJSON(500, gin.H{"error": "Failed to verify user"})
			return
		}

		if user.Blocked {
			c.AbortWithStatusJSON(403, gin.H{"error": "This account has been blocked"})
			return
		}

		c.Set("user_id", userID)
		c.Set("token", tokenString)

		c.Next()
	}
}

func ServiceAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		serviceToken := c.GetHeader("X-Service-Token")
		expectedToken := viper.GetString("SERVICE_TOKEN")

		if serviceToken == "" || expectedToken == "" || subtle.ConstantTimeCompare([]byte(serviceToken), []byte(expectedToken)) != 1 {
			c.JSON(401, gin.H{"error": "unauthorized service"})
			c.Abort()
			return
		}

		c.Set("service", "ai-layer")
		c.Next()
	}
}

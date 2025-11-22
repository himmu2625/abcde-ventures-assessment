package middleware

import (
	"net/http"
	"strings"

	"shopping-cart/internal/repository"
	"shopping-cart/internal/models"

	"github.com/gin-gonic/gin"
)

// context keys are unexported types to avoid collisions.
type contextKey string

const (
	contextKeyUser    contextKey = "user"
	contextKeyUserID  contextKey = "userID"
	authorizationType             = "bearer"
)

// AuthMiddleware validates the Authorization header and loads the user into context.
// Expected header: Authorization: Bearer <token>
func AuthMiddleware(userRepo *repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "authorization header is required",
			})
			c.Abort()
			return
		}

		// Support common "Bearer <token>" format (case-insensitive)
		parts := strings.Fields(authHeader)
		if len(parts) != 2 || strings.ToLower(parts[0]) != authorizationType {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid authorization header format; expected: Bearer <token>",
			})
			c.Abort()
			return
		}

		token := strings.TrimSpace(parts[1])
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "token is required",
			})
			c.Abort()
			return
		}

		// Validate token: repository should return user or error
		user, err := userRepo.FindByToken(token)
		if err != nil || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid or expired token",
			})
			c.Abort()
			return
		}

		// Store user and user ID in context for handlers to use
		c.Set(string(contextKeyUser), user)
		c.Set(string(contextKeyUserID), user.ID)

		c.Next()
	}
}

// GetUserFromContext returns the authenticated user's ID (uint) and a boolean indicating presence.
// This preserves compatibility with existing handlers that expect a user ID.
func GetUserFromContext(c *gin.Context) (uint, bool) {
	val, exists := c.Get(string(contextKeyUserID))
	if !exists {
		return 0, false
	}
	id, ok := val.(uint)
	return id, ok
}

// GetUserModelFromContext returns the full user model from context if available.
func GetUserModelFromContext(c *gin.Context) (*models.User, bool) {
	val, exists := c.Get(string(contextKeyUser))
	if !exists {
		return nil, false
	}
	user, ok := val.(*models.User)
	return user, ok
}

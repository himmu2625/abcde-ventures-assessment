package handlers

import (
	"net/http"

	"shopping-cart/internal/repository"
	"shopping-cart/internal/services"

	"github.com/gin-gonic/gin"
)

// UserHandler handles user registration and login.
type UserHandler struct {
	service *services.UserService
}

// NewUserHandler returns a new UserHandler.
func NewUserHandler(s *services.UserService) *UserHandler {
	return &UserHandler{service: s}
}

// createUserRequest is the payload for creating a new user.
type createUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// loginRequest is the payload for authenticating a user.
type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// CreateUser handles POST /users.
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "username and password are required"})
		return
	}

	user, err := h.service.CreateUser(req.Username, req.Password)
	if err != nil {
		switch err {
		case repository.ErrUserAlreadyExists:
			c.JSON(http.StatusConflict, gin.H{"error": "user_exists", "message": "username already exists"})
		case services.ErrUsernameRequired, services.ErrPasswordRequired:
			c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to create user"})
		}
		return
	}

	c.JSON(http.StatusCreated, user.ToResponse())
}

// Login handles POST /users/login.
func (h *UserHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "username and password are required"})
		return
	}

	user, token, err := h.service.Login(req.Username, req.Password)
	if err != nil {
		switch err {
		case services.ErrInvalidCredentials:
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid_credentials", "message": "invalid username or password"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "login failed"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token, "user": user.ToResponse()})
}

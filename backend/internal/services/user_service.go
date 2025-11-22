package services

import (
	"errors"

	"shopping-cart/internal/models"
	"shopping-cart/internal/repository"
	"shopping-cart/pkg/utils"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrUsernameRequired   = errors.New("username is required")
	ErrPasswordRequired   = errors.New("password is required")
)

// UserService contains business logic for authentication and user management.
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService constructs a UserService.
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// CreateUser validates, hashes, and stores a new user.
func (s *UserService) CreateUser(username, password string) (*models.User, error) {
	if username == "" {
		return nil, ErrUsernameRequired
	}
	if password == "" {
		return nil, ErrPasswordRequired
	}

	hashed, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username: username,
		Password: hashed,
	}

	return user, s.repo.Create(user)
}

// Login verifies credentials and creates a new session token.
func (s *UserService) Login(username, password string) (*models.User, string, error) {
	if username == "" {
		return nil, "", ErrUsernameRequired
	}
	if password == "" {
		return nil, "", ErrPasswordRequired
	}

	user, err := s.repo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}

	if !utils.CheckPasswordHash(password, user.Password) {
		return nil, "", ErrInvalidCredentials
	}

	token, err := utils.GenerateToken()
	if err != nil {
		return nil, "", err
	}

	if err := s.repo.UpdateToken(user.ID, token); err != nil {
		return nil, "", err
	}

	user.Token = token
	return user, token, nil
}

// ValidateToken returns the user associated with the given token.
func (s *UserService) ValidateToken(token string) (*models.User, error) {
	if token == "" {
		return nil, repository.ErrInvalidToken
	}
	return s.repo.FindByToken(token)
}

// Logout invalidates a user's token.
func (s *UserService) Logout(userID uint) error {
	return s.repo.InvalidateToken(userID)
}

// GetUserByID fetches a user by ID.
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	return s.repo.FindByID(id)
}

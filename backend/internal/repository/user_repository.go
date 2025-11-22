package repository

import (
	"errors"

	"shopping-cart/internal/models"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidToken      = errors.New("invalid token")
)

// UserRepository encapsulates user persistence operations.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository returns a UserRepository bound to db.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts a new user; returns ErrUserAlreadyExists if username is taken.
func (r *UserRepository) Create(user *models.User) error {
	var existing models.User
	if err := r.db.Where("username = ?", user.Username).First(&existing).Error; err == nil {
		return ErrUserAlreadyExists
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.db.Create(user).Error
}

// FindByID loads a user by ID.
func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var u models.User
	err := r.db.First(&u, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

// FindByUsername loads a user by username.
func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	var u models.User
	err := r.db.Where("username = ?", username).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

// FindByToken fetches a user by their active token; returns ErrInvalidToken if not found.
func (r *UserRepository) FindByToken(token string) (*models.User, error) {
	var u models.User
	err := r.db.Where("token = ?", token).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}
	return &u, nil
}

// UpdateToken sets the active token for a user (single active token behavior).
func (r *UserRepository) UpdateToken(userID uint, token string) error {
	return r.db.Model(&models.User{}).Where("id = ?", userID).Update("token", token).Error
}

// InvalidateToken clears a user's active token.
func (r *UserRepository) InvalidateToken(userID uint) error {
	return r.db.Model(&models.User{}).Where("id = ?", userID).Update("token", "").Error
}

// Update saves changes to a user row.
func (r *UserRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}

// Delete soft-deletes a user.
func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&models.User{}, id).Error
}

// List returns all users.
func (r *UserRepository) List() ([]models.User, error) {
	var users []models.User
	err := r.db.Find(&users).Error
	return users, err
}

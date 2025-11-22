package services

import (
	"errors"

	"shopping-cart/internal/models"
	"shopping-cart/internal/repository"
)

var (
	ErrItemNameRequired = errors.New("item name is required")
	ErrItemPriceInvalid = errors.New("item price must be greater than 0")
)

// ItemService contains business rules for managing items.
type ItemService struct {
	repo *repository.ItemRepository
}

// NewItemService creates an ItemService.
func NewItemService(repo *repository.ItemRepository) *ItemService {
	return &ItemService{repo: repo}
}

// CreateItem validates and creates a new item.
func (s *ItemService) CreateItem(name, description string, price float64) (*models.Item, error) {
	if name == "" {
		return nil, ErrItemNameRequired
	}
	if price <= 0 {
		return nil, ErrItemPriceInvalid
	}

	item := &models.Item{
		Name:        name,
		Description: description,
		Price:       price,
	}

	return item, s.repo.Create(item)
}

// GetItemByID returns an item by ID.
func (s *ItemService) GetItemByID(id uint) (*models.Item, error) {
	return s.repo.FindByID(id)
}

// UpdateItem modifies an existing item using partial updates.
func (s *ItemService) UpdateItem(id uint, name, description string, price float64) (*models.Item, error) {
	item, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if name != "" {
		item.Name = name
	}
	if description != "" {
		item.Description = description
	}
	if price > 0 {
		item.Price = price
	}

	return item, s.repo.Update(item)
}

// DeleteItem removes an item.
func (s *ItemService) DeleteItem(id uint) error {
	return s.repo.Delete(id)
}

// ListItems returns all stored items.
func (s *ItemService) ListItems() ([]models.Item, error) {
	return s.repo.List()
}

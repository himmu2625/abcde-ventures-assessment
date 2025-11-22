package repository

import (
	"errors"

	"shopping-cart/internal/models"

	"gorm.io/gorm"
)

var (
	ErrItemNotFound = errors.New("item not found")
)

// ItemRepository wraps item DB operations.
type ItemRepository struct {
	db *gorm.DB
}

// NewItemRepository constructs an ItemRepository.
func NewItemRepository(db *gorm.DB) *ItemRepository {
	return &ItemRepository{db: db}
}

// Create inserts a new item.
func (r *ItemRepository) Create(item *models.Item) error {
	return r.db.Create(item).Error
}

// FindByID returns an item by ID.
func (r *ItemRepository) FindByID(id uint) (*models.Item, error) {
	var item models.Item
	err := r.db.First(&item, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrItemNotFound
		}
		return nil, err
	}
	return &item, nil
}

// Update saves changes to an item.
func (r *ItemRepository) Update(item *models.Item) error {
	return r.db.Save(item).Error
}

// Delete soft-deletes an item by ID.
func (r *ItemRepository) Delete(id uint) error {
	return r.db.Delete(&models.Item{}, id).Error
}

// List returns all items.
func (r *ItemRepository) List() ([]models.Item, error) {
	var items []models.Item
	err := r.db.Find(&items).Error
	return items, err
}

// FindByIDs returns items matching any of the provided IDs.
func (r *ItemRepository) FindByIDs(ids []uint) ([]models.Item, error) {
	var items []models.Item
	if len(ids) == 0 {
		return items, nil
	}
	err := r.db.Where("id IN ?", ids).Find(&items).Error
	return items, err
}

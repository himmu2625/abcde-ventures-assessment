package repository

import (
	"errors"

	"shopping-cart/internal/models"

	"gorm.io/gorm"
)

var (
	ErrCartNotFound     = errors.New("cart not found")
	ErrCartItemNotFound = errors.New("cart item not found")
)

// CartRepository provides DB access for carts and cart items.
type CartRepository struct {
	db *gorm.DB
}

// NewCartRepository returns a new CartRepository bound to db.
func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

// Create inserts a new cart record.
func (r *CartRepository) Create(cart *models.Cart) error {
	return r.db.Create(cart).Error
}

// FindByID returns a cart by its ID, preloading items and item details.
func (r *CartRepository) FindByID(id uint) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.
		Preload("CartItems").
		Preload("CartItems.Item").
		First(&cart, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCartNotFound
		}
		return nil, err
	}
	return &cart, nil
}

// FindByUserID returns a cart for the given user, with items preloaded.
func (r *CartRepository) FindByUserID(userID uint) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.
		Preload("CartItems").
		Preload("CartItems.Item").
		Where("user_id = ?", userID).
		First(&cart).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCartNotFound
		}
		return nil, err
	}
	return &cart, nil
}

// GetOrCreateCart returns an existing cart for the user or creates a new one.
func (r *CartRepository) GetOrCreateCart(userID uint) (*models.Cart, error) {
	cart, err := r.FindByUserID(userID)
	if err == nil {
		return cart, nil
	}
	if err != nil && !errors.Is(err, ErrCartNotFound) {
		return nil, err
	}

	newCart := &models.Cart{UserID: userID}
	if err := r.Create(newCart); err != nil {
		return nil, err
	}
	// reload with preloads
	return r.FindByID(newCart.ID)
}

// AddItem adds an item to a cart or increments quantity if it already exists.
func (r *CartRepository) AddItem(cartID uint, itemID uint, quantity int) (*models.CartItem, error) {
	var ci models.CartItem
	err := r.db.
		Where("cart_id = ? AND item_id = ?", cartID, itemID).
		First(&ci).Error

	if err == nil {
		// update existing quantity
		ci.Quantity += quantity
		if saveErr := r.db.Save(&ci).Error; saveErr != nil {
			return nil, saveErr
		}
		// return with item preloaded
		_ = r.db.Preload("Item").First(&ci, ci.ID).Error
		return &ci, nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		newItem := &models.CartItem{
			CartID:   cartID,
			ItemID:   itemID,
			Quantity: quantity,
		}
		if createErr := r.db.Create(newItem).Error; createErr != nil {
			return nil, createErr
		}
		_ = r.db.Preload("Item").First(newItem, newItem.ID).Error
		return newItem, nil
	}

	return nil, err
}

// RemoveItem deletes a cart item by cart and item IDs.
func (r *CartRepository) RemoveItem(cartID uint, itemID uint) error {
	result := r.db.Where("cart_id = ? AND item_id = ?", cartID, itemID).Delete(&models.CartItem{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrCartItemNotFound
	}
	return nil
}

// UpdateItemQuantity sets the quantity for a cart item.
func (r *CartRepository) UpdateItemQuantity(cartID uint, itemID uint, quantity int) error {
	result := r.db.Model(&models.CartItem{}).
		Where("cart_id = ? AND item_id = ?", cartID, itemID).
		Update("quantity", quantity)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrCartItemNotFound
	}
	return nil
}

// ClearCart removes all items from a cart.
func (r *CartRepository) ClearCart(cartID uint) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&models.CartItem{}).Error
}

// List returns all carts with their items (used for admin/debug).
func (r *CartRepository) List() ([]models.Cart, error) {
	var carts []models.Cart
	err := r.db.Preload("CartItems").Preload("CartItems.Item").Find(&carts).Error
	return carts, err
}

// Delete soft-deletes a cart and its items.
func (r *CartRepository) Delete(id uint) error {
	_ = r.db.Where("cart_id = ?", id).Delete(&models.CartItem{}).Error
	return r.db.Delete(&models.Cart{}, id).Error
}

// GetCartItems returns cart items for a specific cart with item details.
func (r *CartRepository) GetCartItems(cartID uint) ([]models.CartItem, error) {
	var items []models.CartItem
	err := r.db.Preload("Item").Where("cart_id = ?", cartID).Find(&items).Error
	return items, err
}

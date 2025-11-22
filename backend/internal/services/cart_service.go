package services

import (
	"errors"

	"shopping-cart/internal/models"
	"shopping-cart/internal/repository"
)

var (
	ErrItemIDRequired      = errors.New("item_id is required")
	ErrQuantityInvalid     = errors.New("quantity must be at least 1")
	ErrItemNotFoundForCart = errors.New("item not found")
)

// CartService contains all business logic for cart operations.
type CartService struct {
	cartRepo *repository.CartRepository
	itemRepo *repository.ItemRepository
}

// NewCartService constructs a CartService.
func NewCartService(cartRepo *repository.CartRepository, itemRepo *repository.ItemRepository) *CartService {
	return &CartService{cartRepo: cartRepo, itemRepo: itemRepo}
}

// AddToCart ensures the user has a cart, verifies item validity,
// and then adds (or increments) an item inside the cart.
func (s *CartService) AddToCart(userID, itemID uint, quantity int) (*models.Cart, error) {
	if itemID == 0 {
		return nil, ErrItemIDRequired
	}
	if quantity < 1 {
		quantity = 1
	}

	// Ensure the item exists
	if _, err := s.itemRepo.FindByID(itemID); err != nil {
		if errors.Is(err, repository.ErrItemNotFound) {
			return nil, ErrItemNotFoundForCart
		}
		return nil, err
	}

	// Fetch or create user's cart
	cart, err := s.cartRepo.GetOrCreateCart(userID)
	if err != nil {
		return nil, err
	}

	// Add or increment item
	if _, err := s.cartRepo.AddItem(cart.ID, itemID, quantity); err != nil {
		return nil, err
	}

	return s.cartRepo.FindByID(cart.ID)
}

// GetCartByUserID returns the cart belonging to the given user.
func (s *CartService) GetCartByUserID(userID uint) (*models.Cart, error) {
	return s.cartRepo.FindByUserID(userID)
}

// GetCartByID fetches a cart by its ID.
func (s *CartService) GetCartByID(id uint) (*models.Cart, error) {
	return s.cartRepo.FindByID(id)
}

// RemoveFromCart deletes an item from the user's cart.
func (s *CartService) RemoveFromCart(userID, itemID uint) error {
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return err
	}
	return s.cartRepo.RemoveItem(cart.ID, itemID)
}

// UpdateCartItemQuantity modifies the quantity of an item in the cart.
func (s *CartService) UpdateCartItemQuantity(userID, itemID uint, quantity int) error {
	if quantity < 1 {
		return ErrQuantityInvalid
	}

	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return err
	}
	return s.cartRepo.UpdateItemQuantity(cart.ID, itemID, quantity)
}

// ClearCart removes all items from the user's cart.
func (s *CartService) ClearCart(userID uint) error {
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return err
	}
	return s.cartRepo.ClearCart(cart.ID)
}

// ListCarts returns all carts (useful for admin/debug).
func (s *CartService) ListCarts() ([]models.Cart, error) {
	return s.cartRepo.List()
}

// GetCartTotal calculates the total cart value.
func (s *CartService) GetCartTotal(cartID uint) (float64, error) {
	items, err := s.cartRepo.GetCartItems(cartID)
	if err != nil {
		return 0, err
	}

	var total float64
	for _, item := range items {
		total += item.Item.Price * float64(item.Quantity)
	}

	return total, nil
}

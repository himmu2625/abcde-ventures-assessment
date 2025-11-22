package services

import (
	"encoding/json"
	"errors"

	"shopping-cart/internal/models"
	"shopping-cart/internal/repository"
)

var (
	ErrCartEmpty    = errors.New("cart is empty")
	ErrCartNotFound = errors.New("cart not found")
)

// OrderService handles creation and retrieval of orders.
type OrderService struct {
	orderRepo *repository.OrderRepository
	cartRepo  *repository.CartRepository
}

// NewOrderService returns an OrderService.
func NewOrderService(orderRepo *repository.OrderRepository, cartRepo *repository.CartRepository) *OrderService {
	return &OrderService{orderRepo: orderRepo, cartRepo: cartRepo}
}

// ItemSnapshot describes one purchased item inside an order's historical snapshot.
type ItemSnapshot struct {
	ItemID   uint    `json:"item_id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
	Subtotal float64 `json:"subtotal"`
}

// CreateOrderFromCart transforms a user's cart into a completed order.
func (s *OrderService) CreateOrderFromCart(userID uint) (*models.Order, error) {
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrCartNotFound) {
			return nil, ErrCartNotFound
		}
		return nil, err
	}

	cartItems, err := s.cartRepo.GetCartItems(cart.ID)
	if err != nil {
		return nil, err
	}
	if len(cartItems) == 0 {
		return nil, ErrCartEmpty
	}

	var (
		total      float64
		snapshots  []ItemSnapshot
		orderItems []models.OrderItem
	)

	for _, ci := range cartItems {
		subtotal := ci.Item.Price * float64(ci.Quantity)
		total += subtotal

		snapshots = append(snapshots, ItemSnapshot{
			ItemID:   ci.ItemID,
			Name:     ci.Item.Name,
			Price:    ci.Item.Price,
			Quantity: ci.Quantity,
			Subtotal: subtotal,
		})

		orderItems = append(orderItems, models.OrderItem{
			ItemID:    ci.ItemID,
			ItemName:  ci.Item.Name,
			ItemPrice: ci.Item.Price,
			Quantity:  ci.Quantity,
		})
	}

	snapJSON, err := json.Marshal(snapshots)
	if err != nil {
		return nil, err
	}

	order := &models.Order{
		UserID:        userID,
		CartID:        cart.ID,
		Total:         total,
		Status:        "completed",
		ItemsSnapshot: string(snapJSON),
	}

	if err := s.orderRepo.CreateWithItems(order, orderItems); err != nil {
		return nil, err
	}

	_ = s.cartRepo.ClearCart(cart.ID)
	return order, nil
}

// GetOrderByID returns a specific order.
func (s *OrderService) GetOrderByID(id uint) (*models.Order, error) {
	return s.orderRepo.FindByID(id)
}

// GetOrdersByUserID lists orders for a user.
func (s *OrderService) GetOrdersByUserID(userID uint) ([]models.Order, error) {
	return s.orderRepo.FindByUserID(userID)
}

// ListOrders returns all orders.
func (s *OrderService) ListOrders() ([]models.Order, error) {
	return s.orderRepo.List()
}

// GetOrderItems returns order items for an order.
func (s *OrderService) GetOrderItems(orderID uint) ([]models.OrderItem, error) {
	return s.orderRepo.GetOrderItems(orderID)
}

// GetOrderSnapshots returns parsed historical snapshots for an order.
func (s *OrderService) GetOrderSnapshots(order *models.Order) ([]ItemSnapshot, error) {
	if order.ItemsSnapshot == "" {
		return nil, nil
	}

	var snapshots []ItemSnapshot
	if err := json.Unmarshal([]byte(order.ItemsSnapshot), &snapshots); err != nil {
		return nil, err
	}

	return snapshots, nil
}

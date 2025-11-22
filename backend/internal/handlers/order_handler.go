package handlers

import (
	"net/http"

	"shopping-cart/internal/middleware"
	"shopping-cart/internal/services"

	"github.com/gin-gonic/gin"
)

// OrderHandler handles order-related endpoints.
type OrderHandler struct {
	service *services.OrderService
}

// NewOrderHandler constructs an OrderHandler.
func NewOrderHandler(s *services.OrderService) *OrderHandler {
	return &OrderHandler{service: s}
}

// CreateOrder handles POST /orders — converts the user's cart to an order.
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, ok := middleware.GetUserFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "message": "user not authenticated"})
		return
	}

	order, err := h.service.CreateOrderFromCart(userID)
	if err != nil {
		switch err {
		case services.ErrCartNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "cart not found"})
		case services.ErrCartEmpty:
			c.JSON(http.StatusBadRequest, gin.H{"error": "cart_empty", "message": "cart is empty"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to create order"})
		}
		return
	}

	snapshots, _ := h.service.GetOrderSnapshots(order)

	c.JSON(http.StatusCreated, gin.H{
		"id":         order.ID,
		"user_id":    order.UserID,
		"cart_id":    order.CartID,
		"total":      order.Total,
		"status":     order.Status,
		"items":      snapshots,
		"created_at": order.CreatedAt,
	})
}

// ListOrders returns all orders.
func (h *OrderHandler) ListOrders(c *gin.Context) {
	orders, err := h.service.ListOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to list orders"})
		return
	}

	var out []gin.H
	for _, order := range orders {
		snapshots, _ := h.service.GetOrderSnapshots(&order)
		out = append(out, gin.H{
			"id":         order.ID,
			"user_id":    order.UserID,
			"cart_id":    order.CartID,
			"total":      order.Total,
			"status":     order.Status,
			"items":      snapshots,
			"created_at": order.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"orders": out})
}

// GetUserOrders returns orders for the authenticated user.
func (h *OrderHandler) GetUserOrders(c *gin.Context) {
	userID, ok := middleware.GetUserFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "message": "user not authenticated"})
		return
	}

	orders, err := h.service.GetOrdersByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to get orders"})
		return
	}

	var out []gin.H
	for _, order := range orders {
		snapshots, _ := h.service.GetOrderSnapshots(&order)
		out = append(out, gin.H{
			"id":         order.ID,
			"user_id":    order.UserID,
			"cart_id":    order.CartID,
			"total":      order.Total,
			"status":     order.Status,
			"items":      snapshots,
			"created_at": order.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"orders": out})
}

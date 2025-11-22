package handlers

import (
	"net/http"

	"shopping-cart/internal/middleware"
	"shopping-cart/internal/services"

	"github.com/gin-gonic/gin"
)

// CartHandler handles requests related to shopping carts.
type CartHandler struct {
	service *services.CartService
}

// NewCartHandler constructs a CartHandler.
func NewCartHandler(s *services.CartService) *CartHandler {
	return &CartHandler{service: s}
}

// addToCartRequest represents the expected JSON payload for adding an item.
type addToCartRequest struct {
	ItemID   uint `json:"item_id" binding:"required"`
	Quantity int  `json:"quantity"`
}

// AddToCart adds an item to the authenticated user's cart.
func (h *CartHandler) AddToCart(c *gin.Context) {
	userID, ok := middleware.GetUserFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "message": "user not authenticated"})
		return
	}

	var req addToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "item_id is required"})
		return
	}

	// Default quantity to 1 if not provided or invalid.
	if req.Quantity < 1 {
		req.Quantity = 1
	}

	cart, err := h.service.AddToCart(userID, req.ItemID, req.Quantity)
	if err != nil {
		switch {
		case err == services.ErrItemIDRequired:
			c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "item_id is required"})
		case err == services.ErrItemNotFoundForCart:
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "item not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to add item to cart"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"cart_id": cart.ID,
		"user_id": cart.UserID,
		"items":   cart.CartItems,
	})
}

// ListCarts returns all carts (used for admin/debug purposes).
func (h *CartHandler) ListCarts(c *gin.Context) {
	carts, err := h.service.ListCarts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to list carts"})
		return
	}

	var out []gin.H
	for _, cart := range carts {
		out = append(out, gin.H{
			"id":      cart.ID,
			"user_id": cart.UserID,
			"items":   cart.CartItems,
		})
	}

	c.JSON(http.StatusOK, gin.H{"carts": out})
}

// GetUserCart returns the cart for the currently authenticated user.
func (h *CartHandler) GetUserCart(c *gin.Context) {
	userID, ok := middleware.GetUserFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized", "message": "user not authenticated"})
		return
	}

	cart, err := h.service.GetCartByUserID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "cart not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"cart_id": cart.ID,
		"user_id": cart.UserID,
		"items":   cart.CartItems,
	})
}

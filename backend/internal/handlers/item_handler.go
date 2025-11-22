package handlers

import (
	"net/http"

	"shopping-cart/internal/repository"
	"shopping-cart/internal/services"

	"github.com/gin-gonic/gin"
)

// ItemHandler handles item-related HTTP requests.
type ItemHandler struct {
	service *services.ItemService
}

// NewItemHandler creates an ItemHandler.
func NewItemHandler(s *services.ItemService) *ItemHandler {
	return &ItemHandler{service: s}
}

// createItemRequest is the payload for creating a new item.
type createItemRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
}

// CreateItem handles POST /items.
func (h *ItemHandler) CreateItem(c *gin.Context) {
	var req createItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "name and positive price are required"})
		return
	}

	item, err := h.service.CreateItem(req.Name, req.Description, req.Price)
	if err != nil {
		switch {
		case err == services.ErrItemNameRequired:
			c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "item name is required"})
		case err == services.ErrItemPriceInvalid:
			c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "item price must be greater than 0"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to create item"})
		}
		return
	}

	c.JSON(http.StatusCreated, item)
}

// ListItems handles GET /items and returns all items.
func (h *ItemHandler) ListItems(c *gin.Context) {
	items, err := h.service.ListItems()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to list items"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": items})
}

// GetItem handles GET /items/:id.
func (h *ItemHandler) GetItem(c *gin.Context) {
	var uri struct {
		ID uint `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "validation_error", "message": "valid item id is required"})
		return
	}

	item, err := h.service.GetItemByID(uri.ID)
	if err != nil {
		if err == repository.ErrItemNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found", "message": "item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error", "message": "failed to get item"})
		return
	}

	c.JSON(http.StatusOK, item)
}

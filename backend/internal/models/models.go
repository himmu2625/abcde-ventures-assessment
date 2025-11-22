package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents an application user. Password and Token fields are intentionally
// omitted from JSON responses to avoid leaking sensitive information.
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"uniqueIndex;not null;size:100" json:"username"`
	Password  string         `gorm:"not null" json:"-"` // hashed password, hidden in JSON
	Token     string         `gorm:"size:500" json:"-"` // current active token, hidden in JSON
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	Carts  []Cart  `gorm:"foreignKey:UserID" json:"carts,omitempty"`
	Orders []Order `gorm:"foreignKey:UserID" json:"orders,omitempty"`
}

// Item represents a product available for purchase.
type Item struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"not null;size:200" json:"name"`
	Description string         `gorm:"size:1000" json:"description,omitempty"`
	Price       float64        `gorm:"not null" json:"price"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Cart represents a user's shopping cart. There should be at most one cart per user
// enforced by the unique index on UserID.
type Cart struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"not null;uniqueIndex" json:"user_id"` // one cart per user
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	CartItems []CartItem `gorm:"foreignKey:CartID" json:"items,omitempty"`
}

// CartItem represents a single item entry in a cart along with its quantity.
type CartItem struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CartID    uint           `gorm:"not null;index" json:"cart_id"`
	ItemID    uint           `gorm:"not null;index" json:"item_id"`
	Quantity  int            `gorm:"not null;default:1" json:"quantity"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations (omitted from some JSON responses to avoid heavy nested payloads)
	Item Item `gorm:"foreignKey:ItemID" json:"item,omitempty"`
}

// Order stores a completed purchase. ItemsSnapshot can be used to keep a JSON
// snapshot of the purchased items for historical accuracy (optional).
type Order struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	UserID        uint           `gorm:"not null;index" json:"user_id"`
	CartID        uint           `gorm:"not null" json:"cart_id"`
	Total         float64        `gorm:"not null" json:"total"`
	Status        string         `gorm:"not null;default:completed;size:50" json:"status"`
	ItemsSnapshot string         `gorm:"type:text" json:"items_snapshot,omitempty"` // optional JSON snapshot
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// Associations
	OrderItems []OrderItem `gorm:"foreignKey:OrderID" json:"order_items,omitempty"`
}

// OrderItem is a snapshot record of an item inside an order.
// This keeps historical details even if the master Item record changes later.
type OrderItem struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	OrderID   uint           `gorm:"not null;index" json:"order_id"`
	ItemID    uint           `gorm:"not null;index" json:"item_id"`
	ItemName  string         `gorm:"not null;size:200" json:"item_name"`
	ItemPrice float64        `gorm:"not null" json:"item_price"`
	Quantity  int            `gorm:"not null" json:"quantity"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// AutoMigrate performs GORM automigration for all models used by the application.
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&Item{},
		&Cart{},
		&CartItem{},
		&Order{},
		&OrderItem{},
	)
}

// UserResponse defines a safe, public-facing representation of a user.
type UserResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

// ToResponse converts a User model to UserResponse, omitting sensitive fields.
func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		CreatedAt: u.CreatedAt,
	}
}

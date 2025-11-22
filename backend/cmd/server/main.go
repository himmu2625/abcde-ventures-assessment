package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"shopping-cart/internal/config"
	"shopping-cart/internal/handlers"
	"shopping-cart/internal/middleware"
	"shopping-cart/internal/models"
	"shopping-cart/internal/repository"
	"shopping-cart/internal/services"
)

func main() {
	// Load variables from .env file if present
	_ = godotenv.Load()

	// Initialize database connection
	db, err := config.InitDatabase()
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	// Run schema migrations
	if err := models.AutoMigrate(db); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}
	log.Println("Database migration completed")

	// Repositories
	userRepo := repository.NewUserRepository(db)
	itemRepo := repository.NewItemRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Services
	userService := services.NewUserService(userRepo)
	itemService := services.NewItemService(itemRepo)
	cartService := services.NewCartService(cartRepo, itemRepo)
	orderService := services.NewOrderService(orderRepo, cartRepo)

	// Handlers
	userHandler := handlers.NewUserHandler(userService)
	itemHandler := handlers.NewItemHandler(itemService)
	cartHandler := handlers.NewCartHandler(cartService)
	orderHandler := handlers.NewOrderHandler(orderService)

	// Router
	router := gin.Default()

	// CORS configuration
	allowedOrigins := os.Getenv("CORS_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost:5173,http://localhost:3000"
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Request logging
	router.Use(middleware.Logger())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Public user endpoints
	router.POST("/users", userHandler.CreateUser)
	router.POST("/users/login", userHandler.Login)

	// Public item endpoints
	router.POST("/items", itemHandler.CreateItem)
	router.GET("/items", itemHandler.ListItems)

	// Cart routes (authenticated where needed)
	router.GET("/carts", cartHandler.ListCarts)
	router.POST("/carts", middleware.AuthMiddleware(userRepo), cartHandler.AddToCart)

	// Order routes
	router.GET("/orders", orderHandler.ListOrders)
	router.POST("/orders", middleware.AuthMiddleware(userRepo), orderHandler.CreateOrder)

	// Server port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}

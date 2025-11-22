package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"shopping-cart/internal/config"
	"shopping-cart/internal/handlers"
	"shopping-cart/internal/middleware"
	"shopping-cart/internal/models"
	"shopping-cart/internal/repository"
	"shopping-cart/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type IntegrationTestSuite struct {
	suite.Suite
	router       *gin.Engine
	userHandler  *handlers.UserHandler
	itemHandler  *handlers.ItemHandler
	cartHandler  *handlers.CartHandler
	orderHandler *handlers.OrderHandler
	userRepo     *repository.UserRepository
}

func (suite *IntegrationTestSuite) SetupTest() {
	gin.SetMode(gin.TestMode)

	db, err := config.InitTestDatabase()
	suite.Require().NoError(err)

	err = models.AutoMigrate(db)
	suite.Require().NoError(err)

	// Initialize all repositories
	suite.userRepo = repository.NewUserRepository(db)
	itemRepo := repository.NewItemRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Initialize all services
	userService := services.NewUserService(suite.userRepo)
	itemService := services.NewItemService(itemRepo)
	cartService := services.NewCartService(cartRepo, itemRepo)
	orderService := services.NewOrderService(orderRepo, cartRepo)

	// Initialize all handlers
	suite.userHandler = handlers.NewUserHandler(userService)
	suite.itemHandler = handlers.NewItemHandler(itemService)
	suite.cartHandler = handlers.NewCartHandler(cartService)
	suite.orderHandler = handlers.NewOrderHandler(orderService)

	// Setup router with all routes
	suite.router = gin.New()

	// Public routes
	suite.router.POST("/users", suite.userHandler.CreateUser)
	suite.router.POST("/users/login", suite.userHandler.Login)
	suite.router.POST("/items", suite.itemHandler.CreateItem)
	suite.router.GET("/items", suite.itemHandler.ListItems)
	suite.router.GET("/carts", suite.cartHandler.ListCarts)
	suite.router.GET("/orders", suite.orderHandler.ListOrders)

	// Protected routes
	suite.router.POST("/carts", middleware.AuthMiddleware(suite.userRepo), suite.cartHandler.AddToCart)
	suite.router.POST("/orders", middleware.AuthMiddleware(suite.userRepo), suite.orderHandler.CreateOrder)
}

func (suite *IntegrationTestSuite) TestFullShoppingFlow() {
	// 1. Create a user
	createUserBody := map[string]string{
		"username": "shopper",
		"password": "shopperpass",
	}
	jsonBody, _ := json.Marshal(createUserBody)

	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	// 2. Login to get token
	loginBody := map[string]string{
		"username": "shopper",
		"password": "shopperpass",
	}
	jsonBody, _ = json.Marshal(loginBody)

	req, _ = http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var loginResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &loginResponse)
	token := loginResponse["token"].(string)
	assert.NotEmpty(suite.T(), token)

	// 3. Create items
	items := []map[string]interface{}{
		{"name": "Product A", "description": "Description A", "price": 25.00},
		{"name": "Product B", "description": "Description B", "price": 35.00},
	}

	var itemIDs []float64
	for _, item := range items {
		jsonBody, _ = json.Marshal(item)
		req, _ = http.NewRequest("POST", "/items", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w = httptest.NewRecorder()
		suite.router.ServeHTTP(w, req)
		assert.Equal(suite.T(), http.StatusCreated, w.Code)

		var itemResponse map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &itemResponse)
		itemIDs = append(itemIDs, itemResponse["id"].(float64))
	}

	// 4. Add items to cart
	for _, itemID := range itemIDs {
		addToCartBody := map[string]interface{}{
			"item_id":  uint(itemID),
			"quantity": 2,
		}
		jsonBody, _ = json.Marshal(addToCartBody)
		req, _ = http.NewRequest("POST", "/carts", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		w = httptest.NewRecorder()
		suite.router.ServeHTTP(w, req)
		assert.Equal(suite.T(), http.StatusOK, w.Code)
	}

	// 5. Check cart
	req, _ = http.NewRequest("GET", "/carts", nil)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var cartsResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &cartsResponse)
	carts := cartsResponse["carts"].([]interface{})
	assert.Len(suite.T(), carts, 1)

	// 6. Create order
	req, _ = http.NewRequest("POST", "/orders", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var orderResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &orderResponse)
	assert.Equal(suite.T(), "completed", orderResponse["status"])
	// Total should be (25*2 + 35*2) = 120.00
	assert.Equal(suite.T(), 120.00, orderResponse["total"])

	// 7. Check orders
	req, _ = http.NewRequest("GET", "/orders", nil)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var ordersResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &ordersResponse)
	orders := ordersResponse["orders"].([]interface{})
	assert.Len(suite.T(), orders, 1)
}

func (suite *IntegrationTestSuite) TestCartRequiresAuth() {
	// Create an item first
	itemBody := map[string]interface{}{
		"name":  "Test Item",
		"price": 10.00,
	}
	jsonBody, _ := json.Marshal(itemBody)
	req, _ := http.NewRequest("POST", "/items", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	var itemResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &itemResponse)

	// Try to add to cart without auth
	addToCartBody := map[string]interface{}{
		"item_id":  itemResponse["id"],
		"quantity": 1,
	}
	jsonBody, _ = json.Marshal(addToCartBody)
	req, _ = http.NewRequest("POST", "/carts", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

func (suite *IntegrationTestSuite) TestOrderRequiresAuth() {
	req, _ := http.NewRequest("POST", "/orders", nil)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

func (suite *IntegrationTestSuite) TestOrderWithEmptyCart() {
	// Create user and login
	createUserBody := map[string]string{
		"username": "emptycartuser",
		"password": "password123",
	}
	jsonBody, _ := json.Marshal(createUserBody)
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	loginBody := map[string]string{
		"username": "emptycartuser",
		"password": "password123",
	}
	jsonBody, _ = json.Marshal(loginBody)
	req, _ = http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	var loginResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &loginResponse)
	token := loginResponse["token"].(string)

	// Try to create order with no cart
	req, _ = http.NewRequest("POST", "/orders", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusNotFound, w.Code)
}

func (suite *IntegrationTestSuite) TestSingleActiveToken() {
	// Create user
	createUserBody := map[string]string{
		"username": "tokenuser",
		"password": "password123",
	}
	jsonBody, _ := json.Marshal(createUserBody)
	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	// First login
	loginBody := map[string]string{
		"username": "tokenuser",
		"password": "password123",
	}
	jsonBody, _ = json.Marshal(loginBody)
	req, _ = http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	var firstLoginResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &firstLoginResponse)
	firstToken := firstLoginResponse["token"].(string)

	// Second login (should invalidate first token)
	req, _ = http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	var secondLoginResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &secondLoginResponse)
	secondToken := secondLoginResponse["token"].(string)

	// Tokens should be different
	assert.NotEqual(suite.T(), firstToken, secondToken)

	// Create an item to test auth
	itemBody := map[string]interface{}{
		"name":  "Auth Test Item",
		"price": 10.00,
	}
	jsonBody, _ = json.Marshal(itemBody)
	req, _ = http.NewRequest("POST", "/items", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	var itemResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &itemResponse)

	// First token should no longer work
	addToCartBody := map[string]interface{}{
		"item_id":  itemResponse["id"],
		"quantity": 1,
	}
	jsonBody, _ = json.Marshal(addToCartBody)
	req, _ = http.NewRequest("POST", "/carts", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+firstToken)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)

	// Second token should work
	req, _ = http.NewRequest("POST", "/carts", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+secondToken)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	assert.Equal(suite.T(), http.StatusOK, w.Code)
}

func TestIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(IntegrationTestSuite))
}

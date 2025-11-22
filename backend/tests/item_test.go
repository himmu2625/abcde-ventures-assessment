package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"shopping-cart/internal/config"
	"shopping-cart/internal/handlers"
	"shopping-cart/internal/models"
	"shopping-cart/internal/repository"
	"shopping-cart/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ItemTestSuite struct {
	suite.Suite
	router      *gin.Engine
	itemHandler *handlers.ItemHandler
	itemRepo    *repository.ItemRepository
}

func (suite *ItemTestSuite) SetupTest() {
	gin.SetMode(gin.TestMode)

	db, err := config.InitTestDatabase()
	suite.Require().NoError(err)

	err = models.AutoMigrate(db)
	suite.Require().NoError(err)

	suite.itemRepo = repository.NewItemRepository(db)
	itemService := services.NewItemService(suite.itemRepo)
	suite.itemHandler = handlers.NewItemHandler(itemService)

	suite.router = gin.New()
	suite.router.POST("/items", suite.itemHandler.CreateItem)
	suite.router.GET("/items", suite.itemHandler.ListItems)
}

func (suite *ItemTestSuite) TestCreateItem_Success() {
	body := map[string]interface{}{
		"name":        "Test Item",
		"description": "A test item description",
		"price":       99.99,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/items", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Test Item", response["name"])
	assert.Equal(suite.T(), "A test item description", response["description"])
	assert.Equal(suite.T(), 99.99, response["price"])
}

func (suite *ItemTestSuite) TestCreateItem_MissingName() {
	body := map[string]interface{}{
		"description": "A test item",
		"price":       99.99,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/items", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

func (suite *ItemTestSuite) TestCreateItem_InvalidPrice() {
	body := map[string]interface{}{
		"name":        "Test Item",
		"description": "A test item",
		"price":       -10.00,
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/items", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

func (suite *ItemTestSuite) TestListItems_Empty() {
	req, _ := http.NewRequest("GET", "/items", nil)

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response["items"])
}

func (suite *ItemTestSuite) TestListItems_WithItems() {
	// Create some items first
	items := []map[string]interface{}{
		{"name": "Item 1", "description": "Desc 1", "price": 10.00},
		{"name": "Item 2", "description": "Desc 2", "price": 20.00},
	}

	for _, item := range items {
		jsonBody, _ := json.Marshal(item)
		req, _ := http.NewRequest("POST", "/items", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		suite.router.ServeHTTP(w, req)
	}

	// Now list items
	req, _ := http.NewRequest("GET", "/items", nil)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	itemsList := response["items"].([]interface{})
	assert.Len(suite.T(), itemsList, 2)
}

func TestItemTestSuite(t *testing.T) {
	suite.Run(t, new(ItemTestSuite))
}

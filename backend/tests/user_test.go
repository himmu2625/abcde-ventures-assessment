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

type UserTestSuite struct {
	suite.Suite
	router      *gin.Engine
	userHandler *handlers.UserHandler
	userRepo    *repository.UserRepository
}

func (suite *UserTestSuite) SetupTest() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Initialize test database
	db, err := config.InitTestDatabase()
	suite.Require().NoError(err)

	// Run migrations
	err = models.AutoMigrate(db)
	suite.Require().NoError(err)

	// Initialize components
	suite.userRepo = repository.NewUserRepository(db)
	userService := services.NewUserService(suite.userRepo)
	suite.userHandler = handlers.NewUserHandler(userService)

	// Setup router
	suite.router = gin.New()
	suite.router.POST("/users", suite.userHandler.CreateUser)
	suite.router.POST("/users/login", suite.userHandler.Login)
}

func (suite *UserTestSuite) TestCreateUser_Success() {
	body := map[string]string{
		"username": "newuser",
		"password": "testpassword",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "newuser", response["username"])
	assert.NotNil(suite.T(), response["id"])
}

func (suite *UserTestSuite) TestCreateUser_DuplicateUsername() {
	// Create first user
	body := map[string]string{
		"username": "duplicateuser",
		"password": "testpassword",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	// Try to create user with same username
	req, _ = http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusConflict, w.Code)
}

func (suite *UserTestSuite) TestCreateUser_MissingUsername() {
	body := map[string]string{
		"password": "testpassword",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

func (suite *UserTestSuite) TestCreateUser_MissingPassword() {
	body := map[string]string{
		"username": "testuser",
	}
	jsonBody, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

func (suite *UserTestSuite) TestLogin_Success() {
	// First create a user
	createBody := map[string]string{
		"username": "loginuser",
		"password": "loginpassword",
	}
	jsonBody, _ := json.Marshal(createBody)

	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	// Now try to login
	loginBody := map[string]string{
		"username": "loginuser",
		"password": "loginpassword",
	}
	jsonBody, _ = json.Marshal(loginBody)

	req, _ = http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), response["token"])
	assert.NotNil(suite.T(), response["user"])
}

func (suite *UserTestSuite) TestLogin_InvalidPassword() {
	// First create a user
	createBody := map[string]string{
		"username": "wrongpassuser",
		"password": "correctpassword",
	}
	jsonBody, _ := json.Marshal(createBody)

	req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	// Try to login with wrong password
	loginBody := map[string]string{
		"username": "wrongpassuser",
		"password": "wrongpassword",
	}
	jsonBody, _ = json.Marshal(loginBody)

	req, _ = http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

func (suite *UserTestSuite) TestLogin_NonExistentUser() {
	loginBody := map[string]string{
		"username": "nonexistent",
		"password": "somepassword",
	}
	jsonBody, _ := json.Marshal(loginBody)

	req, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

func TestUserTestSuite(t *testing.T) {
	suite.Run(t, new(UserTestSuite))
}

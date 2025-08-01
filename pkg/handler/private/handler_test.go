package private

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/usecase/mocks"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestPrivateHandler_CreateUser(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPrivateHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		requestBody := CreateUserRequest{
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RolePrivate,
		}

		mockUserUsecase.On("CreateUser", mock.Anything, mock.MatchedBy(func(user *domain.User) bool {
			return user.Name == "Test User" && user.Email == "test@example.com" && user.Role == domain.RolePrivate
		})).Return(nil).Once()

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "id")
		assert.Equal(t, "Test User", response["name"])
		assert.Equal(t, "test@example.com", response["email"])
		assert.Equal(t, string(domain.RolePrivate), response["role"])

		mockUserUsecase.AssertExpectations(t)
	})

	t.Run("invalid request body", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		requestBody := map[string]interface{}{
			"name": "", // Missing required name
		}

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrInvalidInput.Code, response["code"])
	})

	t.Run("usecase error", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		requestBody := CreateUserRequest{
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RolePrivate,
		}

		mockUserUsecase.On("CreateUser", mock.Anything, mock.Anything).Return(domain.ErrDuplicateUser).Once()

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrDuplicateUser.Code, response["code"])

		mockUserUsecase.AssertExpectations(t)
	})
}

func TestPrivateHandler_UpdateUser(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPrivateHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		userID := "user123"
		existingUser := &domain.User{
			ID:        userID,
			Name:      "Old Name",
			Email:     "old@example.com",
			Role:      domain.RolePrivate,
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now().Add(-1 * time.Hour),
		}

		requestBody := UpdateUserRequest{
			Name:  "New Name",
			Email: "new@example.com",
		}

		mockUserUsecase.On("GetUser", mock.Anything, userID).Return(existingUser, nil).Once()
		mockUserUsecase.On("UpdateUser", mock.Anything, userID, mock.MatchedBy(func(user *domain.User) bool {
			return user.Name == "New Name" && user.Email == "new@example.com"
		})).Return(nil).Once()

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("PUT", "/api/v1/users/"+userID, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, userID, response["id"])
		assert.Equal(t, "New Name", response["name"])
		assert.Equal(t, "new@example.com", response["email"])

		mockUserUsecase.AssertExpectations(t)
	})

	t.Run("user not found", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		userID := "nonexistent"
		requestBody := UpdateUserRequest{
			Name: "New Name",
		}

		mockUserUsecase.On("GetUser", mock.Anything, userID).Return(nil, domain.ErrUserNotFound).Once()

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("PUT", "/api/v1/users/"+userID, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrUserNotFound.Code, response["code"])

		mockUserUsecase.AssertExpectations(t)
	})
}

func TestPrivateHandler_GetPrivateData(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPrivateHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		userID := "user123"
		expectedData := &domain.PrivateData{
			UserID:      userID,
			Preferences: map[string]interface{}{"theme": "dark"},
			Analytics: &domain.AnalyticsData{
				PageViews:   100,
				SessionTime: 3600,
			},
		}

		mockSystemUsecase.On("GetPrivateData", mock.Anything, userID).Return(expectedData, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/users/"+userID+"/data", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response domain.PrivateData
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, userID, response.UserID)
		assert.Equal(t, "dark", response.Preferences["theme"])

		mockSystemUsecase.AssertExpectations(t)
	})

	t.Run("empty user ID", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		req, _ := http.NewRequest("GET", "/api/v1/users//data", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrInvalidInput.Code, response["code"])
	})

	t.Run("usecase error", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		userID := "user123"
		mockSystemUsecase.On("GetPrivateData", mock.Anything, userID).Return(nil, domain.ErrUserNotFound).Once()

		req, _ := http.NewRequest("GET", "/api/v1/users/"+userID+"/data", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrUserNotFound.Code, response["code"])

		mockSystemUsecase.AssertExpectations(t)
	})
}

func TestPrivateHandler_GetProfile(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPrivateHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success with private data", func(t *testing.T) {
		router := setupTestRouter()
		// Add middleware to set user_id in context
		router.Use(func(c *gin.Context) {
			c.Set("user_id", "user123")
			c.Next()
		})
		handler.RegisterRoutes(router)

		userID := "user123"
		user := &domain.User{
			ID:    userID,
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RolePrivate,
		}
		privateData := &domain.PrivateData{
			UserID:      userID,
			Preferences: map[string]interface{}{"theme": "dark"},
		}

		mockUserUsecase.On("GetUser", mock.Anything, userID).Return(user, nil).Once()
		mockSystemUsecase.On("GetPrivateData", mock.Anything, userID).Return(privateData, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/profile", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "user")
		assert.Contains(t, response, "private_data")

		userResponse := response["user"].(map[string]interface{})
		assert.Equal(t, userID, userResponse["id"])
		assert.Equal(t, "Test User", userResponse["name"])

		mockUserUsecase.AssertExpectations(t)
		mockSystemUsecase.AssertExpectations(t)
	})

	t.Run("missing user_id in context", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		req, _ := http.NewRequest("GET", "/api/v1/profile", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrUnauthorized.Code, response["code"])
	})

	t.Run("invalid user_id type in context", func(t *testing.T) {
		router := setupTestRouter()
		// Add middleware to set invalid user_id type in context
		router.Use(func(c *gin.Context) {
			c.Set("user_id", 123) // Invalid type (int instead of string)
			c.Next()
		})
		handler.RegisterRoutes(router)

		req, _ := http.NewRequest("GET", "/api/v1/profile", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrUnauthorized.Code, response["code"])
	})
}

func TestPrivateHandler_RegisterRoutes(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPrivateHandler(mockUserUsecase, mockSystemUsecase)

	router := setupTestRouter()
	handler.RegisterRoutes(router)

	// Test that routes are registered
	routes := router.Routes()

	expectedRoutes := []string{
		"POST /api/v1/users",
		"PUT /api/v1/users/:id",
		"GET /api/v1/users/:id/data",
		"GET /api/v1/profile",
	}

	registeredRoutes := make([]string, 0, len(routes))
	for _, route := range routes {
		registeredRoutes = append(registeredRoutes, route.Method+" "+route.Path)
	}

	for _, expectedRoute := range expectedRoutes {
		assert.Contains(t, registeredRoutes, expectedRoute)
	}
}

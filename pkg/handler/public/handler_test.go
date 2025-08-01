package public

import (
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

func TestPublicHandler_GetUsers(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPublicHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		users := []*domain.User{
			{
				ID:        "user1",
				Name:      "Public User 1",
				Email:     "user1@example.com",
				Role:      domain.RolePublic,
				CreatedAt: time.Now(),
			},
			{
				ID:        "user2",
				Name:      "Private User",
				Email:     "user2@example.com",
				Role:      domain.RolePrivate,
				CreatedAt: time.Now(),
			},
			{
				ID:        "user3",
				Name:      "Public User 2",
				Email:     "user3@example.com",
				Role:      domain.RolePublic,
				CreatedAt: time.Now(),
			},
		}

		mockUserUsecase.On("GetAllUsers", mock.Anything, mock.AnythingOfType("repository.UserFilters")).Return(users, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/users", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)

		// Should only return public users
		responseUsers := response["users"].([]interface{})
		assert.Equal(t, 2, len(responseUsers)) // Only 2 public users
		assert.Equal(t, 2, int(response["count"].(float64)))

		// Check that only public users are returned and sensitive info is filtered
		for _, user := range responseUsers {
			userMap := user.(map[string]interface{})
			assert.Contains(t, userMap, "id")
			assert.Contains(t, userMap, "name")
			assert.Contains(t, userMap, "created_at")
			assert.NotContains(t, userMap, "email") // Email should be filtered out
			assert.NotContains(t, userMap, "role")  // Role should be filtered out
		}

		mockUserUsecase.AssertExpectations(t)
	})

	t.Run("with query parameters", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		users := []*domain.User{
			{
				ID:        "user1",
				Name:      "Public User",
				Email:     "user1@example.com",
				Role:      domain.RolePublic,
				CreatedAt: time.Now(),
			},
		}

		mockUserUsecase.On("GetAllUsers", mock.Anything, mock.AnythingOfType("repository.UserFilters")).Return(users, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/users?limit=5&offset=10&sort_by=name&sort_order=asc&role=public", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		mockUserUsecase.AssertExpectations(t)
	})

	t.Run("usecase error", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		mockUserUsecase.On("GetAllUsers", mock.Anything, mock.Anything).Return(nil, domain.ErrInternalServer).Once()

		req, _ := http.NewRequest("GET", "/api/v1/users", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrInternalServer.Code, response["code"])

		mockUserUsecase.AssertExpectations(t)
	})
}

func TestPublicHandler_GetPublicInfo(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPublicHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		expectedInfo := &domain.PublicInfo{
			ServiceName: "Test Service",
			Version:     "1.0.0",
			Status:      "active",
		}

		mockSystemUsecase.On("GetPublicInfo", mock.Anything).Return(expectedInfo, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/info", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response domain.PublicInfo
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, expectedInfo.ServiceName, response.ServiceName)
		assert.Equal(t, expectedInfo.Version, response.Version)
		assert.Equal(t, expectedInfo.Status, response.Status)

		mockSystemUsecase.AssertExpectations(t)
	})

	t.Run("usecase error", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		mockSystemUsecase.On("GetPublicInfo", mock.Anything).Return(nil, domain.ErrServiceUnavailable).Once()

		req, _ := http.NewRequest("GET", "/api/v1/info", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrServiceUnavailable.Code, response["code"])

		mockSystemUsecase.AssertExpectations(t)
	})
}

func TestPublicHandler_HealthCheck(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPublicHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		req, _ := http.NewRequest("GET", "/api/v1/health", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)

		assert.Equal(t, "healthy", response["status"])
		assert.Equal(t, "multi-api-server", response["service"])
		assert.Equal(t, "1.0.0", response["version"])
		assert.Contains(t, response, "timestamp")
	})
}

func TestPublicHandler_RegisterRoutes(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPublicHandler(mockUserUsecase, mockSystemUsecase)

	router := setupTestRouter()
	handler.RegisterRoutes(router)

	// Test that routes are registered
	routes := router.Routes()

	expectedRoutes := []string{
		"GET /api/v1/users",
		"GET /api/v1/info",
		"GET /api/v1/health",
	}

	registeredRoutes := make([]string, 0, len(routes))
	for _, route := range routes {
		registeredRoutes = append(registeredRoutes, route.Method+" "+route.Path)
	}

	for _, expectedRoute := range expectedRoutes {
		assert.Contains(t, registeredRoutes, expectedRoute)
	}
}

func TestPublicHandler_HandleError(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewPublicHandler(mockUserUsecase, mockSystemUsecase).(*publicHandler)

	t.Run("app error", func(t *testing.T) {
		router := setupTestRouter()
		router.GET("/test", func(c *gin.Context) {
			handler.handleError(c, domain.ErrUserNotFound)
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrUserNotFound.Code, response["code"])
	})

	t.Run("generic error", func(t *testing.T) {
		router := setupTestRouter()
		router.GET("/test", func(c *gin.Context) {
			handler.handleError(c, assert.AnError)
		})

		req, _ := http.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrInternalServer.Code, response["code"])
	})
}

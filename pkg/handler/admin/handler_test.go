package admin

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

func TestAdminHandler_GetAllUsers(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewAdminHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		users := []*domain.User{
			{
				ID:        "user1",
				Name:      "User 1",
				Email:     "user1@example.com",
				Role:      domain.RolePublic,
				CreatedAt: time.Now(),
			},
			{
				ID:        "user2",
				Name:      "User 2",
				Email:     "user2@example.com",
				Role:      domain.RolePrivate,
				CreatedAt: time.Now(),
			},
			{
				ID:        "admin1",
				Name:      "Admin 1",
				Email:     "admin1@example.com",
				Role:      domain.RoleAdmin,
				CreatedAt: time.Now(),
			},
		}

		mockUserUsecase.On("GetAllUsers", mock.Anything, mock.AnythingOfType("repository.UserFilters")).Return(users, nil).Once()
		mockUserUsecase.On("GetUserCount", mock.Anything).Return(3, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/users", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)

		// Admin should see all users with full information
		responseUsers := response["users"].([]interface{})
		assert.Equal(t, 3, len(responseUsers))
		assert.Equal(t, 3, int(response["count"].(float64)))
		assert.Equal(t, 3, int(response["total_count"].(float64)))

		// Check that all user information is returned (admin has full access)
		for _, user := range responseUsers {
			userMap := user.(map[string]interface{})
			assert.Contains(t, userMap, "id")
			assert.Contains(t, userMap, "name")
			assert.Contains(t, userMap, "email")
			assert.Contains(t, userMap, "role")
			assert.Contains(t, userMap, "created_at")
			assert.Contains(t, userMap, "updated_at")
		}

		mockUserUsecase.AssertExpectations(t)
	})

	t.Run("with query parameters", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		users := []*domain.User{
			{
				ID:        "admin1",
				Name:      "Admin User",
				Email:     "admin1@example.com",
				Role:      domain.RoleAdmin,
				CreatedAt: time.Now(),
			},
		}

		mockUserUsecase.On("GetAllUsers", mock.Anything, mock.AnythingOfType("repository.UserFilters")).Return(users, nil).Once()
		mockUserUsecase.On("GetUserCount", mock.Anything).Return(1, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/users?limit=5&offset=0&role=admin", nil)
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

func TestAdminHandler_DeleteUser(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewAdminHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		// Add middleware to set admin user_id in context
		router.Use(func(c *gin.Context) {
			c.Set("user_id", "admin123")
			c.Next()
		})
		handler.RegisterRoutes(router)

		userID := "user123"
		userToDelete := &domain.User{
			ID:    userID,
			Name:  "User to Delete",
			Email: "delete@example.com",
			Role:  domain.RolePublic,
		}

		mockUserUsecase.On("GetUser", mock.Anything, userID).Return(userToDelete, nil).Once()
		mockUserUsecase.On("DeleteUser", mock.Anything, userID).Return(nil).Once()

		req, _ := http.NewRequest("DELETE", "/api/v1/users/"+userID, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "message")
		assert.Contains(t, response, "deleted_user")
		assert.Equal(t, "admin123", response["deleted_by"])

		deletedUser := response["deleted_user"].(map[string]interface{})
		assert.Equal(t, userID, deletedUser["id"])
		assert.Equal(t, "User to Delete", deletedUser["name"])

		mockUserUsecase.AssertExpectations(t)
	})

	t.Run("cannot delete own account", func(t *testing.T) {
		router := setupTestRouter()
		// Add middleware to set admin user_id in context
		router.Use(func(c *gin.Context) {
			c.Set("user_id", "admin123")
			c.Next()
		})
		handler.RegisterRoutes(router)

		userID := "admin123" // Same as admin user ID

		req, _ := http.NewRequest("DELETE", "/api/v1/users/"+userID, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrInvalidInput.Code, response["code"])
		assert.Contains(t, response["details"], "cannot delete your own account")
	})

	t.Run("missing admin user_id in context", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		userID := "user123"

		req, _ := http.NewRequest("DELETE", "/api/v1/users/"+userID, nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrUnauthorized.Code, response["code"])
	})

	t.Run("user not found", func(t *testing.T) {
		router := setupTestRouter()
		// Add middleware to set admin user_id in context
		router.Use(func(c *gin.Context) {
			c.Set("user_id", "admin123")
			c.Next()
		})
		handler.RegisterRoutes(router)

		userID := "nonexistent"

		mockUserUsecase.On("GetUser", mock.Anything, userID).Return(nil, domain.ErrUserNotFound).Once()

		req, _ := http.NewRequest("DELETE", "/api/v1/users/"+userID, nil)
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

func TestAdminHandler_GetSystemStats(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewAdminHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		expectedStats := &domain.SystemStats{
			UserCount:      10,
			ActiveSessions: 5,
			LastUpdated:    time.Now(),
		}

		publicUsers := []*domain.User{{ID: "1", Role: domain.RolePublic}}
		privateUsers := []*domain.User{{ID: "2", Role: domain.RolePrivate}, {ID: "3", Role: domain.RolePrivate}}
		adminUsers := []*domain.User{{ID: "4", Role: domain.RoleAdmin}}

		mockSystemUsecase.On("GetSystemStats", mock.Anything).Return(expectedStats, nil).Once()
		mockUserUsecase.On("GetUsersByRole", mock.Anything, domain.RolePublic).Return(publicUsers, nil).Once()
		mockUserUsecase.On("GetUsersByRole", mock.Anything, domain.RolePrivate).Return(privateUsers, nil).Once()
		mockUserUsecase.On("GetUsersByRole", mock.Anything, domain.RoleAdmin).Return(adminUsers, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/stats", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)

		assert.Contains(t, response, "system_stats")
		assert.Contains(t, response, "users_by_role")
		assert.Contains(t, response, "server_info")

		usersByRole := response["users_by_role"].(map[string]interface{})
		assert.Equal(t, float64(1), usersByRole["public"])
		assert.Equal(t, float64(2), usersByRole["private"])
		assert.Equal(t, float64(1), usersByRole["admin"])

		mockSystemUsecase.AssertExpectations(t)
		mockUserUsecase.AssertExpectations(t)
	})

	t.Run("with refresh", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		expectedStats := &domain.SystemStats{
			UserCount:      15,
			ActiveSessions: 8,
			LastUpdated:    time.Now(),
		}

		mockSystemUsecase.On("RefreshSystemStats", mock.Anything).Return(nil).Once()
		mockSystemUsecase.On("GetSystemStats", mock.Anything).Return(expectedStats, nil).Once()
		mockUserUsecase.On("GetUsersByRole", mock.Anything, domain.RolePublic).Return([]*domain.User{}, nil).Once()
		mockUserUsecase.On("GetUsersByRole", mock.Anything, domain.RolePrivate).Return([]*domain.User{}, nil).Once()
		mockUserUsecase.On("GetUsersByRole", mock.Anything, domain.RoleAdmin).Return([]*domain.User{}, nil).Once()

		req, _ := http.NewRequest("GET", "/api/v1/stats?refresh=true", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		mockSystemUsecase.AssertExpectations(t)
		mockUserUsecase.AssertExpectations(t)
	})
}

func TestAdminHandler_MaintenanceMode(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewAdminHandler(mockUserUsecase, mockSystemUsecase)

	t.Run("success", func(t *testing.T) {
		router := setupTestRouter()
		// Add middleware to set admin user_id in context
		router.Use(func(c *gin.Context) {
			c.Set("user_id", "admin123")
			c.Next()
		})
		handler.RegisterRoutes(router)

		requestBody := MaintenanceModeRequest{
			Status: "maintenance",
			Reason: "System upgrade",
		}

		mockSystemUsecase.On("UpdateServiceStatus", mock.Anything, "maintenance").Return(nil).Once()

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("POST", "/api/v1/maintenance", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Contains(t, response, "message")
		assert.Equal(t, "maintenance", response["new_status"])
		assert.Equal(t, "admin123", response["updated_by"])
		assert.Equal(t, "System upgrade", response["reason"])

		mockSystemUsecase.AssertExpectations(t)
	})

	t.Run("invalid status", func(t *testing.T) {
		router := setupTestRouter()
		// Add middleware to set admin user_id in context
		router.Use(func(c *gin.Context) {
			c.Set("user_id", "admin123")
			c.Next()
		})
		handler.RegisterRoutes(router)

		requestBody := MaintenanceModeRequest{
			Status: "invalid",
		}

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("POST", "/api/v1/maintenance", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrInvalidInput.Code, response["code"])
		assert.Contains(t, response["details"], "status must be one of")
	})

	t.Run("missing admin user_id in context", func(t *testing.T) {
		router := setupTestRouter()
		handler.RegisterRoutes(router)

		requestBody := MaintenanceModeRequest{
			Status: "maintenance",
		}

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("POST", "/api/v1/maintenance", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.ErrUnauthorized.Code, response["code"])
	})
}

func TestAdminHandler_RegisterRoutes(t *testing.T) {
	mockUserUsecase := new(mocks.MockUserUsecase)
	mockSystemUsecase := new(mocks.MockSystemUsecase)
	handler := NewAdminHandler(mockUserUsecase, mockSystemUsecase)

	router := setupTestRouter()
	handler.RegisterRoutes(router)

	// Test that routes are registered
	routes := router.Routes()

	expectedRoutes := []string{
		"GET /api/v1/users",
		"DELETE /api/v1/users/:id",
		"GET /api/v1/stats",
		"POST /api/v1/maintenance",
	}

	registeredRoutes := make([]string, 0, len(routes))
	for _, route := range routes {
		registeredRoutes = append(registeredRoutes, route.Method+" "+route.Path)
	}

	for _, expectedRoute := range expectedRoutes {
		assert.Contains(t, registeredRoutes, expectedRoute)
	}
}

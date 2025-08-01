package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/infrastructure/database"
	"multi-api-server/pkg/handler/admin"
	"multi-api-server/pkg/handler/private"
	"multi-api-server/pkg/handler/public"
	"multi-api-server/pkg/server"
)

// TestAPIServerIntegration tests the complete API server functionality
func TestAPIServerIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Skip if no test database is available
	t.Skip("Requires test database setup with proper schema and test data")

	// Test configuration
	config := &domain.Config{
		Server: domain.ServerConfig{
			PublicPort:  8080,
			PrivatePort: 8081,
			AdminPort:   8082,
		},
		Database: domain.DatabaseConfig{
			Host:            "localhost",
			Port:            5432,
			Database:        "test_db",
			PublicUser:      "public_user",
			PublicPassword:  "public_pass",
			PrivateUser:     "private_user",
			PrivatePassword: "private_pass",
			AdminUser:       "admin_user",
			AdminPassword:   "admin_pass",
			MaxOpenConns:    10,
			MaxIdleConns:    5,
		},
		Auth: domain.AuthConfig{
			JWTSecret:   "test_secret",
			AdminAPIKey: "test_admin_key",
			TokenExpiry: 3600,
		},
	}

	ctx := context.Background()

	t.Run("public API server", func(t *testing.T) {
		testPublicAPIServer(t, ctx, config)
	})

	t.Run("private API server", func(t *testing.T) {
		testPrivateAPIServer(t, ctx, config)
	})

	t.Run("admin API server", func(t *testing.T) {
		testAdminAPIServer(t, ctx, config)
	})

	t.Run("cross-server isolation", func(t *testing.T) {
		testCrossServerIsolation(t, ctx, config)
	})
}

func testPublicAPIServer(t *testing.T, ctx context.Context, config *domain.Config) {
	// Create public API server
	container, err := server.NewContainer(config, domain.PublicServer)
	if err != nil {
		t.Skipf("Failed to create container: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()

	publicHandler := public.NewPublicHandler(container.GetUserUsecase(), container.GetSystemUsecase())
	publicHandler.RegisterRoutes(router)

	t.Run("health check", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/health", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, "healthy", response["status"])
		assert.Equal(t, "multi-api-server", response["service"])
	})

	t.Run("get public info", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/info", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response domain.PublicInfo
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.NotEmpty(t, response.ServiceName)
		assert.NotEmpty(t, response.Version)
		assert.NotEmpty(t, response.Status)
	})

	t.Run("get users (public only)", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/users", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Contains(t, response, "users")
		assert.Contains(t, response, "count")

		users := response["users"].([]interface{})
		for _, user := range users {
			userMap := user.(map[string]interface{})
			// Public API should not expose sensitive information
			assert.NotContains(t, userMap, "email")
			assert.NotContains(t, userMap, "role")
			assert.Contains(t, userMap, "id")
			assert.Contains(t, userMap, "name")
		}
	})

	t.Run("private endpoints should not be accessible", func(t *testing.T) {
		// Try to access private endpoint
		req, _ := http.NewRequest("POST", "/api/v1/users", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func testPrivateAPIServer(t *testing.T, ctx context.Context, config *domain.Config) {
	// Create private API server
	container, err := server.NewContainer(config, domain.PrivateServer)
	if err != nil {
		t.Skipf("Failed to create container: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Add mock authentication middleware for testing
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "test_user_123")
		c.Next()
	})

	privateHandler := private.NewPrivateHandler(container.GetUserUsecase(), container.GetSystemUsecase())
	privateHandler.RegisterRoutes(router)

	t.Run("create user", func(t *testing.T) {
		requestBody := map[string]interface{}{
			"name":  "Test User",
			"email": "test@example.com",
			"role":  "private",
		}

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// May fail if user already exists, but should not be 500
		assert.NotEqual(t, http.StatusInternalServerError, w.Code)

		if w.Code == http.StatusCreated {
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			assert.Contains(t, response, "id")
			assert.Equal(t, "Test User", response["name"])
			assert.Equal(t, "test@example.com", response["email"])
		}
	})

	t.Run("get profile", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/profile", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// May return 404 if test user doesn't exist
		if w.Code == http.StatusOK {
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)

			assert.Contains(t, response, "user")
		}
	})

	t.Run("public endpoints should not be accessible", func(t *testing.T) {
		// Try to access public endpoint
		req, _ := http.NewRequest("GET", "/api/v1/health", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func testAdminAPIServer(t *testing.T, ctx context.Context, config *domain.Config) {
	// Create admin API server
	container, err := server.NewContainer(config, domain.AdminServer)
	if err != nil {
		t.Skipf("Failed to create container: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Add mock authentication middleware for testing
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "admin_123")
		c.Next()
	})

	adminHandler := admin.NewAdminHandler(container.GetUserUsecase(), container.GetSystemUsecase())
	adminHandler.RegisterRoutes(router)

	t.Run("get all users", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/users", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Contains(t, response, "users")
		assert.Contains(t, response, "count")

		users := response["users"].([]interface{})
		for _, user := range users {
			userMap := user.(map[string]interface{})
			// Admin API should expose all information
			assert.Contains(t, userMap, "id")
			assert.Contains(t, userMap, "name")
			assert.Contains(t, userMap, "email")
			assert.Contains(t, userMap, "role")
		}
	})

	t.Run("get system stats", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/v1/stats", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Contains(t, response, "system_stats")
		assert.Contains(t, response, "users_by_role")
		assert.Contains(t, response, "server_info")
	})

	t.Run("maintenance mode", func(t *testing.T) {
		requestBody := map[string]interface{}{
			"status": "maintenance",
			"reason": "Integration test",
		}

		body, _ := json.Marshal(requestBody)
		req, _ := http.NewRequest("POST", "/api/v1/maintenance", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Contains(t, response, "message")
		assert.Equal(t, "maintenance", response["new_status"])
		assert.Equal(t, "admin_123", response["updated_by"])
	})

	t.Run("private endpoints should not be accessible", func(t *testing.T) {
		// Try to access private endpoint
		req, _ := http.NewRequest("GET", "/api/v1/profile", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func testCrossServerIsolation(t *testing.T, ctx context.Context, config *domain.Config) {
	t.Run("different servers use different database connections", func(t *testing.T) {
		// Create containers for different server types
		publicContainer, err := server.NewContainer(config, domain.PublicServer)
		if err != nil {
			t.Skipf("Failed to create public container: %v", err)
		}

		privateContainer, err := server.NewContainer(config, domain.PrivateServer)
		if err != nil {
			t.Skipf("Failed to create private container: %v", err)
		}

		adminContainer, err := server.NewContainer(config, domain.AdminServer)
		if err != nil {
			t.Skipf("Failed to create admin container: %v", err)
		}

		// Verify that containers are different instances
		assert.NotSame(t, publicContainer, privateContainer)
		assert.NotSame(t, privateContainer, adminContainer)
		assert.NotSame(t, publicContainer, adminContainer)

		// Verify that usecases are different instances (they should use different DB connections)
		assert.NotSame(t, publicContainer.GetUserUsecase(), privateContainer.GetUserUsecase())
		assert.NotSame(t, privateContainer.GetUserUsecase(), adminContainer.GetUserUsecase())
	})

	t.Run("RLS isolation test", func(t *testing.T) {
		// This test would verify that different server types can only access
		// data they're supposed to access based on RLS policies
		// This requires proper RLS setup in the test database
		t.Skip("Requires RLS-enabled test database with proper policies")

		// Example test structure:
		// 1. Create test data with different visibility levels
		// 2. Query from public server - should only see public data
		// 3. Query from private server - should see public + private data
		// 4. Query from admin server - should see all data
	})
}

// TestServerLifecycle tests server startup and shutdown
func TestServerLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	t.Skip("Requires test database setup")

	config := &domain.Config{
		Server: domain.ServerConfig{
			PublicPort:  0, // Use random port for testing
			PrivatePort: 0,
			AdminPort:   0,
		},
		Database: domain.DatabaseConfig{
			Host:           "localhost",
			Port:           5432,
			Database:       "test_db",
			PublicUser:     "test_user",
			PublicPassword: "test_password",
			MaxOpenConns:   5,
			MaxIdleConns:   2,
		},
	}

	t.Run("server startup and shutdown", func(t *testing.T) {
		// Test that servers can start and stop cleanly
		container, err := server.NewContainer(config, domain.PublicServer)
		if err != nil {
			t.Skipf("Failed to create container: %v", err)
		}
		defer container.Close()

		serverFactory := server.NewServerFactory()

		publicServer, err := serverFactory.CreateServer(domain.PublicServer, config, container)
		if err != nil {
			t.Skipf("Failed to create server: %v", err)
		}

		// Start server in goroutine
		errChan := make(chan error, 1)
		go func() {
			errChan <- publicServer.Start()
		}()

		// Give server time to start
		time.Sleep(100 * time.Millisecond)

		// Stop server
		err = publicServer.Stop()
		assert.NoError(t, err)

		// Check that start goroutine completed
		select {
		case err := <-errChan:
			// Server should stop cleanly
			assert.NoError(t, err)
		case <-time.After(5 * time.Second):
			t.Error("Server did not stop within timeout")
		}
	})

	t.Run("graceful shutdown", func(t *testing.T) {
		// Test graceful shutdown functionality
		t.Skip("Requires implementation of graceful shutdown test")
	})
}

// TestDatabaseConnectivity tests database connectivity for different server types
func TestDatabaseConnectivity(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	t.Skip("Requires test database setup with RLS users")

	config := domain.DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		Database:        "test_db",
		PublicUser:      "public_user",
		PublicPassword:  "public_pass",
		PrivateUser:     "private_user",
		PrivatePassword: "private_pass",
		AdminUser:       "admin_user",
		AdminPassword:   "admin_pass",
		MaxOpenConns:    10,
		MaxIdleConns:    5,
	}

	manager := database.NewManager(config)

	serverTypes := []domain.ServerType{
		domain.PublicServer,
		domain.PrivateServer,
		domain.AdminServer,
	}

	for _, serverType := range serverTypes {
		t.Run(fmt.Sprintf("connectivity for %s server", serverType), func(t *testing.T) {
			conn, err := manager.GetConnection(serverType)
			if err != nil {
				t.Skipf("Database not available for %s server: %v", serverType, err)
			}
			defer conn.Close()

			// Test basic connectivity
			err = conn.Ping()
			assert.NoError(t, err)

			// Test that we can execute a simple query
			var result int
			err = conn.GetDB().QueryRow("SELECT 1").Scan(&result)
			assert.NoError(t, err)
			assert.Equal(t, 1, result)
		})
	}

	t.Run("health checks for all server types", func(t *testing.T) {
		healthResults := manager.HealthCheck()
		for serverType, err := range healthResults {
			if err != nil {
				t.Logf("Health check failed for %s server: %v", serverType, err)
			}
		}
	})
}

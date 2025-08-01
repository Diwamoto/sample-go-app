package database

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"multi-api-server/internal/domain"
)

// TestDatabaseConnection tests the database connection functionality
func TestDatabaseConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Test configuration for in-memory or test database
	config := domain.DatabaseConfig{
		Host:           "localhost",
		Port:           5432,
		Database:       "test_db",
		PublicUser:     "test_user",
		PublicPassword: "test_password",
		MaxOpenConns:   5,
		MaxIdleConns:   2,
	}

	t.Run("successful connection", func(t *testing.T) {
		// Skip if no test database is available
		t.Skip("Requires test database setup")

		manager := NewManager(config)

		conn, err := manager.GetConnection(domain.PublicServer)
		if err != nil {
			t.Skipf("Database not available for testing: %v", err)
		}
		defer conn.Close()

		// Test basic connectivity
		err = conn.Ping()
		assert.NoError(t, err)
	})

	t.Run("connection pool limits", func(t *testing.T) {
		t.Skip("Requires test database setup")

		manager := NewManager(config)

		conn, err := manager.GetConnection(domain.PublicServer)
		if err != nil {
			t.Skipf("Database not available for testing: %v", err)
		}
		defer conn.Close()

		// Test connection pool settings
		stats := conn.Stats()
		assert.LessOrEqual(t, stats.MaxOpenConnections, config.MaxOpenConns)
	})

	t.Run("context timeout", func(t *testing.T) {
		t.Skip("Requires test database setup")

		// Test with invalid configuration to simulate timeout
		invalidConfig := config
		invalidConfig.Port = 9999 // Invalid port

		manager := NewManager(invalidConfig)

		_, err := manager.GetConnection(domain.PublicServer)
		assert.Error(t, err)
	})
}

// TestDatabaseManager tests the database manager functionality
func TestDatabaseManager(t *testing.T) {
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

	t.Run("different server types use different credentials", func(t *testing.T) {
		// Test that different server types would use different connection strings
		// This is a unit test since we're not actually connecting
		publicConfig := domain.GetDatabaseConfigForServerType(config, domain.PublicServer)
		privateConfig := domain.GetDatabaseConfigForServerType(config, domain.PrivateServer)
		adminConfig := domain.GetDatabaseConfigForServerType(config, domain.AdminServer)

		assert.Equal(t, config.PublicUser, publicConfig.PublicUser)
		assert.Equal(t, config.PublicPassword, publicConfig.PublicPassword)

		assert.Equal(t, config.PrivateUser, privateConfig.PrivateUser)
		assert.Equal(t, config.PrivatePassword, privateConfig.PrivatePassword)

		assert.Equal(t, config.AdminUser, adminConfig.AdminUser)
		assert.Equal(t, config.AdminPassword, adminConfig.AdminPassword)
	})

	t.Run("manager health check", func(t *testing.T) {
		t.Skip("Requires test database setup")

		manager := NewManager(config)

		// Initialize connections first
		_, err := manager.GetConnection(domain.PublicServer)
		if err != nil {
			t.Skipf("Database not available for testing: %v", err)
		}

		// Test health check
		healthResults := manager.HealthCheck()
		assert.Contains(t, healthResults, domain.PublicServer)
	})
}

// TestHealthCheck tests the database health check functionality
func TestHealthCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	config := domain.DatabaseConfig{
		Host:           "localhost",
		Port:           5432,
		Database:       "test_db",
		PublicUser:     "test_user",
		PublicPassword: "test_password",
		MaxOpenConns:   5,
		MaxIdleConns:   2,
	}

	t.Run("health check with valid connection", func(t *testing.T) {
		t.Skip("Requires test database setup")

		manager := NewManager(config)

		// Get connection first
		conn, err := manager.GetConnection(domain.PublicServer)
		if err != nil {
			t.Skipf("Database not available for testing: %v", err)
		}
		defer conn.Close()

		// Test health check
		healthResults := manager.HealthCheck()
		assert.Contains(t, healthResults, domain.PublicServer)
	})

	t.Run("health check with invalid connection", func(t *testing.T) {
		invalidConfig := config
		invalidConfig.Port = 9999 // Invalid port

		manager := NewManager(invalidConfig)

		// Try to get connection (should fail)
		_, err := manager.GetConnection(domain.PublicServer)
		assert.Error(t, err)
	})
}

// TestConnectionRecovery tests connection recovery scenarios
func TestConnectionRecovery(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	t.Run("connection recovery after failure", func(t *testing.T) {
		t.Skip("Requires test database setup and manual intervention")

		config := domain.DatabaseConfig{
			Host:           "localhost",
			Port:           5432,
			Database:       "test_db",
			PublicUser:     "test_user",
			PublicPassword: "test_password",
			MaxOpenConns:   5,
			MaxIdleConns:   2,
		}

		manager := NewManager(config)

		// First connection should work
		conn1, err := manager.GetConnection(domain.PublicServer)
		if err != nil {
			t.Skipf("Database not available for testing: %v", err)
		}
		defer conn1.Close()

		err = conn1.Ping()
		assert.NoError(t, err)

		// Simulate connection recovery by getting a new connection
		conn2, err := manager.GetConnection(domain.PublicServer)
		assert.NoError(t, err)
		defer conn2.Close()

		err = conn2.Ping()
		assert.NoError(t, err)
	})
}

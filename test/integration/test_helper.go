package integration

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"

	"multi-api-server/internal/domain"
)

// TestConfig holds configuration for integration tests
type TestConfig struct {
	DatabaseURL      string
	TestDatabaseName string
	SkipDBTests      bool
}

// GetTestConfig returns test configuration from environment variables
func GetTestConfig() *TestConfig {
	return &TestConfig{
		DatabaseURL:      getEnv("TEST_DATABASE_URL", "postgres://localhost:5432/postgres?sslmode=disable"),
		TestDatabaseName: getEnv("TEST_DATABASE_NAME", "multi_api_server_test"),
		SkipDBTests:      getEnv("SKIP_DB_TESTS", "true") == "true",
	}
}

// SetupTestDatabase creates a test database and returns cleanup function
func SetupTestDatabase(t *testing.T, config *TestConfig) (*domain.Config, func()) {
	if config.SkipDBTests {
		t.Skip("Database tests are disabled (SKIP_DB_TESTS=true)")
	}

	// Connect to PostgreSQL server
	db, err := sql.Open("postgres", config.DatabaseURL)
	if err != nil {
		t.Skipf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Skipf("Database not available: %v", err)
	}

	// Drop test database if it exists
	_, err = db.ExecContext(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s", config.TestDatabaseName))
	if err != nil {
		t.Fatalf("Failed to drop test database: %v", err)
	}

	// Create test database
	_, err = db.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s", config.TestDatabaseName))
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	// Create test users for RLS
	testUsers := []struct {
		username string
		password string
	}{
		{"test_public_user", "test_public_pass"},
		{"test_private_user", "test_private_pass"},
		{"test_admin_user", "test_admin_pass"},
	}

	for _, user := range testUsers {
		// Drop user if exists
		_, _ = db.ExecContext(ctx, fmt.Sprintf("DROP USER IF EXISTS %s", user.username))

		// Create user
		_, err = db.ExecContext(ctx, fmt.Sprintf("CREATE USER %s WITH PASSWORD '%s'", user.username, user.password))
		if err != nil {
			t.Logf("Warning: Failed to create user %s: %v", user.username, err)
		}

		// Grant connect permission to test database
		_, err = db.ExecContext(ctx, fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO %s", config.TestDatabaseName, user.username))
		if err != nil {
			t.Logf("Warning: Failed to grant connect permission to %s: %v", user.username, err)
		}
	}

	// Connect to test database
	testDBURL := fmt.Sprintf("postgres://localhost:5432/%s?sslmode=disable", config.TestDatabaseName)
	testDB, err := sql.Open("postgres", testDBURL)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}
	defer testDB.Close()

	// Create test schema
	if err := createTestSchema(ctx, testDB); err != nil {
		t.Fatalf("Failed to create test schema: %v", err)
	}

	// Setup RLS policies
	if err := setupRLSPolicies(ctx, testDB, testUsers); err != nil {
		t.Logf("Warning: Failed to setup RLS policies: %v", err)
	}

	// Return test configuration
	appConfig := &domain.Config{
		Server: domain.ServerConfig{
			PublicPort:  8080,
			PrivatePort: 8081,
			AdminPort:   8082,
		},
		Database: domain.DatabaseConfig{
			Host:            "localhost",
			Port:            5432,
			Database:        config.TestDatabaseName,
			PublicUser:      "test_public_user",
			PublicPassword:  "test_public_pass",
			PrivateUser:     "test_private_user",
			PrivatePassword: "test_private_pass",
			AdminUser:       "test_admin_user",
			AdminPassword:   "test_admin_pass",
			MaxOpenConns:    10,
			MaxIdleConns:    5,
		},
		Auth: domain.AuthConfig{
			JWTSecret:   "test_jwt_secret",
			AdminAPIKey: "test_admin_api_key",
			TokenExpiry: 3600,
		},
	}

	// Cleanup function
	cleanup := func() {
		// Connect to PostgreSQL server for cleanup
		cleanupDB, err := sql.Open("postgres", config.DatabaseURL)
		if err != nil {
			t.Logf("Failed to connect for cleanup: %v", err)
			return
		}
		defer cleanupDB.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Drop test database
		_, err = cleanupDB.ExecContext(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s", config.TestDatabaseName))
		if err != nil {
			t.Logf("Failed to drop test database: %v", err)
		}

		// Drop test users
		for _, user := range testUsers {
			_, err = cleanupDB.ExecContext(ctx, fmt.Sprintf("DROP USER IF EXISTS %s", user.username))
			if err != nil {
				t.Logf("Failed to drop user %s: %v", user.username, err)
			}
		}
	}

	return appConfig, cleanup
}

// createTestSchema creates the necessary tables for testing
func createTestSchema(ctx context.Context, db *sql.DB) error {
	schema := `
		-- Users table
		CREATE TABLE IF NOT EXISTS users (
			id VARCHAR(255) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			email VARCHAR(255) UNIQUE NOT NULL,
			role VARCHAR(50) NOT NULL CHECK (role IN ('public', 'private', 'admin')),
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		);

		-- System stats table
		CREATE TABLE IF NOT EXISTS system_stats (
			id SERIAL PRIMARY KEY,
			user_count INTEGER NOT NULL DEFAULT 0,
			active_sessions INTEGER NOT NULL DEFAULT 0,
			last_updated TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		);

		-- Public info table
		CREATE TABLE IF NOT EXISTS public_info (
			id SERIAL PRIMARY KEY,
			service_name VARCHAR(255) NOT NULL,
			version VARCHAR(50) NOT NULL,
			status VARCHAR(50) NOT NULL CHECK (status IN ('active', 'maintenance', 'inactive')),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		);

		-- Private data table
		CREATE TABLE IF NOT EXISTS private_data (
			user_id VARCHAR(255) PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			preferences JSONB,
			analytics JSONB,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		);

		-- Insert default data
		INSERT INTO public_info (service_name, version, status) 
		VALUES ('Multi-API Server', '1.0.0', 'active')
		ON CONFLICT DO NOTHING;

		INSERT INTO system_stats (user_count, active_sessions) 
		VALUES (0, 0)
		ON CONFLICT DO NOTHING;
	`

	_, err := db.ExecContext(ctx, schema)
	return err
}

// setupRLSPolicies sets up Row Level Security policies for testing
func setupRLSPolicies(ctx context.Context, db *sql.DB, users []struct{ username, password string }) error {
	// Enable RLS on tables
	rlsSetup := `
		-- Enable RLS on users table
		ALTER TABLE users ENABLE ROW LEVEL SECURITY;

		-- Enable RLS on private_data table
		ALTER TABLE private_data ENABLE ROW LEVEL SECURITY;

		-- Grant basic permissions to test users
		GRANT USAGE ON SCHEMA public TO test_public_user, test_private_user, test_admin_user;
		GRANT SELECT ON users TO test_public_user, test_private_user, test_admin_user;
		GRANT SELECT ON public_info TO test_public_user, test_private_user, test_admin_user;
		GRANT SELECT ON system_stats TO test_admin_user;

		-- Grant additional permissions for private and admin users
		GRANT INSERT, UPDATE, DELETE ON users TO test_private_user, test_admin_user;
		GRANT SELECT, INSERT, UPDATE, DELETE ON private_data TO test_private_user, test_admin_user;
		GRANT UPDATE ON public_info TO test_admin_user;
		GRANT UPDATE ON system_stats TO test_admin_user;

		-- Grant sequence permissions
		GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO test_private_user, test_admin_user;

		-- Create RLS policies for users table
		DROP POLICY IF EXISTS public_users_policy ON users;
		CREATE POLICY public_users_policy ON users
			FOR SELECT TO test_public_user
			USING (role = 'public');

		DROP POLICY IF EXISTS private_users_policy ON users;
		CREATE POLICY private_users_policy ON users
			FOR ALL TO test_private_user
			USING (role IN ('public', 'private'));

		DROP POLICY IF EXISTS admin_users_policy ON users;
		CREATE POLICY admin_users_policy ON users
			FOR ALL TO test_admin_user
			USING (true);

		-- Create RLS policies for private_data table
		DROP POLICY IF EXISTS private_data_policy ON private_data;
		CREATE POLICY private_data_policy ON private_data
			FOR ALL TO test_private_user, test_admin_user
			USING (true);
	`

	_, err := db.ExecContext(ctx, rlsSetup)
	return err
}

// CreateTestUsers creates test users in the database
func CreateTestUsers(ctx context.Context, db *sql.DB) error {
	testUsers := []struct {
		id    string
		name  string
		email string
		role  string
	}{
		{"test_public_1", "Public User 1", "public1@test.example", "public"},
		{"test_public_2", "Public User 2", "public2@test.example", "public"},
		{"test_private_1", "Private User 1", "private1@test.example", "private"},
		{"test_private_2", "Private User 2", "private2@test.example", "private"},
		{"test_admin_1", "Admin User 1", "admin1@test.example", "admin"},
	}

	for _, user := range testUsers {
		_, err := db.ExecContext(ctx,
			"INSERT INTO users (id, name, email, role) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING",
			user.id, user.name, user.email, user.role)
		if err != nil {
			return fmt.Errorf("failed to create test user %s: %w", user.id, err)
		}
	}

	return nil
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// SkipIfNoDatabase skips the test if database is not available
func SkipIfNoDatabase(t *testing.T) {
	config := GetTestConfig()
	if config.SkipDBTests {
		t.Skip("Database tests are disabled")
	}
}

// WaitForServer waits for a server to be ready
func WaitForServer(url string, timeout time.Duration) error {
	client := &http.Client{Timeout: 1 * time.Second}
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	return fmt.Errorf("server not ready within timeout")
}

// TestDatabaseAvailable checks if test database is available
func TestDatabaseAvailable(t *testing.T) bool {
	config := GetTestConfig()
	if config.SkipDBTests {
		return false
	}

	db, err := sql.Open("postgres", config.DatabaseURL)
	if err != nil {
		return false
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return db.PingContext(ctx) == nil
}

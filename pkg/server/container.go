package server

import (
	"fmt"
	"log"
	"os"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/infrastructure/database"
	"multi-api-server/internal/repository"
	"multi-api-server/internal/usecase"
)

// Container holds all dependencies for the application
type Container struct {
	config        *domain.Config
	serverType    domain.ServerType
	userUsecase   usecase.UserUsecase
	systemUsecase usecase.SystemUsecase
	userRepo      repository.UserRepository
	systemRepo    repository.SystemRepository
	dbManager     *database.Manager
}

// NewContainer creates a new dependency injection container
func NewContainer(config *domain.Config, serverType domain.ServerType) (*Container, error) {
	log.Printf("Creating container for server type: %s", serverType)

	// Validate server type
	if !isValidServerType(serverType) {
		return nil, fmt.Errorf("invalid server type: %s", serverType)
	}

	// Get database configuration for the specific server type (RLS support)
	dbConfig := domain.GetDatabaseConfigForServerType(config.Database, serverType)

	// Log database configuration (without sensitive information)
	log.Printf("Database config for %s: host=%s, port=%d, database=%s",
		serverType, dbConfig.Host, dbConfig.Port, dbConfig.Database)

	// Create database manager
	dbManager := database.NewManager(dbConfig)

	// Get connection for the specific server type
	conn, err := dbManager.GetConnection(serverType)
	if err != nil {
		return nil, fmt.Errorf("failed to get database connection for %s: %w", serverType, err)
	}

	// Test the connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database for %s: %w", serverType, err)
	}

	log.Printf("Database connection established for server type: %s", serverType)

	// Create repository implementations
	userRepo := database.NewUserRepository(conn.GetDB())
	systemRepo := database.NewSystemRepository(conn.GetDB())

	// Create usecase implementations
	userUsecase := usecase.NewUserUsecase(userRepo, systemRepo)
	systemUsecase := usecase.NewSystemUsecase(systemRepo, userRepo)

	log.Printf("Container created successfully for server type: %s", serverType)

	return &Container{
		config:        config,
		serverType:    serverType,
		userUsecase:   userUsecase,
		systemUsecase: systemUsecase,
		userRepo:      userRepo,
		systemRepo:    systemRepo,
		dbManager:     dbManager,
	}, nil
}

// GetUserUsecase returns the user usecase
func (c *Container) GetUserUsecase() usecase.UserUsecase {
	return c.userUsecase
}

// GetSystemUsecase returns the system usecase
func (c *Container) GetSystemUsecase() usecase.SystemUsecase {
	return c.systemUsecase
}

// GetUserRepository returns the user repository
func (c *Container) GetUserRepository() repository.UserRepository {
	return c.userRepo
}

// GetSystemRepository returns the system repository
func (c *Container) GetSystemRepository() repository.SystemRepository {
	return c.systemRepo
}

// GetConfig returns the application configuration
func (c *Container) GetConfig() *domain.Config {
	return c.config
}

// GetServerType returns the server type
func (c *Container) GetServerType() domain.ServerType {
	return c.serverType
}

// GetDatabaseManager returns the database manager
func (c *Container) GetDatabaseManager() *database.Manager {
	return c.dbManager
}

// HealthCheck performs health check on all dependencies
func (c *Container) HealthCheck() error {
	// Check database connections
	healthResults := c.dbManager.HealthCheck()

	for serverType, err := range healthResults {
		if err != nil {
			return fmt.Errorf("database health check failed for %s: %w", serverType, err)
		}
	}

	log.Printf("Container health check passed for server type: %s", c.serverType)
	return nil
}

// GetConnectionStats returns database connection statistics
func (c *Container) GetConnectionStats() map[domain.ServerType]database.ConnectionStats {
	return c.dbManager.GetStats()
}

// SwitchServerType creates a new container with a different server type (for testing purposes)
func (c *Container) SwitchServerType(newServerType domain.ServerType) (*Container, error) {
	if !isValidServerType(newServerType) {
		return nil, fmt.Errorf("invalid server type: %s", newServerType)
	}

	log.Printf("Switching container from %s to %s", c.serverType, newServerType)
	return NewContainer(c.config, newServerType)
}

// Close closes all resources in the container
func (c *Container) Close() error {
	log.Printf("Closing container for server type: %s", c.serverType)

	if c.dbManager != nil {
		if err := c.dbManager.CloseAll(); err != nil {
			return fmt.Errorf("failed to close database manager: %w", err)
		}
	}

	log.Printf("Container closed successfully for server type: %s", c.serverType)
	return nil
}

// isValidServerType validates if the server type is supported
func isValidServerType(serverType domain.ServerType) bool {
	switch serverType {
	case domain.PublicServer, domain.PrivateServer, domain.AdminServer:
		return true
	default:
		return false
	}
}

// GetDatabaseConfigForServerType returns the database configuration for the specific server type
// This method demonstrates RLS support by showing how different server types get different DB configs
func GetDatabaseConfigForServerType(baseConfig domain.DatabaseConfig, serverType domain.ServerType) domain.DatabaseConfig {
	config := baseConfig

	switch serverType {
	case domain.PublicServer:
		log.Printf("Configuring database for public server with user: %s", config.PublicUser)
		// Public server uses limited privileges
		config.PublicUser = getEnvOrDefault("DB_PUBLIC_USER", config.PublicUser)
		config.PublicPassword = getEnvOrDefault("DB_PUBLIC_PASSWORD", config.PublicPassword)

	case domain.PrivateServer:
		log.Printf("Configuring database for private server with user: %s", config.PrivateUser)
		// Private server uses authenticated user privileges
		config.PrivateUser = getEnvOrDefault("DB_PRIVATE_USER", config.PrivateUser)
		config.PrivatePassword = getEnvOrDefault("DB_PRIVATE_PASSWORD", config.PrivatePassword)

	case domain.AdminServer:
		log.Printf("Configuring database for admin server with user: %s", config.AdminUser)
		// Admin server uses full privileges
		config.AdminUser = getEnvOrDefault("DB_ADMIN_USER", config.AdminUser)
		config.AdminPassword = getEnvOrDefault("DB_ADMIN_PASSWORD", config.AdminPassword)
	}

	return config
}

// Helper function to get environment variable or default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

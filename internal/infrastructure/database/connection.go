package database

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"multi-api-server/internal/domain"
)

// Connection represents a database connection with RLS support
type Connection struct {
	db         *sqlx.DB
	serverType domain.ServerType
	config     domain.DatabaseConfig
}

// NewConnection creates a new database connection for the specified server type
func NewConnection(config domain.DatabaseConfig, serverType domain.ServerType) (*Connection, error) {
	// Get server-specific database configuration
	dbConfig := getDatabaseConfigForServerType(config, serverType)

	// Build connection string
	connStr := buildConnectionString(dbConfig)

	// Open database connection
	db, err := sqlx.Open("postgres", connStr)
	if err != nil {
		return nil, domain.NewDatabaseError(fmt.Sprintf("failed to open database connection: %v", err))
	}

	// Configure connection pool
	db.SetMaxOpenConns(dbConfig.MaxOpenConns)
	db.SetMaxIdleConns(dbConfig.MaxIdleConns)
	db.SetConnMaxLifetime(time.Hour)

	// Test the connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, domain.NewDatabaseError(fmt.Sprintf("failed to ping database: %v", err))
	}

	return &Connection{
		db:         db,
		serverType: serverType,
		config:     dbConfig,
	}, nil
}

// GetDB returns the underlying sqlx.DB instance
func (c *Connection) GetDB() *sqlx.DB {
	return c.db
}

// GetServerType returns the server type for this connection
func (c *Connection) GetServerType() domain.ServerType {
	return c.serverType
}

// Close closes the database connection
func (c *Connection) Close() error {
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}

// Ping tests the database connection
func (c *Connection) Ping() error {
	return c.db.Ping()
}

// Stats returns database connection statistics
func (c *Connection) Stats() ConnectionStats {
	stats := c.db.Stats()
	return ConnectionStats{
		MaxOpenConnections: stats.MaxOpenConnections,
		OpenConnections:    stats.OpenConnections,
		InUse:              stats.InUse,
		Idle:               stats.Idle,
		WaitCount:          stats.WaitCount,
		WaitDuration:       stats.WaitDuration,
		MaxIdleClosed:      stats.MaxIdleClosed,
		MaxLifetimeClosed:  stats.MaxLifetimeClosed,
	}
}

// ConnectionStats represents database connection statistics
type ConnectionStats struct {
	MaxOpenConnections int
	OpenConnections    int
	InUse              int
	Idle               int
	WaitCount          int64
	WaitDuration       time.Duration
	MaxIdleClosed      int64
	MaxLifetimeClosed  int64
}

// getDatabaseConfigForServerType returns database configuration for the specified server type
func getDatabaseConfigForServerType(config domain.DatabaseConfig, serverType domain.ServerType) domain.DatabaseConfig {
	dbConfig := config

	// Set server-specific credentials for RLS support
	switch serverType {
	case domain.PublicServer:
		dbConfig.PublicUser = getEnvOrDefault("DB_PUBLIC_USER", config.PublicUser)
		dbConfig.PublicPassword = getEnvOrDefault("DB_PUBLIC_PASSWORD", config.PublicPassword)
	case domain.PrivateServer:
		dbConfig.PrivateUser = getEnvOrDefault("DB_PRIVATE_USER", config.PrivateUser)
		dbConfig.PrivatePassword = getEnvOrDefault("DB_PRIVATE_PASSWORD", config.PrivatePassword)
	case domain.AdminServer:
		dbConfig.AdminUser = getEnvOrDefault("DB_ADMIN_USER", config.AdminUser)
		dbConfig.AdminPassword = getEnvOrDefault("DB_ADMIN_PASSWORD", config.AdminPassword)
	}

	// Override with environment variables if present
	dbConfig.Host = getEnvOrDefault("DB_HOST", config.Host)
	dbConfig.Port = getEnvAsIntOrDefault("DB_PORT", config.Port)
	dbConfig.Database = getEnvOrDefault("DB_NAME", config.Database)
	dbConfig.MaxOpenConns = getEnvAsIntOrDefault("DB_MAX_OPEN_CONNS", config.MaxOpenConns)
	dbConfig.MaxIdleConns = getEnvAsIntOrDefault("DB_MAX_IDLE_CONNS", config.MaxIdleConns)

	return dbConfig
}

// buildConnectionString builds a PostgreSQL connection string
func buildConnectionString(config domain.DatabaseConfig) string {
	var user, password string

	// Select appropriate credentials based on server type
	if config.PublicUser != "" {
		user = config.PublicUser
		password = config.PublicPassword
	} else if config.PrivateUser != "" {
		user = config.PrivateUser
		password = config.PrivatePassword
	} else if config.AdminUser != "" {
		user = config.AdminUser
		password = config.AdminPassword
	}

	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		config.Host,
		config.Port,
		user,
		password,
		config.Database,
	)
}

// getEnvOrDefault returns environment variable value or default
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsIntOrDefault returns environment variable as int or default
func getEnvAsIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

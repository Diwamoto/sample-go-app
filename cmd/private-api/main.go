package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"multi-api-server/internal/domain"
	"multi-api-server/pkg/server"
)

func main() {
	// Parse command line arguments
	var (
		configFile = flag.String("config", "config/config.yaml", "Path to configuration file")
		port       = flag.Int("port", 0, "Port to run the server on (overrides config)")
		help       = flag.Bool("help", false, "Show help message")
	)
	flag.Parse()

	// Show help if requested
	if *help {
		showHelp()
		return
	}

	// Load configuration
	config, err := loadConfiguration(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Override port if specified via command line
	if *port != 0 {
		config.Server.PrivatePort = *port
		log.Printf("Port overridden via command line: %d", *port)
	}

	// Validate configuration
	if err := validateConfig(config); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	// Create dependency injection container
	container, err := server.NewContainer(config, domain.PrivateServer)
	if err != nil {
		log.Fatalf("Failed to create container: %v", err)
	}
	defer func() {
		if err := container.Close(); err != nil {
			log.Printf("Error closing container: %v", err)
		}
	}()

	// Perform health check
	if err := container.HealthCheck(); err != nil {
		log.Fatalf("Health check failed: %v", err)
	}

	// Create server factory and server instance
	factory := server.NewServerFactory()
	srv, err := factory.CreateServer(domain.PrivateServer, config, container)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Setup graceful shutdown
	shutdownManager := server.NewShutdownManager(srv, container)
	shutdownManager.Start()

	// Start the server
	log.Printf("Starting Private API Server...")
	log.Printf("Configuration loaded from: %s", *configFile)
	log.Printf("Server will listen on port: %d", config.Server.PrivatePort)
	log.Printf("Database: %s@%s:%d/%s", config.Database.PrivateUser, config.Database.Host, config.Database.Port, config.Database.Database)
	log.Printf("Authentication: JWT authentication enabled")
	log.Printf("JWT Token Expiry: %d seconds", config.Auth.TokenExpiry)

	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// loadConfiguration loads configuration from file with environment variable overrides
func loadConfiguration(configFile string) (*domain.Config, error) {
	// Check if config file exists
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		log.Printf("Config file %s not found, using default configuration with environment overrides", configFile)
		return domain.LoadConfigFromEnv(), nil
	}

	// Load configuration with environment variable overrides
	config, err := domain.LoadConfigWithEnvOverride(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	log.Printf("Configuration loaded successfully from: %s", configFile)
	return config, nil
}

// validateConfig validates the configuration for private server
func validateConfig(config *domain.Config) error {
	// Validate server configuration
	if config.Server.PrivatePort <= 0 || config.Server.PrivatePort > 65535 {
		return fmt.Errorf("invalid private port: %d (must be between 1-65535)", config.Server.PrivatePort)
	}

	// Validate database configuration
	if config.Database.Host == "" {
		return fmt.Errorf("database host cannot be empty")
	}
	if config.Database.Port <= 0 || config.Database.Port > 65535 {
		return fmt.Errorf("invalid database port: %d (must be between 1-65535)", config.Database.Port)
	}
	if config.Database.Database == "" {
		return fmt.Errorf("database name cannot be empty")
	}
	if config.Database.PrivateUser == "" {
		return fmt.Errorf("database private user cannot be empty")
	}

	// Validate authentication configuration (required for private API)
	if config.Auth.JWTSecret == "" {
		return fmt.Errorf("JWT secret cannot be empty for private API server")
	}
	if len(config.Auth.JWTSecret) < 32 {
		log.Printf("WARNING: JWT secret is shorter than recommended 32 characters")
	}
	if config.Auth.TokenExpiry <= 0 {
		return fmt.Errorf("token expiry must be greater than 0")
	}

	// Validate connection pool settings
	if config.Database.MaxOpenConns <= 0 {
		return fmt.Errorf("max_open_conns must be greater than 0")
	}
	if config.Database.MaxIdleConns <= 0 {
		return fmt.Errorf("max_idle_conns must be greater than 0")
	}
	if config.Database.MaxIdleConns > config.Database.MaxOpenConns {
		return fmt.Errorf("max_idle_conns cannot be greater than max_open_conns")
	}

	log.Printf("Configuration validation passed")
	return nil
}

// showHelp displays help information
func showHelp() {
	fmt.Println("Private API Server")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  private-api [OPTIONS]")
	fmt.Println()
	fmt.Println("OPTIONS:")
	fmt.Println("  -config string")
	fmt.Println("        Path to configuration file (default: config/config.yaml)")
	fmt.Println("  -port int")
	fmt.Println("        Port to run the server on (overrides config)")
	fmt.Println("  -help")
	fmt.Println("        Show this help message")
	fmt.Println()
	fmt.Println("ENVIRONMENT VARIABLES:")
	fmt.Println("  PRIVATE_PORT         - Override private server port")
	fmt.Println("  DB_HOST              - Database host")
	fmt.Println("  DB_PORT              - Database port")
	fmt.Println("  DB_NAME              - Database name")
	fmt.Println("  DB_PRIVATE_USER      - Database user for private API")
	fmt.Println("  DB_PRIVATE_PASSWORD  - Database password for private API")
	fmt.Println("  DB_MAX_OPEN_CONNS    - Maximum open database connections")
	fmt.Println("  DB_MAX_IDLE_CONNS    - Maximum idle database connections")
	fmt.Println("  JWT_SECRET           - JWT signing secret (required)")
	fmt.Println("  TOKEN_EXPIRY         - JWT token expiry in seconds")
	fmt.Println()
	fmt.Println("AUTHENTICATION:")
	fmt.Println("  This server requires JWT authentication for all endpoints.")
	fmt.Println("  Include 'Authorization: Bearer <token>' header in requests.")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  # Start with default configuration")
	fmt.Println("  ./private-api")
	fmt.Println()
	fmt.Println("  # Start with custom config file")
	fmt.Println("  ./private-api -config /path/to/config.yaml")
	fmt.Println()
	fmt.Println("  # Start on custom port")
	fmt.Println("  ./private-api -port 9081")
	fmt.Println()
	fmt.Println("  # Start with environment variables")
	fmt.Println("  JWT_SECRET=mysecret DB_PRIVATE_USER=myuser ./private-api")
}

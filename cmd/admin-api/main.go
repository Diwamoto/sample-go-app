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
		config.Server.AdminPort = *port
		log.Printf("Port overridden via command line: %d", *port)
	}

	// Validate configuration
	if err := validateConfig(config); err != nil {
		log.Fatalf("Configuration validation failed: %v", err)
	}

	// Create dependency injection container
	container, err := server.NewContainer(config, domain.AdminServer)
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
	srv, err := factory.CreateServer(domain.AdminServer, config, container)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Setup graceful shutdown
	shutdownManager := server.NewShutdownManager(srv, container)
	shutdownManager.Start()

	// Start the server
	log.Printf("Starting Admin API Server...")
	log.Printf("Configuration loaded from: %s", *configFile)
	log.Printf("Server will listen on port: %d", config.Server.AdminPort)
	log.Printf("Database: %s@%s:%d/%s", config.Database.AdminUser, config.Database.Host, config.Database.Port, config.Database.Database)
	log.Printf("Authentication: Admin API Key authentication enabled")
	log.Printf("Audit logging: Enabled")
	log.Printf("WARNING: This is an administrative server with elevated privileges")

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

// validateConfig validates the configuration for admin server
func validateConfig(config *domain.Config) error {
	// Validate server configuration
	if config.Server.AdminPort <= 0 || config.Server.AdminPort > 65535 {
		return fmt.Errorf("invalid admin port: %d (must be between 1-65535)", config.Server.AdminPort)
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
	if config.Database.AdminUser == "" {
		return fmt.Errorf("database admin user cannot be empty")
	}

	// Validate authentication configuration (required for admin API)
	if config.Auth.AdminAPIKey == "" {
		return fmt.Errorf("admin API key cannot be empty for admin API server")
	}
	if len(config.Auth.AdminAPIKey) < 16 {
		log.Printf("WARNING: Admin API key is shorter than recommended 16 characters")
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

	// Security warnings for admin server
	if config.Server.AdminPort == config.Server.PublicPort {
		return fmt.Errorf("admin port cannot be the same as public port")
	}
	if config.Server.AdminPort == config.Server.PrivatePort {
		return fmt.Errorf("admin port cannot be the same as private port")
	}

	log.Printf("Configuration validation passed")
	return nil
}

// showHelp displays help information
func showHelp() {
	fmt.Println("Admin API Server")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  admin-api [OPTIONS]")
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
	fmt.Println("  ADMIN_PORT           - Override admin server port")
	fmt.Println("  DB_HOST              - Database host")
	fmt.Println("  DB_PORT              - Database port")
	fmt.Println("  DB_NAME              - Database name")
	fmt.Println("  DB_ADMIN_USER        - Database user for admin API")
	fmt.Println("  DB_ADMIN_PASSWORD    - Database password for admin API")
	fmt.Println("  DB_MAX_OPEN_CONNS    - Maximum open database connections")
	fmt.Println("  DB_MAX_IDLE_CONNS    - Maximum idle database connections")
	fmt.Println("  ADMIN_API_KEY        - Admin API key (required)")
	fmt.Println()
	fmt.Println("AUTHENTICATION:")
	fmt.Println("  This server requires Admin API Key authentication for all endpoints.")
	fmt.Println("  Include 'X-Admin-API-Key: <key>' header in requests.")
	fmt.Println()
	fmt.Println("SECURITY NOTES:")
	fmt.Println("  - This server has elevated database privileges")
	fmt.Println("  - All operations are logged for audit purposes")
	fmt.Println("  - Ensure the admin API key is kept secure")
	fmt.Println("  - Consider running on a separate network/port")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  # Start with default configuration")
	fmt.Println("  ./admin-api")
	fmt.Println()
	fmt.Println("  # Start with custom config file")
	fmt.Println("  ./admin-api -config /path/to/config.yaml")
	fmt.Println()
	fmt.Println("  # Start on custom port")
	fmt.Println("  ./admin-api -port 9082")
	fmt.Println()
	fmt.Println("  # Start with environment variables")
	fmt.Println("  ADMIN_API_KEY=mykey DB_ADMIN_USER=admin ./admin-api")
}

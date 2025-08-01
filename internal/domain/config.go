package domain

import (
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// ServerType represents the type of API server
type ServerType string

const (
	PublicServer  ServerType = "public"
	PrivateServer ServerType = "private"
	AdminServer   ServerType = "admin"
)

// Config represents the application configuration
type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Auth     AuthConfig     `yaml:"auth"`
}

// ServerConfig contains server-specific configuration
type ServerConfig struct {
	PublicPort  int `yaml:"public_port"`
	PrivatePort int `yaml:"private_port"`
	AdminPort   int `yaml:"admin_port"`
}

// DatabaseConfig contains database connection configuration
type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Database string `yaml:"database"`

	// RLS対応：各APIサーバ用のデータベースユーザー設定
	PublicUser      string `yaml:"public_user"`
	PublicPassword  string `yaml:"public_password"`
	PrivateUser     string `yaml:"private_user"`
	PrivatePassword string `yaml:"private_password"`
	AdminUser       string `yaml:"admin_user"`
	AdminPassword   string `yaml:"admin_password"`

	// 接続プール設定
	MaxOpenConns int `yaml:"max_open_conns"`
	MaxIdleConns int `yaml:"max_idle_conns"`
}

// AuthConfig contains authentication configuration
type AuthConfig struct {
	JWTSecret   string `yaml:"jwt_secret"`
	AdminAPIKey string `yaml:"admin_api_key"`
	TokenExpiry int    `yaml:"token_expiry"`
}

// LoadConfigFromFile loads configuration from a YAML file
func LoadConfigFromFile(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filePath, err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", filePath, err)
	}

	return &config, nil
}

// LoadConfig loads configuration from file with fallback to default values
func LoadConfig(filePath string) (*Config, error) {
	// Try to load from file first
	if filePath != "" {
		if _, err := os.Stat(filePath); err == nil {
			return LoadConfigFromFile(filePath)
		}
	}

	// Return default configuration if file doesn't exist
	return GetDefaultConfig(), nil
}

// GetDefaultConfig returns a configuration with default values
func GetDefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			PublicPort:  8080,
			PrivatePort: 8081,
			AdminPort:   8082,
		},
		Database: DatabaseConfig{
			Host:         "localhost",
			Port:         5432,
			Database:     "multi_api_server",
			MaxOpenConns: 25,
			MaxIdleConns: 5,
		},
		Auth: AuthConfig{
			TokenExpiry: 3600, // 1 hour in seconds
		},
	}
}

// SaveConfigToFile saves configuration to a YAML file
func SaveConfigToFile(config *Config, filePath string) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file %s: %w", filePath, err)
	}

	return nil
}

// LoadConfigFromEnv loads configuration from environment variables
func LoadConfigFromEnv() *Config {
	config := GetDefaultConfig()

	// Server configuration
	if port := getEnvAsInt("PUBLIC_PORT", 0); port != 0 {
		config.Server.PublicPort = port
	}
	if port := getEnvAsInt("PRIVATE_PORT", 0); port != 0 {
		config.Server.PrivatePort = port
	}
	if port := getEnvAsInt("ADMIN_PORT", 0); port != 0 {
		config.Server.AdminPort = port
	}

	// Database configuration
	if host := getEnv("DB_HOST", ""); host != "" {
		config.Database.Host = host
	}
	if port := getEnvAsInt("DB_PORT", 0); port != 0 {
		config.Database.Port = port
	}
	if database := getEnv("DB_NAME", ""); database != "" {
		config.Database.Database = database
	}

	// RLS対応：各APIサーバ用のデータベースユーザー設定
	if user := getEnv("DB_PUBLIC_USER", ""); user != "" {
		config.Database.PublicUser = user
	}
	if password := getEnv("DB_PUBLIC_PASSWORD", ""); password != "" {
		config.Database.PublicPassword = password
	}
	if user := getEnv("DB_PRIVATE_USER", ""); user != "" {
		config.Database.PrivateUser = user
	}
	if password := getEnv("DB_PRIVATE_PASSWORD", ""); password != "" {
		config.Database.PrivatePassword = password
	}
	if user := getEnv("DB_ADMIN_USER", ""); user != "" {
		config.Database.AdminUser = user
	}
	if password := getEnv("DB_ADMIN_PASSWORD", ""); password != "" {
		config.Database.AdminPassword = password
	}

	// 接続プール設定
	if maxOpen := getEnvAsInt("DB_MAX_OPEN_CONNS", 0); maxOpen != 0 {
		config.Database.MaxOpenConns = maxOpen
	}
	if maxIdle := getEnvAsInt("DB_MAX_IDLE_CONNS", 0); maxIdle != 0 {
		config.Database.MaxIdleConns = maxIdle
	}

	// Auth configuration
	if secret := getEnv("JWT_SECRET", ""); secret != "" {
		config.Auth.JWTSecret = secret
	}
	if apiKey := getEnv("ADMIN_API_KEY", ""); apiKey != "" {
		config.Auth.AdminAPIKey = apiKey
	}
	if expiry := getEnvAsInt("TOKEN_EXPIRY", 0); expiry != 0 {
		config.Auth.TokenExpiry = expiry
	}

	return config
}

// LoadConfigWithEnvOverride loads configuration from file and overrides with environment variables
func LoadConfigWithEnvOverride(filePath string) (*Config, error) {
	// Load base configuration from file
	config, err := LoadConfig(filePath)
	if err != nil {
		return nil, err
	}

	// Override with environment variables
	envConfig := LoadConfigFromEnv()

	// Merge configurations (env takes precedence)
	if envConfig.Server.PublicPort != GetDefaultConfig().Server.PublicPort {
		config.Server.PublicPort = envConfig.Server.PublicPort
	}
	if envConfig.Server.PrivatePort != GetDefaultConfig().Server.PrivatePort {
		config.Server.PrivatePort = envConfig.Server.PrivatePort
	}
	if envConfig.Server.AdminPort != GetDefaultConfig().Server.AdminPort {
		config.Server.AdminPort = envConfig.Server.AdminPort
	}

	if envConfig.Database.Host != GetDefaultConfig().Database.Host {
		config.Database.Host = envConfig.Database.Host
	}
	if envConfig.Database.Port != GetDefaultConfig().Database.Port {
		config.Database.Port = envConfig.Database.Port
	}
	if envConfig.Database.Database != GetDefaultConfig().Database.Database {
		config.Database.Database = envConfig.Database.Database
	}

	// RLS対応：環境変数からのDB認証情報の上書き
	if envConfig.Database.PublicUser != "" {
		config.Database.PublicUser = envConfig.Database.PublicUser
	}
	if envConfig.Database.PublicPassword != "" {
		config.Database.PublicPassword = envConfig.Database.PublicPassword
	}
	if envConfig.Database.PrivateUser != "" {
		config.Database.PrivateUser = envConfig.Database.PrivateUser
	}
	if envConfig.Database.PrivatePassword != "" {
		config.Database.PrivatePassword = envConfig.Database.PrivatePassword
	}
	if envConfig.Database.AdminUser != "" {
		config.Database.AdminUser = envConfig.Database.AdminUser
	}
	if envConfig.Database.AdminPassword != "" {
		config.Database.AdminPassword = envConfig.Database.AdminPassword
	}

	if envConfig.Database.MaxOpenConns != GetDefaultConfig().Database.MaxOpenConns {
		config.Database.MaxOpenConns = envConfig.Database.MaxOpenConns
	}
	if envConfig.Database.MaxIdleConns != GetDefaultConfig().Database.MaxIdleConns {
		config.Database.MaxIdleConns = envConfig.Database.MaxIdleConns
	}

	if envConfig.Auth.JWTSecret != "" {
		config.Auth.JWTSecret = envConfig.Auth.JWTSecret
	}
	if envConfig.Auth.AdminAPIKey != "" {
		config.Auth.AdminAPIKey = envConfig.Auth.AdminAPIKey
	}
	if envConfig.Auth.TokenExpiry != GetDefaultConfig().Auth.TokenExpiry {
		config.Auth.TokenExpiry = envConfig.Auth.TokenExpiry
	}

	return config, nil
}

// GetDatabaseConfigForServerType returns database configuration for specific server type (RLS対応)
func GetDatabaseConfigForServerType(dbConfig DatabaseConfig, serverType ServerType) DatabaseConfig {
	config := dbConfig

	switch serverType {
	case PublicServer:
		config.PublicUser = dbConfig.PublicUser
		config.PublicPassword = dbConfig.PublicPassword
	case PrivateServer:
		config.PrivateUser = dbConfig.PrivateUser
		config.PrivatePassword = dbConfig.PrivatePassword
	case AdminServer:
		config.AdminUser = dbConfig.AdminUser
		config.AdminPassword = dbConfig.AdminPassword
	}

	return config
}

// Helper functions for environment variable parsing
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

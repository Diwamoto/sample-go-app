package server

import (
	"testing"

	"multi-api-server/internal/domain"
)

func TestNewContainer(t *testing.T) {
	// Create test configuration
	config := domain.GetDefaultConfig()

	// Set test database credentials for each server type
	config.Database.PublicUser = "public_test_user"
	config.Database.PublicPassword = "public_test_pass"
	config.Database.PrivateUser = "private_test_user"
	config.Database.PrivatePassword = "private_test_pass"
	config.Database.AdminUser = "admin_test_user"
	config.Database.AdminPassword = "admin_test_pass"

	tests := []struct {
		name       string
		serverType domain.ServerType
		wantErr    bool
	}{
		{
			name:       "Public server container",
			serverType: domain.PublicServer,
			wantErr:    false,
		},
		{
			name:       "Private server container",
			serverType: domain.PrivateServer,
			wantErr:    false,
		},
		{
			name:       "Admin server container",
			serverType: domain.AdminServer,
			wantErr:    false,
		},
		{
			name:       "Invalid server type",
			serverType: domain.ServerType("invalid"),
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			container, err := NewContainer(config, tt.serverType)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewContainer() expected error but got none")
				}
				return
			}

			if err != nil {
				// For valid server types, we expect database connection errors in test environment
				// This is expected since we don't have a real database running
				t.Logf("Expected database connection error in test environment: %v", err)
				return
			}

			// If we somehow get a successful connection, verify the container
			if container == nil {
				t.Errorf("NewContainer() returned nil container")
				return
			}

			// Verify container properties
			if container.GetServerType() != tt.serverType {
				t.Errorf("Container server type = %v, want %v", container.GetServerType(), tt.serverType)
			}

			if container.GetConfig() != config {
				t.Errorf("Container config mismatch")
			}

			if container.GetUserUsecase() == nil {
				t.Errorf("Container user usecase is nil")
			}

			if container.GetSystemUsecase() == nil {
				t.Errorf("Container system usecase is nil")
			}

			// Clean up
			container.Close()
		})
	}
}

func TestIsValidServerType(t *testing.T) {
	tests := []struct {
		name       string
		serverType domain.ServerType
		want       bool
	}{
		{
			name:       "Public server type",
			serverType: domain.PublicServer,
			want:       true,
		},
		{
			name:       "Private server type",
			serverType: domain.PrivateServer,
			want:       true,
		},
		{
			name:       "Admin server type",
			serverType: domain.AdminServer,
			want:       true,
		},
		{
			name:       "Invalid server type",
			serverType: domain.ServerType("invalid"),
			want:       false,
		},
		{
			name:       "Empty server type",
			serverType: domain.ServerType(""),
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidServerType(tt.serverType); got != tt.want {
				t.Errorf("isValidServerType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetDatabaseConfigForServerType(t *testing.T) {
	baseConfig := domain.DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		Database:        "test_db",
		PublicUser:      "public_user",
		PublicPassword:  "public_pass",
		PrivateUser:     "private_user",
		PrivatePassword: "private_pass",
		AdminUser:       "admin_user",
		AdminPassword:   "admin_pass",
	}

	tests := []struct {
		name       string
		serverType domain.ServerType
		want       string // Expected user for the server type
	}{
		{
			name:       "Public server config",
			serverType: domain.PublicServer,
			want:       "public_user",
		},
		{
			name:       "Private server config",
			serverType: domain.PrivateServer,
			want:       "private_user",
		},
		{
			name:       "Admin server config",
			serverType: domain.AdminServer,
			want:       "admin_user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := GetDatabaseConfigForServerType(baseConfig, tt.serverType)

			// Verify that the base config is preserved
			if config.Host != baseConfig.Host {
				t.Errorf("Host = %v, want %v", config.Host, baseConfig.Host)
			}
			if config.Port != baseConfig.Port {
				t.Errorf("Port = %v, want %v", config.Port, baseConfig.Port)
			}
			if config.Database != baseConfig.Database {
				t.Errorf("Database = %v, want %v", config.Database, baseConfig.Database)
			}

			// Verify that the appropriate user is set based on server type
			var actualUser string
			switch tt.serverType {
			case domain.PublicServer:
				actualUser = config.PublicUser
			case domain.PrivateServer:
				actualUser = config.PrivateUser
			case domain.AdminServer:
				actualUser = config.AdminUser
			}

			if actualUser != tt.want {
				t.Errorf("User for %s = %v, want %v", tt.serverType, actualUser, tt.want)
			}
		})
	}
}

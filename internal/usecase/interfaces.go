package usecase

import (
	"context"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
)

// UserUsecase defines the interface for user business logic
type UserUsecase interface {
	// GetUser retrieves a user by ID
	GetUser(ctx context.Context, id string) (*domain.User, error)

	// GetUserByEmail retrieves a user by email
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)

	// CreateUser creates a new user with validation
	CreateUser(ctx context.Context, user *domain.User) error

	// UpdateUser updates an existing user with validation
	UpdateUser(ctx context.Context, id string, user *domain.User) error

	// DeleteUser deletes a user by ID
	DeleteUser(ctx context.Context, id string) error

	// GetAllUsers retrieves all users with optional filtering
	GetAllUsers(ctx context.Context, filters repository.UserFilters) ([]*domain.User, error)

	// GetUsersByRole retrieves users by role
	GetUsersByRole(ctx context.Context, role domain.UserRole) ([]*domain.User, error)

	// UserExists checks if a user exists by ID
	UserExists(ctx context.Context, id string) (bool, error)

	// UserExistsByEmail checks if a user exists by email
	UserExistsByEmail(ctx context.Context, email string) (bool, error)

	// GetUserCount returns the total number of users
	GetUserCount(ctx context.Context) (int, error)

	// ValidateUserPermission validates if a user has permission for a specific role level
	ValidateUserPermission(ctx context.Context, userID string, requiredRole domain.UserRole) error
}

// SystemUsecase defines the interface for system business logic
type SystemUsecase interface {
	// GetSystemStats retrieves current system statistics
	GetSystemStats(ctx context.Context) (*domain.SystemStats, error)

	// GetPublicInfo retrieves public service information
	GetPublicInfo(ctx context.Context) (*domain.PublicInfo, error)

	// GetPrivateData retrieves private data for a specific user
	GetPrivateData(ctx context.Context, userID string) (*domain.PrivateData, error)

	// CreatePrivateData creates private data for a user
	CreatePrivateData(ctx context.Context, data *domain.PrivateData) error

	// UpdatePrivateData updates private data for a user
	UpdatePrivateData(ctx context.Context, userID string, data *domain.PrivateData) error

	// DeletePrivateData deletes private data for a user
	DeletePrivateData(ctx context.Context, userID string) error

	// RecordUserActivity records user activity for analytics
	RecordUserActivity(ctx context.Context, userID string) error

	// UpdateUserSessionTime updates session time for a user
	UpdateUserSessionTime(ctx context.Context, userID string, sessionTime int) error

	// GetUserAnalytics retrieves analytics data for a user
	GetUserAnalytics(ctx context.Context, userID string) (*domain.AnalyticsData, error)

	// RefreshSystemStats refreshes system statistics
	RefreshSystemStats(ctx context.Context) error

	// UpdateServiceStatus updates the service status
	UpdateServiceStatus(ctx context.Context, status string) error
}

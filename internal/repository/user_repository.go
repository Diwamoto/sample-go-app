package repository

import (
	"context"

	"multi-api-server/internal/domain"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id string) (*domain.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*domain.User, error)

	// GetAll retrieves all users with optional filtering
	GetAll(ctx context.Context, filters UserFilters) ([]*domain.User, error)

	// Create creates a new user
	Create(ctx context.Context, user *domain.User) error

	// Update updates an existing user
	Update(ctx context.Context, id string, user *domain.User) error

	// Delete deletes a user by ID
	Delete(ctx context.Context, id string) error

	// Exists checks if a user exists by ID
	Exists(ctx context.Context, id string) (bool, error)

	// ExistsByEmail checks if a user exists by email
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// Count returns the total number of users
	Count(ctx context.Context) (int, error)

	// GetByRole retrieves users by role
	GetByRole(ctx context.Context, role domain.UserRole) ([]*domain.User, error)
}

// UserFilters represents filtering options for user queries
type UserFilters struct {
	Role      *domain.UserRole `json:"role,omitempty"`
	Limit     *int             `json:"limit,omitempty"`
	Offset    *int             `json:"offset,omitempty"`
	SortBy    string           `json:"sort_by,omitempty"`    // "name", "email", "created_at", "updated_at"
	SortOrder string           `json:"sort_order,omitempty"` // "asc", "desc"
}

// Validate validates the user filters
func (f *UserFilters) Validate() error {
	if f.Limit != nil && *f.Limit < 0 {
		return domain.ErrInvalidInput
	}

	if f.Offset != nil && *f.Offset < 0 {
		return domain.ErrInvalidInput
	}

	if f.SortBy != "" {
		validSortFields := []string{"name", "email", "created_at", "updated_at"}
		isValid := false
		for _, field := range validSortFields {
			if f.SortBy == field {
				isValid = true
				break
			}
		}
		if !isValid {
			return domain.ErrInvalidInput
		}
	}

	if f.SortOrder != "" && f.SortOrder != "asc" && f.SortOrder != "desc" {
		return domain.ErrInvalidInput
	}

	return nil
}

// SetDefaults sets default values for user filters
func (f *UserFilters) SetDefaults() {
	if f.SortBy == "" {
		f.SortBy = "created_at"
	}
	if f.SortOrder == "" {
		f.SortOrder = "desc"
	}
	if f.Limit == nil {
		limit := 100
		f.Limit = &limit
	}
	if f.Offset == nil {
		offset := 0
		f.Offset = &offset
	}
}

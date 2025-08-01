package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
)

// UserRepositoryImpl implements the UserRepository interface
type UserRepositoryImpl struct {
	db *sqlx.DB
}

// NewUserRepository creates a new UserRepository implementation
func NewUserRepository(db *sqlx.DB) repository.UserRepository {
	return &UserRepositoryImpl{
		db: db,
	}
}

// GetByID retrieves a user by ID
func (r *UserRepositoryImpl) GetByID(ctx context.Context, id string) (*domain.User, error) {
	query := `
		SELECT id, name, email, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user domain.User
	err := r.db.GetContext(ctx, &user, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		return nil, domain.NewDatabaseError(fmt.Sprintf("failed to get user by ID: %v", err))
	}

	return &user, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepositoryImpl) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT id, name, email, role, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var user domain.User
	err := r.db.GetContext(ctx, &user, query, email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		return nil, domain.NewDatabaseError(fmt.Sprintf("failed to get user by email: %v", err))
	}

	return &user, nil
}

// GetAll retrieves all users with optional filtering
func (r *UserRepositoryImpl) GetAll(ctx context.Context, filters repository.UserFilters) ([]*domain.User, error) {
	// Validate and set defaults
	if err := filters.Validate(); err != nil {
		return nil, err
	}
	filters.SetDefaults()

	// Build query
	query := `SELECT id, name, email, role, created_at, updated_at FROM users`
	args := []interface{}{}
	conditions := []string{}
	argIndex := 1

	// Add role filter
	if filters.Role != nil {
		conditions = append(conditions, fmt.Sprintf("role = $%d", argIndex))
		args = append(args, string(*filters.Role))
		argIndex++
	}

	// Add WHERE clause if conditions exist
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	// Add ORDER BY
	query += fmt.Sprintf(" ORDER BY %s %s", filters.SortBy, strings.ToUpper(filters.SortOrder))

	// Add LIMIT and OFFSET
	if filters.Limit != nil {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, *filters.Limit)
		argIndex++
	}

	if filters.Offset != nil {
		query += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, *filters.Offset)
	}

	var users []*domain.User
	err := r.db.SelectContext(ctx, &users, query, args...)
	if err != nil {
		return nil, domain.NewDatabaseError(fmt.Sprintf("failed to get all users: %v", err))
	}

	return users, nil
}

// Create creates a new user
func (r *UserRepositoryImpl) Create(ctx context.Context, user *domain.User) error {
	// Validate user
	if err := user.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	// Check if user already exists by email
	exists, err := r.ExistsByEmail(ctx, user.Email)
	if err != nil {
		return err
	}
	if exists {
		return domain.ErrDuplicateUser
	}

	// Set timestamps
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	query := `
		INSERT INTO users (id, name, email, role, created_at, updated_at)
		VALUES (:id, :name, :email, :role, :created_at, :updated_at)
	`

	_, err = r.db.NamedExecContext(ctx, query, user)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to create user: %v", err))
	}

	return nil
}

// Update updates an existing user
func (r *UserRepositoryImpl) Update(ctx context.Context, id string, user *domain.User) error {
	// Validate user
	if err := user.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	// Check if user exists
	exists, err := r.Exists(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return domain.ErrUserNotFound
	}

	// Check if email is already taken by another user
	existingUser, err := r.GetByEmail(ctx, user.Email)
	if err != nil && err != domain.ErrUserNotFound {
		return err
	}
	if existingUser != nil && existingUser.ID != id {
		return domain.ErrDuplicateUser
	}

	// Set updated timestamp
	user.UpdatedAt = time.Now()

	query := `
		UPDATE users
		SET name = $2, email = $3, role = $4, updated_at = $5
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id, user.Name, user.Email, user.Role, user.UpdatedAt)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to update user: %v", err))
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to get rows affected: %v", err))
	}

	if rowsAffected == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}

// Delete deletes a user by ID
func (r *UserRepositoryImpl) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to delete user: %v", err))
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to get rows affected: %v", err))
	}

	if rowsAffected == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}

// Exists checks if a user exists by ID
func (r *UserRepositoryImpl) Exists(ctx context.Context, id string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`

	var exists bool
	err := r.db.GetContext(ctx, &exists, query, id)
	if err != nil {
		return false, domain.NewDatabaseError(fmt.Sprintf("failed to check user existence: %v", err))
	}

	return exists, nil
}

// ExistsByEmail checks if a user exists by email
func (r *UserRepositoryImpl) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := r.db.GetContext(ctx, &exists, query, email)
	if err != nil {
		return false, domain.NewDatabaseError(fmt.Sprintf("failed to check user existence by email: %v", err))
	}

	return exists, nil
}

// Count returns the total number of users
func (r *UserRepositoryImpl) Count(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM users`

	var count int
	err := r.db.GetContext(ctx, &count, query)
	if err != nil {
		return 0, domain.NewDatabaseError(fmt.Sprintf("failed to count users: %v", err))
	}

	return count, nil
}

// GetByRole retrieves users by role
func (r *UserRepositoryImpl) GetByRole(ctx context.Context, role domain.UserRole) ([]*domain.User, error) {
	query := `
		SELECT id, name, email, role, created_at, updated_at
		FROM users
		WHERE role = $1
		ORDER BY created_at DESC
	`

	var users []*domain.User
	err := r.db.SelectContext(ctx, &users, query, string(role))
	if err != nil {
		return nil, domain.NewDatabaseError(fmt.Sprintf("failed to get users by role: %v", err))
	}

	return users, nil
}

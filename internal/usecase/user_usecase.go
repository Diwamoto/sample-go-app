package usecase

import (
	"context"
	"time"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
)

// userUsecase implements the UserUsecase interface
type userUsecase struct {
	userRepo   repository.UserRepository
	systemRepo repository.SystemRepository
}

// NewUserUsecase creates a new UserUsecase instance
func NewUserUsecase(userRepo repository.UserRepository, systemRepo repository.SystemRepository) UserUsecase {
	return &userUsecase{
		userRepo:   userRepo,
		systemRepo: systemRepo,
	}
}

// GetUser retrieves a user by ID
func (u *userUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	if id == "" {
		return nil, domain.NewValidationError("user ID is required")
	}

	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, domain.WrapError(err)
	}

	if user == nil {
		return nil, domain.ErrUserNotFound
	}

	return user, nil
}

// GetUserByEmail retrieves a user by email
func (u *userUsecase) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	if email == "" {
		return nil, domain.NewValidationError("email is required")
	}

	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, domain.WrapError(err)
	}

	if user == nil {
		return nil, domain.ErrUserNotFound
	}

	return user, nil
}

// CreateUser creates a new user with validation
func (u *userUsecase) CreateUser(ctx context.Context, user *domain.User) error {
	if user == nil {
		return domain.NewValidationError("user data is required")
	}

	// Validate user data
	if err := user.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	// Check if user already exists by email
	exists, err := u.userRepo.ExistsByEmail(ctx, user.Email)
	if err != nil {
		return domain.WrapError(err)
	}

	if exists {
		return domain.ErrDuplicateUser.WithDetails("user with this email already exists")
	}

	// Check if user already exists by ID
	if user.ID != "" {
		exists, err := u.userRepo.Exists(ctx, user.ID)
		if err != nil {
			return domain.WrapError(err)
		}

		if exists {
			return domain.ErrDuplicateUser.WithDetails("user with this ID already exists")
		}
	}

	// Set timestamps
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	// Create user
	if err := u.userRepo.Create(ctx, user); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

// UpdateUser updates an existing user with validation
func (u *userUsecase) UpdateUser(ctx context.Context, id string, user *domain.User) error {
	if id == "" {
		return domain.NewValidationError("user ID is required")
	}

	if user == nil {
		return domain.NewValidationError("user data is required")
	}

	// Check if user exists
	existingUser, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return domain.WrapError(err)
	}

	if existingUser == nil {
		return domain.ErrUserNotFound
	}

	// Validate updated user data
	user.ID = id // Ensure ID matches
	if err := user.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	// Check if email is being changed and if new email already exists
	if user.Email != existingUser.Email {
		exists, err := u.userRepo.ExistsByEmail(ctx, user.Email)
		if err != nil {
			return domain.WrapError(err)
		}

		if exists {
			return domain.ErrDuplicateUser.WithDetails("user with this email already exists")
		}
	}

	// Preserve creation time and update modification time
	user.CreatedAt = existingUser.CreatedAt
	user.UpdatedAt = time.Now()

	// Update user
	if err := u.userRepo.Update(ctx, id, user); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

// DeleteUser deletes a user by ID
func (u *userUsecase) DeleteUser(ctx context.Context, id string) error {
	if id == "" {
		return domain.NewValidationError("user ID is required")
	}

	// Check if user exists
	exists, err := u.userRepo.Exists(ctx, id)
	if err != nil {
		return domain.WrapError(err)
	}

	if !exists {
		return domain.ErrUserNotFound
	}

	// Delete associated private data if exists
	if u.systemRepo != nil {
		// Ignore error if private data doesn't exist
		_ = u.systemRepo.DeletePrivateData(ctx, id)
	}

	// Delete user
	if err := u.userRepo.Delete(ctx, id); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

// GetAllUsers retrieves all users with optional filtering
func (u *userUsecase) GetAllUsers(ctx context.Context, filters repository.UserFilters) ([]*domain.User, error) {
	// Validate filters
	if err := filters.Validate(); err != nil {
		return nil, domain.NewValidationError("invalid filters")
	}

	// Set default values
	filters.SetDefaults()

	users, err := u.userRepo.GetAll(ctx, filters)
	if err != nil {
		return nil, domain.WrapError(err)
	}

	return users, nil
}

// GetUsersByRole retrieves users by role
func (u *userUsecase) GetUsersByRole(ctx context.Context, role domain.UserRole) ([]*domain.User, error) {
	if !role.IsValid() {
		return nil, domain.NewValidationError("invalid user role")
	}

	users, err := u.userRepo.GetByRole(ctx, role)
	if err != nil {
		return nil, domain.WrapError(err)
	}

	return users, nil
}

// UserExists checks if a user exists by ID
func (u *userUsecase) UserExists(ctx context.Context, id string) (bool, error) {
	if id == "" {
		return false, domain.NewValidationError("user ID is required")
	}

	exists, err := u.userRepo.Exists(ctx, id)
	if err != nil {
		return false, domain.WrapError(err)
	}

	return exists, nil
}

// UserExistsByEmail checks if a user exists by email
func (u *userUsecase) UserExistsByEmail(ctx context.Context, email string) (bool, error) {
	if email == "" {
		return false, domain.NewValidationError("email is required")
	}

	exists, err := u.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return false, domain.WrapError(err)
	}

	return exists, nil
}

// GetUserCount returns the total number of users
func (u *userUsecase) GetUserCount(ctx context.Context) (int, error) {
	count, err := u.userRepo.Count(ctx)
	if err != nil {
		return 0, domain.WrapError(err)
	}

	return count, nil
}

// ValidateUserPermission validates if a user has permission for a specific role level
func (u *userUsecase) ValidateUserPermission(ctx context.Context, userID string, requiredRole domain.UserRole) error {
	if userID == "" {
		return domain.NewValidationError("user ID is required")
	}

	if !requiredRole.IsValid() {
		return domain.NewValidationError("invalid required role")
	}

	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return domain.WrapError(err)
	}

	if user == nil {
		return domain.ErrUserNotFound
	}

	if !user.HasPermission(requiredRole) {
		return domain.ErrForbidden.WithDetails("user does not have required permission level")
	}

	return nil
}

package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
	"multi-api-server/internal/repository/mocks"
)

func TestUserUsecase_GetUser(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	mockSystemRepo := new(mocks.MockSystemRepository)
	usecase := NewUserUsecase(mockUserRepo, mockSystemRepo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		userID := "user123"
		expectedUser := &domain.User{
			ID:    userID,
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RolePublic,
		}

		mockUserRepo.On("GetByID", ctx, userID).Return(expectedUser, nil).Once()

		result, err := usecase.GetUser(ctx, userID)

		assert.NoError(t, err)
		assert.Equal(t, expectedUser, result)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("empty user ID", func(t *testing.T) {
		result, err := usecase.GetUser(ctx, "")

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "user ID is required")
	})

	t.Run("user not found", func(t *testing.T) {
		userID := "nonexistent"

		mockUserRepo.On("GetByID", ctx, userID).Return(nil, nil).Once()

		result, err := usecase.GetUser(ctx, userID)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, domain.ErrUserNotFound, err)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		userID := "user123"
		repoErr := errors.New("database error")

		mockUserRepo.On("GetByID", ctx, userID).Return(nil, repoErr).Once()

		result, err := usecase.GetUser(ctx, userID)

		assert.Error(t, err)
		assert.Nil(t, result)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestUserUsecase_CreateUser(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	mockSystemRepo := new(mocks.MockSystemRepository)
	usecase := NewUserUsecase(mockUserRepo, mockSystemRepo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		user := &domain.User{
			ID:    "user123",
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RolePublic,
		}

		mockUserRepo.On("ExistsByEmail", ctx, user.Email).Return(false, nil).Once()
		mockUserRepo.On("Exists", ctx, user.ID).Return(false, nil).Once()
		mockUserRepo.On("Create", ctx, mock.MatchedBy(func(u *domain.User) bool {
			return u.ID == user.ID && u.Name == user.Name && u.Email == user.Email
		})).Return(nil).Once()

		err := usecase.CreateUser(ctx, user)

		assert.NoError(t, err)
		assert.False(t, user.CreatedAt.IsZero())
		assert.False(t, user.UpdatedAt.IsZero())
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("nil user", func(t *testing.T) {
		err := usecase.CreateUser(ctx, nil)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user data is required")
	})

	t.Run("invalid user data", func(t *testing.T) {
		user := &domain.User{
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RolePublic,
			// Missing ID
		}

		err := usecase.CreateUser(ctx, user)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user ID is required")
	})

	t.Run("duplicate email", func(t *testing.T) {
		user := &domain.User{
			ID:    "user123",
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RolePublic,
		}

		mockUserRepo.On("ExistsByEmail", ctx, user.Email).Return(true, nil).Once()

		err := usecase.CreateUser(ctx, user)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrDuplicateUser.Code, err.(*domain.AppError).Code)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("duplicate ID", func(t *testing.T) {
		user := &domain.User{
			ID:    "user123",
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RolePublic,
		}

		mockUserRepo.On("ExistsByEmail", ctx, user.Email).Return(false, nil).Once()
		mockUserRepo.On("Exists", ctx, user.ID).Return(true, nil).Once()

		err := usecase.CreateUser(ctx, user)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrDuplicateUser.Code, err.(*domain.AppError).Code)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestUserUsecase_UpdateUser(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	mockSystemRepo := new(mocks.MockSystemRepository)
	usecase := NewUserUsecase(mockUserRepo, mockSystemRepo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		userID := "user123"
		existingUser := &domain.User{
			ID:        userID,
			Name:      "Old Name",
			Email:     "old@example.com",
			Role:      domain.RolePublic,
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now().Add(-1 * time.Hour),
		}
		updatedUser := &domain.User{
			ID:    userID,
			Name:  "New Name",
			Email: "new@example.com",
			Role:  domain.RolePrivate,
		}

		mockUserRepo.On("GetByID", ctx, userID).Return(existingUser, nil).Once()
		mockUserRepo.On("ExistsByEmail", ctx, updatedUser.Email).Return(false, nil).Once()
		mockUserRepo.On("Update", ctx, userID, mock.MatchedBy(func(u *domain.User) bool {
			return u.ID == userID && u.Name == "New Name" && u.Email == "new@example.com"
		})).Return(nil).Once()

		err := usecase.UpdateUser(ctx, userID, updatedUser)

		assert.NoError(t, err)
		assert.Equal(t, existingUser.CreatedAt, updatedUser.CreatedAt)
		assert.True(t, updatedUser.UpdatedAt.After(existingUser.UpdatedAt))
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("empty user ID", func(t *testing.T) {
		user := &domain.User{Name: "Test"}
		err := usecase.UpdateUser(ctx, "", user)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user ID is required")
	})

	t.Run("nil user", func(t *testing.T) {
		err := usecase.UpdateUser(ctx, "user123", nil)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user data is required")
	})

	t.Run("user not found", func(t *testing.T) {
		userID := "nonexistent"
		user := &domain.User{
			ID:    userID,
			Name:  "Test User",
			Email: "test@example.com",
			Role:  domain.RolePublic,
		}

		mockUserRepo.On("GetByID", ctx, userID).Return(nil, nil).Once()

		err := usecase.UpdateUser(ctx, userID, user)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrUserNotFound, err)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestUserUsecase_DeleteUser(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	mockSystemRepo := new(mocks.MockSystemRepository)
	usecase := NewUserUsecase(mockUserRepo, mockSystemRepo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		userID := "user123"

		mockUserRepo.On("Exists", ctx, userID).Return(true, nil).Once()
		mockSystemRepo.On("DeletePrivateData", ctx, userID).Return(nil).Once()
		mockUserRepo.On("Delete", ctx, userID).Return(nil).Once()

		err := usecase.DeleteUser(ctx, userID)

		assert.NoError(t, err)
		mockUserRepo.AssertExpectations(t)
		mockSystemRepo.AssertExpectations(t)
	})

	t.Run("empty user ID", func(t *testing.T) {
		err := usecase.DeleteUser(ctx, "")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user ID is required")
	})

	t.Run("user not found", func(t *testing.T) {
		userID := "nonexistent"

		mockUserRepo.On("Exists", ctx, userID).Return(false, nil).Once()

		err := usecase.DeleteUser(ctx, userID)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrUserNotFound, err)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("success without system repo", func(t *testing.T) {
		userID := "user123"
		usecaseWithoutSystemRepo := NewUserUsecase(mockUserRepo, nil)

		mockUserRepo.On("Exists", ctx, userID).Return(true, nil).Once()
		mockUserRepo.On("Delete", ctx, userID).Return(nil).Once()

		err := usecaseWithoutSystemRepo.DeleteUser(ctx, userID)

		assert.NoError(t, err)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestUserUsecase_GetAllUsers(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	mockSystemRepo := new(mocks.MockSystemRepository)
	usecase := NewUserUsecase(mockUserRepo, mockSystemRepo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		filters := repository.UserFilters{
			Limit:  &[]int{10}[0],
			Offset: &[]int{0}[0],
		}
		expectedUsers := []*domain.User{
			{ID: "user1", Name: "User 1", Email: "user1@example.com", Role: domain.RolePublic},
			{ID: "user2", Name: "User 2", Email: "user2@example.com", Role: domain.RolePrivate},
		}

		mockUserRepo.On("GetAll", ctx, mock.MatchedBy(func(f repository.UserFilters) bool {
			return f.Limit != nil && *f.Limit == 10
		})).Return(expectedUsers, nil).Once()

		result, err := usecase.GetAllUsers(ctx, filters)

		assert.NoError(t, err)
		assert.Equal(t, expectedUsers, result)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("invalid filters", func(t *testing.T) {
		filters := repository.UserFilters{
			Limit: &[]int{-1}[0], // Invalid negative limit
		}

		result, err := usecase.GetAllUsers(ctx, filters)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "invalid filters")
	})
}

func TestUserUsecase_ValidateUserPermission(t *testing.T) {
	mockUserRepo := new(mocks.MockUserRepository)
	mockSystemRepo := new(mocks.MockSystemRepository)
	usecase := NewUserUsecase(mockUserRepo, mockSystemRepo)
	ctx := context.Background()

	t.Run("admin has permission", func(t *testing.T) {
		userID := "admin123"
		adminUser := &domain.User{
			ID:   userID,
			Role: domain.RoleAdmin,
		}

		mockUserRepo.On("GetByID", ctx, userID).Return(adminUser, nil).Once()

		err := usecase.ValidateUserPermission(ctx, userID, domain.RolePrivate)

		assert.NoError(t, err)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("user lacks permission", func(t *testing.T) {
		userID := "user123"
		publicUser := &domain.User{
			ID:   userID,
			Role: domain.RolePublic,
		}

		mockUserRepo.On("GetByID", ctx, userID).Return(publicUser, nil).Once()

		err := usecase.ValidateUserPermission(ctx, userID, domain.RoleAdmin)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrForbidden.Code, err.(*domain.AppError).Code)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("empty user ID", func(t *testing.T) {
		err := usecase.ValidateUserPermission(ctx, "", domain.RolePublic)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user ID is required")
	})

	t.Run("invalid required role", func(t *testing.T) {
		err := usecase.ValidateUserPermission(ctx, "user123", "invalid")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid required role")
	})

	t.Run("user not found", func(t *testing.T) {
		userID := "nonexistent"

		mockUserRepo.On("GetByID", ctx, userID).Return(nil, nil).Once()

		err := usecase.ValidateUserPermission(ctx, userID, domain.RolePublic)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrUserNotFound, err)
		mockUserRepo.AssertExpectations(t)
	})
}

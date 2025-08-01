package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
)

// MockUserUsecase is a mock implementation of UserUsecase
type MockUserUsecase struct {
	mock.Mock
}

// GetUser mocks the GetUser method
func (m *MockUserUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

// GetUserByEmail mocks the GetUserByEmail method
func (m *MockUserUsecase) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

// CreateUser mocks the CreateUser method
func (m *MockUserUsecase) CreateUser(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

// UpdateUser mocks the UpdateUser method
func (m *MockUserUsecase) UpdateUser(ctx context.Context, id string, user *domain.User) error {
	args := m.Called(ctx, id, user)
	return args.Error(0)
}

// DeleteUser mocks the DeleteUser method
func (m *MockUserUsecase) DeleteUser(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// GetAllUsers mocks the GetAllUsers method
func (m *MockUserUsecase) GetAllUsers(ctx context.Context, filters repository.UserFilters) ([]*domain.User, error) {
	args := m.Called(ctx, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.User), args.Error(1)
}

// GetUsersByRole mocks the GetUsersByRole method
func (m *MockUserUsecase) GetUsersByRole(ctx context.Context, role domain.UserRole) ([]*domain.User, error) {
	args := m.Called(ctx, role)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.User), args.Error(1)
}

// UserExists mocks the UserExists method
func (m *MockUserUsecase) UserExists(ctx context.Context, id string) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

// UserExistsByEmail mocks the UserExistsByEmail method
func (m *MockUserUsecase) UserExistsByEmail(ctx context.Context, email string) (bool, error) {
	args := m.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

// GetUserCount mocks the GetUserCount method
func (m *MockUserUsecase) GetUserCount(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Int(0), args.Error(1)
}

// ValidateUserPermission mocks the ValidateUserPermission method
func (m *MockUserUsecase) ValidateUserPermission(ctx context.Context, userID string, requiredRole domain.UserRole) error {
	args := m.Called(ctx, userID, requiredRole)
	return args.Error(0)
}

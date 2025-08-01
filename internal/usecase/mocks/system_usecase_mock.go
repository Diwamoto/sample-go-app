package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"multi-api-server/internal/domain"
)

// MockSystemUsecase is a mock implementation of SystemUsecase
type MockSystemUsecase struct {
	mock.Mock
}

// GetSystemStats mocks the GetSystemStats method
func (m *MockSystemUsecase) GetSystemStats(ctx context.Context) (*domain.SystemStats, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.SystemStats), args.Error(1)
}

// GetPublicInfo mocks the GetPublicInfo method
func (m *MockSystemUsecase) GetPublicInfo(ctx context.Context) (*domain.PublicInfo, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.PublicInfo), args.Error(1)
}

// GetPrivateData mocks the GetPrivateData method
func (m *MockSystemUsecase) GetPrivateData(ctx context.Context, userID string) (*domain.PrivateData, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.PrivateData), args.Error(1)
}

// CreatePrivateData mocks the CreatePrivateData method
func (m *MockSystemUsecase) CreatePrivateData(ctx context.Context, data *domain.PrivateData) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

// UpdatePrivateData mocks the UpdatePrivateData method
func (m *MockSystemUsecase) UpdatePrivateData(ctx context.Context, userID string, data *domain.PrivateData) error {
	args := m.Called(ctx, userID, data)
	return args.Error(0)
}

// DeletePrivateData mocks the DeletePrivateData method
func (m *MockSystemUsecase) DeletePrivateData(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// RecordUserActivity mocks the RecordUserActivity method
func (m *MockSystemUsecase) RecordUserActivity(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// UpdateUserSessionTime mocks the UpdateUserSessionTime method
func (m *MockSystemUsecase) UpdateUserSessionTime(ctx context.Context, userID string, sessionTime int) error {
	args := m.Called(ctx, userID, sessionTime)
	return args.Error(0)
}

// GetUserAnalytics mocks the GetUserAnalytics method
func (m *MockSystemUsecase) GetUserAnalytics(ctx context.Context, userID string) (*domain.AnalyticsData, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AnalyticsData), args.Error(1)
}

// RefreshSystemStats mocks the RefreshSystemStats method
func (m *MockSystemUsecase) RefreshSystemStats(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

// UpdateServiceStatus mocks the UpdateServiceStatus method
func (m *MockSystemUsecase) UpdateServiceStatus(ctx context.Context, status string) error {
	args := m.Called(ctx, status)
	return args.Error(0)
}

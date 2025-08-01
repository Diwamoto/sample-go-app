package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"multi-api-server/internal/domain"
)

// MockSystemRepository is a mock implementation of SystemRepository
type MockSystemRepository struct {
	mock.Mock
}

// GetSystemStats mocks the GetSystemStats method
func (m *MockSystemRepository) GetSystemStats(ctx context.Context) (*domain.SystemStats, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.SystemStats), args.Error(1)
}

// UpdateSystemStats mocks the UpdateSystemStats method
func (m *MockSystemRepository) UpdateSystemStats(ctx context.Context, stats *domain.SystemStats) error {
	args := m.Called(ctx, stats)
	return args.Error(0)
}

// GetPublicInfo mocks the GetPublicInfo method
func (m *MockSystemRepository) GetPublicInfo(ctx context.Context) (*domain.PublicInfo, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.PublicInfo), args.Error(1)
}

// UpdatePublicInfo mocks the UpdatePublicInfo method
func (m *MockSystemRepository) UpdatePublicInfo(ctx context.Context, info *domain.PublicInfo) error {
	args := m.Called(ctx, info)
	return args.Error(0)
}

// GetPrivateData mocks the GetPrivateData method
func (m *MockSystemRepository) GetPrivateData(ctx context.Context, userID string) (*domain.PrivateData, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.PrivateData), args.Error(1)
}

// CreatePrivateData mocks the CreatePrivateData method
func (m *MockSystemRepository) CreatePrivateData(ctx context.Context, data *domain.PrivateData) error {
	args := m.Called(ctx, data)
	return args.Error(0)
}

// UpdatePrivateData mocks the UpdatePrivateData method
func (m *MockSystemRepository) UpdatePrivateData(ctx context.Context, userID string, data *domain.PrivateData) error {
	args := m.Called(ctx, userID, data)
	return args.Error(0)
}

// DeletePrivateData mocks the DeletePrivateData method
func (m *MockSystemRepository) DeletePrivateData(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// GetActiveSessionCount mocks the GetActiveSessionCount method
func (m *MockSystemRepository) GetActiveSessionCount(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Int(0), args.Error(1)
}

// UpdateActiveSessionCount mocks the UpdateActiveSessionCount method
func (m *MockSystemRepository) UpdateActiveSessionCount(ctx context.Context, count int) error {
	args := m.Called(ctx, count)
	return args.Error(0)
}

// IncrementActiveSessionCount mocks the IncrementActiveSessionCount method
func (m *MockSystemRepository) IncrementActiveSessionCount(ctx context.Context, delta int) error {
	args := m.Called(ctx, delta)
	return args.Error(0)
}

// GetAnalytics mocks the GetAnalytics method
func (m *MockSystemRepository) GetAnalytics(ctx context.Context, userID string) (*domain.AnalyticsData, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AnalyticsData), args.Error(1)
}

// UpdateAnalytics mocks the UpdateAnalytics method
func (m *MockSystemRepository) UpdateAnalytics(ctx context.Context, userID string, analytics *domain.AnalyticsData) error {
	args := m.Called(ctx, userID, analytics)
	return args.Error(0)
}

// RecordPageView mocks the RecordPageView method
func (m *MockSystemRepository) RecordPageView(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// UpdateSessionTime mocks the UpdateSessionTime method
func (m *MockSystemRepository) UpdateSessionTime(ctx context.Context, userID string, sessionTime int) error {
	args := m.Called(ctx, userID, sessionTime)
	return args.Error(0)
}

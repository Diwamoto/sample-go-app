package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository/mocks"
)

func TestSystemUsecase_GetSystemStats(t *testing.T) {
	mockSystemRepo := new(mocks.MockSystemRepository)
	mockUserRepo := new(mocks.MockUserRepository)
	usecase := NewSystemUsecase(mockSystemRepo, mockUserRepo)
	ctx := context.Background()

	t.Run("success with existing stats", func(t *testing.T) {
		expectedStats := &domain.SystemStats{
			UserCount:      10,
			ActiveSessions: 5,
			LastUpdated:    time.Now(),
		}

		mockSystemRepo.On("GetSystemStats", ctx).Return(expectedStats, nil).Once()

		result, err := usecase.GetSystemStats(ctx)

		assert.NoError(t, err)
		assert.Equal(t, expectedStats, result)
		mockSystemRepo.AssertExpectations(t)
	})

	t.Run("success with default stats", func(t *testing.T) {
		mockSystemRepo.On("GetSystemStats", ctx).Return(nil, nil).Once()
		mockUserRepo.On("Count", ctx).Return(15, nil).Once()
		mockSystemRepo.On("GetActiveSessionCount", ctx).Return(8, nil).Once()
		mockSystemRepo.On("UpdateSystemStats", ctx, mock.MatchedBy(func(stats *domain.SystemStats) bool {
			return stats.UserCount == 15 && stats.ActiveSessions == 8
		})).Return(nil).Once()

		result, err := usecase.GetSystemStats(ctx)

		assert.NoError(t, err)
		assert.Equal(t, 15, result.UserCount)
		assert.Equal(t, 8, result.ActiveSessions)
		assert.False(t, result.LastUpdated.IsZero())
		mockSystemRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		repoErr := errors.New("database error")

		mockSystemRepo.On("GetSystemStats", ctx).Return(nil, repoErr).Once()

		result, err := usecase.GetSystemStats(ctx)

		assert.Error(t, err)
		assert.Nil(t, result)
		mockSystemRepo.AssertExpectations(t)
	})
}

func TestSystemUsecase_GetPublicInfo(t *testing.T) {
	mockSystemRepo := new(mocks.MockSystemRepository)
	mockUserRepo := new(mocks.MockUserRepository)
	usecase := NewSystemUsecase(mockSystemRepo, mockUserRepo)
	ctx := context.Background()

	t.Run("success with existing info", func(t *testing.T) {
		expectedInfo := &domain.PublicInfo{
			ServiceName: "Test Service",
			Version:     "2.0.0",
			Status:      "active",
		}

		mockSystemRepo.On("GetPublicInfo", ctx).Return(expectedInfo, nil).Once()

		result, err := usecase.GetPublicInfo(ctx)

		assert.NoError(t, err)
		assert.Equal(t, expectedInfo, result)
		mockSystemRepo.AssertExpectations(t)
	})

	t.Run("success with default info", func(t *testing.T) {
		mockSystemRepo.On("GetPublicInfo", ctx).Return(nil, nil).Once()
		mockSystemRepo.On("UpdatePublicInfo", ctx, mock.MatchedBy(func(info *domain.PublicInfo) bool {
			return info.ServiceName == "Multi-API Server" && info.Version == "1.0.0" && info.Status == "active"
		})).Return(nil).Once()

		result, err := usecase.GetPublicInfo(ctx)

		assert.NoError(t, err)
		assert.Equal(t, "Multi-API Server", result.ServiceName)
		assert.Equal(t, "1.0.0", result.Version)
		assert.Equal(t, "active", result.Status)
		mockSystemRepo.AssertExpectations(t)
	})

	t.Run("repository error", func(t *testing.T) {
		repoErr := errors.New("database error")

		mockSystemRepo.On("GetPublicInfo", ctx).Return(nil, repoErr).Once()

		result, err := usecase.GetPublicInfo(ctx)

		assert.Error(t, err)
		assert.Nil(t, result)
		mockSystemRepo.AssertExpectations(t)
	})
}

func TestSystemUsecase_GetPrivateData(t *testing.T) {
	mockSystemRepo := new(mocks.MockSystemRepository)
	mockUserRepo := new(mocks.MockUserRepository)
	usecase := NewSystemUsecase(mockSystemRepo, mockUserRepo)
	ctx := context.Background()

	t.Run("success with existing data", func(t *testing.T) {
		userID := "user123"
		expectedData := &domain.PrivateData{
			UserID:      userID,
			Preferences: map[string]interface{}{"theme": "dark"},
			Analytics: &domain.AnalyticsData{
				PageViews:   100,
				SessionTime: 3600,
			},
		}

		mockUserRepo.On("Exists", ctx, userID).Return(true, nil).Once()
		mockSystemRepo.On("GetPrivateData", ctx, userID).Return(expectedData, nil).Once()

		result, err := usecase.GetPrivateData(ctx, userID)

		assert.NoError(t, err)
		assert.Equal(t, expectedData, result)
		mockSystemRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("success with default data", func(t *testing.T) {
		userID := "user123"

		mockUserRepo.On("Exists", ctx, userID).Return(true, nil).Once()
		mockSystemRepo.On("GetPrivateData", ctx, userID).Return(nil, nil).Once()
		mockSystemRepo.On("CreatePrivateData", ctx, mock.MatchedBy(func(data *domain.PrivateData) bool {
			return data.UserID == userID && data.Preferences != nil && data.Analytics != nil
		})).Return(nil).Once()

		result, err := usecase.GetPrivateData(ctx, userID)

		assert.NoError(t, err)
		assert.Equal(t, userID, result.UserID)
		assert.NotNil(t, result.Preferences)
		assert.NotNil(t, result.Analytics)
		mockSystemRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("empty user ID", func(t *testing.T) {
		result, err := usecase.GetPrivateData(ctx, "")

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "user ID is required")
	})

	t.Run("user not found", func(t *testing.T) {
		userID := "nonexistent"

		mockUserRepo.On("Exists", ctx, userID).Return(false, nil).Once()

		result, err := usecase.GetPrivateData(ctx, userID)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Equal(t, domain.ErrUserNotFound, err)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestSystemUsecase_CreatePrivateData(t *testing.T) {
	mockSystemRepo := new(mocks.MockSystemRepository)
	mockUserRepo := new(mocks.MockUserRepository)
	usecase := NewSystemUsecase(mockSystemRepo, mockUserRepo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		userID := "user123"
		data := &domain.PrivateData{
			UserID:      userID,
			Preferences: map[string]interface{}{"theme": "dark"},
			Analytics: &domain.AnalyticsData{
				PageViews:   0,
				SessionTime: 0,
			},
		}

		mockUserRepo.On("Exists", ctx, userID).Return(true, nil).Once()
		mockSystemRepo.On("GetPrivateData", ctx, userID).Return(nil, nil).Once()
		mockSystemRepo.On("CreatePrivateData", ctx, data).Return(nil).Once()

		err := usecase.CreatePrivateData(ctx, data)

		assert.NoError(t, err)
		mockSystemRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("nil data", func(t *testing.T) {
		err := usecase.CreatePrivateData(ctx, nil)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "private data is required")
	})

	t.Run("invalid data", func(t *testing.T) {
		data := &domain.PrivateData{
			// Missing UserID
			Preferences: map[string]interface{}{"theme": "dark"},
		}

		err := usecase.CreatePrivateData(ctx, data)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user ID is required")
	})

	t.Run("user not found", func(t *testing.T) {
		userID := "nonexistent"
		data := &domain.PrivateData{
			UserID:      userID,
			Preferences: map[string]interface{}{"theme": "dark"},
		}

		mockUserRepo.On("Exists", ctx, userID).Return(false, nil).Once()

		err := usecase.CreatePrivateData(ctx, data)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrUserNotFound, err)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("data already exists", func(t *testing.T) {
		userID := "user123"
		data := &domain.PrivateData{
			UserID:      userID,
			Preferences: map[string]interface{}{"theme": "dark"},
		}
		existingData := &domain.PrivateData{
			UserID: userID,
		}

		mockUserRepo.On("Exists", ctx, userID).Return(true, nil).Once()
		mockSystemRepo.On("GetPrivateData", ctx, userID).Return(existingData, nil).Once()

		err := usecase.CreatePrivateData(ctx, data)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "private data already exists")
		mockSystemRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestSystemUsecase_UpdateServiceStatus(t *testing.T) {
	mockSystemRepo := new(mocks.MockSystemRepository)
	mockUserRepo := new(mocks.MockUserRepository)
	usecase := NewSystemUsecase(mockSystemRepo, mockUserRepo)
	ctx := context.Background()

	t.Run("success with existing info", func(t *testing.T) {
		status := "maintenance"
		existingInfo := &domain.PublicInfo{
			ServiceName: "Test Service",
			Version:     "1.0.0",
			Status:      "active",
		}

		mockSystemRepo.On("GetPublicInfo", ctx).Return(existingInfo, nil).Once()
		mockSystemRepo.On("UpdatePublicInfo", ctx, mock.MatchedBy(func(info *domain.PublicInfo) bool {
			return info.Status == status && info.ServiceName == "Test Service"
		})).Return(nil).Once()

		err := usecase.UpdateServiceStatus(ctx, status)

		assert.NoError(t, err)
		mockSystemRepo.AssertExpectations(t)
	})

	t.Run("success with default info", func(t *testing.T) {
		status := "inactive"

		mockSystemRepo.On("GetPublicInfo", ctx).Return(nil, nil).Once()
		mockSystemRepo.On("UpdatePublicInfo", ctx, mock.MatchedBy(func(info *domain.PublicInfo) bool {
			return info.Status == status && info.ServiceName == "Multi-API Server"
		})).Return(nil).Once()

		err := usecase.UpdateServiceStatus(ctx, status)

		assert.NoError(t, err)
		mockSystemRepo.AssertExpectations(t)
	})

	t.Run("empty status", func(t *testing.T) {
		err := usecase.UpdateServiceStatus(ctx, "")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "status is required")
	})

	t.Run("invalid status", func(t *testing.T) {
		err := usecase.UpdateServiceStatus(ctx, "invalid")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "status must be one of")
	})
}

func TestSystemUsecase_RecordUserActivity(t *testing.T) {
	mockSystemRepo := new(mocks.MockSystemRepository)
	mockUserRepo := new(mocks.MockUserRepository)
	usecase := NewSystemUsecase(mockSystemRepo, mockUserRepo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		userID := "user123"

		mockUserRepo.On("Exists", ctx, userID).Return(true, nil).Once()
		mockSystemRepo.On("RecordPageView", ctx, userID).Return(nil).Once()

		err := usecase.RecordUserActivity(ctx, userID)

		assert.NoError(t, err)
		mockSystemRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("empty user ID", func(t *testing.T) {
		err := usecase.RecordUserActivity(ctx, "")

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user ID is required")
	})

	t.Run("user not found", func(t *testing.T) {
		userID := "nonexistent"

		mockUserRepo.On("Exists", ctx, userID).Return(false, nil).Once()

		err := usecase.RecordUserActivity(ctx, userID)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrUserNotFound, err)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestSystemUsecase_UpdateUserSessionTime(t *testing.T) {
	mockSystemRepo := new(mocks.MockSystemRepository)
	mockUserRepo := new(mocks.MockUserRepository)
	usecase := NewSystemUsecase(mockSystemRepo, mockUserRepo)
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		userID := "user123"
		sessionTime := 3600

		mockUserRepo.On("Exists", ctx, userID).Return(true, nil).Once()
		mockSystemRepo.On("UpdateSessionTime", ctx, userID, sessionTime).Return(nil).Once()

		err := usecase.UpdateUserSessionTime(ctx, userID, sessionTime)

		assert.NoError(t, err)
		mockSystemRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("empty user ID", func(t *testing.T) {
		err := usecase.UpdateUserSessionTime(ctx, "", 3600)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "user ID is required")
	})

	t.Run("negative session time", func(t *testing.T) {
		err := usecase.UpdateUserSessionTime(ctx, "user123", -1)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "session time cannot be negative")
	})

	t.Run("user not found", func(t *testing.T) {
		userID := "nonexistent"

		mockUserRepo.On("Exists", ctx, userID).Return(false, nil).Once()

		err := usecase.UpdateUserSessionTime(ctx, userID, 3600)

		assert.Error(t, err)
		assert.Equal(t, domain.ErrUserNotFound, err)
		mockUserRepo.AssertExpectations(t)
	})
}

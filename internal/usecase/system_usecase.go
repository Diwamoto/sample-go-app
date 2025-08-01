package usecase

import (
	"context"
	"time"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
)

// systemUsecase implements the SystemUsecase interface
type systemUsecase struct {
	systemRepo repository.SystemRepository
	userRepo   repository.UserRepository
}

// NewSystemUsecase creates a new SystemUsecase instance
func NewSystemUsecase(systemRepo repository.SystemRepository, userRepo repository.UserRepository) SystemUsecase {
	return &systemUsecase{
		systemRepo: systemRepo,
		userRepo:   userRepo,
	}
}

// GetSystemStats retrieves current system statistics
func (s *systemUsecase) GetSystemStats(ctx context.Context) (*domain.SystemStats, error) {
	stats, err := s.systemRepo.GetSystemStats(ctx)
	if err != nil {
		return nil, domain.WrapError(err)
	}

	if stats == nil {
		// If no stats exist, create default stats
		stats = &domain.SystemStats{
			UserCount:      0,
			ActiveSessions: 0,
			LastUpdated:    time.Now(),
		}

		// Try to get actual user count
		if s.userRepo != nil {
			if count, err := s.userRepo.Count(ctx); err == nil {
				stats.UserCount = count
			}
		}

		// Try to get actual active session count
		if activeCount, err := s.systemRepo.GetActiveSessionCount(ctx); err == nil {
			stats.ActiveSessions = activeCount
		}

		// Update the stats in the repository
		_ = s.systemRepo.UpdateSystemStats(ctx, stats)
	}

	return stats, nil
}

// GetPublicInfo retrieves public service information
func (s *systemUsecase) GetPublicInfo(ctx context.Context) (*domain.PublicInfo, error) {
	info, err := s.systemRepo.GetPublicInfo(ctx)
	if err != nil {
		return nil, domain.WrapError(err)
	}

	if info == nil {
		// If no public info exists, create default info
		info = &domain.PublicInfo{
			ServiceName: "Multi-API Server",
			Version:     "1.0.0",
			Status:      "active",
		}

		// Update the info in the repository
		_ = s.systemRepo.UpdatePublicInfo(ctx, info)
	}

	return info, nil
}

// GetPrivateData retrieves private data for a specific user
func (s *systemUsecase) GetPrivateData(ctx context.Context, userID string) (*domain.PrivateData, error) {
	if userID == "" {
		return nil, domain.NewValidationError("user ID is required")
	}

	// Verify user exists
	if s.userRepo != nil {
		exists, err := s.userRepo.Exists(ctx, userID)
		if err != nil {
			return nil, domain.WrapError(err)
		}

		if !exists {
			return nil, domain.ErrUserNotFound
		}
	}

	data, err := s.systemRepo.GetPrivateData(ctx, userID)
	if err != nil {
		return nil, domain.WrapError(err)
	}

	if data == nil {
		// If no private data exists, create default data
		data = &domain.PrivateData{
			UserID:      userID,
			Preferences: make(map[string]interface{}),
			Analytics: &domain.AnalyticsData{
				PageViews:     0,
				SessionTime:   0,
				LastActivity:  time.Now(),
				CustomMetrics: make(map[string]interface{}),
			},
		}

		// Create the data in the repository
		if err := s.systemRepo.CreatePrivateData(ctx, data); err != nil {
			// If creation fails, still return the default data
			return data, nil
		}
	}

	return data, nil
}

// CreatePrivateData creates private data for a user
func (s *systemUsecase) CreatePrivateData(ctx context.Context, data *domain.PrivateData) error {
	if data == nil {
		return domain.NewValidationError("private data is required")
	}

	// Validate private data
	if err := data.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	// Verify user exists
	if s.userRepo != nil {
		exists, err := s.userRepo.Exists(ctx, data.UserID)
		if err != nil {
			return domain.WrapError(err)
		}

		if !exists {
			return domain.ErrUserNotFound
		}
	}

	// Check if private data already exists
	existing, err := s.systemRepo.GetPrivateData(ctx, data.UserID)
	if err != nil {
		return domain.WrapError(err)
	}

	if existing != nil {
		return domain.NewAppError("PRIVATE_DATA_EXISTS", "private data already exists for this user")
	}

	// Initialize analytics if not provided
	if data.Analytics == nil {
		data.Analytics = &domain.AnalyticsData{
			PageViews:     0,
			SessionTime:   0,
			LastActivity:  time.Now(),
			CustomMetrics: make(map[string]interface{}),
		}
	}

	// Initialize preferences if not provided
	if data.Preferences == nil {
		data.Preferences = make(map[string]interface{})
	}

	// Create private data
	if err := s.systemRepo.CreatePrivateData(ctx, data); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

// UpdatePrivateData updates private data for a user
func (s *systemUsecase) UpdatePrivateData(ctx context.Context, userID string, data *domain.PrivateData) error {
	if userID == "" {
		return domain.NewValidationError("user ID is required")
	}

	if data == nil {
		return domain.NewValidationError("private data is required")
	}

	// Ensure userID matches
	data.UserID = userID

	// Validate private data
	if err := data.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	// Verify user exists
	if s.userRepo != nil {
		exists, err := s.userRepo.Exists(ctx, userID)
		if err != nil {
			return domain.WrapError(err)
		}

		if !exists {
			return domain.ErrUserNotFound
		}
	}

	// Check if private data exists
	existing, err := s.systemRepo.GetPrivateData(ctx, userID)
	if err != nil {
		return domain.WrapError(err)
	}

	if existing == nil {
		return domain.NewAppError("PRIVATE_DATA_NOT_FOUND", "private data not found for this user")
	}

	// Update private data
	if err := s.systemRepo.UpdatePrivateData(ctx, userID, data); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

// DeletePrivateData deletes private data for a user
func (s *systemUsecase) DeletePrivateData(ctx context.Context, userID string) error {
	if userID == "" {
		return domain.NewValidationError("user ID is required")
	}

	// Check if private data exists
	existing, err := s.systemRepo.GetPrivateData(ctx, userID)
	if err != nil {
		return domain.WrapError(err)
	}

	if existing == nil {
		return domain.NewAppError("PRIVATE_DATA_NOT_FOUND", "private data not found for this user")
	}

	// Delete private data
	if err := s.systemRepo.DeletePrivateData(ctx, userID); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

// RecordUserActivity records user activity for analytics
func (s *systemUsecase) RecordUserActivity(ctx context.Context, userID string) error {
	if userID == "" {
		return domain.NewValidationError("user ID is required")
	}

	// Verify user exists
	if s.userRepo != nil {
		exists, err := s.userRepo.Exists(ctx, userID)
		if err != nil {
			return domain.WrapError(err)
		}

		if !exists {
			return domain.ErrUserNotFound
		}
	}

	// Record page view
	if err := s.systemRepo.RecordPageView(ctx, userID); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

// UpdateUserSessionTime updates session time for a user
func (s *systemUsecase) UpdateUserSessionTime(ctx context.Context, userID string, sessionTime int) error {
	if userID == "" {
		return domain.NewValidationError("user ID is required")
	}

	if sessionTime < 0 {
		return domain.NewValidationError("session time cannot be negative")
	}

	// Verify user exists
	if s.userRepo != nil {
		exists, err := s.userRepo.Exists(ctx, userID)
		if err != nil {
			return domain.WrapError(err)
		}

		if !exists {
			return domain.ErrUserNotFound
		}
	}

	// Update session time
	if err := s.systemRepo.UpdateSessionTime(ctx, userID, sessionTime); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

// GetUserAnalytics retrieves analytics data for a user
func (s *systemUsecase) GetUserAnalytics(ctx context.Context, userID string) (*domain.AnalyticsData, error) {
	if userID == "" {
		return nil, domain.NewValidationError("user ID is required")
	}

	// Verify user exists
	if s.userRepo != nil {
		exists, err := s.userRepo.Exists(ctx, userID)
		if err != nil {
			return nil, domain.WrapError(err)
		}

		if !exists {
			return nil, domain.ErrUserNotFound
		}
	}

	analytics, err := s.systemRepo.GetAnalytics(ctx, userID)
	if err != nil {
		return nil, domain.WrapError(err)
	}

	if analytics == nil {
		// If no analytics exist, create default analytics
		analytics = &domain.AnalyticsData{
			PageViews:     0,
			SessionTime:   0,
			LastActivity:  time.Now(),
			CustomMetrics: make(map[string]interface{}),
		}

		// Update analytics in the repository
		_ = s.systemRepo.UpdateAnalytics(ctx, userID, analytics)
	}

	return analytics, nil
}

// RefreshSystemStats refreshes system statistics
func (s *systemUsecase) RefreshSystemStats(ctx context.Context) error {
	stats := &domain.SystemStats{
		LastUpdated: time.Now(),
	}

	// Get current user count
	if s.userRepo != nil {
		count, err := s.userRepo.Count(ctx)
		if err != nil {
			return domain.WrapError(err)
		}
		stats.UserCount = count
	}

	// Get current active session count
	activeCount, err := s.systemRepo.GetActiveSessionCount(ctx)
	if err != nil {
		// If we can't get active sessions, default to 0
		stats.ActiveSessions = 0
	} else {
		stats.ActiveSessions = activeCount
	}

	// Update system stats
	if err := s.systemRepo.UpdateSystemStats(ctx, stats); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

// UpdateServiceStatus updates the service status
func (s *systemUsecase) UpdateServiceStatus(ctx context.Context, status string) error {
	if status == "" {
		return domain.NewValidationError("status is required")
	}

	// Validate status
	validStatuses := []string{"active", "maintenance", "inactive"}
	isValid := false
	for _, validStatus := range validStatuses {
		if status == validStatus {
			isValid = true
			break
		}
	}

	if !isValid {
		return domain.NewValidationError("status must be one of: active, maintenance, inactive")
	}

	// Get current public info
	info, err := s.systemRepo.GetPublicInfo(ctx)
	if err != nil {
		return domain.WrapError(err)
	}

	if info == nil {
		// Create default info with new status
		info = &domain.PublicInfo{
			ServiceName: "Multi-API Server",
			Version:     "1.0.0",
			Status:      status,
		}
	} else {
		// Update status
		info.Status = status
	}

	// Update public info
	if err := s.systemRepo.UpdatePublicInfo(ctx, info); err != nil {
		return domain.WrapError(err)
	}

	return nil
}

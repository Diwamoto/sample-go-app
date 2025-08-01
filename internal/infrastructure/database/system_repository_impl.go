package database

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
)

// SystemRepositoryImpl implements the SystemRepository interface
type SystemRepositoryImpl struct {
	db *sqlx.DB
}

// NewSystemRepository creates a new SystemRepository implementation
func NewSystemRepository(db *sqlx.DB) repository.SystemRepository {
	return &SystemRepositoryImpl{
		db: db,
	}
}

// GetSystemStats retrieves current system statistics
func (r *SystemRepositoryImpl) GetSystemStats(ctx context.Context) (*domain.SystemStats, error) {
	query := `
		SELECT user_count, active_sessions, last_updated
		FROM system_stats
		ORDER BY last_updated DESC
		LIMIT 1
	`

	var stats domain.SystemStats
	err := r.db.GetContext(ctx, &stats, query)
	if err != nil {
		if err == sql.ErrNoRows {
			// Return default stats if no record exists
			return &domain.SystemStats{
				UserCount:      0,
				ActiveSessions: 0,
				LastUpdated:    time.Now(),
			}, nil
		}
		return nil, domain.NewDatabaseError(fmt.Sprintf("failed to get system stats: %v", err))
	}

	return &stats, nil
}

// UpdateSystemStats updates system statistics
func (r *SystemRepositoryImpl) UpdateSystemStats(ctx context.Context, stats *domain.SystemStats) error {
	if err := stats.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	stats.LastUpdated = time.Now()

	query := `
		INSERT INTO system_stats (user_count, active_sessions, last_updated)
		VALUES ($1, $2, $3)
	`

	_, err := r.db.ExecContext(ctx, query, stats.UserCount, stats.ActiveSessions, stats.LastUpdated)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to update system stats: %v", err))
	}

	return nil
}

// GetPublicInfo retrieves public service information
func (r *SystemRepositoryImpl) GetPublicInfo(ctx context.Context) (*domain.PublicInfo, error) {
	query := `
		SELECT service_name, version, status
		FROM public_info
		ORDER BY id DESC
		LIMIT 1
	`

	var info domain.PublicInfo
	err := r.db.GetContext(ctx, &info, query)
	if err != nil {
		if err == sql.ErrNoRows {
			// Return default info if no record exists
			return &domain.PublicInfo{
				ServiceName: "Multi API Server",
				Version:     "1.0.0",
				Status:      "active",
			}, nil
		}
		return nil, domain.NewDatabaseError(fmt.Sprintf("failed to get public info: %v", err))
	}

	return &info, nil
}

// UpdatePublicInfo updates public service information
func (r *SystemRepositoryImpl) UpdatePublicInfo(ctx context.Context, info *domain.PublicInfo) error {
	if err := info.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	query := `
		INSERT INTO public_info (service_name, version, status)
		VALUES ($1, $2, $3)
	`

	_, err := r.db.ExecContext(ctx, query, info.ServiceName, info.Version, info.Status)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to update public info: %v", err))
	}

	return nil
}

// GetPrivateData retrieves private data for a specific user
func (r *SystemRepositoryImpl) GetPrivateData(ctx context.Context, userID string) (*domain.PrivateData, error) {
	query := `
		SELECT user_id, preferences, analytics
		FROM private_data
		WHERE user_id = $1
	`

	var data struct {
		UserID      string `db:"user_id"`
		Preferences string `db:"preferences"`
		Analytics   string `db:"analytics"`
	}

	err := r.db.GetContext(ctx, &data, query, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		return nil, domain.NewDatabaseError(fmt.Sprintf("failed to get private data: %v", err))
	}

	// Parse JSON data
	privateData := &domain.PrivateData{
		UserID: data.UserID,
	}

	if data.Preferences != "" {
		if err := json.Unmarshal([]byte(data.Preferences), &privateData.Preferences); err != nil {
			return nil, domain.NewDatabaseError(fmt.Sprintf("failed to parse preferences JSON: %v", err))
		}
	}

	if data.Analytics != "" {
		if err := json.Unmarshal([]byte(data.Analytics), &privateData.Analytics); err != nil {
			return nil, domain.NewDatabaseError(fmt.Sprintf("failed to parse analytics JSON: %v", err))
		}
	}

	return privateData, nil
}

// CreatePrivateData creates private data for a user
func (r *SystemRepositoryImpl) CreatePrivateData(ctx context.Context, data *domain.PrivateData) error {
	if err := data.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	// Marshal JSON data
	preferencesJSON, err := json.Marshal(data.Preferences)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to marshal preferences: %v", err))
	}

	analyticsJSON, err := json.Marshal(data.Analytics)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to marshal analytics: %v", err))
	}

	query := `
		INSERT INTO private_data (user_id, preferences, analytics)
		VALUES ($1, $2, $3)
	`

	_, err = r.db.ExecContext(ctx, query, data.UserID, string(preferencesJSON), string(analyticsJSON))
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to create private data: %v", err))
	}

	return nil
}

// UpdatePrivateData updates private data for a user
func (r *SystemRepositoryImpl) UpdatePrivateData(ctx context.Context, userID string, data *domain.PrivateData) error {
	if err := data.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	// Marshal JSON data
	preferencesJSON, err := json.Marshal(data.Preferences)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to marshal preferences: %v", err))
	}

	analyticsJSON, err := json.Marshal(data.Analytics)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to marshal analytics: %v", err))
	}

	query := `
		UPDATE private_data
		SET preferences = $2, analytics = $3
		WHERE user_id = $1
	`

	result, err := r.db.ExecContext(ctx, query, userID, string(preferencesJSON), string(analyticsJSON))
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to update private data: %v", err))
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

// DeletePrivateData deletes private data for a user
func (r *SystemRepositoryImpl) DeletePrivateData(ctx context.Context, userID string) error {
	query := `DELETE FROM private_data WHERE user_id = $1`

	result, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to delete private data: %v", err))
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

// GetActiveSessionCount retrieves the current number of active sessions
func (r *SystemRepositoryImpl) GetActiveSessionCount(ctx context.Context) (int, error) {
	query := `
		SELECT active_sessions
		FROM system_stats
		ORDER BY last_updated DESC
		LIMIT 1
	`

	var count int
	err := r.db.GetContext(ctx, &count, query)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, domain.NewDatabaseError(fmt.Sprintf("failed to get active session count: %v", err))
	}

	return count, nil
}

// UpdateActiveSessionCount updates the active session count
func (r *SystemRepositoryImpl) UpdateActiveSessionCount(ctx context.Context, count int) error {
	if count < 0 {
		return domain.NewValidationError("active session count cannot be negative")
	}

	query := `
		INSERT INTO system_stats (user_count, active_sessions, last_updated)
		SELECT 
			COALESCE((SELECT user_count FROM system_stats ORDER BY last_updated DESC LIMIT 1), 0),
			$1,
			$2
	`

	_, err := r.db.ExecContext(ctx, query, count, time.Now())
	if err != nil {
		return domain.NewDatabaseError(fmt.Sprintf("failed to update active session count: %v", err))
	}

	return nil
}

// IncrementActiveSessionCount increments the active session count by delta
func (r *SystemRepositoryImpl) IncrementActiveSessionCount(ctx context.Context, delta int) error {
	currentCount, err := r.GetActiveSessionCount(ctx)
	if err != nil {
		return err
	}

	newCount := currentCount + delta
	if newCount < 0 {
		newCount = 0
	}

	return r.UpdateActiveSessionCount(ctx, newCount)
}

// GetAnalytics retrieves analytics data for a user
func (r *SystemRepositoryImpl) GetAnalytics(ctx context.Context, userID string) (*domain.AnalyticsData, error) {
	privateData, err := r.GetPrivateData(ctx, userID)
	if err != nil {
		return nil, err
	}

	if privateData.Analytics == nil {
		return &domain.AnalyticsData{
			PageViews:     0,
			SessionTime:   0,
			LastActivity:  time.Now(),
			CustomMetrics: make(map[string]interface{}),
		}, nil
	}

	return privateData.Analytics, nil
}

// UpdateAnalytics updates analytics data for a user
func (r *SystemRepositoryImpl) UpdateAnalytics(ctx context.Context, userID string, analytics *domain.AnalyticsData) error {
	if err := analytics.Validate(); err != nil {
		return domain.NewValidationError(err.Error())
	}

	// Get existing private data
	privateData, err := r.GetPrivateData(ctx, userID)
	if err != nil {
		if err == domain.ErrUserNotFound {
			// Create new private data with analytics
			privateData = &domain.PrivateData{
				UserID:      userID,
				Preferences: make(map[string]interface{}),
				Analytics:   analytics,
			}
			return r.CreatePrivateData(ctx, privateData)
		}
		return err
	}

	// Update analytics
	privateData.Analytics = analytics
	return r.UpdatePrivateData(ctx, userID, privateData)
}

// RecordPageView records a page view for analytics
func (r *SystemRepositoryImpl) RecordPageView(ctx context.Context, userID string) error {
	analytics, err := r.GetAnalytics(ctx, userID)
	if err != nil && err != domain.ErrUserNotFound {
		return err
	}

	if analytics == nil {
		analytics = &domain.AnalyticsData{
			PageViews:     1,
			SessionTime:   0,
			LastActivity:  time.Now(),
			CustomMetrics: make(map[string]interface{}),
		}
	} else {
		analytics.PageViews++
		analytics.LastActivity = time.Now()
	}

	return r.UpdateAnalytics(ctx, userID, analytics)
}

// UpdateSessionTime updates session time for a user
func (r *SystemRepositoryImpl) UpdateSessionTime(ctx context.Context, userID string, sessionTime int) error {
	if sessionTime < 0 {
		return domain.NewValidationError("session time cannot be negative")
	}

	analytics, err := r.GetAnalytics(ctx, userID)
	if err != nil && err != domain.ErrUserNotFound {
		return err
	}

	if analytics == nil {
		analytics = &domain.AnalyticsData{
			PageViews:     0,
			SessionTime:   sessionTime,
			LastActivity:  time.Now(),
			CustomMetrics: make(map[string]interface{}),
		}
	} else {
		analytics.SessionTime = sessionTime
		analytics.LastActivity = time.Now()
	}

	return r.UpdateAnalytics(ctx, userID, analytics)
}

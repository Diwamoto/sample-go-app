package repository

import (
	"context"

	"multi-api-server/internal/domain"
)

// SystemRepository defines the interface for system data access
type SystemRepository interface {
	// GetSystemStats retrieves current system statistics
	GetSystemStats(ctx context.Context) (*domain.SystemStats, error)

	// UpdateSystemStats updates system statistics
	UpdateSystemStats(ctx context.Context, stats *domain.SystemStats) error

	// GetPublicInfo retrieves public service information
	GetPublicInfo(ctx context.Context) (*domain.PublicInfo, error)

	// UpdatePublicInfo updates public service information
	UpdatePublicInfo(ctx context.Context, info *domain.PublicInfo) error

	// GetPrivateData retrieves private data for a specific user
	GetPrivateData(ctx context.Context, userID string) (*domain.PrivateData, error)

	// CreatePrivateData creates private data for a user
	CreatePrivateData(ctx context.Context, data *domain.PrivateData) error

	// UpdatePrivateData updates private data for a user
	UpdatePrivateData(ctx context.Context, userID string, data *domain.PrivateData) error

	// DeletePrivateData deletes private data for a user
	DeletePrivateData(ctx context.Context, userID string) error

	// GetActiveSessionCount retrieves the current number of active sessions
	GetActiveSessionCount(ctx context.Context) (int, error)

	// UpdateActiveSessionCount updates the active session count
	UpdateActiveSessionCount(ctx context.Context, count int) error

	// IncrementActiveSessionCount increments the active session count by delta
	IncrementActiveSessionCount(ctx context.Context, delta int) error

	// GetAnalytics retrieves analytics data for a user
	GetAnalytics(ctx context.Context, userID string) (*domain.AnalyticsData, error)

	// UpdateAnalytics updates analytics data for a user
	UpdateAnalytics(ctx context.Context, userID string, analytics *domain.AnalyticsData) error

	// RecordPageView records a page view for analytics
	RecordPageView(ctx context.Context, userID string) error

	// UpdateSessionTime updates session time for a user
	UpdateSessionTime(ctx context.Context, userID string, sessionTime int) error
}

// SystemStatsFilters represents filtering options for system stats queries
type SystemStatsFilters struct {
	FromDate *string `json:"from_date,omitempty"` // ISO 8601 format
	ToDate   *string `json:"to_date,omitempty"`   // ISO 8601 format
}

// AnalyticsFilters represents filtering options for analytics queries
type AnalyticsFilters struct {
	UserID   string   `json:"user_id"`
	FromDate *string  `json:"from_date,omitempty"` // ISO 8601 format
	ToDate   *string  `json:"to_date,omitempty"`   // ISO 8601 format
	Metrics  []string `json:"metrics,omitempty"`   // specific metrics to retrieve
}

// Validate validates the analytics filters
func (f *AnalyticsFilters) Validate() error {
	if f.UserID == "" {
		return domain.ErrInvalidInput
	}
	return nil
}

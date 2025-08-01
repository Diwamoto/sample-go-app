package domain

import (
	"errors"
	"time"
)

// SystemStats represents system statistics
type SystemStats struct {
	UserCount      int       `json:"user_count" db:"user_count"`
	ActiveSessions int       `json:"active_sessions" db:"active_sessions"`
	LastUpdated    time.Time `json:"last_updated" db:"last_updated"`
}

// Validate validates the system stats entity
func (s *SystemStats) Validate() error {
	if s.UserCount < 0 {
		return errors.New("user count cannot be negative")
	}

	if s.ActiveSessions < 0 {
		return errors.New("active sessions cannot be negative")
	}

	if s.LastUpdated.IsZero() {
		return errors.New("last updated time is required")
	}

	return nil
}

// PublicInfo represents public service information
type PublicInfo struct {
	ServiceName string `json:"service_name" db:"service_name"`
	Version     string `json:"version" db:"version"`
	Status      string `json:"status" db:"status"`
}

// Validate validates the public info entity
func (p *PublicInfo) Validate() error {
	if p.ServiceName == "" {
		return errors.New("service name is required")
	}

	if p.Version == "" {
		return errors.New("version is required")
	}

	if p.Status == "" {
		return errors.New("status is required")
	}

	validStatuses := []string{"active", "maintenance", "inactive"}
	isValidStatus := false
	for _, status := range validStatuses {
		if p.Status == status {
			isValidStatus = true
			break
		}
	}

	if !isValidStatus {
		return errors.New("status must be one of: active, maintenance, inactive")
	}

	return nil
}

// AnalyticsData represents analytics information for private data
type AnalyticsData struct {
	PageViews     int                    `json:"page_views" db:"page_views"`
	SessionTime   int                    `json:"session_time" db:"session_time"` // in seconds
	LastActivity  time.Time              `json:"last_activity" db:"last_activity"`
	CustomMetrics map[string]interface{} `json:"custom_metrics" db:"custom_metrics"`
}

// Validate validates the analytics data
func (a *AnalyticsData) Validate() error {
	if a.PageViews < 0 {
		return errors.New("page views cannot be negative")
	}

	if a.SessionTime < 0 {
		return errors.New("session time cannot be negative")
	}

	return nil
}

// PrivateData represents private user data
type PrivateData struct {
	UserID      string                 `json:"user_id" db:"user_id"`
	Preferences map[string]interface{} `json:"preferences" db:"preferences"`
	Analytics   *AnalyticsData         `json:"analytics" db:"analytics"`
}

// Validate validates the private data entity
func (p *PrivateData) Validate() error {
	if p.UserID == "" {
		return errors.New("user ID is required")
	}

	if p.Analytics != nil {
		if err := p.Analytics.Validate(); err != nil {
			return err
		}
	}

	return nil
}

// GetPreference gets a preference value by key
func (p *PrivateData) GetPreference(key string) (interface{}, bool) {
	if p.Preferences == nil {
		return nil, false
	}
	value, exists := p.Preferences[key]
	return value, exists
}

// SetPreference sets a preference value
func (p *PrivateData) SetPreference(key string, value interface{}) {
	if p.Preferences == nil {
		p.Preferences = make(map[string]interface{})
	}
	p.Preferences[key] = value
}

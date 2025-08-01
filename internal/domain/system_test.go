package domain

import (
	"testing"
	"time"
)

func TestSystemStats_Validate(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		stats   SystemStats
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid system stats",
			stats: SystemStats{
				UserCount:      10,
				ActiveSessions: 5,
				LastUpdated:    now,
			},
			wantErr: false,
		},
		{
			name: "negative user count",
			stats: SystemStats{
				UserCount:      -1,
				ActiveSessions: 5,
				LastUpdated:    now,
			},
			wantErr: true,
			errMsg:  "user count cannot be negative",
		},
		{
			name: "negative active sessions",
			stats: SystemStats{
				UserCount:      10,
				ActiveSessions: -1,
				LastUpdated:    now,
			},
			wantErr: true,
			errMsg:  "active sessions cannot be negative",
		},
		{
			name: "zero last updated time",
			stats: SystemStats{
				UserCount:      10,
				ActiveSessions: 5,
				LastUpdated:    time.Time{},
			},
			wantErr: true,
			errMsg:  "last updated time is required",
		},
		{
			name: "zero values are valid",
			stats: SystemStats{
				UserCount:      0,
				ActiveSessions: 0,
				LastUpdated:    now,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.stats.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("SystemStats.Validate() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("SystemStats.Validate() error = %v, want %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("SystemStats.Validate() error = %v, wantErr %v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestPublicInfo_Validate(t *testing.T) {
	tests := []struct {
		name    string
		info    PublicInfo
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid public info",
			info: PublicInfo{
				ServiceName: "Test Service",
				Version:     "1.0.0",
				Status:      "active",
			},
			wantErr: false,
		},
		{
			name: "empty service name",
			info: PublicInfo{
				Version: "1.0.0",
				Status:  "active",
			},
			wantErr: true,
			errMsg:  "service name is required",
		},
		{
			name: "empty version",
			info: PublicInfo{
				ServiceName: "Test Service",
				Status:      "active",
			},
			wantErr: true,
			errMsg:  "version is required",
		},
		{
			name: "empty status",
			info: PublicInfo{
				ServiceName: "Test Service",
				Version:     "1.0.0",
			},
			wantErr: true,
			errMsg:  "status is required",
		},
		{
			name: "invalid status",
			info: PublicInfo{
				ServiceName: "Test Service",
				Version:     "1.0.0",
				Status:      "invalid",
			},
			wantErr: true,
			errMsg:  "status must be one of: active, maintenance, inactive",
		},
		{
			name: "maintenance status",
			info: PublicInfo{
				ServiceName: "Test Service",
				Version:     "1.0.0",
				Status:      "maintenance",
			},
			wantErr: false,
		},
		{
			name: "inactive status",
			info: PublicInfo{
				ServiceName: "Test Service",
				Version:     "1.0.0",
				Status:      "inactive",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.info.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("PublicInfo.Validate() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("PublicInfo.Validate() error = %v, want %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("PublicInfo.Validate() error = %v, wantErr %v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestAnalyticsData_Validate(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name      string
		analytics AnalyticsData
		wantErr   bool
		errMsg    string
	}{
		{
			name: "valid analytics data",
			analytics: AnalyticsData{
				PageViews:     100,
				SessionTime:   3600,
				LastActivity:  now,
				CustomMetrics: map[string]interface{}{"key": "value"},
			},
			wantErr: false,
		},
		{
			name: "negative page views",
			analytics: AnalyticsData{
				PageViews:     -1,
				SessionTime:   3600,
				LastActivity:  now,
				CustomMetrics: map[string]interface{}{},
			},
			wantErr: true,
			errMsg:  "page views cannot be negative",
		},
		{
			name: "negative session time",
			analytics: AnalyticsData{
				PageViews:     100,
				SessionTime:   -1,
				LastActivity:  now,
				CustomMetrics: map[string]interface{}{},
			},
			wantErr: true,
			errMsg:  "session time cannot be negative",
		},
		{
			name: "zero values are valid",
			analytics: AnalyticsData{
				PageViews:     0,
				SessionTime:   0,
				LastActivity:  now,
				CustomMetrics: nil,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.analytics.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("AnalyticsData.Validate() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("AnalyticsData.Validate() error = %v, want %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("AnalyticsData.Validate() error = %v, wantErr %v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestPrivateData_Validate(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		data    PrivateData
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid private data",
			data: PrivateData{
				UserID:      "user123",
				Preferences: map[string]interface{}{"theme": "dark"},
				Analytics: &AnalyticsData{
					PageViews:     100,
					SessionTime:   3600,
					LastActivity:  now,
					CustomMetrics: map[string]interface{}{},
				},
			},
			wantErr: false,
		},
		{
			name: "empty user ID",
			data: PrivateData{
				Preferences: map[string]interface{}{"theme": "dark"},
				Analytics:   nil,
			},
			wantErr: true,
			errMsg:  "user ID is required",
		},
		{
			name: "invalid analytics",
			data: PrivateData{
				UserID:      "user123",
				Preferences: map[string]interface{}{"theme": "dark"},
				Analytics: &AnalyticsData{
					PageViews:     -1,
					SessionTime:   3600,
					LastActivity:  now,
					CustomMetrics: map[string]interface{}{},
				},
			},
			wantErr: true,
			errMsg:  "page views cannot be negative",
		},
		{
			name: "nil analytics is valid",
			data: PrivateData{
				UserID:      "user123",
				Preferences: map[string]interface{}{"theme": "dark"},
				Analytics:   nil,
			},
			wantErr: false,
		},
		{
			name: "nil preferences is valid",
			data: PrivateData{
				UserID:      "user123",
				Preferences: nil,
				Analytics:   nil,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.data.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("PrivateData.Validate() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("PrivateData.Validate() error = %v, want %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("PrivateData.Validate() error = %v, wantErr %v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestPrivateData_GetPreference(t *testing.T) {
	data := PrivateData{
		UserID: "user123",
		Preferences: map[string]interface{}{
			"theme":    "dark",
			"language": "en",
			"count":    42,
		},
	}

	tests := []struct {
		name       string
		key        string
		wantValue  interface{}
		wantExists bool
	}{
		{"existing string preference", "theme", "dark", true},
		{"existing string preference 2", "language", "en", true},
		{"existing int preference", "count", 42, true},
		{"non-existing preference", "nonexistent", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotValue, gotExists := data.GetPreference(tt.key)
			if gotValue != tt.wantValue {
				t.Errorf("PrivateData.GetPreference() value = %v, want %v", gotValue, tt.wantValue)
			}
			if gotExists != tt.wantExists {
				t.Errorf("PrivateData.GetPreference() exists = %v, want %v", gotExists, tt.wantExists)
			}
		})
	}
}

func TestPrivateData_GetPreference_NilPreferences(t *testing.T) {
	data := PrivateData{
		UserID:      "user123",
		Preferences: nil,
	}

	value, exists := data.GetPreference("theme")
	if value != nil {
		t.Errorf("PrivateData.GetPreference() with nil preferences value = %v, want nil", value)
	}
	if exists {
		t.Errorf("PrivateData.GetPreference() with nil preferences exists = %v, want false", exists)
	}
}

func TestPrivateData_SetPreference(t *testing.T) {
	data := PrivateData{
		UserID:      "user123",
		Preferences: nil,
	}

	// Test setting preference on nil map
	data.SetPreference("theme", "dark")
	if data.Preferences == nil {
		t.Error("PrivateData.SetPreference() should initialize preferences map")
	}
	if data.Preferences["theme"] != "dark" {
		t.Errorf("PrivateData.SetPreference() value = %v, want dark", data.Preferences["theme"])
	}

	// Test setting another preference
	data.SetPreference("language", "en")
	if data.Preferences["language"] != "en" {
		t.Errorf("PrivateData.SetPreference() value = %v, want en", data.Preferences["language"])
	}

	// Test overwriting existing preference
	data.SetPreference("theme", "light")
	if data.Preferences["theme"] != "light" {
		t.Errorf("PrivateData.SetPreference() overwrite value = %v, want light", data.Preferences["theme"])
	}
}

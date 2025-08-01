package domain

import (
	"errors"
	"net/http"
	"testing"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name   string
		appErr *AppError
		want   string
	}{
		{
			name: "error without details",
			appErr: &AppError{
				Code:    "TEST_ERROR",
				Message: "Test error message",
			},
			want: "Test error message",
		},
		{
			name: "error with details",
			appErr: &AppError{
				Code:    "TEST_ERROR",
				Message: "Test error message",
				Details: "Additional details",
			},
			want: "Test error message: Additional details",
		},
		{
			name: "error with empty details",
			appErr: &AppError{
				Code:    "TEST_ERROR",
				Message: "Test error message",
				Details: "",
			},
			want: "Test error message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.appErr.Error(); got != tt.want {
				t.Errorf("AppError.Error() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAppError_WithDetails(t *testing.T) {
	originalErr := &AppError{
		Code:    "TEST_ERROR",
		Message: "Test error message",
	}

	newErr := originalErr.WithDetails("Additional details")

	// Check that original error is unchanged
	if originalErr.Details != "" {
		t.Errorf("Original error was modified, Details = %v, want empty", originalErr.Details)
	}

	// Check that new error has details
	if newErr.Details != "Additional details" {
		t.Errorf("New error Details = %v, want 'Additional details'", newErr.Details)
	}

	// Check that other fields are copied
	if newErr.Code != originalErr.Code {
		t.Errorf("New error Code = %v, want %v", newErr.Code, originalErr.Code)
	}
	if newErr.Message != originalErr.Message {
		t.Errorf("New error Message = %v, want %v", newErr.Message, originalErr.Message)
	}
}

func TestGetHTTPStatus(t *testing.T) {
	tests := []struct {
		name string
		code string
		want int
	}{
		{"USER_NOT_FOUND", "USER_NOT_FOUND", http.StatusNotFound},
		{"UNAUTHORIZED", "UNAUTHORIZED", http.StatusUnauthorized},
		{"FORBIDDEN", "FORBIDDEN", http.StatusForbidden},
		{"INVALID_INPUT", "INVALID_INPUT", http.StatusBadRequest},
		{"VALIDATION_FAILED", "VALIDATION_FAILED", http.StatusBadRequest},
		{"DUPLICATE_USER", "DUPLICATE_USER", http.StatusConflict},
		{"INVALID_TOKEN", "INVALID_TOKEN", http.StatusUnauthorized},
		{"TOKEN_EXPIRED", "TOKEN_EXPIRED", http.StatusUnauthorized},
		{"SERVICE_UNAVAILABLE", "SERVICE_UNAVAILABLE", http.StatusServiceUnavailable},
		{"DATABASE_ERROR", "DATABASE_ERROR", http.StatusInternalServerError},
		{"INTERNAL_SERVER", "INTERNAL_SERVER", http.StatusInternalServerError},
		{"UNKNOWN_ERROR", "UNKNOWN_ERROR", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GetHTTPStatus(tt.code); got != tt.want {
				t.Errorf("GetHTTPStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewAppError(t *testing.T) {
	code := "TEST_CODE"
	message := "Test message"

	err := NewAppError(code, message)

	if err.Code != code {
		t.Errorf("NewAppError() Code = %v, want %v", err.Code, code)
	}
	if err.Message != message {
		t.Errorf("NewAppError() Message = %v, want %v", err.Message, message)
	}
	if err.Details != "" {
		t.Errorf("NewAppError() Details = %v, want empty", err.Details)
	}
}

func TestNewValidationError(t *testing.T) {
	details := "Validation failed details"
	err := NewValidationError(details)

	if err.Code != ErrValidationFailed.Code {
		t.Errorf("NewValidationError() Code = %v, want %v", err.Code, ErrValidationFailed.Code)
	}
	if err.Message != ErrValidationFailed.Message {
		t.Errorf("NewValidationError() Message = %v, want %v", err.Message, ErrValidationFailed.Message)
	}
	if err.Details != details {
		t.Errorf("NewValidationError() Details = %v, want %v", err.Details, details)
	}
}

func TestNewDatabaseError(t *testing.T) {
	details := "Database connection failed"
	err := NewDatabaseError(details)

	if err.Code != ErrDatabaseError.Code {
		t.Errorf("NewDatabaseError() Code = %v, want %v", err.Code, ErrDatabaseError.Code)
	}
	if err.Message != ErrDatabaseError.Message {
		t.Errorf("NewDatabaseError() Message = %v, want %v", err.Message, ErrDatabaseError.Message)
	}
	if err.Details != details {
		t.Errorf("NewDatabaseError() Details = %v, want %v", err.Details, details)
	}
}

func TestIsAppError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr *AppError
		wantOk  bool
	}{
		{
			name:    "AppError",
			err:     ErrUserNotFound,
			wantErr: ErrUserNotFound,
			wantOk:  true,
		},
		{
			name:    "custom AppError",
			err:     NewAppError("CUSTOM", "Custom error"),
			wantErr: NewAppError("CUSTOM", "Custom error"),
			wantOk:  true,
		},
		{
			name:    "standard error",
			err:     errors.New("standard error"),
			wantErr: nil,
			wantOk:  false,
		},
		{
			name:    "nil error",
			err:     nil,
			wantErr: nil,
			wantOk:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotErr, gotOk := IsAppError(tt.err)
			if gotOk != tt.wantOk {
				t.Errorf("IsAppError() ok = %v, want %v", gotOk, tt.wantOk)
			}
			if tt.wantOk {
				if gotErr.Code != tt.wantErr.Code {
					t.Errorf("IsAppError() error Code = %v, want %v", gotErr.Code, tt.wantErr.Code)
				}
				if gotErr.Message != tt.wantErr.Message {
					t.Errorf("IsAppError() error Message = %v, want %v", gotErr.Message, tt.wantErr.Message)
				}
			} else {
				if gotErr != nil {
					t.Errorf("IsAppError() error = %v, want nil", gotErr)
				}
			}
		})
	}
}

func TestWrapError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		wantErr *AppError
	}{
		{
			name:    "AppError",
			err:     ErrUserNotFound,
			wantErr: ErrUserNotFound,
		},
		{
			name:    "standard error",
			err:     errors.New("standard error"),
			wantErr: ErrInternalServer.WithDetails("standard error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotErr := WrapError(tt.err)
			if gotErr.Code != tt.wantErr.Code {
				t.Errorf("WrapError() Code = %v, want %v", gotErr.Code, tt.wantErr.Code)
			}
			if gotErr.Message != tt.wantErr.Message {
				t.Errorf("WrapError() Message = %v, want %v", gotErr.Message, tt.wantErr.Message)
			}
			if gotErr.Details != tt.wantErr.Details {
				t.Errorf("WrapError() Details = %v, want %v", gotErr.Details, tt.wantErr.Details)
			}
		})
	}
}

func TestPredefinedErrors(t *testing.T) {
	// Test that predefined errors have expected codes and messages
	tests := []struct {
		name string
		err  *AppError
		code string
	}{
		{"ErrUserNotFound", ErrUserNotFound, "USER_NOT_FOUND"},
		{"ErrUnauthorized", ErrUnauthorized, "UNAUTHORIZED"},
		{"ErrForbidden", ErrForbidden, "FORBIDDEN"},
		{"ErrInvalidInput", ErrInvalidInput, "INVALID_INPUT"},
		{"ErrInternalServer", ErrInternalServer, "INTERNAL_SERVER"},
		{"ErrDuplicateUser", ErrDuplicateUser, "DUPLICATE_USER"},
		{"ErrInvalidToken", ErrInvalidToken, "INVALID_TOKEN"},
		{"ErrTokenExpired", ErrTokenExpired, "TOKEN_EXPIRED"},
		{"ErrDatabaseError", ErrDatabaseError, "DATABASE_ERROR"},
		{"ErrValidationFailed", ErrValidationFailed, "VALIDATION_FAILED"},
		{"ErrServiceUnavailable", ErrServiceUnavailable, "SERVICE_UNAVAILABLE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Code != tt.code {
				t.Errorf("%s Code = %v, want %v", tt.name, tt.err.Code, tt.code)
			}
			if tt.err.Message == "" {
				t.Errorf("%s Message is empty", tt.name)
			}
		})
	}
}

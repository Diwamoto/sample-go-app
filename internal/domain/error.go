package domain

import (
	"fmt"
	"net/http"
)

// AppError represents an application error with code and message
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s", e.Message, e.Details)
	}
	return e.Message
}

// WithDetails adds details to the error
func (e *AppError) WithDetails(details string) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: e.Message,
		Details: details,
	}
}

// Predefined application errors
var (
	ErrUserNotFound       = &AppError{Code: "USER_NOT_FOUND", Message: "ユーザーが見つかりません"}
	ErrUnauthorized       = &AppError{Code: "UNAUTHORIZED", Message: "認証が必要です"}
	ErrForbidden          = &AppError{Code: "FORBIDDEN", Message: "アクセス権限がありません"}
	ErrInvalidInput       = &AppError{Code: "INVALID_INPUT", Message: "入力データが無効です"}
	ErrInternalServer     = &AppError{Code: "INTERNAL_SERVER", Message: "内部サーバーエラー"}
	ErrDuplicateUser      = &AppError{Code: "DUPLICATE_USER", Message: "ユーザーが既に存在します"}
	ErrInvalidToken       = &AppError{Code: "INVALID_TOKEN", Message: "無効なトークンです"}
	ErrTokenExpired       = &AppError{Code: "TOKEN_EXPIRED", Message: "トークンの有効期限が切れています"}
	ErrDatabaseError      = &AppError{Code: "DATABASE_ERROR", Message: "データベースエラーが発生しました"}
	ErrValidationFailed   = &AppError{Code: "VALIDATION_FAILED", Message: "バリデーションに失敗しました"}
	ErrServiceUnavailable = &AppError{Code: "SERVICE_UNAVAILABLE", Message: "サービスが利用できません"}
)

// GetHTTPStatus returns the appropriate HTTP status code for the error
func GetHTTPStatus(code string) int {
	switch code {
	case "USER_NOT_FOUND":
		return http.StatusNotFound
	case "UNAUTHORIZED":
		return http.StatusUnauthorized
	case "FORBIDDEN":
		return http.StatusForbidden
	case "INVALID_INPUT", "VALIDATION_FAILED":
		return http.StatusBadRequest
	case "DUPLICATE_USER":
		return http.StatusConflict
	case "INVALID_TOKEN", "TOKEN_EXPIRED":
		return http.StatusUnauthorized
	case "SERVICE_UNAVAILABLE":
		return http.StatusServiceUnavailable
	case "DATABASE_ERROR", "INTERNAL_SERVER":
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// NewAppError creates a new application error
func NewAppError(code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// NewValidationError creates a validation error with details
func NewValidationError(details string) *AppError {
	return ErrValidationFailed.WithDetails(details)
}

// NewDatabaseError creates a database error with details
func NewDatabaseError(details string) *AppError {
	return ErrDatabaseError.WithDetails(details)
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) (*AppError, bool) {
	if appErr, ok := err.(*AppError); ok {
		return appErr, true
	}
	return nil, false
}

// WrapError wraps a generic error as an internal server error
func WrapError(err error) *AppError {
	if appErr, ok := IsAppError(err); ok {
		return appErr
	}
	return ErrInternalServer.WithDetails(err.Error())
}

package domain

import (
	"errors"
	"regexp"
	"time"
)

// UserRole represents the role of a user
type UserRole string

const (
	RolePublic  UserRole = "public"
	RolePrivate UserRole = "private"
	RoleAdmin   UserRole = "admin"
)

// User represents a user entity
type User struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Email     string    `json:"email" db:"email"`
	Role      UserRole  `json:"role" db:"role"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Validate validates the user entity
func (u *User) Validate() error {
	if u.ID == "" {
		return errors.New("user ID is required")
	}

	if u.Name == "" {
		return errors.New("user name is required")
	}

	if len(u.Name) < 2 || len(u.Name) > 100 {
		return errors.New("user name must be between 2 and 100 characters")
	}

	if u.Email == "" {
		return errors.New("user email is required")
	}

	if !isValidEmail(u.Email) {
		return errors.New("user email format is invalid")
	}

	if !u.Role.IsValid() {
		return errors.New("user role is invalid")
	}

	return nil
}

// IsValid checks if the user role is valid
func (r UserRole) IsValid() bool {
	switch r {
	case RolePublic, RolePrivate, RoleAdmin:
		return true
	default:
		return false
	}
}

// String returns the string representation of UserRole
func (r UserRole) String() string {
	return string(r)
}

// isValidEmail validates email format using regex
func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// HasPermission checks if the user has permission for a specific role level
func (u *User) HasPermission(requiredRole UserRole) bool {
	switch u.Role {
	case RoleAdmin:
		return true // Admin has all permissions
	case RolePrivate:
		return requiredRole == RolePrivate || requiredRole == RolePublic
	case RolePublic:
		return requiredRole == RolePublic
	default:
		return false
	}
}

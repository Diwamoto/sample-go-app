package domain

import (
	"testing"
	"time"
)

func TestUser_Validate(t *testing.T) {
	tests := []struct {
		name    string
		user    User
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid user",
			user: User{
				ID:    "user123",
				Name:  "Test User",
				Email: "test@example.com",
				Role:  RolePublic,
			},
			wantErr: false,
		},
		{
			name: "empty ID",
			user: User{
				Name:  "Test User",
				Email: "test@example.com",
				Role:  RolePublic,
			},
			wantErr: true,
			errMsg:  "user ID is required",
		},
		{
			name: "empty name",
			user: User{
				ID:    "user123",
				Email: "test@example.com",
				Role:  RolePublic,
			},
			wantErr: true,
			errMsg:  "user name is required",
		},
		{
			name: "name too short",
			user: User{
				ID:    "user123",
				Name:  "A",
				Email: "test@example.com",
				Role:  RolePublic,
			},
			wantErr: true,
			errMsg:  "user name must be between 2 and 100 characters",
		},
		{
			name: "name too long",
			user: User{
				ID:    "user123",
				Name:  string(make([]byte, 101)),
				Email: "test@example.com",
				Role:  RolePublic,
			},
			wantErr: true,
			errMsg:  "user name must be between 2 and 100 characters",
		},
		{
			name: "empty email",
			user: User{
				ID:   "user123",
				Name: "Test User",
				Role: RolePublic,
			},
			wantErr: true,
			errMsg:  "user email is required",
		},
		{
			name: "invalid email format",
			user: User{
				ID:    "user123",
				Name:  "Test User",
				Email: "invalid-email",
				Role:  RolePublic,
			},
			wantErr: true,
			errMsg:  "user email format is invalid",
		},
		{
			name: "invalid role",
			user: User{
				ID:    "user123",
				Name:  "Test User",
				Email: "test@example.com",
				Role:  "invalid",
			},
			wantErr: true,
			errMsg:  "user role is invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.Validate()
			if tt.wantErr {
				if err == nil {
					t.Errorf("User.Validate() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if err.Error() != tt.errMsg {
					t.Errorf("User.Validate() error = %v, want %v", err.Error(), tt.errMsg)
				}
			} else {
				if err != nil {
					t.Errorf("User.Validate() error = %v, wantErr %v", err, tt.wantErr)
				}
			}
		})
	}
}

func TestUserRole_IsValid(t *testing.T) {
	tests := []struct {
		name string
		role UserRole
		want bool
	}{
		{"public role", RolePublic, true},
		{"private role", RolePrivate, true},
		{"admin role", RoleAdmin, true},
		{"invalid role", "invalid", false},
		{"empty role", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.role.IsValid(); got != tt.want {
				t.Errorf("UserRole.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUserRole_String(t *testing.T) {
	tests := []struct {
		name string
		role UserRole
		want string
	}{
		{"public role", RolePublic, "public"},
		{"private role", RolePrivate, "private"},
		{"admin role", RoleAdmin, "admin"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.role.String(); got != tt.want {
				t.Errorf("UserRole.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUser_HasPermission(t *testing.T) {
	tests := []struct {
		name         string
		userRole     UserRole
		requiredRole UserRole
		want         bool
	}{
		{"admin has public permission", RoleAdmin, RolePublic, true},
		{"admin has private permission", RoleAdmin, RolePrivate, true},
		{"admin has admin permission", RoleAdmin, RoleAdmin, true},
		{"private has public permission", RolePrivate, RolePublic, true},
		{"private has private permission", RolePrivate, RolePrivate, true},
		{"private does not have admin permission", RolePrivate, RoleAdmin, false},
		{"public has public permission", RolePublic, RolePublic, true},
		{"public does not have private permission", RolePublic, RolePrivate, false},
		{"public does not have admin permission", RolePublic, RoleAdmin, false},
		{"invalid role has no permission", "invalid", RolePublic, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{Role: tt.userRole}
			if got := user.HasPermission(tt.requiredRole); got != tt.want {
				t.Errorf("User.HasPermission() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		name  string
		email string
		want  bool
	}{
		{"valid email", "test@example.com", true},
		{"valid email with subdomain", "user@mail.example.com", true},
		{"valid email with numbers", "user123@example123.com", true},
		{"valid email with special chars", "user.name+tag@example.com", true},
		{"invalid email without @", "testexample.com", false},
		{"invalid email without domain", "test@", false},
		{"invalid email without user", "@example.com", false},
		{"invalid email with spaces", "test @example.com", false},
		{"empty email", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidEmail(tt.email); got != tt.want {
				t.Errorf("isValidEmail() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUser_ValidateWithTimestamps(t *testing.T) {
	now := time.Now()
	user := User{
		ID:        "user123",
		Name:      "Test User",
		Email:     "test@example.com",
		Role:      RolePublic,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := user.Validate()
	if err != nil {
		t.Errorf("User.Validate() with timestamps error = %v, want nil", err)
	}
}

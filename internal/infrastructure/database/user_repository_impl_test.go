package database

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
)

// TestUserRepositoryIntegration tests the user repository with actual database
func TestUserRepositoryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Skip if no test database is available
	t.Skip("Requires test database setup with proper schema")

	config := domain.DatabaseConfig{
		Host:           "localhost",
		Port:           5432,
		Database:       "test_db",
		PublicUser:     "test_user",
		PublicPassword: "test_password",
		MaxOpenConns:   5,
		MaxIdleConns:   2,
	}

	manager := NewManager(config)
	ctx := context.Background()

	conn, err := manager.GetConnection(domain.PublicServer)
	if err != nil {
		t.Skipf("Database not available for testing: %v", err)
	}
	defer conn.Close()

	repo := NewUserRepository(conn.GetDB())

	// Clean up any existing test data
	defer func() {
		_, _ = conn.GetDB().ExecContext(ctx, "DELETE FROM users WHERE email LIKE '%@test.example'")
	}()

	t.Run("create and get user", func(t *testing.T) {
		user := &domain.User{
			ID:        "test_user_1",
			Name:      "Test User 1",
			Email:     "user1@test.example",
			Role:      domain.RolePublic,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Create user
		err := repo.Create(ctx, user)
		require.NoError(t, err)

		// Get user by ID
		retrievedUser, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		require.NotNil(t, retrievedUser)

		assert.Equal(t, user.ID, retrievedUser.ID)
		assert.Equal(t, user.Name, retrievedUser.Name)
		assert.Equal(t, user.Email, retrievedUser.Email)
		assert.Equal(t, user.Role, retrievedUser.Role)

		// Get user by email
		retrievedByEmail, err := repo.GetByEmail(ctx, user.Email)
		require.NoError(t, err)
		require.NotNil(t, retrievedByEmail)
		assert.Equal(t, user.ID, retrievedByEmail.ID)

		// Check if user exists
		exists, err := repo.Exists(ctx, user.ID)
		require.NoError(t, err)
		assert.True(t, exists)

		// Check if user exists by email
		existsByEmail, err := repo.ExistsByEmail(ctx, user.Email)
		require.NoError(t, err)
		assert.True(t, existsByEmail)
	})

	t.Run("update user", func(t *testing.T) {
		user := &domain.User{
			ID:        "test_user_2",
			Name:      "Test User 2",
			Email:     "user2@test.example",
			Role:      domain.RolePrivate,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Create user
		err := repo.Create(ctx, user)
		require.NoError(t, err)

		// Update user
		user.Name = "Updated Test User 2"
		user.Email = "updated_user2@test.example"
		user.UpdatedAt = time.Now()

		err = repo.Update(ctx, user.ID, user)
		require.NoError(t, err)

		// Verify update
		retrievedUser, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		require.NotNil(t, retrievedUser)

		assert.Equal(t, "Updated Test User 2", retrievedUser.Name)
		assert.Equal(t, "updated_user2@test.example", retrievedUser.Email)
		assert.True(t, retrievedUser.UpdatedAt.After(retrievedUser.CreatedAt))
	})

	t.Run("delete user", func(t *testing.T) {
		user := &domain.User{
			ID:        "test_user_3",
			Name:      "Test User 3",
			Email:     "user3@test.example",
			Role:      domain.RoleAdmin,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Create user
		err := repo.Create(ctx, user)
		require.NoError(t, err)

		// Verify user exists
		exists, err := repo.Exists(ctx, user.ID)
		require.NoError(t, err)
		assert.True(t, exists)

		// Delete user
		err = repo.Delete(ctx, user.ID)
		require.NoError(t, err)

		// Verify user no longer exists
		exists, err = repo.Exists(ctx, user.ID)
		require.NoError(t, err)
		assert.False(t, exists)

		// Verify GetByID returns nil
		retrievedUser, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		assert.Nil(t, retrievedUser)
	})

	t.Run("get all users with filters", func(t *testing.T) {
		// Create test users
		users := []*domain.User{
			{
				ID:        "test_user_4",
				Name:      "Test User 4",
				Email:     "user4@test.example",
				Role:      domain.RolePublic,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			{
				ID:        "test_user_5",
				Name:      "Test User 5",
				Email:     "user5@test.example",
				Role:      domain.RolePrivate,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		}

		for _, user := range users {
			err := repo.Create(ctx, user)
			require.NoError(t, err)
		}

		// Test GetAll with no filters
		filters := repository.UserFilters{}
		filters.SetDefaults()

		allUsers, err := repo.GetAll(ctx, filters)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(allUsers), 2)

		// Test GetAll with role filter
		publicRole := domain.RolePublic
		filters.Role = &publicRole

		publicUsers, err := repo.GetAll(ctx, filters)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(publicUsers), 1)

		for _, user := range publicUsers {
			assert.Equal(t, domain.RolePublic, user.Role)
		}

		// Test GetByRole
		privateUsers, err := repo.GetByRole(ctx, domain.RolePrivate)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(privateUsers), 1)

		for _, user := range privateUsers {
			assert.Equal(t, domain.RolePrivate, user.Role)
		}
	})

	t.Run("count users", func(t *testing.T) {
		// Get initial count
		initialCount, err := repo.Count(ctx)
		require.NoError(t, err)

		// Create a test user
		user := &domain.User{
			ID:        "test_user_count",
			Name:      "Count Test User",
			Email:     "count@test.example",
			Role:      domain.RolePublic,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		err = repo.Create(ctx, user)
		require.NoError(t, err)

		// Get new count
		newCount, err := repo.Count(ctx)
		require.NoError(t, err)

		assert.Equal(t, initialCount+1, newCount)
	})

	t.Run("duplicate constraints", func(t *testing.T) {
		user1 := &domain.User{
			ID:        "test_user_dup_1",
			Name:      "Duplicate Test User 1",
			Email:     "duplicate@test.example",
			Role:      domain.RolePublic,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		user2 := &domain.User{
			ID:        "test_user_dup_2",
			Name:      "Duplicate Test User 2",
			Email:     "duplicate@test.example", // Same email
			Role:      domain.RolePublic,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		// Create first user
		err := repo.Create(ctx, user1)
		require.NoError(t, err)

		// Try to create second user with same email - should fail
		err = repo.Create(ctx, user2)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "duplicate") // or "unique" depending on DB error message
	})
}

// TestUserRepositoryEdgeCases tests edge cases and error conditions
func TestUserRepositoryEdgeCases(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	t.Skip("Requires test database setup with proper schema")

	config := domain.DatabaseConfig{
		Host:           "localhost",
		Port:           5432,
		Database:       "test_db",
		PublicUser:     "test_user",
		PublicPassword: "test_password",
		MaxOpenConns:   5,
		MaxIdleConns:   2,
	}

	manager := NewManager(config)
	ctx := context.Background()

	conn, err := manager.GetConnection(domain.PublicServer)
	if err != nil {
		t.Skipf("Database not available for testing: %v", err)
	}
	defer conn.Close()

	repo := NewUserRepository(conn.GetDB())

	t.Run("get non-existent user", func(t *testing.T) {
		user, err := repo.GetByID(ctx, "non_existent_user")
		require.NoError(t, err)
		assert.Nil(t, user)

		user, err = repo.GetByEmail(ctx, "nonexistent@test.example")
		require.NoError(t, err)
		assert.Nil(t, user)

		exists, err := repo.Exists(ctx, "non_existent_user")
		require.NoError(t, err)
		assert.False(t, exists)

		exists, err = repo.ExistsByEmail(ctx, "nonexistent@test.example")
		require.NoError(t, err)
		assert.False(t, exists)
	})

	t.Run("delete non-existent user", func(t *testing.T) {
		err := repo.Delete(ctx, "non_existent_user")
		// Should not error even if user doesn't exist
		assert.NoError(t, err)
	})

	t.Run("update non-existent user", func(t *testing.T) {
		user := &domain.User{
			ID:        "non_existent_user",
			Name:      "Non Existent",
			Email:     "nonexistent@test.example",
			Role:      domain.RolePublic,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		err := repo.Update(ctx, user.ID, user)
		// Should not error even if user doesn't exist (depending on implementation)
		// This behavior may vary based on implementation
		assert.NoError(t, err)
	})

	t.Run("context cancellation", func(t *testing.T) {
		// Create a context that's already cancelled
		cancelledCtx, cancel := context.WithCancel(ctx)
		cancel()

		user := &domain.User{
			ID:        "test_cancelled",
			Name:      "Cancelled Test",
			Email:     "cancelled@test.example",
			Role:      domain.RolePublic,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		err := repo.Create(cancelledCtx, user)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "context")
	})
}

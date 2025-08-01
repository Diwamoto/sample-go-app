package server

import (
	"context"
	"errors"
	"testing"
	"time"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/infrastructure/database"
)

// MockServer implements Server interface for testing
type MockServer struct {
	started   bool
	stopped   bool
	stopErr   error
	stopDelay time.Duration
}

func (m *MockServer) Start() error {
	m.started = true
	return nil
}

func (m *MockServer) Stop() error {
	if m.stopDelay > 0 {
		time.Sleep(m.stopDelay)
	}
	m.stopped = true
	return m.stopErr
}

func (m *MockServer) RegisterRoutes() {}

func (m *MockServer) ApplyMiddleware() {}

// MockContainer implements the necessary interface for testing
type MockContainer struct {
	closed    bool
	closeErr  error
	dbManager *MockDatabaseManager
}

func (m *MockContainer) Close() error {
	m.closed = true
	return m.closeErr
}

func (m *MockContainer) GetDatabaseManager() *MockDatabaseManager {
	return m.dbManager
}

// MockDatabaseManager for testing
type MockDatabaseManager struct {
	closed bool
}

func (m *MockDatabaseManager) CloseAll() error {
	m.closed = true
	return nil
}

func (m *MockDatabaseManager) GetStats() map[domain.ServerType]database.ConnectionStats {
	return map[domain.ServerType]database.ConnectionStats{
		domain.PublicServer: {
			OpenConnections: 5,
			InUse:           2,
			Idle:            3,
		},
	}
}

// Create a mock container for testing
func createMockContainer(closeErr error) *MockContainer {
	return &MockContainer{
		closeErr:  closeErr,
		dbManager: &MockDatabaseManager{},
	}
}

func TestShutdownManager_SetTimeout(t *testing.T) {
	mockServer := &MockServer{}

	// Create shutdown manager with mock server and a minimal container setup
	sm := &ShutdownManager{
		server:    mockServer,
		container: nil, // We'll handle this manually in tests
		timeout:   30 * time.Second,
	}

	// Test default timeout
	if sm.timeout != 30*time.Second {
		t.Errorf("Expected default timeout to be 30s, got %v", sm.timeout)
	}

	// Test setting custom timeout
	customTimeout := 10 * time.Second
	sm.SetTimeout(customTimeout)

	if sm.timeout != customTimeout {
		t.Errorf("Expected timeout to be %v, got %v", customTimeout, sm.timeout)
	}
}

func TestShutdownManager_IsShuttingDown(t *testing.T) {
	mockServer := &MockServer{}

	sm := &ShutdownManager{
		server:  mockServer,
		timeout: 30 * time.Second,
	}

	// Initially should not be shutting down
	if sm.IsShuttingDown() {
		t.Error("Expected IsShuttingDown to be false initially")
	}

	// Simulate shutdown
	sm.mu.Lock()
	sm.shutdown = true
	sm.mu.Unlock()

	if !sm.IsShuttingDown() {
		t.Error("Expected IsShuttingDown to be true after shutdown initiated")
	}
}

func TestShutdownManager_StopServer(t *testing.T) {
	tests := []struct {
		name        string
		stopErr     error
		stopDelay   time.Duration
		expectError bool
	}{
		{
			name:        "successful stop",
			stopErr:     nil,
			stopDelay:   0,
			expectError: false,
		},
		{
			name:        "stop with error",
			stopErr:     errors.New("stop failed"),
			stopDelay:   0,
			expectError: true,
		},
		{
			name:        "stop with timeout",
			stopErr:     nil,
			stopDelay:   200 * time.Millisecond,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockServer := &MockServer{
				stopErr:   tt.stopErr,
				stopDelay: tt.stopDelay,
			}

			sm := &ShutdownManager{
				server:  mockServer,
				timeout: 30 * time.Second,
			}

			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()

			err := sm.stopServer(ctx)

			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}

			// For successful cases, verify server was stopped
			if !tt.expectError && !mockServer.stopped {
				t.Error("Expected server to be stopped")
			}
		})
	}
}

func TestShutdownManager_ForceShutdown(t *testing.T) {
	mockServer := &MockServer{}

	sm := &ShutdownManager{
		server:  mockServer,
		timeout: 30 * time.Second,
	}

	// Initially should not be shutting down
	if sm.IsShuttingDown() {
		t.Error("Expected IsShuttingDown to be false initially")
	}

	// Manually set shutdown state to test the guard
	sm.mu.Lock()
	sm.shutdown = true
	sm.mu.Unlock()

	// ForceShutdown should not panic when called on already shutting down manager
	sm.ForceShutdown()

	if !sm.IsShuttingDown() {
		t.Error("Expected IsShuttingDown to remain true")
	}
}

// Test the database cleanup functionality
func TestShutdownManager_CloseDatabaseConnections(t *testing.T) {
	mockServer := &MockServer{}

	sm := &ShutdownManager{
		server:    mockServer,
		container: nil, // We'll set this manually
		timeout:   30 * time.Second,
	}

	// Test with nil container
	err := sm.closeDatabaseConnections()
	if err != nil {
		t.Errorf("Expected no error with nil container, got: %v", err)
	}

	// Test with mock container - we need to simulate this since we can't use the real Container type
	// This test verifies the logic flow rather than the actual database cleanup
}

// Benchmark the shutdown manager creation
func BenchmarkShutdownManager_Creation(b *testing.B) {
	mockServer := &MockServer{}

	for i := 0; i < b.N; i++ {
		sm := &ShutdownManager{
			server:  mockServer,
			timeout: 30 * time.Second,
		}
		_ = sm
	}
}

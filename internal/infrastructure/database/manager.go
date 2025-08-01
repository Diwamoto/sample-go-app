package database

import (
	"fmt"
	"sync"

	"multi-api-server/internal/domain"
)

// Manager manages database connections for different server types
type Manager struct {
	connections map[domain.ServerType]*Connection
	config      domain.DatabaseConfig
	mu          sync.RWMutex
}

// NewManager creates a new database connection manager
func NewManager(config domain.DatabaseConfig) *Manager {
	return &Manager{
		connections: make(map[domain.ServerType]*Connection),
		config:      config,
	}
}

// GetConnection returns a database connection for the specified server type
func (m *Manager) GetConnection(serverType domain.ServerType) (*Connection, error) {
	m.mu.RLock()
	conn, exists := m.connections[serverType]
	m.mu.RUnlock()

	if exists && conn != nil {
		// Test the connection
		if err := conn.Ping(); err == nil {
			return conn, nil
		}
		// Connection is stale, remove it
		m.mu.Lock()
		delete(m.connections, serverType)
		m.mu.Unlock()
		conn.Close()
	}

	// Create new connection
	m.mu.Lock()
	defer m.mu.Unlock()

	// Double-check after acquiring write lock
	if conn, exists := m.connections[serverType]; exists && conn != nil {
		if err := conn.Ping(); err == nil {
			return conn, nil
		}
		conn.Close()
	}

	// Create new connection
	newConn, err := NewConnection(m.config, serverType)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection for server type %s: %w", serverType, err)
	}

	m.connections[serverType] = newConn
	return newConn, nil
}

// CloseConnection closes the connection for the specified server type
func (m *Manager) CloseConnection(serverType domain.ServerType) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if conn, exists := m.connections[serverType]; exists {
		delete(m.connections, serverType)
		return conn.Close()
	}

	return nil
}

// CloseAll closes all database connections
func (m *Manager) CloseAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var lastErr error
	for serverType, conn := range m.connections {
		if err := conn.Close(); err != nil {
			lastErr = err
		}
		delete(m.connections, serverType)
	}

	return lastErr
}

// GetStats returns connection statistics for all server types
func (m *Manager) GetStats() map[domain.ServerType]ConnectionStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := make(map[domain.ServerType]ConnectionStats)
	for serverType, conn := range m.connections {
		stats[serverType] = conn.Stats()
	}

	return stats
}

// HealthCheck performs health check on all connections
func (m *Manager) HealthCheck() map[domain.ServerType]error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	results := make(map[domain.ServerType]error)
	for serverType, conn := range m.connections {
		results[serverType] = conn.Ping()
	}

	return results
}

// InitializeConnections pre-initializes connections for all server types
func (m *Manager) InitializeConnections() error {
	serverTypes := []domain.ServerType{
		domain.PublicServer,
		domain.PrivateServer,
		domain.AdminServer,
	}

	for _, serverType := range serverTypes {
		if _, err := m.GetConnection(serverType); err != nil {
			return fmt.Errorf("failed to initialize connection for %s: %w", serverType, err)
		}
	}

	return nil
}

package server

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// ShutdownManager handles graceful shutdown of the server and its resources
type ShutdownManager struct {
	server    Server
	container *Container
	timeout   time.Duration
	mu        sync.Mutex
	shutdown  bool
}

// NewShutdownManager creates a new shutdown manager
func NewShutdownManager(server Server, container *Container) *ShutdownManager {
	return &ShutdownManager{
		server:    server,
		container: container,
		timeout:   30 * time.Second, // Default 30 second timeout
	}
}

// SetTimeout sets the graceful shutdown timeout
func (sm *ShutdownManager) SetTimeout(timeout time.Duration) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.timeout = timeout
}

// Start starts the graceful shutdown handler
func (sm *ShutdownManager) Start() {
	// Create channel to receive OS signals
	sigChan := make(chan os.Signal, 1)

	// Register the channel to receive specific signals
	signal.Notify(sigChan,
		os.Interrupt,    // SIGINT (Ctrl+C)
		syscall.SIGTERM, // SIGTERM (termination request)
		syscall.SIGQUIT, // SIGQUIT (quit from keyboard)
	)

	// Start goroutine to handle shutdown signals
	go sm.handleShutdown(sigChan)
}

// handleShutdown handles the actual shutdown process
func (sm *ShutdownManager) handleShutdown(sigChan <-chan os.Signal) {
	// Wait for shutdown signal
	sig := <-sigChan

	sm.mu.Lock()
	if sm.shutdown {
		sm.mu.Unlock()
		log.Printf("Shutdown already in progress, ignoring signal: %v", sig)
		return
	}
	sm.shutdown = true
	sm.mu.Unlock()

	log.Printf("Received shutdown signal: %v", sig)
	log.Printf("Initiating graceful shutdown with timeout: %v", sm.timeout)

	// Create context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), sm.timeout)
	defer cancel()

	// Channel to signal completion of shutdown tasks
	done := make(chan error, 1)

	// Start shutdown process in a separate goroutine
	go func() {
		done <- sm.performShutdown(ctx)
	}()

	// Wait for shutdown to complete or timeout
	select {
	case err := <-done:
		if err != nil {
			log.Printf("Graceful shutdown completed with errors: %v", err)
			os.Exit(1)
		} else {
			log.Printf("Graceful shutdown completed successfully")
			os.Exit(0)
		}
	case <-ctx.Done():
		log.Printf("Graceful shutdown timed out, forcing exit")
		os.Exit(1)
	}
}

// performShutdown performs the actual shutdown steps
func (sm *ShutdownManager) performShutdown(ctx context.Context) error {
	var shutdownErrors []error

	log.Printf("Step 1: Stopping HTTP server...")
	if err := sm.stopServer(ctx); err != nil {
		log.Printf("Error stopping server: %v", err)
		shutdownErrors = append(shutdownErrors, fmt.Errorf("server stop error: %w", err))
	} else {
		log.Printf("HTTP server stopped successfully")
	}

	log.Printf("Step 2: Closing database connections...")
	if err := sm.closeDatabaseConnections(); err != nil {
		log.Printf("Error closing database connections: %v", err)
		shutdownErrors = append(shutdownErrors, fmt.Errorf("database cleanup error: %w", err))
	} else {
		log.Printf("Database connections closed successfully")
	}

	log.Printf("Step 3: Cleaning up container resources...")
	if err := sm.cleanupContainer(); err != nil {
		log.Printf("Error cleaning up container: %v", err)
		shutdownErrors = append(shutdownErrors, fmt.Errorf("container cleanup error: %w", err))
	} else {
		log.Printf("Container resources cleaned up successfully")
	}

	// Return combined errors if any
	if len(shutdownErrors) > 0 {
		return fmt.Errorf("shutdown completed with %d errors: %v", len(shutdownErrors), shutdownErrors)
	}

	return nil
}

// stopServer stops the HTTP server gracefully
func (sm *ShutdownManager) stopServer(ctx context.Context) error {
	if sm.server == nil {
		return nil
	}

	// Create a channel to receive the stop result
	stopChan := make(chan error, 1)

	// Stop server in a goroutine
	go func() {
		stopChan <- sm.server.Stop()
	}()

	// Wait for server to stop or context to timeout
	select {
	case err := <-stopChan:
		return err
	case <-ctx.Done():
		return fmt.Errorf("server stop timed out: %w", ctx.Err())
	}
}

// closeDatabaseConnections closes all database connections
func (sm *ShutdownManager) closeDatabaseConnections() error {
	if sm.container == nil {
		return nil
	}

	dbManager := sm.container.GetDatabaseManager()
	if dbManager == nil {
		return nil
	}

	// Get connection stats before closing for logging
	stats := dbManager.GetStats()
	for serverType, stat := range stats {
		log.Printf("Closing database connection for %s: OpenConnections=%d, InUse=%d, Idle=%d",
			serverType, stat.OpenConnections, stat.InUse, stat.Idle)
	}

	// Close all database connections
	if err := dbManager.CloseAll(); err != nil {
		return fmt.Errorf("failed to close database connections: %w", err)
	}

	return nil
}

// cleanupContainer cleans up container resources
func (sm *ShutdownManager) cleanupContainer() error {
	if sm.container == nil {
		return nil
	}

	// Close container resources
	if err := sm.container.Close(); err != nil {
		return fmt.Errorf("failed to close container: %w", err)
	}

	return nil
}

// ForceShutdown forces immediate shutdown without graceful cleanup
func (sm *ShutdownManager) ForceShutdown() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.shutdown {
		return
	}
	sm.shutdown = true

	log.Printf("Force shutdown initiated")

	// Try to cleanup quickly
	if sm.container != nil {
		if err := sm.container.Close(); err != nil {
			log.Printf("Error during force cleanup: %v", err)
		}
	}

	os.Exit(1)
}

// IsShuttingDown returns true if shutdown is in progress
func (sm *ShutdownManager) IsShuttingDown() bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.shutdown
}

// WaitForShutdown blocks until shutdown is initiated
func (sm *ShutdownManager) WaitForShutdown() {
	for {
		if sm.IsShuttingDown() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

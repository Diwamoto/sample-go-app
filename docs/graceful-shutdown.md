# Graceful Shutdown Implementation

## Overview

The multi-API server system implements a robust graceful shutdown mechanism that ensures proper cleanup of resources when the server receives termination signals.

## Features

### Signal Handling
The shutdown manager listens for the following OS signals:
- `SIGINT` (Ctrl+C) - Interrupt signal
- `SIGTERM` - Termination request
- `SIGQUIT` - Quit from keyboard

### Shutdown Process

The graceful shutdown follows these steps in order:

1. **Signal Reception**: Detect shutdown signal and log the event
2. **HTTP Server Shutdown**: Stop accepting new connections and gracefully close existing ones
3. **Database Cleanup**: Close all database connections and connection pools
4. **Resource Cleanup**: Clean up container resources and dependencies
5. **Exit**: Exit the process with appropriate status code

### Timeout Handling

- Default timeout: 30 seconds
- Configurable timeout via `SetTimeout()` method
- If shutdown takes longer than timeout, the process will force exit

### Database Connection Cleanup

The system properly closes database connections for all server types:
- Public API database connections
- Private API database connections  
- Admin API database connections

Connection statistics are logged before cleanup for debugging purposes.

## Usage

### Basic Usage

The graceful shutdown is automatically set up in each main entry point:

```go
// Setup graceful shutdown
shutdownManager := server.NewShutdownManager(srv, container)
shutdownManager.Start()

// Start the server
if err := srv.Start(); err != nil {
    log.Fatalf("Failed to start server: %v", err)
}
```

### Custom Timeout

```go
shutdownManager := server.NewShutdownManager(srv, container)
shutdownManager.SetTimeout(60 * time.Second) // 60 second timeout
shutdownManager.Start()
```

### Force Shutdown

In emergency situations, you can force immediate shutdown:

```go
shutdownManager.ForceShutdown()
```

## Implementation Details

### ShutdownManager Structure

```go
type ShutdownManager struct {
    server    Server
    container *Container
    timeout   time.Duration
    mu        sync.Mutex
    shutdown  bool
}
```

### Key Methods

- `Start()`: Begins listening for shutdown signals
- `SetTimeout(duration)`: Sets the graceful shutdown timeout
- `IsShuttingDown()`: Returns true if shutdown is in progress
- `ForceShutdown()`: Forces immediate shutdown
- `WaitForShutdown()`: Blocks until shutdown is initiated

### Error Handling

The shutdown process collects all errors that occur during cleanup and reports them:

- Server stop errors
- Database connection cleanup errors
- Container resource cleanup errors

If any errors occur, they are logged and the process exits with status code 1.

## Testing

The graceful shutdown functionality is thoroughly tested with:

- Unit tests for individual components
- Timeout handling tests
- Error condition tests
- Performance benchmarks

Run tests with:
```bash
go test ./pkg/server -v -run TestShutdownManager
```

## Logging

The shutdown process provides detailed logging:

```
2025/08/01 15:10:41 Received shutdown signal: interrupt
2025/08/01 15:10:41 Initiating graceful shutdown with timeout: 30s
2025/08/01 15:10:41 Step 1: Stopping HTTP server...
2025/08/01 15:10:41 HTTP server stopped successfully
2025/08/01 15:10:41 Step 2: Closing database connections...
2025/08/01 15:10:41 Closing database connection for public: OpenConnections=5, InUse=2, Idle=3
2025/08/01 15:10:41 Database connections closed successfully
2025/08/01 15:10:41 Step 3: Cleaning up container resources...
2025/08/01 15:10:41 Container resources cleaned up successfully
2025/08/01 15:10:41 Graceful shutdown completed successfully
```

## Best Practices

1. **Always use graceful shutdown** in production environments
2. **Set appropriate timeouts** based on your application's needs
3. **Monitor shutdown logs** to identify potential issues
4. **Test shutdown behavior** in your deployment pipeline
5. **Handle shutdown gracefully** in client applications

## Troubleshooting

### Common Issues

1. **Shutdown timeout**: Increase timeout if your application needs more time to clean up
2. **Database connection errors**: Check database connectivity and permissions
3. **Resource leaks**: Ensure all resources are properly closed in the container

### Debug Mode

Enable debug logging to get more detailed shutdown information:

```bash
export LOG_LEVEL=debug
./public-api
```

## Integration with Container Orchestration

The graceful shutdown works well with container orchestration platforms:

### Docker
```dockerfile
# Dockerfile
STOPSIGNAL SIGTERM
```

### Kubernetes
```yaml
# deployment.yaml
spec:
  template:
    spec:
      terminationGracePeriodSeconds: 60
      containers:
      - name: api-server
        # ... other config
```

This ensures the container orchestration system gives enough time for graceful shutdown to complete.
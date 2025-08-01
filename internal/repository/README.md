# Repository Interfaces

This package defines the repository interfaces for the multi-API server application following clean architecture principles.

## Interfaces

### UserRepository

The `UserRepository` interface defines methods for user data access operations:

- **CRUD Operations**: Create, Read, Update, Delete users
- **Query Operations**: Get by ID, email, role; check existence; count users
- **Filtering**: Support for role-based filtering, pagination, and sorting

### SystemRepository

The `SystemRepository` interface defines methods for system-related data access:

- **System Statistics**: Get and update system stats (user count, active sessions)
- **Public Information**: Manage public service information
- **Private Data**: Handle user-specific private data and analytics
- **Session Management**: Track and update active session counts
- **Analytics**: Record page views, session times, and custom metrics

## Key Features

1. **Context Support**: All methods accept `context.Context` for cancellation and timeout handling
2. **Error Handling**: Uses domain-specific errors defined in `internal/domain/error.go`
3. **Filtering**: Provides structured filtering options with validation
4. **Clean Architecture**: Interfaces are defined in the repository layer, implementations will be in infrastructure layer

## Usage

These interfaces should be implemented by concrete repository classes in the `internal/infrastructure/database` package. The implementations will handle the actual database operations while these interfaces define the contract for data access.

## Requirements Satisfied

- **Requirement 3.1**: Business logic is placed in internal package
- **Requirement 3.2**: Shared service layer accessible by all API servers
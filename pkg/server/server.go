package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"multi-api-server/internal/domain"
	"multi-api-server/pkg/handler/admin"
	"multi-api-server/pkg/handler/private"
	"multi-api-server/pkg/handler/public"
	"multi-api-server/pkg/middleware"
)

// Server represents a generic API server
type Server interface {
	Start() error
	Stop() error
	RegisterRoutes()
	ApplyMiddleware()
}

// ServerFactory creates servers based on type
type ServerFactory interface {
	CreateServer(serverType domain.ServerType, config *domain.Config, container *Container) (Server, error)
}

// baseServer provides common functionality for all server types
type baseServer struct {
	engine     *gin.Engine
	httpServer *http.Server
	config     *domain.Config
	serverType domain.ServerType
}

// PublicServer implements Server interface for public API
type PublicServer struct {
	*baseServer
	handler public.PublicHandlerSet
}

// PrivateServer implements Server interface for private API
type PrivateServer struct {
	*baseServer
	handler private.PrivateHandlerSet
}

// AdminServer implements Server interface for admin API
type AdminServer struct {
	*baseServer
	handler admin.AdminHandlerSet
}

// serverFactory implements ServerFactory interface
type serverFactory struct{}

// NewServerFactory creates a new ServerFactory instance
func NewServerFactory() ServerFactory {
	return &serverFactory{}
}

// CreateServer creates a server instance based on the server type
func (f *serverFactory) CreateServer(serverType domain.ServerType, config *domain.Config, container *Container) (Server, error) {
	// Create base server
	base := &baseServer{
		engine:     gin.New(),
		config:     config,
		serverType: serverType,
	}

	// Create server-specific implementation
	switch serverType {
	case domain.PublicServer:
		handler := public.NewPublicHandler(container.userUsecase, container.systemUsecase)
		return &PublicServer{
			baseServer: base,
			handler:    handler,
		}, nil

	case domain.PrivateServer:
		handler := private.NewPrivateHandler(container.userUsecase, container.systemUsecase)
		return &PrivateServer{
			baseServer: base,
			handler:    handler,
		}, nil

	case domain.AdminServer:
		handler := admin.NewAdminHandler(container.userUsecase, container.systemUsecase)
		return &AdminServer{
			baseServer: base,
			handler:    handler,
		}, nil

	default:
		return nil, fmt.Errorf("unsupported server type: %s", serverType)
	}
}

// startServer starts the HTTP server (internal method)
func (s *baseServer) startServer() error {
	// Get port based on server type
	port := s.getPort()

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      s.engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server
	fmt.Printf("Starting %s server on port %d\n", s.serverType, port)
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

// stopServer gracefully stops the HTTP server (internal method)
func (s *baseServer) stopServer() error {
	if s.httpServer == nil {
		return nil
	}

	fmt.Printf("Stopping %s server...\n", s.serverType)

	// Create context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to gracefully shutdown server: %w", err)
	}

	fmt.Printf("%s server stopped\n", s.serverType)
	return nil
}

// getPort returns the appropriate port for the server type
func (s *baseServer) getPort() int {
	switch s.serverType {
	case domain.PublicServer:
		return s.config.Server.PublicPort
	case domain.PrivateServer:
		return s.config.Server.PrivatePort
	case domain.AdminServer:
		return s.config.Server.AdminPort
	default:
		return 8080 // fallback
	}
}

// PublicServer implementations

// Start starts the public API server
func (s *PublicServer) Start() error {
	s.ApplyMiddleware()
	s.RegisterRoutes()
	return s.startServer()
}

// Stop stops the public API server
func (s *PublicServer) Stop() error {
	return s.stopServer()
}

// RegisterRoutes registers routes for public API server
func (s *PublicServer) RegisterRoutes() {
	s.handler.RegisterRoutes(s.engine)
}

// ApplyMiddleware applies middleware for public API server
func (s *PublicServer) ApplyMiddleware() {
	s.engine.Use(middleware.LoggingMiddleware())
	s.engine.Use(middleware.RecoveryMiddleware())
	s.engine.Use(middleware.ErrorHandlingMiddleware())
	s.engine.Use(middleware.CORSMiddleware())
	s.engine.Use(middleware.PublicRateLimitMiddleware())
}

// PrivateServer implementations

// Start starts the private API server
func (s *PrivateServer) Start() error {
	s.ApplyMiddleware()
	s.RegisterRoutes()
	return s.startServer()
}

// Stop stops the private API server
func (s *PrivateServer) Stop() error {
	return s.stopServer()
}

// RegisterRoutes registers routes for private API server
func (s *PrivateServer) RegisterRoutes() {
	s.handler.RegisterRoutes(s.engine)
}

// ApplyMiddleware applies middleware for private API server
func (s *PrivateServer) ApplyMiddleware() {
	s.engine.Use(middleware.LoggingMiddleware())
	s.engine.Use(middleware.RecoveryMiddleware())
	s.engine.Use(middleware.ErrorHandlingMiddleware())
	s.engine.Use(middleware.CORSMiddleware())

	// Create JWT config from app config
	jwtConfig := &middleware.JWTConfig{
		Secret:        s.config.Auth.JWTSecret,
		Expiry:        time.Duration(s.config.Auth.TokenExpiry) * time.Second,
		Issuer:        "multi-api-server",
		SigningMethod: jwt.SigningMethodHS256,
	}

	s.engine.Use(middleware.AuthMiddleware(jwtConfig))
	s.engine.Use(middleware.UserContextMiddleware())
	s.engine.Use(middleware.PrivateRateLimitMiddleware())
}

// AdminServer implementations

// Start starts the admin API server
func (s *AdminServer) Start() error {
	s.ApplyMiddleware()
	s.RegisterRoutes()
	return s.startServer()
}

// Stop stops the admin API server
func (s *AdminServer) Stop() error {
	return s.stopServer()
}

// RegisterRoutes registers routes for admin API server
func (s *AdminServer) RegisterRoutes() {
	s.handler.RegisterRoutes(s.engine)
}

// ApplyMiddleware applies middleware for admin API server
func (s *AdminServer) ApplyMiddleware() {
	s.engine.Use(middleware.LoggingMiddleware())
	s.engine.Use(middleware.RecoveryMiddleware())
	s.engine.Use(middleware.ErrorHandlingMiddleware())
	s.engine.Use(middleware.CORSMiddleware())
	s.engine.Use(middleware.AdminAuthMiddleware(s.config.Auth.AdminAPIKey))
	s.engine.Use(middleware.AuditLogMiddleware())
	s.engine.Use(middleware.AdminRateLimitMiddleware())
}

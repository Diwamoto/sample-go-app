package middleware

import (
	"multi-api-server/internal/domain"
	"time"

	"github.com/gin-gonic/gin"
)

// MiddlewareConfig holds configuration for all middleware
type MiddlewareConfig struct {
	JWT         *JWTConfig
	RateLimit   *RateLimitConfig
	AdminAPIKey string
}

// DefaultMiddlewareConfig returns default middleware configuration
func DefaultMiddlewareConfig() *MiddlewareConfig {
	return &MiddlewareConfig{
		JWT:         DefaultJWTConfig(),
		RateLimit:   DefaultRateLimitConfig(),
		AdminAPIKey: "default-admin-key-change-in-production",
	}
}

// NewMiddlewareConfigFromDomain creates middleware config from domain config
func NewMiddlewareConfigFromDomain(config *domain.Config) *MiddlewareConfig {
	jwtConfig := DefaultJWTConfig()
	if config.Auth.JWTSecret != "" {
		jwtConfig.Secret = config.Auth.JWTSecret
	}
	if config.Auth.TokenExpiry > 0 {
		jwtConfig.Expiry = time.Duration(config.Auth.TokenExpiry) * time.Second
	}

	return &MiddlewareConfig{
		JWT:         jwtConfig,
		RateLimit:   DefaultRateLimitConfig(),
		AdminAPIKey: config.Auth.AdminAPIKey,
	}
}

// ApplyCommonMiddleware applies common middleware to all servers
func ApplyCommonMiddleware(router *gin.Engine) {
	router.Use(LoggingMiddleware())
	router.Use(RecoveryMiddleware())
	router.Use(ErrorHandlingMiddleware())
}

// ApplyPublicMiddleware applies middleware specific to public API server
func ApplyPublicMiddleware(router *gin.Engine, config *MiddlewareConfig) {
	ApplyCommonMiddleware(router)
	router.Use(CORSMiddleware())
	router.Use(PublicRateLimitMiddleware())
}

// ApplyPrivateMiddleware applies middleware specific to private API server
func ApplyPrivateMiddleware(router *gin.Engine, config *MiddlewareConfig) {
	ApplyCommonMiddleware(router)
	router.Use(AuthMiddleware(config.JWT))
	router.Use(UserContextMiddleware())
	router.Use(PrivateRateLimitMiddleware())
}

// ApplyAdminMiddleware applies middleware specific to admin API server
func ApplyAdminMiddleware(router *gin.Engine, config *MiddlewareConfig) {
	ApplyCommonMiddleware(router)
	router.Use(AdminAuthMiddleware(config.AdminAPIKey))
	router.Use(AuditLogMiddleware())
	router.Use(AdminRateLimitMiddleware())
}

// ApplyMiddlewareByServerType applies appropriate middleware based on server type
func ApplyMiddlewareByServerType(router *gin.Engine, serverType domain.ServerType, config *MiddlewareConfig) {
	if config == nil {
		config = DefaultMiddlewareConfig()
	}

	switch serverType {
	case domain.PublicServer:
		ApplyPublicMiddleware(router, config)
	case domain.PrivateServer:
		ApplyPrivateMiddleware(router, config)
	case domain.AdminServer:
		ApplyAdminMiddleware(router, config)
	default:
		// Apply common middleware as fallback
		ApplyCommonMiddleware(router)
	}
}

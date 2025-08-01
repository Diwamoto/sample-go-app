package middleware

import (
	"net/http"
	"sync"
	"time"

	"multi-api-server/internal/domain"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimiter represents a rate limiter for a specific client
type RateLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimitConfig holds configuration for rate limiting
type RateLimitConfig struct {
	RequestsPerSecond int           // Number of requests allowed per second
	BurstSize         int           // Maximum burst size
	CleanupInterval   time.Duration // Interval to clean up old limiters
}

// DefaultRateLimitConfig returns default rate limiting configuration
func DefaultRateLimitConfig() *RateLimitConfig {
	return &RateLimitConfig{
		RequestsPerSecond: 10,
		BurstSize:         20,
		CleanupInterval:   time.Minute * 5,
	}
}

// RateLimitStore manages rate limiters for different clients
type RateLimitStore struct {
	limiters map[string]*RateLimiter
	mu       sync.RWMutex
	config   *RateLimitConfig
}

// NewRateLimitStore creates a new rate limit store
func NewRateLimitStore(config *RateLimitConfig) *RateLimitStore {
	if config == nil {
		config = DefaultRateLimitConfig()
	}

	store := &RateLimitStore{
		limiters: make(map[string]*RateLimiter),
		config:   config,
	}

	// Start cleanup goroutine
	go store.cleanupRoutine()

	return store
}

// GetLimiter returns a rate limiter for the given client ID
func (s *RateLimitStore) GetLimiter(clientID string) *rate.Limiter {
	s.mu.Lock()
	defer s.mu.Unlock()

	limiter, exists := s.limiters[clientID]
	if !exists {
		limiter = &RateLimiter{
			limiter:  rate.NewLimiter(rate.Limit(s.config.RequestsPerSecond), s.config.BurstSize),
			lastSeen: time.Now(),
		}
		s.limiters[clientID] = limiter
	} else {
		limiter.lastSeen = time.Now()
	}

	return limiter.limiter
}

// cleanupRoutine periodically removes old rate limiters
func (s *RateLimitStore) cleanupRoutine() {
	ticker := time.NewTicker(s.config.CleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		s.cleanup()
	}
}

// cleanup removes rate limiters that haven't been used recently
func (s *RateLimitStore) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	cutoff := time.Now().Add(-s.config.CleanupInterval)
	for clientID, limiter := range s.limiters {
		if limiter.lastSeen.Before(cutoff) {
			delete(s.limiters, clientID)
		}
	}
}

// Global rate limit store
var globalRateLimitStore *RateLimitStore

// InitRateLimit initializes the global rate limit store
func InitRateLimit(config *RateLimitConfig) {
	globalRateLimitStore = NewRateLimitStore(config)
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(config *RateLimitConfig) gin.HandlerFunc {
	if globalRateLimitStore == nil {
		InitRateLimit(config)
	}

	return func(c *gin.Context) {
		// Use client IP as the identifier
		clientID := c.ClientIP()

		limiter := globalRateLimitStore.GetLimiter(clientID)

		if !limiter.Allow() {
			err := &domain.AppError{
				Code:    "RATE_LIMIT_EXCEEDED",
				Message: "リクエスト制限を超過しました。しばらく待ってから再試行してください。",
			}
			c.JSON(http.StatusTooManyRequests, err)
			c.Abort()
			return
		}

		c.Next()
	}
}

// PublicRateLimitMiddleware creates a rate limiting middleware for public API
func PublicRateLimitMiddleware() gin.HandlerFunc {
	config := &RateLimitConfig{
		RequestsPerSecond: 5, // More restrictive for public API
		BurstSize:         10,
		CleanupInterval:   time.Minute * 5,
	}
	return RateLimitMiddleware(config)
}

// PrivateRateLimitMiddleware creates a rate limiting middleware for private API
func PrivateRateLimitMiddleware() gin.HandlerFunc {
	config := &RateLimitConfig{
		RequestsPerSecond: 20, // More permissive for authenticated users
		BurstSize:         40,
		CleanupInterval:   time.Minute * 5,
	}
	return RateLimitMiddleware(config)
}

// AdminRateLimitMiddleware creates a rate limiting middleware for admin API
func AdminRateLimitMiddleware() gin.HandlerFunc {
	config := &RateLimitConfig{
		RequestsPerSecond: 50, // Most permissive for admin users
		BurstSize:         100,
		CleanupInterval:   time.Minute * 5,
	}
	return RateLimitMiddleware(config)
}

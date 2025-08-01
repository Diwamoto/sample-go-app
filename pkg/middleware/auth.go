package middleware

import (
	"log"
	"net/http"
	"strings"
	"time"

	"multi-api-server/internal/domain"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// UserClaims represents JWT claims for user authentication
type UserClaims struct {
	UserID string          `json:"user_id"`
	Role   domain.UserRole `json:"role"`
	jwt.RegisteredClaims
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret        string
	Expiry        time.Duration
	Issuer        string
	SigningMethod jwt.SigningMethod
}

// DefaultJWTConfig returns default JWT configuration
func DefaultJWTConfig() *JWTConfig {
	return &JWTConfig{
		Secret:        "default-secret-change-in-production",
		Expiry:        time.Hour * 24,
		Issuer:        "multi-api-server",
		SigningMethod: jwt.SigningMethodHS256,
	}
}

// GenerateToken generates a JWT token for a user
func GenerateToken(userID string, role domain.UserRole, config *JWTConfig) (string, error) {
	if config == nil {
		config = DefaultJWTConfig()
	}

	claims := UserClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.Expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    config.Issuer,
		},
	}

	token := jwt.NewWithClaims(config.SigningMethod, claims)
	return token.SignedString([]byte(config.Secret))
}

// ValidateToken validates a JWT token and returns the claims
func ValidateToken(tokenString string, config *JWTConfig) (*UserClaims, error) {
	if config == nil {
		config = DefaultJWTConfig()
	}

	token, err := jwt.ParseWithClaims(tokenString, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method != config.SigningMethod {
			return nil, domain.ErrInvalidToken.WithDetails("無効な署名方法です")
		}
		return []byte(config.Secret), nil
	})

	if err != nil {
		if strings.Contains(err.Error(), "token is expired") {
			return nil, domain.ErrTokenExpired
		}
		return nil, domain.ErrInvalidToken.WithDetails(err.Error())
	}

	if claims, ok := token.Claims.(*UserClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, domain.ErrInvalidToken.WithDetails("無効なトークンクレームです")
}

// AuthMiddleware creates a JWT authentication middleware
func AuthMiddleware(config *JWTConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultJWTConfig()
	}

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized)
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>" format
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("無効な認証ヘッダー形式です"))
			c.Abort()
			return
		}

		tokenString := tokenParts[1]
		claims, err := ValidateToken(tokenString, config)
		if err != nil {
			if appErr, ok := domain.IsAppError(err); ok {
				c.JSON(domain.GetHTTPStatus(appErr.Code), appErr)
			} else {
				c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails(err.Error()))
			}
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("user_role", claims.Role)
		c.Set("user_claims", claims)

		c.Next()
	}
}

// RequireRole creates a middleware that requires specific user roles
func RequireRole(requiredRoles ...domain.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("ユーザー情報が見つかりません"))
			c.Abort()
			return
		}

		role, ok := userRole.(domain.UserRole)
		if !ok {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("無効なユーザーロールです"))
			c.Abort()
			return
		}

		// Check if user has any of the required roles
		hasRequiredRole := false
		for _, requiredRole := range requiredRoles {
			if role == requiredRole {
				hasRequiredRole = true
				break
			}
		}

		if !hasRequiredRole {
			c.JSON(http.StatusForbidden, domain.ErrForbidden.WithDetails("必要な権限がありません"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// AdminAuthMiddleware creates an admin authentication middleware using API key
func AdminAuthMiddleware(adminAPIKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check for API key in header
		apiKey := c.GetHeader("X-Admin-API-Key")
		if apiKey == "" {
			// Also check Authorization header for API key
			authHeader := c.GetHeader("Authorization")
			if strings.HasPrefix(authHeader, "ApiKey ") {
				apiKey = strings.TrimPrefix(authHeader, "ApiKey ")
			}
		}

		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("管理者APIキーが必要です"))
			c.Abort()
			return
		}

		if apiKey != adminAPIKey {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("無効な管理者APIキーです"))
			c.Abort()
			return
		}

		// Set admin context
		c.Set("is_admin", true)
		c.Set("user_role", domain.RoleAdmin)

		c.Next()
	}
}

// UserContextMiddleware adds user context information to the request
func UserContextMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if exists {
			c.Header("X-User-ID", userID.(string))
		}

		userRole, exists := c.Get("user_role")
		if exists {
			c.Header("X-User-Role", string(userRole.(domain.UserRole)))
		}

		c.Next()
	}
}

// AuditLogMiddleware logs admin actions for audit purposes
func AuditLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Log the request before processing
		userID, _ := c.Get("user_id")
		isAdmin, _ := c.Get("is_admin")

		if isAdmin == true {
			// Log admin action
			logAdminAction(c.Request.Method, c.Request.URL.Path, userID, c.ClientIP())
		}

		c.Next()

		// Log the response after processing
		if isAdmin == true {
			logAdminResponse(c.Request.Method, c.Request.URL.Path, c.Writer.Status(), userID, c.ClientIP())
		}
	}
}

// logAdminAction logs admin actions (in a real implementation, this would go to a proper audit log)
func logAdminAction(method, path string, userID interface{}, clientIP string) {
	// In a production environment, this should log to a secure audit log system
	// For now, we'll use standard logging
	if userID != nil {
		log.Printf("[AUDIT] Admin action: %s %s by user %v from %s", method, path, userID, clientIP)
	} else {
		log.Printf("[AUDIT] Admin action: %s %s from %s", method, path, clientIP)
	}
}

// logAdminResponse logs admin action responses
func logAdminResponse(method, path string, statusCode int, userID interface{}, clientIP string) {
	if userID != nil {
		log.Printf("[AUDIT] Admin response: %s %s -> %d by user %v from %s", method, path, statusCode, userID, clientIP)
	} else {
		log.Printf("[AUDIT] Admin response: %s %s -> %d from %s", method, path, statusCode, clientIP)
	}
}

// GetUserID extracts user ID from gin context
func GetUserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", false
	}

	id, ok := userID.(string)
	return id, ok
}

// GetUserRole extracts user role from gin context
func GetUserRole(c *gin.Context) (domain.UserRole, bool) {
	userRole, exists := c.Get("user_role")
	if !exists {
		return "", false
	}

	role, ok := userRole.(domain.UserRole)
	return role, ok
}

// GetUserClaims extracts user claims from gin context
func GetUserClaims(c *gin.Context) (*UserClaims, bool) {
	claims, exists := c.Get("user_claims")
	if !exists {
		return nil, false
	}

	userClaims, ok := claims.(*UserClaims)
	return userClaims, ok
}

// IsAdmin checks if the current user is an admin
func IsAdmin(c *gin.Context) bool {
	isAdmin, exists := c.Get("is_admin")
	if exists {
		if admin, ok := isAdmin.(bool); ok && admin {
			return true
		}
	}

	role, exists := GetUserRole(c)
	return exists && role == domain.RoleAdmin
}

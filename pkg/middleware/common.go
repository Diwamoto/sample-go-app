package middleware

import (
	"log"
	"net/http"
	"time"

	"multi-api-server/internal/domain"

	"github.com/gin-gonic/gin"
)

// ErrorHandlingMiddleware handles application errors and converts them to appropriate HTTP responses
func ErrorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Handle errors that occurred during request processing
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			// Check if it's an AppError
			if appErr, ok := domain.IsAppError(err); ok {
				c.JSON(domain.GetHTTPStatus(appErr.Code), appErr)
			} else {
				// Wrap unknown errors as internal server error
				wrappedErr := domain.WrapError(err)
				c.JSON(domain.GetHTTPStatus(wrappedErr.Code), wrappedErr)
			}
			c.Abort()
		}
	}
}

// LoggingMiddleware provides structured logging for HTTP requests
func LoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		log.Printf("[%s] %s %s %d %s %s %s\n",
			param.TimeStamp.Format(time.RFC3339),
			param.Method,
			param.Path,
			param.StatusCode,
			param.Latency,
			param.ClientIP,
			param.ErrorMessage,
		)
		return ""
	})
}

// RecoveryMiddleware recovers from panics and converts them to internal server errors
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		log.Printf("Panic recovered: %v", recovered)

		err := domain.ErrInternalServer.WithDetails("サーバーで予期しないエラーが発生しました")
		c.JSON(domain.GetHTTPStatus(err.Code), err)
		c.Abort()
	})
}

// CORSMiddleware handles Cross-Origin Resource Sharing
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		c.Header("Access-Control-Expose-Headers", "Content-Length")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

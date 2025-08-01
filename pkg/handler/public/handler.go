package public

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
	"multi-api-server/internal/usecase"
)

// PublicHandlerSet defines the interface for public API handlers
type PublicHandlerSet interface {
	RegisterRoutes(router *gin.Engine)
	GetUsers() gin.HandlerFunc
	GetPublicInfo() gin.HandlerFunc
	HealthCheck() gin.HandlerFunc
}

// publicHandler implements the PublicHandlerSet interface
type publicHandler struct {
	userUsecase   usecase.UserUsecase
	systemUsecase usecase.SystemUsecase
}

// NewPublicHandler creates a new PublicHandlerSet instance
func NewPublicHandler(userUsecase usecase.UserUsecase, systemUsecase usecase.SystemUsecase) PublicHandlerSet {
	return &publicHandler{
		userUsecase:   userUsecase,
		systemUsecase: systemUsecase,
	}
}

// RegisterRoutes registers all public API routes
func (h *publicHandler) RegisterRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")
	{
		v1.GET("/users", h.GetUsers())
		v1.GET("/info", h.GetPublicInfo())
		v1.GET("/health", h.HealthCheck())
	}
}

// GetUsers retrieves public user list
func (h *publicHandler) GetUsers() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Parse query parameters for filtering
		filters := repository.UserFilters{}

		// Parse limit parameter
		if limitStr := c.Query("limit"); limitStr != "" {
			if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
				filters.Limit = &limit
			}
		}

		// Parse offset parameter
		if offsetStr := c.Query("offset"); offsetStr != "" {
			if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
				filters.Offset = &offset
			}
		}

		// Parse sort_by parameter
		if sortBy := c.Query("sort_by"); sortBy != "" {
			filters.SortBy = sortBy
		}

		// Parse sort_order parameter
		if sortOrder := c.Query("sort_order"); sortOrder != "" {
			filters.SortOrder = sortOrder
		}

		// Parse role parameter (only allow public role for public API)
		if roleStr := c.Query("role"); roleStr != "" {
			if roleStr == string(domain.RolePublic) {
				role := domain.RolePublic
				filters.Role = &role
			}
		}

		// Get users from usecase
		users, err := h.userUsecase.GetAllUsers(c.Request.Context(), filters)
		if err != nil {
			h.handleError(c, err)
			return
		}

		// Filter out sensitive information for public API
		publicUsers := make([]map[string]interface{}, 0, len(users))
		for _, user := range users {
			// Only include public users and limited information
			if user.Role == domain.RolePublic {
				publicUser := map[string]interface{}{
					"id":         user.ID,
					"name":       user.Name,
					"created_at": user.CreatedAt,
				}
				publicUsers = append(publicUsers, publicUser)
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"users": publicUsers,
			"count": len(publicUsers),
		})
	}
}

// GetPublicInfo retrieves public service information
func (h *publicHandler) GetPublicInfo() gin.HandlerFunc {
	return func(c *gin.Context) {
		info, err := h.systemUsecase.GetPublicInfo(c.Request.Context())
		if err != nil {
			h.handleError(c, err)
			return
		}

		c.JSON(http.StatusOK, info)
	}
}

// HealthCheck provides health check endpoint
func (h *publicHandler) HealthCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "multi-api-server",
			"version": "1.0.0",
			"timestamp": gin.H{
				"unix": c.Request.Context().Value("timestamp"),
			},
		})
	}
}

// handleError handles errors and returns appropriate HTTP responses
func (h *publicHandler) handleError(c *gin.Context, err error) {
	if appErr, ok := domain.IsAppError(err); ok {
		c.JSON(domain.GetHTTPStatus(appErr.Code), appErr)
		return
	}

	// For unknown errors, return internal server error
	c.JSON(http.StatusInternalServerError, domain.ErrInternalServer)
}

package admin

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/repository"
	"multi-api-server/internal/usecase"
)

// AdminHandlerSet defines the interface for admin API handlers
type AdminHandlerSet interface {
	RegisterRoutes(router *gin.Engine)
	GetAllUsers() gin.HandlerFunc
	DeleteUser() gin.HandlerFunc
	GetSystemStats() gin.HandlerFunc
	MaintenanceMode() gin.HandlerFunc
}

// adminHandler implements the AdminHandlerSet interface
type adminHandler struct {
	userUsecase   usecase.UserUsecase
	systemUsecase usecase.SystemUsecase
}

// NewAdminHandler creates a new AdminHandlerSet instance
func NewAdminHandler(userUsecase usecase.UserUsecase, systemUsecase usecase.SystemUsecase) AdminHandlerSet {
	return &adminHandler{
		userUsecase:   userUsecase,
		systemUsecase: systemUsecase,
	}
}

// RegisterRoutes registers all admin API routes
func (h *adminHandler) RegisterRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")
	{
		v1.GET("/users", h.GetAllUsers())
		v1.DELETE("/users/:id", h.DeleteUser())
		v1.GET("/stats", h.GetSystemStats())
		v1.POST("/maintenance", h.MaintenanceMode())
	}
}

// GetAllUsers retrieves all users with admin privileges
func (h *adminHandler) GetAllUsers() gin.HandlerFunc {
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

		// Parse role parameter (admin can see all roles)
		if roleStr := c.Query("role"); roleStr != "" {
			role := domain.UserRole(roleStr)
			if role.IsValid() {
				filters.Role = &role
			}
		}

		// Get users from usecase
		users, err := h.userUsecase.GetAllUsers(c.Request.Context(), filters)
		if err != nil {
			h.handleError(c, err)
			return
		}

		// Return all user information (admin has full access)
		adminUsers := make([]map[string]interface{}, 0, len(users))
		for _, user := range users {
			adminUser := map[string]interface{}{
				"id":         user.ID,
				"name":       user.Name,
				"email":      user.Email,
				"role":       user.Role,
				"created_at": user.CreatedAt,
				"updated_at": user.UpdatedAt,
			}
			adminUsers = append(adminUsers, adminUser)
		}

		// Get total count for pagination
		totalCount, err := h.userUsecase.GetUserCount(c.Request.Context())
		if err != nil {
			// If count fails, still return users but without total count
			totalCount = -1
		}

		response := gin.H{
			"users": adminUsers,
			"count": len(adminUsers),
		}

		if totalCount >= 0 {
			response["total_count"] = totalCount
		}

		c.JSON(http.StatusOK, response)
	}
}

// DeleteUser deletes a user by ID (admin only)
func (h *adminHandler) DeleteUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, domain.ErrInvalidInput.WithDetails("user ID is required"))
			return
		}

		// Get admin user ID from context
		adminUserID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("admin user ID not found in context"))
			return
		}

		adminUserIDStr, ok := adminUserID.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("invalid admin user ID in context"))
			return
		}

		// Prevent admin from deleting themselves
		if userID == adminUserIDStr {
			c.JSON(http.StatusBadRequest, domain.ErrInvalidInput.WithDetails("cannot delete your own account"))
			return
		}

		// Get user to be deleted for audit logging
		userToDelete, err := h.userUsecase.GetUser(c.Request.Context(), userID)
		if err != nil {
			h.handleError(c, err)
			return
		}

		// Delete user through usecase
		if err := h.userUsecase.DeleteUser(c.Request.Context(), userID); err != nil {
			h.handleError(c, err)
			return
		}

		// Return success response with deleted user info
		c.JSON(http.StatusOK, gin.H{
			"message": "ユーザーが正常に削除されました",
			"deleted_user": gin.H{
				"id":    userToDelete.ID,
				"name":  userToDelete.Name,
				"email": userToDelete.Email,
				"role":  userToDelete.Role,
			},
			"deleted_by": adminUserIDStr,
		})
	}
}

// GetSystemStats retrieves system statistics (admin only)
func (h *adminHandler) GetSystemStats() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if refresh is requested
		refresh := c.Query("refresh") == "true"

		if refresh {
			// Refresh system stats before retrieving
			if err := h.systemUsecase.RefreshSystemStats(c.Request.Context()); err != nil {
				// Log error but continue to get current stats
				// In production, you might want to log this error
			}
		}

		// Get system stats
		stats, err := h.systemUsecase.GetSystemStats(c.Request.Context())
		if err != nil {
			h.handleError(c, err)
			return
		}

		// Get additional admin-specific statistics
		usersByRole := make(map[string]int)
		for _, role := range []domain.UserRole{domain.RolePublic, domain.RolePrivate, domain.RoleAdmin} {
			users, err := h.userUsecase.GetUsersByRole(c.Request.Context(), role)
			if err == nil {
				usersByRole[string(role)] = len(users)
			}
		}

		// Return comprehensive stats
		response := gin.H{
			"system_stats":  stats,
			"users_by_role": usersByRole,
			"server_info": gin.H{
				"service": "multi-api-server",
				"version": "1.0.0",
				"type":    "admin",
			},
		}

		c.JSON(http.StatusOK, response)
	}
}

// MaintenanceModeRequest represents the request body for maintenance mode
type MaintenanceModeRequest struct {
	Status string `json:"status" binding:"required"`
	Reason string `json:"reason,omitempty"`
}

// MaintenanceMode sets the service maintenance mode (admin only)
func (h *adminHandler) MaintenanceMode() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req MaintenanceModeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, domain.ErrInvalidInput.WithDetails(err.Error()))
			return
		}

		// Validate status
		validStatuses := []string{"active", "maintenance", "inactive"}
		isValidStatus := false
		for _, status := range validStatuses {
			if req.Status == status {
				isValidStatus = true
				break
			}
		}

		if !isValidStatus {
			c.JSON(http.StatusBadRequest, domain.ErrInvalidInput.WithDetails("status must be one of: active, maintenance, inactive"))
			return
		}

		// Get admin user ID from context for audit
		adminUserID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("admin user ID not found in context"))
			return
		}

		adminUserIDStr, ok := adminUserID.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("invalid admin user ID in context"))
			return
		}

		// Update service status
		if err := h.systemUsecase.UpdateServiceStatus(c.Request.Context(), req.Status); err != nil {
			h.handleError(c, err)
			return
		}

		// Return success response
		response := gin.H{
			"message":    "サービスステータスが正常に更新されました",
			"new_status": req.Status,
			"updated_by": adminUserIDStr,
		}

		if req.Reason != "" {
			response["reason"] = req.Reason
		}

		c.JSON(http.StatusOK, response)
	}
}

// handleError handles errors and returns appropriate HTTP responses
func (h *adminHandler) handleError(c *gin.Context, err error) {
	if appErr, ok := domain.IsAppError(err); ok {
		c.JSON(domain.GetHTTPStatus(appErr.Code), appErr)
		return
	}

	// For unknown errors, return internal server error
	c.JSON(http.StatusInternalServerError, domain.ErrInternalServer)
}

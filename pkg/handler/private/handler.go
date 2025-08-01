package private

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"multi-api-server/internal/domain"
	"multi-api-server/internal/usecase"
)

// PrivateHandlerSet defines the interface for private API handlers
type PrivateHandlerSet interface {
	RegisterRoutes(router *gin.Engine)
	CreateUser() gin.HandlerFunc
	UpdateUser() gin.HandlerFunc
	GetPrivateData() gin.HandlerFunc
	GetProfile() gin.HandlerFunc
}

// privateHandler implements the PrivateHandlerSet interface
type privateHandler struct {
	userUsecase   usecase.UserUsecase
	systemUsecase usecase.SystemUsecase
}

// NewPrivateHandler creates a new PrivateHandlerSet instance
func NewPrivateHandler(userUsecase usecase.UserUsecase, systemUsecase usecase.SystemUsecase) PrivateHandlerSet {
	return &privateHandler{
		userUsecase:   userUsecase,
		systemUsecase: systemUsecase,
	}
}

// RegisterRoutes registers all private API routes
func (h *privateHandler) RegisterRoutes(router *gin.Engine) {
	v1 := router.Group("/api/v1")
	{
		v1.POST("/users", h.CreateUser())
		v1.PUT("/users/:id", h.UpdateUser())
		v1.GET("/users/:id/data", h.GetPrivateData())
		v1.GET("/profile", h.GetProfile())
	}
}

// CreateUserRequest represents the request body for creating a user
type CreateUserRequest struct {
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name" binding:"required"`
	Email string          `json:"email" binding:"required,email"`
	Role  domain.UserRole `json:"role,omitempty"`
}

// CreateUser creates a new user
func (h *privateHandler) CreateUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, domain.ErrInvalidInput.WithDetails(err.Error()))
			return
		}

		// Create user entity
		user := &domain.User{
			ID:    req.ID,
			Name:  req.Name,
			Email: req.Email,
			Role:  req.Role,
		}

		// Set default role if not provided
		if user.Role == "" {
			user.Role = domain.RolePrivate
		}

		// Generate ID if not provided
		if user.ID == "" {
			user.ID = h.generateUserID()
		}

		// Create user through usecase
		if err := h.userUsecase.CreateUser(c.Request.Context(), user); err != nil {
			h.handleError(c, err)
			return
		}

		// Return created user (without sensitive information)
		c.JSON(http.StatusCreated, gin.H{
			"id":         user.ID,
			"name":       user.Name,
			"email":      user.Email,
			"role":       user.Role,
			"created_at": user.CreatedAt,
			"updated_at": user.UpdatedAt,
		})
	}
}

// UpdateUserRequest represents the request body for updating a user
type UpdateUserRequest struct {
	Name  string          `json:"name,omitempty"`
	Email string          `json:"email,omitempty"`
	Role  domain.UserRole `json:"role,omitempty"`
}

// UpdateUser updates an existing user
func (h *privateHandler) UpdateUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, domain.ErrInvalidInput.WithDetails("user ID is required"))
			return
		}

		var req UpdateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, domain.ErrInvalidInput.WithDetails(err.Error()))
			return
		}

		// Get existing user
		existingUser, err := h.userUsecase.GetUser(c.Request.Context(), userID)
		if err != nil {
			h.handleError(c, err)
			return
		}

		// Update user fields
		updatedUser := &domain.User{
			ID:        existingUser.ID,
			Name:      existingUser.Name,
			Email:     existingUser.Email,
			Role:      existingUser.Role,
			CreatedAt: existingUser.CreatedAt,
			UpdatedAt: existingUser.UpdatedAt,
		}

		if req.Name != "" {
			updatedUser.Name = req.Name
		}
		if req.Email != "" {
			updatedUser.Email = req.Email
		}
		if req.Role != "" {
			updatedUser.Role = req.Role
		}

		// Update user through usecase
		if err := h.userUsecase.UpdateUser(c.Request.Context(), userID, updatedUser); err != nil {
			h.handleError(c, err)
			return
		}

		// Return updated user
		c.JSON(http.StatusOK, gin.H{
			"id":         updatedUser.ID,
			"name":       updatedUser.Name,
			"email":      updatedUser.Email,
			"role":       updatedUser.Role,
			"created_at": updatedUser.CreatedAt,
			"updated_at": updatedUser.UpdatedAt,
		})
	}
}

// GetPrivateData retrieves private data for a specific user
func (h *privateHandler) GetPrivateData() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Param("id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, domain.ErrInvalidInput.WithDetails("user ID is required"))
			return
		}

		// Get private data through usecase
		privateData, err := h.systemUsecase.GetPrivateData(c.Request.Context(), userID)
		if err != nil {
			h.handleError(c, err)
			return
		}

		c.JSON(http.StatusOK, privateData)
	}
}

// GetProfile retrieves the current user's profile
func (h *privateHandler) GetProfile() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from context (set by authentication middleware)
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("user ID not found in context"))
			return
		}

		userIDStr, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, domain.ErrUnauthorized.WithDetails("invalid user ID in context"))
			return
		}

		// Get user profile
		user, err := h.userUsecase.GetUser(c.Request.Context(), userIDStr)
		if err != nil {
			h.handleError(c, err)
			return
		}

		// Get private data
		privateData, err := h.systemUsecase.GetPrivateData(c.Request.Context(), userIDStr)
		if err != nil {
			// If private data doesn't exist, still return user profile
			if appErr, ok := domain.IsAppError(err); ok && appErr.Code != "USER_NOT_FOUND" {
				privateData = nil
			} else {
				h.handleError(c, err)
				return
			}
		}

		// Return profile with private data
		profile := gin.H{
			"user": gin.H{
				"id":         user.ID,
				"name":       user.Name,
				"email":      user.Email,
				"role":       user.Role,
				"created_at": user.CreatedAt,
				"updated_at": user.UpdatedAt,
			},
		}

		if privateData != nil {
			profile["private_data"] = privateData
		}

		c.JSON(http.StatusOK, profile)
	}
}

// generateUserID generates a unique user ID
func (h *privateHandler) generateUserID() string {
	// Simple implementation - in production, use UUID or similar
	return "user_" + h.generateRandomString(8)
}

// generateRandomString generates a random string of specified length
func (h *privateHandler) generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[i%len(charset)]
	}
	return string(result)
}

// handleError handles errors and returns appropriate HTTP responses
func (h *privateHandler) handleError(c *gin.Context, err error) {
	if appErr, ok := domain.IsAppError(err); ok {
		c.JSON(domain.GetHTTPStatus(appErr.Code), appErr)
		return
	}

	// For unknown errors, return internal server error
	c.JSON(http.StatusInternalServerError, domain.ErrInternalServer)
}

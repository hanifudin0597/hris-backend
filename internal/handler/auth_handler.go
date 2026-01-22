package handler

import (
	"hris-backend/internal/middleware"
	"hris-backend/internal/service"
	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication HTTP requests
type AuthHandler struct {
	service *service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

// LoginRequest represents login request body
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	result, err := h.service.Login(c.Request.Context(), &service.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Login successful", gin.H{
		"user": gin.H{
			"id":       result.User.ID,
			"uuid":     result.User.UUID,
			"email":    result.User.Email,
			"role":     result.User.Role,
			"employee": result.User.Employee,
		},
		"tokens": result.TokenPair,
	})
}

// RegisterRequest represents registration request body
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Role     string `json:"role" validate:"required,oneof=admin hr manager employee"`
}

// Register handles user registration (admin only)
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	user, err := h.service.Register(c.Request.Context(), &service.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	utils.CreatedResponse(c, "User registered successfully", gin.H{
		"id":    user.ID,
		"uuid":  user.UUID,
		"email": user.Email,
		"role":  user.Role,
	})
}

// RefreshTokenRequest represents refresh token request body
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if errs := utils.BindAndValidate(c, &req); len(errs) > 0 {
		utils.ValidationErrorResponse(c, errs)
		return
	}

	tokenPair, err := h.service.RefreshToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "Token refreshed successfully", tokenPair)
}

// Logout handles user logout
func (h *AuthHandler) Logout(c *gin.Context) {
	// For now, just return success
	// In production, you might want to blacklist the token
	utils.SuccessResponse(c, "Logged out successfully", nil)
}

// GetMe returns current user info
func (h *AuthHandler) GetMe(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		utils.UnauthorizedResponse(c, "User not found")
		return
	}

	user, err := h.service.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}

	utils.SuccessResponse(c, "User retrieved successfully", gin.H{
		"id":       user.ID,
		"uuid":     user.UUID,
		"email":    user.Email,
		"role":     user.Role,
		"employee": user.Employee,
	})
}

package middleware

import (
	"strings"

	"hris-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware creates a JWT authentication middleware
func AuthMiddleware(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.UnauthorizedResponse(c, "Authorization header is required")
			c.Abort()
			return
		}

		// Check Bearer prefix
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			utils.UnauthorizedResponse(c, "Invalid authorization header format")
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validate access token
		claims, err := jwtManager.ValidateAccessToken(tokenString)
		if err != nil {
			utils.UnauthorizedResponse(c, "Invalid or expired token")
			c.Abort()
			return
		}

		// Set user info in context (int64 UserID, string UserUUID)
		c.Set("userID", claims.UserID)
		c.Set("userUUID", claims.UserUUID)
		c.Set("userEmail", claims.Email)
		c.Set("userRole", claims.Role)

		c.Next()
	}
}

// RoleMiddleware creates a role-based authorization middleware
func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("userRole")
		if !exists {
			utils.UnauthorizedResponse(c, "User role not found")
			c.Abort()
			return
		}

		role := userRole.(string)
		allowed := false
		for _, allowedRole := range allowedRoles {
			if role == allowedRole {
				allowed = true
				break
			}
		}

		if !allowed {
			utils.ForbiddenResponse(c, "Access denied: insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// AdminOnly middleware allows only admin users
func AdminOnly() gin.HandlerFunc {
	return RoleMiddleware("admin")
}

// HROrAdmin middleware allows HR and admin users
func HROrAdmin() gin.HandlerFunc {
	return RoleMiddleware("admin", "hr")
}

// ManagerOrAbove middleware allows manager, HR, and admin users
func ManagerOrAbove() gin.HandlerFunc {
	return RoleMiddleware("admin", "hr", "manager")
}

// GetUserID retrieves the user ID (int64) from the context
func GetUserID(c *gin.Context) int64 {
	userID, exists := c.Get("userID")
	if !exists {
		return 0
	}
	return userID.(int64)
}

// GetUserUUID retrieves the user UUID from the context
func GetUserUUID(c *gin.Context) string {
	userUUID, exists := c.Get("userUUID")
	if !exists {
		return ""
	}
	return userUUID.(string)
}

// GetUserEmail retrieves the user email from the context
func GetUserEmail(c *gin.Context) string {
	email, exists := c.Get("userEmail")
	if !exists {
		return ""
	}
	return email.(string)
}

// GetUserRole retrieves the user role from the context
func GetUserRole(c *gin.Context) string {
	role, exists := c.Get("userRole")
	if !exists {
		return ""
	}
	return role.(string)
}

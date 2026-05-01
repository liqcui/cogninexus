package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// JWTValidator defines the interface for JWT validation
type JWTValidator interface {
	ValidateToken(token string) (map[string]interface{}, error)
}

// AuthMiddleware creates a JWT authentication middleware
func AuthMiddleware(validator JWTValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			respondWithError(c, errors.Unauthorized("missing authorization header"))
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>" format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			respondWithError(c, errors.Unauthorized("invalid authorization header format"))
			c.Abort()
			return
		}

		token := parts[1]

		// Validate token
		claims, err := validator.ValidateToken(token)
		if err != nil {
			logger.Warn("Token validation failed",
				zap.String("error", err.Error()),
				zap.String("ip", c.ClientIP()),
			)
			respondWithError(c, errors.Unauthorized("invalid or expired token"))
			c.Abort()
			return
		}

		// Store claims in context
		c.Set("user_id", claims["user_id"])
		c.Set("tenant_id", claims["tenant_id"])
		c.Set("username", claims["username"])
		c.Set("roles", claims["roles"])

		c.Next()
	}
}

// RequireRole creates a middleware that requires specific roles
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles, exists := c.Get("roles")
		if !exists {
			respondWithError(c, errors.Forbidden("no roles found"))
			c.Abort()
			return
		}

		userRolesList, ok := userRoles.([]string)
		if !ok {
			respondWithError(c, errors.Internal("invalid roles format", nil))
			c.Abort()
			return
		}

		// Check if user has any of the required roles
		hasRole := false
		for _, requiredRole := range roles {
			for _, userRole := range userRolesList {
				if userRole == requiredRole {
					hasRole = true
					break
				}
			}
			if hasRole {
				break
			}
		}

		if !hasRole {
			respondWithError(c, errors.Forbidden("insufficient permissions"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireTenant creates a middleware that validates tenant access
func RequireTenant() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, exists := c.Get("tenant_id")
		if !exists || tenantID == "" {
			respondWithError(c, errors.Forbidden("no tenant access"))
			c.Abort()
			return
		}

		// Extract tenant_id from URL parameter if present
		urlTenantID := c.Param("tenant_id")
		if urlTenantID != "" && urlTenantID != tenantID {
			respondWithError(c, errors.Forbidden("tenant access denied"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// respondWithError sends an error response
func respondWithError(c *gin.Context, err *errors.AppError) {
	c.JSON(err.HTTPStatus, gin.H{
		"error": gin.H{
			"code":    err.Code,
			"message": err.Message,
			"details": err.Details,
		},
	})
}

package api

import "github.com/gin-gonic/gin"

// GetTenantID extracts tenant ID from Gin context
// Returns default UUID if not found (for development mode)
func GetTenantID(c *gin.Context) string {
	tenantID := c.GetString("tenant_id")
	if tenantID == "" {
		// Default tenant UUID for development mode
		return "00000000-0000-0000-0000-000000000001"
	}
	return tenantID
}

// GetUserID extracts user ID from Gin context
// Returns default UUID if not found (for development mode)
func GetUserID(c *gin.Context) string {
	userID := c.GetString("user_id")
	if userID == "" {
		// Default user UUID for development mode
		return "10000000-0000-0000-0000-000000000001"
	}
	return userID
}

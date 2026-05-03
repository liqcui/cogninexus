package v2

import (
	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/internal/auth"
)

// AuthHandler handles authentication endpoints for v2 API
type AuthHandler struct {
	authHandler *auth.Handler
}

// NewAuthHandler creates a new v2 auth handler
func NewAuthHandler(authHandler *auth.Handler) *AuthHandler {
	return &AuthHandler{
		authHandler: authHandler,
	}
}

// Login handles user login
// POST /api/v2/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	h.authHandler.Login(c)
}

// Register handles user registration
// POST /api/v2/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	h.authHandler.Register(c)
}

// RefreshToken handles token refresh
// POST /api/v2/auth/refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	h.authHandler.RefreshToken(c)
}

// Logout handles user logout
// POST /api/v2/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	h.authHandler.Logout(c)
}

// GetMe returns current user information
// GET /api/v2/auth/me
func (h *AuthHandler) GetMe(c *gin.Context) {
	h.authHandler.GetMe(c)
}

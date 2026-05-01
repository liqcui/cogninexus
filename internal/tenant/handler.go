package tenant

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for tenant management
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new tenant handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "tenant-handler")),
	}
}

// RegisterRoutes registers tenant routes
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	// Tenant management endpoints
	tenants := r.Group("/tenants")
	{
		tenants.POST("", h.CreateTenant)
		tenants.GET("", h.ListTenants)
		tenants.GET("/:id", h.GetTenant)
		tenants.PATCH("/:id", h.UpdateTenant)
		tenants.GET("/:id/statistics", h.GetTenantStatistics)
	}

	// User management endpoints
	users := r.Group("/users")
	{
		users.POST("", h.CreateUser)
		users.GET("", h.ListUsers)
		users.GET("/:id", h.GetUser)
		users.PATCH("/:id", h.UpdateUser)
		users.DELETE("/:id", h.DeleteUser)
	}

	// Role management endpoints
	roles := r.Group("/roles")
	{
		roles.POST("", h.CreateRole)
		roles.GET("", h.ListRoles)
		roles.GET("/:id", h.GetRole)
		roles.PATCH("/:id", h.UpdateRole)
		roles.DELETE("/:id", h.DeleteRole)
	}

	// Invitation endpoints
	invitations := r.Group("/invitations")
	{
		invitations.POST("", h.InviteUser)
		invitations.POST("/accept", h.AcceptInvitation)
	}
}

// CreateTenant handles tenant creation
func (h *Handler) CreateTenant(c *gin.Context) {
	var req CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenant, err := h.service.CreateTenant(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to create tenant",
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create tenant"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"tenant":  tenant,
		"message": "Tenant created successfully",
	})
}

// GetTenant handles retrieving a tenant
func (h *Handler) GetTenant(c *gin.Context) {
	id := c.Param("id")

	tenant, err := h.service.GetTenant(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get tenant",
			zap.String("tenant_id", id),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Tenant not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tenant": tenant})
}

// UpdateTenant handles tenant updates
func (h *Handler) UpdateTenant(c *gin.Context) {
	id := c.Param("id")

	var req UpdateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenant, err := h.service.UpdateTenant(c.Request.Context(), id, &req)
	if err != nil {
		h.logger.Error("Failed to update tenant",
			zap.String("tenant_id", id),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update tenant"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tenant":  tenant,
		"message": "Tenant updated successfully",
	})
}

// ListTenants handles listing tenants
func (h *Handler) ListTenants(c *gin.Context) {
	var req ListTenantsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenants, total, err := h.service.ListTenants(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to list tenants",
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list tenants"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tenants": tenants,
		"total":   total,
		"limit":   req.Limit,
		"offset":  req.Offset,
	})
}

// GetTenantStatistics handles retrieving tenant statistics
func (h *Handler) GetTenantStatistics(c *gin.Context) {
	id := c.Param("id")

	stats, err := h.service.GetTenantStatistics(c.Request.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get tenant statistics",
			zap.String("tenant_id", id),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// CreateUser handles user creation
func (h *Handler) CreateUser(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.CreateUser(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to create user",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"user":    user,
		"message": "User created successfully",
	})
}

// GetUser handles retrieving a user
func (h *Handler) GetUser(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.Param("id")

	user, err := h.service.GetUser(c.Request.Context(), tenantID, userID)
	if err != nil {
		h.logger.Error("Failed to get user",
			zap.String("tenant_id", tenantID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// UpdateUser handles user updates
func (h *Handler) UpdateUser(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.Param("id")

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.UpdateUser(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to update user",
			zap.String("tenant_id", tenantID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user":    user,
		"message": "User updated successfully",
	})
}

// DeleteUser handles user deletion
func (h *Handler) DeleteUser(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.Param("id")

	err := h.service.DeleteUser(c.Request.Context(), tenantID, userID)
	if err != nil {
		h.logger.Error("Failed to delete user",
			zap.String("tenant_id", tenantID),
			zap.String("user_id", userID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
	})
}

// ListUsers handles listing users
func (h *Handler) ListUsers(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	users, total, err := h.service.ListUsers(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list users",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list users"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users":  users,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// CreateRole handles role creation
func (h *Handler) CreateRole(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role, err := h.service.CreateRole(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to create role",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create role"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"role":    role,
		"message": "Role created successfully",
	})
}

// GetRole handles retrieving a role
func (h *Handler) GetRole(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	roleID := c.Param("id")

	role, err := h.service.GetRole(c.Request.Context(), tenantID, roleID)
	if err != nil {
		h.logger.Error("Failed to get role",
			zap.String("tenant_id", tenantID),
			zap.String("role_id", roleID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"role": role})
}

// UpdateRole handles role updates
func (h *Handler) UpdateRole(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	roleID := c.Param("id")

	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role, err := h.service.UpdateRole(c.Request.Context(), tenantID, roleID, &req)
	if err != nil {
		h.logger.Error("Failed to update role",
			zap.String("tenant_id", tenantID),
			zap.String("role_id", roleID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update role"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"role":    role,
		"message": "Role updated successfully",
	})
}

// DeleteRole handles role deletion
func (h *Handler) DeleteRole(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	roleID := c.Param("id")

	err := h.service.DeleteRole(c.Request.Context(), tenantID, roleID)
	if err != nil {
		h.logger.Error("Failed to delete role",
			zap.String("tenant_id", tenantID),
			zap.String("role_id", roleID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete role"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Role deleted successfully",
	})
}

// ListRoles handles listing roles
func (h *Handler) ListRoles(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListRolesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	roles, total, err := h.service.ListRoles(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list roles",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list roles"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"roles":  roles,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// InviteUser handles user invitation
func (h *Handler) InviteUser(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	invitedBy := c.GetString("user_id")

	var req InviteUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	invitation, err := h.service.InviteUser(c.Request.Context(), tenantID, invitedBy, &req)
	if err != nil {
		h.logger.Error("Failed to invite user",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to invite user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"invitation": invitation,
		"message":    "Invitation sent successfully",
	})
}

// AcceptInvitation handles invitation acceptance
func (h *Handler) AcceptInvitation(c *gin.Context) {
	var req AcceptInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.AcceptInvitation(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to accept invitation",
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to accept invitation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user":    user,
		"message": "Invitation accepted successfully",
	})
}

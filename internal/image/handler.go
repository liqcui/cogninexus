package image

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Handler handles HTTP requests for image management
type Handler struct {
	service *Service
	logger  *zap.Logger
}

// NewHandler creates a new image handler
func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		logger:  logger.Get().With(zap.String("component", "image-handler")),
	}
}

// RegisterRoutes registers image management routes
func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
	// Registry endpoints
	registries := r.Group("/registries")
	{
		registries.POST("", h.CreateRegistry)
		registries.GET("", h.ListRegistries)
		registries.GET("/:id", h.GetRegistry)
		registries.PATCH("/:id", h.UpdateRegistry)
		registries.DELETE("/:id", h.DeleteRegistry)
	}

	// Image endpoints
	images := r.Group("/images")
	{
		images.POST("", h.CreateImage)
		images.GET("", h.ListImages)
		images.GET("/:id", h.GetImage)
		images.DELETE("/:id", h.DeleteImage)
		images.POST("/:id/scan", h.ScanImage)
	}

	// Template endpoints
	templates := r.Group("/templates")
	{
		templates.POST("", h.CreateTemplate)
		templates.GET("", h.ListTemplates)
	}

	// Build endpoints
	builds := r.Group("/builds")
	{
		builds.POST("", h.CreateBuild)
	}

	// Statistics endpoint
	r.GET("/statistics", h.GetStatistics)
}

// CreateRegistry handles registry creation
func (h *Handler) CreateRegistry(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req CreateRegistryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	registry, err := h.service.CreateRegistry(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to create registry",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create registry"})
		return
	}

	// Don't expose password
	registry.Password = ""

	c.JSON(http.StatusCreated, gin.H{
		"registry": registry,
		"message":  "Registry created successfully",
	})
}

// ListRegistries handles listing registries
func (h *Handler) ListRegistries(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListRegistriesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	registries, total, err := h.service.ListRegistries(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list registries",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list registries"})
		return
	}

	// Don't expose passwords
	for _, registry := range registries {
		registry.Password = ""
	}

	c.JSON(http.StatusOK, gin.H{
		"registries": registries,
		"total":      total,
		"limit":      req.Limit,
		"offset":     req.Offset,
	})
}

// GetRegistry handles getting a registry by ID
func (h *Handler) GetRegistry(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	registryID := c.Param("id")

	registry, err := h.service.GetRegistry(c.Request.Context(), registryID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get registry",
			zap.String("registry_id", registryID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Registry not found"})
		return
	}

	// Don't expose password
	registry.Password = ""

	c.JSON(http.StatusOK, gin.H{
		"registry": registry,
	})
}

// UpdateRegistry handles updating a registry
func (h *Handler) UpdateRegistry(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	registryID := c.Param("id")

	var req UpdateRegistryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdateRegistry(c.Request.Context(), registryID, tenantID, &req); err != nil {
		h.logger.Error("Failed to update registry",
			zap.String("registry_id", registryID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update registry"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Registry updated successfully",
	})
}

// DeleteRegistry handles registry deletion
func (h *Handler) DeleteRegistry(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	registryID := c.Param("id")

	if err := h.service.DeleteRegistry(c.Request.Context(), registryID, tenantID); err != nil {
		h.logger.Error("Failed to delete registry",
			zap.String("registry_id", registryID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete registry"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Registry deleted successfully",
	})
}

// CreateImage handles image registration
func (h *Handler) CreateImage(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req CreateImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	image, err := h.service.CreateImage(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to register image",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register image"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"image":   image,
		"message": "Image registered successfully",
	})
}

// ListImages handles listing images
func (h *Handler) ListImages(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListImagesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	images, total, err := h.service.ListImages(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list images",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list images"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"images": images,
		"total":  total,
		"limit":  req.Limit,
		"offset": req.Offset,
	})
}

// GetImage handles getting an image by ID
func (h *Handler) GetImage(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	imageID := c.Param("id")

	image, err := h.service.GetImage(c.Request.Context(), imageID, tenantID)
	if err != nil {
		h.logger.Error("Failed to get image",
			zap.String("image_id", imageID),
			zap.Error(err),
		)
		c.JSON(http.StatusNotFound, gin.H{"error": "Image not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"image": image,
	})
}

// DeleteImage handles image deletion
func (h *Handler) DeleteImage(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	imageID := c.Param("id")

	if err := h.service.DeleteImage(c.Request.Context(), imageID, tenantID); err != nil {
		h.logger.Error("Failed to delete image",
			zap.String("image_id", imageID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete image"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Image deleted successfully",
	})
}

// ScanImage handles image scanning
func (h *Handler) ScanImage(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	imageID := c.Param("id")

	if err := h.service.ScanImage(c.Request.Context(), imageID, tenantID); err != nil {
		h.logger.Error("Failed to scan image",
			zap.String("image_id", imageID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan image"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "Image scan initiated",
	})
}

// CreateTemplate handles template creation
func (h *Handler) CreateTemplate(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	template, err := h.service.CreateTemplate(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to create template",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create template"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"template": template,
		"message":  "Template created successfully",
	})
}

// ListTemplates handles listing templates
func (h *Handler) ListTemplates(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	var req ListTemplatesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	templates, total, err := h.service.ListTemplates(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to list templates",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list templates"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"templates": templates,
		"total":     total,
		"limit":     req.Limit,
		"offset":    req.Offset,
	})
}

// CreateBuild handles build creation
func (h *Handler) CreateBuild(c *gin.Context) {
	tenantID := c.GetString("tenant_id")
	userID := c.GetString("user_id")

	var req CreateBuildRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	build, err := h.service.CreateBuild(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.logger.Error("Failed to create build",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create build"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"build":   build,
		"message": "Build created successfully",
	})
}

// GetStatistics handles getting image statistics
func (h *Handler) GetStatistics(c *gin.Context) {
	tenantID := c.GetString("tenant_id")

	stats, err := h.service.GetStatistics(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get statistics",
			zap.String("tenant_id", tenantID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

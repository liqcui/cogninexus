package image

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Service handles image management business logic
type Service struct {
	repo   *Repository
	logger *zap.Logger
}

// NewService creates a new image service
func NewService(db *sql.DB) *Service {
	return &Service{
		repo:   NewRepository(db),
		logger: logger.Get().With(zap.String("component", "image-service")),
	}
}

// CreateRegistry creates a new registry
func (s *Service) CreateRegistry(ctx context.Context, tenantID string, req *CreateRegistryRequest) (*Registry, error) {
	s.logger.Info("Creating registry",
		zap.String("tenant_id", tenantID),
		zap.String("name", req.Name),
		zap.String("type", string(req.Type)),
	)

	configJSON, _ := json.Marshal(req.Config)

	registry := &Registry{
		TenantID:    tenantID,
		Name:        req.Name,
		Type:        req.Type,
		Endpoint:    req.Endpoint,
		Username:    req.Username,
		Password:    req.Password,
		IsDefault:   req.IsDefault,
		IsPublic:    req.IsPublic,
		Description: req.Description,
		Config:      string(configJSON),
	}

	if err := s.repo.CreateRegistry(ctx, registry); err != nil {
		return nil, fmt.Errorf("failed to create registry: %w", err)
	}

	return registry, nil
}

// GetRegistry retrieves a registry
func (s *Service) GetRegistry(ctx context.Context, id, tenantID string) (*Registry, error) {
	return s.repo.GetRegistry(ctx, id, tenantID)
}

// ListRegistries lists registries
func (s *Service) ListRegistries(ctx context.Context, tenantID string, req *ListRegistriesRequest) ([]*Registry, int, error) {
	return s.repo.ListRegistries(ctx, tenantID, req)
}

// UpdateRegistry updates a registry
func (s *Service) UpdateRegistry(ctx context.Context, id, tenantID string, req *UpdateRegistryRequest) error {
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Endpoint != "" {
		updates["endpoint"] = req.Endpoint
	}
	if req.Username != "" {
		updates["username"] = req.Username
	}
	if req.Password != "" {
		updates["password"] = req.Password
	}
	updates["is_default"] = req.IsDefault
	updates["is_public"] = req.IsPublic
	if req.Description != "" {
		updates["description"] = req.Description
	}

	return s.repo.UpdateRegistry(ctx, id, tenantID, updates)
}

// DeleteRegistry deletes a registry
func (s *Service) DeleteRegistry(ctx context.Context, id, tenantID string) error {
	return s.repo.DeleteRegistry(ctx, id, tenantID)
}

// CreateImage creates a new image record
func (s *Service) CreateImage(ctx context.Context, tenantID string, req *CreateImageRequest) (*Image, error) {
	s.logger.Info("Registering image",
		zap.String("tenant_id", tenantID),
		zap.String("repository", req.Repository),
		zap.String("tag", req.Tag),
	)

	image := &Image{
		TenantID:    tenantID,
		RegistryID:  req.RegistryID,
		Name:        req.Name,
		Repository:  req.Repository,
		Tag:         req.Tag,
		Description: req.Description,
		IsPublic:    req.IsPublic,
	}

	if err := s.repo.CreateImage(ctx, image); err != nil {
		return nil, fmt.Errorf("failed to create image: %w", err)
	}

	return image, nil
}

// GetImage retrieves an image
func (s *Service) GetImage(ctx context.Context, id, tenantID string) (*Image, error) {
	return s.repo.GetImage(ctx, id, tenantID)
}

// ListImages lists images
func (s *Service) ListImages(ctx context.Context, tenantID string, req *ListImagesRequest) ([]*Image, int, error) {
	return s.repo.ListImages(ctx, tenantID, req)
}

// DeleteImage deletes an image
func (s *Service) DeleteImage(ctx context.Context, id, tenantID string) error {
	return s.repo.DeleteImage(ctx, id, tenantID)
}

// CreateTemplate creates a new image template
func (s *Service) CreateTemplate(ctx context.Context, tenantID, userID string, req *CreateTemplateRequest) (*ImageTemplate, error) {
	s.logger.Info("Creating image template",
		zap.String("tenant_id", tenantID),
		zap.String("name", req.Name),
	)

	configJSON, _ := json.Marshal(req.Config)

	template := &ImageTemplate{
		TenantID:    tenantID,
		Name:        req.Name,
		Category:    req.Category,
		Framework:   req.Framework,
		Version:     req.Version,
		Image:       req.Image,
		Description: req.Description,
		Icon:        req.Icon,
		IsPublic:    req.IsPublic,
		GPUSupport:  req.GPUSupport,
		Config:      string(configJSON),
		CreatedBy:   userID,
	}

	if err := s.repo.CreateTemplate(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	return template, nil
}

// ListTemplates lists image templates
func (s *Service) ListTemplates(ctx context.Context, tenantID string, req *ListTemplatesRequest) ([]*ImageTemplate, int, error) {
	return s.repo.ListTemplates(ctx, tenantID, req)
}

// CreateBuild creates a new image build
func (s *Service) CreateBuild(ctx context.Context, tenantID, userID string, req *CreateBuildRequest) (*ImageBuild, error) {
	s.logger.Info("Creating image build",
		zap.String("tenant_id", tenantID),
		zap.String("repository", req.Repository),
		zap.String("tag", req.Tag),
	)

	buildArgsJSON, _ := json.Marshal(req.BuildArgs)

	build := &ImageBuild{
		TenantID:   tenantID,
		UserID:     userID,
		Name:       req.Name,
		RegistryID: req.RegistryID,
		Repository: req.Repository,
		Tag:        req.Tag,
		Dockerfile: req.Dockerfile,
		Context:    req.Context,
		BuildArgs:  string(buildArgsJSON),
	}

	if err := s.repo.CreateBuild(ctx, build); err != nil {
		return nil, fmt.Errorf("failed to create build: %w", err)
	}

	// TODO: Trigger actual build job (Kubernetes Job or Tekton Pipeline)
	s.logger.Info("Build created, queued for processing", zap.String("build_id", build.ID))

	return build, nil
}

// ScanImage initiates an image vulnerability scan
func (s *Service) ScanImage(ctx context.Context, imageID, tenantID string) error {
	s.logger.Info("Scanning image",
		zap.String("image_id", imageID),
		zap.String("tenant_id", tenantID),
	)

	// Update scan status to scanning
	updates := make(map[string]interface{})
	updates["scan_status"] = ScanStatusScanning

	if err := s.repo.UpdateImage(ctx, imageID, tenantID, updates); err != nil {
		return fmt.Errorf("failed to update scan status: %w", err)
	}

	// TODO: Trigger actual scan (Trivy, Clair, etc.)
	s.logger.Info("Scan initiated", zap.String("image_id", imageID))

	return nil
}

// GetStatistics retrieves image statistics
func (s *Service) GetStatistics(ctx context.Context, tenantID string) (*ImageStatistics, error) {
	return s.repo.GetStatistics(ctx, tenantID)
}

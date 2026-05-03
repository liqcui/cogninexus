package atomic_step

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"github.com/liqcui/cogninexus/pkg/workflow/template"
	"go.uber.org/zap"
)

// SyncService synchronizes atomic steps from code registry to database
type SyncService struct {
	atomicRepo repositories.AtomicStepRepository
	logger     *zap.Logger
}

// NewSyncService creates a new sync service
func NewSyncService(atomicRepo repositories.AtomicStepRepository, logger *zap.Logger) *SyncService {
	return &SyncService{
		atomicRepo: atomicRepo,
		logger:     logger,
	}
}

// SyncFromRegistry synchronizes all atomic steps from the global registry to database
func (s *SyncService) SyncFromRegistry(ctx context.Context) error {
	s.logger.Info("Starting atomic step sync from registry")

	categories := []string{"benchmark", "training", "analysis", "data", "stability"}
	syncedCount := 0
	errorCount := 0

	for _, category := range categories {
		steps, err := template.ListAtomicSteps(category)
		if err != nil {
			s.logger.Warn("Failed to list atomic steps for category",
				zap.String("category", category),
				zap.Error(err),
			)
			continue
		}

		s.logger.Info("Syncing atomic steps",
			zap.String("category", category),
			zap.Int("count", len(steps)),
		)

		for _, step := range steps {
			if err := s.syncAtomicStep(ctx, step); err != nil {
				s.logger.Error("Failed to sync atomic step",
					zap.String("step_id", step.ID),
					zap.String("step_name", step.Name),
					zap.Error(err),
				)
				errorCount++
				continue
			}
			syncedCount++
		}
	}

	s.logger.Info("Atomic step sync completed",
		zap.Int("synced", syncedCount),
		zap.Int("errors", errorCount),
	)

	if errorCount > 0 {
		return fmt.Errorf("sync completed with %d errors", errorCount)
	}

	return nil
}

// syncAtomicStep synchronizes a single atomic step to database
func (s *SyncService) syncAtomicStep(ctx context.Context, step *template.AtomicStep) error {
	// Convert container command to JSON (ensure nil becomes null, not empty slice)
	containerCommand, err := json.Marshal(step.Container.Command)
	if err != nil {
		return fmt.Errorf("failed to marshal container command: %w", err)
	}
	if string(containerCommand) == "null" {
		containerCommand = []byte("[]") // Use empty array instead of null for better JSONB compatibility
	}

	// Convert container args to JSON
	containerArgs, err := json.Marshal(step.Container.Args)
	if err != nil {
		return fmt.Errorf("failed to marshal container args: %w", err)
	}
	if string(containerArgs) == "null" {
		containerArgs = []byte("[]")
	}

	// Convert container env to JSON
	containerEnv, err := json.Marshal(step.Container.Env)
	if err != nil {
		return fmt.Errorf("failed to marshal container env: %w", err)
	}
	if string(containerEnv) == "null" {
		containerEnv = []byte("{}")
	}

	// Convert inputs to JSON
	inputs, err := json.Marshal(step.Inputs)
	if err != nil {
		return fmt.Errorf("failed to marshal inputs: %w", err)
	}
	if string(inputs) == "null" {
		inputs = []byte("[]")
	}

	// Convert outputs to JSON
	outputs, err := json.Marshal(step.Outputs)
	if err != nil {
		return fmt.Errorf("failed to marshal outputs: %w", err)
	}
	if string(outputs) == "null" {
		outputs = []byte("[]")
	}

	// Convert resources to JSON
	resources, err := json.Marshal(step.Resources)
	if err != nil {
		return fmt.Errorf("failed to marshal resources: %w", err)
	}
	if string(resources) == "null" {
		resources = []byte("{}")
	}

	// Handle metadata
	metadata := []byte("{}")
	if step.VisualNode != nil {
		metadataMap := map[string]interface{}{
			"author":                    step.Author,
			"estimated_duration_minutes": step.EstimatedDurationMinutes,
		}
		if metadataJSON, err := json.Marshal(metadataMap); err == nil {
			metadata = metadataJSON
		}
	}

	// Handle icon and color
	icon := "⚙️" // Default icon
	color := "#3B82F6" // Default blue color
	if step.VisualNode != nil {
		if step.VisualNode.Icon != "" {
			icon = step.VisualNode.Icon
		}
		if step.VisualNode.Color != "" {
			color = step.VisualNode.Color
		}
	}

	// Create database model
	dbStep := &models.AtomicStep{
		ID:                 step.ID,
		Name:               step.Name,
		DisplayName:        step.DisplayName,
		Description:        step.Description,
		Category:           step.Category,
		Version:            step.Version,
		TenantID:           nil, // Global steps have no tenant
		CreatedBy:          nil, // System-created
		ContainerImage:     step.Container.Image,
		ContainerCommand:   containerCommand,
		ContainerArgs:      containerArgs,
		ContainerEnv:       containerEnv,
		Inputs:             inputs,
		Outputs:            outputs,
		Resources:          resources,
		Icon:               icon,
		Color:              color,
		IsPublic:           true,  // Global steps are public
		IsVerified:         true,  // Global steps are verified
		GPURequired:        step.GPURequired,
		PrivilegedRequired: false, // Default value
		UsageCount:         0,
		Metadata:           metadata,
		Tags:               step.Tags,
	}

	// Upsert to database
	if err := s.atomicRepo.Upsert(ctx, dbStep); err != nil {
		return fmt.Errorf("failed to upsert atomic step: %w", err)
	}

	s.logger.Debug("Synced atomic step",
		zap.String("step_id", step.ID),
		zap.String("step_name", step.Name),
		zap.String("category", step.Category),
	)

	return nil
}

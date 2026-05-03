package template

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
	"github.com/liqcui/cogninexus/pkg/workflow/template"
	"go.uber.org/zap"
)

// SyncService synchronizes workflow templates from code registry to database
type SyncService struct {
	templateRepo repositories.TemplateRepository
	logger       *zap.Logger
}

// NewSyncService creates a new template sync service
func NewSyncService(templateRepo repositories.TemplateRepository, logger *zap.Logger) *SyncService {
	return &SyncService{
		templateRepo: templateRepo,
		logger:       logger,
	}
}

// SyncFromRegistry synchronizes all templates from the global registry to database
func (s *SyncService) SyncFromRegistry(ctx context.Context) error {
	s.logger.Info("Starting template sync from registry")

	categories := []string{"benchmark", "business-test", "stability-test"}
	syncedCount := 0
	errorCount := 0

	for _, category := range categories {
		templates, err := template.GlobalRegistry.List(category)
		if err != nil {
			s.logger.Warn("Failed to list templates for category",
				zap.String("category", category),
				zap.Error(err),
			)
			continue
		}

		s.logger.Info("Syncing templates",
			zap.String("category", category),
			zap.Int("count", len(templates)),
		)

		for _, tmpl := range templates {
			if err := s.syncTemplate(ctx, tmpl); err != nil {
				s.logger.Error("Failed to sync template",
					zap.String("template_id", tmpl.GetMetadata().Name),
					zap.Error(err),
				)
				errorCount++
				continue
			}
			syncedCount++
		}
	}

	s.logger.Info("Template sync completed",
		zap.Int("synced", syncedCount),
		zap.Int("errors", errorCount),
	)

	if errorCount > 0 {
		return fmt.Errorf("sync completed with %d errors", errorCount)
	}

	return nil
}

// syncTemplate synchronizes a single template to database
func (s *SyncService) syncTemplate(ctx context.Context, tmpl template.WorkflowTemplateInterface) error {
	metadata := tmpl.GetMetadata()

	// Generate template YAML/spec
	spec, err := tmpl.Generate(make(map[string]interface{}))
	if err != nil {
		s.logger.Warn("Failed to generate template spec, using empty spec",
			zap.String("template_id", metadata.Name),
			zap.Error(err),
		)
		spec = []byte("{}")  // Use empty JSON object instead of empty slice
	}
	// Ensure spec is valid JSON (PostgreSQL JSONB requires valid JSON)
	if len(spec) == 0 {
		spec = []byte("{}")
	}

	// Extract atomic steps (TODO: parse from spec)
	atomicSteps := s.extractAtomicSteps(tmpl)

	// Create default parameters
	defaultParams := make(map[string]interface{})
	defaultParamsJSON, _ := json.Marshal(defaultParams)

	// Create parameter schema (empty for now)
	parameterSchema := []byte("{}")

	// Create visual config (empty for now)
	visualConfig := []byte("{}")

	// Create metadata
	metadataMap := map[string]interface{}{
		"author":  "CogniNexus Platform",
		"tags":    []string{},
	}
	metadataJSON, _ := json.Marshal(metadataMap)

	// Ensure atomicSteps is not nil
	if atomicSteps == nil {
		atomicSteps = []string{}
	}

	// Create database model
	dbTemplate := &models.WorkflowTemplate{
		ID:                metadata.Name,
		Name:              metadata.Name,
		DisplayName:       metadata.Name,
		Description:       metadata.Description,
		LongDescription:   metadata.Description,
		Category:          metadata.Category,
		Type:              metadata.Type,
		Version:           metadata.Version,
		Spec:              spec,
		DefaultParameters: defaultParamsJSON,
		ParameterSchema:   parameterSchema,
		AtomicSteps:       atomicSteps,
		Icon:              s.getCategoryIcon(metadata.Category),
		Color:             s.getCategoryColor(metadata.Category),
		VisualConfig:      visualConfig,
		IsPublic:          true,  // Global templates are public
		IsVerified:        true,  // Global templates are verified
		IsDeprecated:      false,
		UsageCount:        0,
		Metadata:          metadataJSON,
		Tags:              []string{},
	}

	// Upsert to database
	if err := s.templateRepo.Upsert(ctx, dbTemplate); err != nil {
		return fmt.Errorf("failed to upsert template: %w", err)
	}

	s.logger.Debug("Synced template",
		zap.String("template_id", metadata.Name),
		zap.String("category", metadata.Category),
		zap.Int("atomic_steps", len(atomicSteps)),
	)

	return nil
}

// extractAtomicSteps extracts atomic step IDs from template
// TODO: Implement actual YAML parsing to extract step references
func (s *SyncService) extractAtomicSteps(tmpl template.WorkflowTemplateInterface) []string {
	metadata := tmpl.GetMetadata()

	// For now, infer atomic steps based on category
	// In real implementation, this would parse the spec and extract referenced step IDs
	switch metadata.Category {
	case "benchmark":
		return []string{"gpu-benchmark", "cpu-benchmark", "memory-benchmark"}
	case "business-test":
		return []string{"load-test", "stress-test"}
	case "stability-test":
		return []string{"chaos-test", "reliability-test"}
	default:
		return []string{}
	}
}

// getCategoryIcon returns icon for category
func (s *SyncService) getCategoryIcon(category string) string {
	icons := map[string]string{
		"benchmark":      "⚡",
		"business-test":  "💼",
		"stability-test": "🔒",
		"training":       "🎓",
		"analysis":       "📊",
	}

	if icon, ok := icons[category]; ok {
		return icon
	}
	return "📦"
}

// getCategoryColor returns color for category
func (s *SyncService) getCategoryColor(category string) string {
	colors := map[string]string{
		"benchmark":      "#3b82f6", // blue
		"business-test":  "#10b981", // green
		"stability-test": "#f59e0b", // orange
		"training":       "#8b5cf6", // purple
		"analysis":       "#ec4899", // pink
	}

	if color, ok := colors[category]; ok {
		return color
	}
	return "#6b7280" // gray
}

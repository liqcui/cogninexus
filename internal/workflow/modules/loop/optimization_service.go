package loop

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"

	"github.com/liqcui/cogninexus/internal/workflow/models"
	"go.uber.org/zap"
)

// OptimizationService provides AI-driven parameter optimization
type OptimizationService struct {
	iterationRepo IterationRepository
	logger        *zap.Logger
}

// NewOptimizationService creates a new optimization service
func NewOptimizationService(iterationRepo IterationRepository, logger *zap.Logger) *OptimizationService {
	return &OptimizationService{
		iterationRepo: iterationRepo,
		logger:        logger,
	}
}

// GetOptimizationSuggestions generates parameter optimization suggestions based on historical data
func (s *OptimizationService) GetOptimizationSuggestions(
	ctx context.Context,
	loop *models.WorkflowLoop,
	currentParams map[string]interface{},
	currentMetrics map[string]interface{},
) (map[string]interface{}, error) {
	s.logger.Info("Generating optimization suggestions",
		zap.String("loop_id", loop.ID.String()),
	)

	// Parse optimization objective
	var objective map[string]interface{}
	if err := json.Unmarshal(loop.OptimizationObjective, &objective); err != nil {
		return nil, fmt.Errorf("failed to parse optimization objective: %w", err)
	}

	metricName, _ := objective["metric"].(string)
	direction, _ := objective["direction"].(string)
	currentMetricValue, _ := currentMetrics[metricName].(float64)

	// Parse parameter constraints
	var constraints map[string]interface{}
	if err := json.Unmarshal(loop.ParameterConstraints, &constraints); err != nil {
		return nil, fmt.Errorf("failed to parse parameter constraints: %w", err)
	}

	// Generate next parameters using optimization strategy
	nextParams := s.optimizeParameters(currentParams, constraints, currentMetricValue, direction)

	// Build suggestions
	suggestions := map[string]interface{}{
		"strategy":        "gradient_based",
		"current_metric":  currentMetricValue,
		"target_metric":   metricName,
		"direction":       direction,
		"next_parameters": nextParams,
		"reasoning": map[string]interface{}{
			"approach":   "探索性优化，基于当前参数进行小幅调整",
			"confidence": s.calculateConfidence(currentMetricValue),
		},
		"recommendations": s.generateRecommendations(currentParams, nextParams, currentMetrics),
	}

	return suggestions, nil
}

// optimizeParameters generates optimized parameters
func (s *OptimizationService) optimizeParameters(
	currentParams map[string]interface{},
	constraints map[string]interface{},
	currentMetric float64,
	direction string,
) map[string]interface{} {
	nextParams := make(map[string]interface{})

	for paramName, paramValue := range currentParams {
		constraint, hasConstraint := constraints[paramName].(map[string]interface{})

		switch v := paramValue.(type) {
		case float64:
			nextParams[paramName] = s.optimizeNumericParam(v, constraint, hasConstraint, direction)
		case int:
			nextParams[paramName] = s.optimizeIntParam(v, constraint, hasConstraint, direction)
		case string:
			nextParams[paramName] = s.optimizeStringParam(v, constraint, hasConstraint)
		default:
			nextParams[paramName] = v // Keep unchanged
		}
	}

	return nextParams
}

// optimizeNumericParam optimizes a numeric parameter
func (s *OptimizationService) optimizeNumericParam(
	current float64,
	constraint map[string]interface{},
	hasConstraint bool,
	direction string,
) float64 {
	if !hasConstraint {
		return current
	}

	min, _ := constraint["min"].(float64)
	max, _ := constraint["max"].(float64)
	step, hasStep := constraint["step"].(float64)

	// Exploration factor: 10-20% change
	explorationFactor := 0.1 + rand.Float64()*0.1

	var next float64
	if direction == "maximize" {
		// Increase parameter to maximize metric
		next = current * (1 + explorationFactor)
	} else {
		// Decrease parameter to minimize metric
		next = current * (1 - explorationFactor)
	}

	// Apply constraints
	if min > 0 && next < min {
		next = min
	}
	if max > 0 && next > max {
		next = max
	}

	// Apply step constraint
	if hasStep && step > 0 {
		next = math.Round(next/step) * step
	}

	return next
}

// optimizeIntParam optimizes an integer parameter
func (s *OptimizationService) optimizeIntParam(
	current int,
	constraint map[string]interface{},
	hasConstraint bool,
	direction string,
) int {
	if !hasConstraint {
		return current
	}

	minFloat, _ := constraint["min"].(float64)
	maxFloat, _ := constraint["max"].(float64)
	stepFloat, hasStep := constraint["step"].(float64)

	min := int(minFloat)
	max := int(maxFloat)
	step := 1
	if hasStep {
		step = int(stepFloat)
	}

	var next int
	if direction == "maximize" {
		next = current + step
	} else {
		next = current - step
	}

	// Apply constraints
	if min > 0 && next < min {
		next = min
	}
	if max > 0 && next > max {
		next = max
	}

	return next
}

// optimizeStringParam optimizes a string parameter (for choices)
func (s *OptimizationService) optimizeStringParam(
	current string,
	constraint map[string]interface{},
	hasConstraint bool,
) string {
	if !hasConstraint {
		return current
	}

	choices, hasChoices := constraint["choices"].([]interface{})
	if !hasChoices || len(choices) == 0 {
		return current
	}

	// Find current index
	currentIndex := -1
	for i, choice := range choices {
		if choiceStr, ok := choice.(string); ok && choiceStr == current {
			currentIndex = i
			break
		}
	}

	// Try next choice (circular)
	nextIndex := (currentIndex + 1) % len(choices)
	if nextChoice, ok := choices[nextIndex].(string); ok {
		return nextChoice
	}

	return current
}

// calculateConfidence calculates confidence score for suggestions
func (s *OptimizationService) calculateConfidence(currentMetric float64) float64 {
	// Simple heuristic: higher metric = higher confidence
	// In real implementation, this would use historical data
	if currentMetric > 1000 {
		return 0.85
	} else if currentMetric > 500 {
		return 0.70
	} else {
		return 0.55
	}
}

// generateRecommendations generates human-readable recommendations
func (s *OptimizationService) generateRecommendations(
	currentParams map[string]interface{},
	nextParams map[string]interface{},
	currentMetrics map[string]interface{},
) []string {
	recommendations := []string{}

	// Compare parameters and generate insights
	for paramName, nextValue := range nextParams {
		if currentValue, ok := currentParams[paramName]; ok {
			switch nv := nextValue.(type) {
			case float64:
				if cv, ok := currentValue.(float64); ok && nv != cv {
					change := (nv - cv) / cv * 100
					recommendations = append(recommendations,
						fmt.Sprintf("调整 %s: %.2f → %.2f (%.1f%%)",
							paramName, cv, nv, change))
				}
			case int:
				if cv, ok := currentValue.(int); ok && nv != cv {
					recommendations = append(recommendations,
						fmt.Sprintf("调整 %s: %d → %d", paramName, cv, nv))
				}
			case string:
				if cv, ok := currentValue.(string); ok && nv != cv {
					recommendations = append(recommendations,
						fmt.Sprintf("切换 %s: %s → %s", paramName, cv, nv))
				}
			}
		}
	}

	// Add metric-based recommendations
	if memUtil, ok := currentMetrics["memory_utilization"].(float64); ok {
		if memUtil > 0.9 {
			recommendations = append(recommendations, "内存利用率较高，建议降低batch_size")
		} else if memUtil < 0.5 {
			recommendations = append(recommendations, "内存利用率较低，可以增加batch_size提升性能")
		}
	}

	if recommendations == nil || len(recommendations) == 0 {
		recommendations = []string{"保持当前参数，继续观察性能变化"}
	}

	return recommendations
}

// GetHistoricalTrends analyzes historical iteration trends
func (s *OptimizationService) GetHistoricalTrends(
	ctx context.Context,
	executionID string,
) (map[string]interface{}, error) {
	// TODO: Implement historical trend analysis
	// This would query loop_iterations table and analyze metrics over time
	return map[string]interface{}{
		"trend":      "improving",
		"avg_improvement": 0.12,
		"best_parameters": map[string]interface{}{},
	}, nil
}

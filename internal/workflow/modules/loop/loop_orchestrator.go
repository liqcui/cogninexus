package loop

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/liqcui/cogninexus/internal/workflow/modules/builder"
	"go.uber.org/zap"
)

// Orchestrator orchestrates loop executions with DAG support
type Orchestrator struct {
	db               *sql.DB
	loopRepo         LoopRepository
	executionRepo    ExecutionRepository
	iterationRepo    IterationRepository
	baselineRepo     BaselineRepository
	workflowBuilder  *builder.TemplateWorkflowBuilder
	optimizationSvc  *OptimizationService
	logger           *zap.Logger
}

// NewOrchestrator creates a new loop orchestrator
func NewOrchestrator(
	db *sql.DB,
	loopRepo LoopRepository,
	executionRepo ExecutionRepository,
	iterationRepo IterationRepository,
	baselineRepo BaselineRepository,
	workflowBuilder *builder.TemplateWorkflowBuilder,
	optimizationSvc *OptimizationService,
	logger *zap.Logger,
) *Orchestrator {
	return &Orchestrator{
		db:              db,
		loopRepo:        loopRepo,
		executionRepo:   executionRepo,
		iterationRepo:   iterationRepo,
		baselineRepo:    baselineRepo,
		workflowBuilder: workflowBuilder,
		optimizationSvc: optimizationSvc,
		logger:          logger,
	}
}

// StartLoopExecution starts a new loop execution
func (o *Orchestrator) StartLoopExecution(ctx context.Context, loopID uuid.UUID, triggeredBy uuid.UUID) (*models.LoopExecution, error) {
	o.logger.Info("Starting loop execution",
		zap.String("loop_id", loopID.String()),
		zap.String("triggered_by", triggeredBy.String()),
	)

	// Get loop definition
	loop, err := o.loopRepo.GetByID(ctx, loopID)
	if err != nil {
		return nil, fmt.Errorf("failed to get loop: %w", err)
	}

	// Parse initial parameters
	var initialParams map[string]interface{}
	if err := json.Unmarshal(loop.InitialParameters, &initialParams); err != nil {
		return nil, fmt.Errorf("failed to parse initial parameters: %w", err)
	}

	// Create loop execution
	execution := &models.LoopExecution{
		ID:               uuid.New(),
		LoopID:           loopID,
		TenantID:         loop.TenantID,
		ExecutionName:    fmt.Sprintf("%s-%s", loop.Name, time.Now().Format("20060102-150405")),
		TriggeredBy:      triggeredBy,
		TriggerType:      "manual",
		Status:           "running",
		CurrentIteration: 0,
		TotalIterations:  loop.MaxIterations,
		CurrentStage:     loop.StageSequence[0],
		StartedAt:        timePtr(time.Now()),
	}

	if err := o.executionRepo.Create(ctx, execution); err != nil {
		return nil, fmt.Errorf("failed to create execution: %w", err)
	}

	// Start first iteration asynchronously
	go o.runLoop(context.Background(), execution, loop, initialParams)

	return execution, nil
}

// runLoop runs the loop iterations
func (o *Orchestrator) runLoop(ctx context.Context, execution *models.LoopExecution, loop *models.WorkflowLoop, initialParams map[string]interface{}) {
	defer func() {
		if r := recover(); r != nil {
			o.logger.Error("Loop execution panicked",
				zap.String("execution_id", execution.ID.String()),
				zap.Any("panic", r),
			)
			o.failExecution(ctx, execution, fmt.Sprintf("panic: %v", r))
		}
	}()

	currentParams := initialParams
	var previousMetrics map[string]interface{}

	for iteration := 1; iteration <= loop.MaxIterations; iteration++ {
		o.logger.Info("Starting iteration",
			zap.String("execution_id", execution.ID.String()),
			zap.Int("iteration", iteration),
		)

		// Update execution progress
		execution.CurrentIteration = iteration
		execution.ProgressPercentage = float64(iteration) / float64(loop.MaxIterations) * 100
		o.executionRepo.Update(ctx, execution)

		// Run iteration
		iterationResult, err := o.runIteration(ctx, execution, loop, iteration, currentParams)
		if err != nil {
			o.logger.Error("Iteration failed",
				zap.String("execution_id", execution.ID.String()),
				zap.Int("iteration", iteration),
				zap.Error(err),
			)
			o.failExecution(ctx, execution, fmt.Sprintf("iteration %d failed: %v", iteration, err))
			return
		}

		// Parse metrics
		var metrics map[string]interface{}
		if err := json.Unmarshal(iterationResult.Metrics, &metrics); err != nil {
			o.logger.Warn("Failed to parse metrics", zap.Error(err))
			continue
		}

		// Check termination conditions
		shouldStop, reason := o.checkTermination(loop, execution, iteration, metrics, previousMetrics)
		if shouldStop {
			o.logger.Info("Loop terminating",
				zap.String("execution_id", execution.ID.String()),
				zap.String("reason", reason),
			)
			o.completeExecution(ctx, execution, reason)
			return
		}

		// Get next parameters from AI optimization
		nextParams, err := o.getNextParameters(ctx, execution, loop, iterationResult, metrics)
		if err != nil {
			o.logger.Warn("Failed to get next parameters, using current",
				zap.Error(err),
			)
			nextParams = currentParams
		}

		// Update for next iteration
		currentParams = nextParams
		previousMetrics = metrics
	}

	// Max iterations reached
	o.completeExecution(ctx, execution, "max_iterations")
}

// runIteration runs a single iteration
func (o *Orchestrator) runIteration(
	ctx context.Context,
	execution *models.LoopExecution,
	loop *models.WorkflowLoop,
	iterationNumber int,
	parameters map[string]interface{},
) (*models.LoopIteration, error) {
	// Create iteration record
	paramsJSON, _ := json.Marshal(parameters)
	iteration := &models.LoopIteration{
		ID:              uuid.New(),
		LoopExecutionID: execution.ID,
		IterationNumber: iterationNumber,
		InputParameters: paramsJSON,
		Status:          "running",
		StartedAt:       timePtr(time.Now()),
	}

	if err := o.iterationRepo.Create(ctx, iteration); err != nil {
		return nil, fmt.Errorf("failed to create iteration: %w", err)
	}

	// Execute stages in sequence
	for i, stageName := range loop.StageSequence {
		execution.CurrentStage = stageName
		o.executionRepo.Update(ctx, execution)

		if err := o.executeStage(ctx, iteration, loop, i, stageName, parameters); err != nil {
			iteration.Status = "failed"
			o.iterationRepo.Update(ctx, iteration)
			return nil, fmt.Errorf("stage %s failed: %w", stageName, err)
		}

		iteration.StagesCompleted = append(iteration.StagesCompleted, stageName)
		o.iterationRepo.Update(ctx, iteration)
	}

	// Complete iteration
	iteration.Status = "completed"
	iteration.CompletedAt = timePtr(time.Now())
	iteration.DurationSeconds = int(time.Since(*iteration.StartedAt).Seconds())
	o.iterationRepo.Update(ctx, iteration)

	return iteration, nil
}

// executeStage executes a single stage
func (o *Orchestrator) executeStage(
	ctx context.Context,
	iteration *models.LoopIteration,
	loop *models.WorkflowLoop,
	stageOrder int,
	stageName string,
	parameters map[string]interface{},
) error {
	o.logger.Info("Executing stage",
		zap.String("iteration_id", iteration.ID.String()),
		zap.String("stage", stageName),
	)

	switch stageName {
	case "test_execution":
		return o.executeTestStage(ctx, iteration, loop, stageOrder, parameters)
	case "result_analysis":
		return o.executeAnalysisStage(ctx, iteration, loop, stageOrder)
	case "baseline_comparison":
		return o.executeComparisonStage(ctx, iteration, loop, stageOrder)
	case "ai_optimization":
		return o.executeOptimizationStage(ctx, iteration, loop, stageOrder)
	default:
		return fmt.Errorf("unsupported stage type: %s", stageName)
	}
}

// executeTestStage executes the test stage
func (o *Orchestrator) executeTestStage(
	ctx context.Context,
	iteration *models.LoopIteration,
	loop *models.WorkflowLoop,
	stageOrder int,
	parameters map[string]interface{},
) error {
	// Build workflow from template
	buildReq := &builder.BuildFromTemplateRequest{
		TemplateID: loop.TestTemplateID,
		BuildRequest: &builder.BuildRequest{
			WorkflowName: fmt.Sprintf("%s-test-iter%d", loop.Name, iteration.IterationNumber),
			TenantID:     loop.TenantID,
			Namespace:    "default",
			Parameters:   parameters,
		},
	}

	result, err := o.workflowBuilder.Build(ctx, buildReq)
	if err != nil {
		return fmt.Errorf("failed to build workflow: %w", err)
	}

	// Update iteration with workflow ID
	iteration.TestWorkflowID = &result.Workflow.ID
	o.iterationRepo.Update(ctx, iteration)

	// TODO: Wait for workflow completion and collect results
	// For now, simulate results
	testResults := map[string]interface{}{
		"workflow_id": result.Workflow.ID.String(),
		"status":      "completed",
	}
	testResultsJSON, _ := json.Marshal(testResults)
	iteration.TestResults = testResultsJSON

	return nil
}

// executeAnalysisStage executes the analysis stage
func (o *Orchestrator) executeAnalysisStage(
	ctx context.Context,
	iteration *models.LoopIteration,
	loop *models.WorkflowLoop,
	stageOrder int,
) error {
	// TODO: Analyze test results and extract metrics
	// For now, simulate metrics
	metrics := map[string]interface{}{
		"throughput":         1500 + iteration.IterationNumber*100, // Simulate improvement
		"latency":            50 - iteration.IterationNumber,
		"memory_utilization": 0.75,
		"error_rate":         0.001,
	}
	metricsJSON, _ := json.Marshal(metrics)
	iteration.Metrics = metricsJSON

	analysisResults := map[string]interface{}{
		"metrics": metrics,
		"charts":  []string{"throughput_over_time", "latency_distribution"},
	}
	analysisResultsJSON, _ := json.Marshal(analysisResults)
	iteration.AnalysisResults = analysisResultsJSON

	return nil
}

// executeComparisonStage executes the baseline comparison stage
func (o *Orchestrator) executeComparisonStage(
	ctx context.Context,
	iteration *models.LoopIteration,
	loop *models.WorkflowLoop,
	stageOrder int,
) error {
	// Get active baseline
	baseline, err := o.baselineRepo.GetActiveBaseline(ctx, loop.ID)
	if err != nil {
		o.logger.Warn("No baseline found, skipping comparison", zap.Error(err))
		return nil
	}

	// Parse current and baseline metrics
	var currentMetrics, baselineMetrics map[string]interface{}
	json.Unmarshal(iteration.Metrics, &currentMetrics)
	json.Unmarshal(baseline.Metrics, &baselineMetrics)

	// Calculate comparison
	comparison := make(map[string]interface{})
	for key, currentVal := range currentMetrics {
		if baselineVal, ok := baselineMetrics[key]; ok {
			if cv, ok := currentVal.(float64); ok {
				if bv, ok := baselineVal.(float64); ok && bv != 0 {
					improvement := (cv - bv) / bv
					comparison[key] = map[string]interface{}{
						"current":     cv,
						"baseline":    bv,
						"improvement": improvement,
					}
				}
			}
		}
	}

	comparisonJSON, _ := json.Marshal(comparison)
	iteration.BaselineComparison = comparisonJSON

	return nil
}

// executeOptimizationStage executes the AI optimization stage
func (o *Orchestrator) executeOptimizationStage(
	ctx context.Context,
	iteration *models.LoopIteration,
	loop *models.WorkflowLoop,
	stageOrder int,
) error {
	// Parse current parameters and metrics
	var currentParams, metrics map[string]interface{}
	json.Unmarshal(iteration.InputParameters, &currentParams)
	json.Unmarshal(iteration.Metrics, &metrics)

	// Get AI suggestions
	suggestions, err := o.optimizationSvc.GetOptimizationSuggestions(ctx, loop, currentParams, metrics)
	if err != nil {
		return fmt.Errorf("failed to get optimization suggestions: %w", err)
	}

	suggestionsJSON, _ := json.Marshal(suggestions)
	iteration.AISuggestions = suggestionsJSON

	// Extract next parameters
	if nextParams, ok := suggestions["next_parameters"].(map[string]interface{}); ok {
		nextParamsJSON, _ := json.Marshal(nextParams)
		iteration.NextParameters = nextParamsJSON
	}

	return nil
}

// getNextParameters gets parameters for the next iteration
func (o *Orchestrator) getNextParameters(
	ctx context.Context,
	execution *models.LoopExecution,
	loop *models.WorkflowLoop,
	iteration *models.LoopIteration,
	currentMetrics map[string]interface{},
) (map[string]interface{}, error) {
	// Try to use AI-suggested parameters first
	if iteration.NextParameters != nil {
		var nextParams map[string]interface{}
		if err := json.Unmarshal(iteration.NextParameters, &nextParams); err == nil {
			return nextParams, nil
		}
	}

	// Fallback to current parameters
	var currentParams map[string]interface{}
	if err := json.Unmarshal(iteration.InputParameters, &currentParams); err != nil {
		return nil, err
	}

	return currentParams, nil
}

// checkTermination checks if loop should terminate
func (o *Orchestrator) checkTermination(
	loop *models.WorkflowLoop,
	execution *models.LoopExecution,
	iteration int,
	currentMetrics map[string]interface{},
	previousMetrics map[string]interface{},
) (bool, string) {
	// Max iterations
	if iteration >= loop.MaxIterations {
		return true, "max_iterations"
	}

	// Convergence check
	if previousMetrics != nil && loop.ConvergenceThreshold > 0 {
		var objective map[string]interface{}
		if err := json.Unmarshal(loop.OptimizationObjective, &objective); err == nil {
			if metricName, ok := objective["metric"].(string); ok {
				if currentVal, ok := currentMetrics[metricName].(float64); ok {
					if prevVal, ok := previousMetrics[metricName].(float64); ok && prevVal != 0 {
						improvement := (currentVal - prevVal) / prevVal
						if improvement < loop.ConvergenceThreshold {
							return true, "converged"
						}
					}
				}
			}
		}
	}

	return false, ""
}

// completeExecution marks execution as completed
func (o *Orchestrator) completeExecution(ctx context.Context, execution *models.LoopExecution, reason string) {
	execution.Status = "completed"
	execution.CompletedAt = timePtr(time.Now())
	execution.TerminationReason = reason
	execution.TotalDurationSeconds = int(time.Since(*execution.StartedAt).Seconds())
	execution.ProgressPercentage = 100

	o.executionRepo.Update(ctx, execution)

	o.logger.Info("Loop execution completed",
		zap.String("execution_id", execution.ID.String()),
		zap.String("reason", reason),
		zap.Int("total_iterations", execution.CurrentIteration),
	)
}

// failExecution marks execution as failed
func (o *Orchestrator) failExecution(ctx context.Context, execution *models.LoopExecution, reason string) {
	execution.Status = "failed"
	execution.CompletedAt = timePtr(time.Now())
	execution.TerminationReason = reason
	if execution.StartedAt != nil {
		execution.TotalDurationSeconds = int(time.Since(*execution.StartedAt).Seconds())
	}

	o.executionRepo.Update(ctx, execution)

	o.logger.Error("Loop execution failed",
		zap.String("execution_id", execution.ID.String()),
		zap.String("reason", reason),
	)
}

// timePtr returns a pointer to time
func timePtr(t time.Time) *time.Time {
	return &t
}

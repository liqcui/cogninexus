package loop

import (
	"context"

	"github.com/google/uuid"
	"github.com/liqcui/cogninexus/internal/workflow/models"
	"github.com/liqcui/cogninexus/internal/workflow/repositories"
)

// LoopRepository defines the interface for workflow loop data access
type LoopRepository interface {
	Create(ctx context.Context, loop *models.WorkflowLoop) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.WorkflowLoop, error)
	Update(ctx context.Context, loop *models.WorkflowLoop) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter *repositories.LoopFilter) ([]*models.WorkflowLoop, int, error)
}

// ExecutionRepository defines the interface for loop execution data access
type ExecutionRepository interface {
	Create(ctx context.Context, execution *models.LoopExecution) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.LoopExecution, error)
	Update(ctx context.Context, execution *models.LoopExecution) error
	List(ctx context.Context, filter *repositories.ExecutionFilter) ([]*models.LoopExecution, int, error)
}

// IterationRepository defines the interface for loop iteration data access
type IterationRepository interface {
	Create(ctx context.Context, iteration *models.LoopIteration) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.LoopIteration, error)
	Update(ctx context.Context, iteration *models.LoopIteration) error
	GetByExecutionID(ctx context.Context, executionID uuid.UUID) ([]*models.LoopIteration, error)
}

// StageExecutionRepository defines the interface for stage execution data access
type StageExecutionRepository interface {
	Create(ctx context.Context, stage *models.LoopStageExecution) error
	GetByIterationID(ctx context.Context, iterationID uuid.UUID) ([]*models.LoopStageExecution, error)
}

// BaselineRepository defines the interface for baseline data access
type BaselineRepository interface {
	Create(ctx context.Context, baseline *models.LoopBaseline) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.LoopBaseline, error)
	GetActiveBaseline(ctx context.Context, loopID uuid.UUID) (*models.LoopBaseline, error)
	SetActiveBaseline(ctx context.Context, loopID uuid.UUID, baselineID uuid.UUID) error
	List(ctx context.Context, loopID uuid.UUID) ([]*models.LoopBaseline, error)
}

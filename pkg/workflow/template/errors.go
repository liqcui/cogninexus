package template

import "errors"

var (
	// Template errors
	ErrTemplateNotFound     = errors.New("template not found")
	ErrTemplateExists       = errors.New("template already exists")
	ErrInvalidTemplate      = errors.New("invalid template")
	ErrInvalidTemplateID    = errors.New("invalid template ID")

	// Atomic step errors
	ErrStepNotFound         = errors.New("atomic step not found")
	ErrStepAlreadyExists    = errors.New("atomic step already exists")
	ErrInvalidStepID        = errors.New("invalid step ID")
	ErrInvalidStepConfig    = errors.New("invalid step configuration")

	// Parameter errors
	ErrMissingParameter     = errors.New("missing required parameter")
	ErrInvalidParameter     = errors.New("invalid parameter value")

	// Artifact errors
	ErrMissingArtifact      = errors.New("missing required artifact")
	ErrInvalidArtifact      = errors.New("invalid artifact")

	// Workflow composition errors
	ErrCyclicDependency     = errors.New("cyclic dependency detected")
	ErrInvalidOrchestration = errors.New("invalid orchestration mode")
	ErrIncompatibleSteps    = errors.New("incompatible steps")
)

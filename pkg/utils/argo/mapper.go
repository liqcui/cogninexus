package argo

import (
	"fmt"

	"github.com/liqcui/cogninexus/internal/workflow/models"
)

// WorkflowToArgo converts a database workflow and its steps to an Argo Workflow spec
func WorkflowToArgo(workflow *models.Workflow, steps []*models.WorkflowStep) (map[string]interface{}, error) {
	if workflow == nil {
		return nil, fmt.Errorf("workflow cannot be nil")
	}

	spec := map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "Workflow",
		"metadata": map[string]interface{}{
			"name":      workflow.ArgoWorkflowName,
			"namespace": workflow.Namespace,
			"labels": map[string]string{
				"workflow-id":   workflow.ID.String(),
				"workflow-type": workflow.WorkflowType,
			},
		},
		"spec": map[string]interface{}{
			"entrypoint": "main",
			"templates":  []map[string]interface{}{},
		},
	}

	// Build templates from steps
	templates, err := BuildTemplatesFromSteps(steps)
	if err != nil {
		return nil, fmt.Errorf("failed to build templates: %w", err)
	}

	// Add main DAG template
	mainTemplate := map[string]interface{}{
		"name": "main",
		"dag": map[string]interface{}{
			"tasks": buildDAGTasks(steps),
		},
	}

	allTemplates := append([]map[string]interface{}{mainTemplate}, templates...)
	spec["spec"].(map[string]interface{})["templates"] = allTemplates

	// Validate the complete Argo workflow spec before returning
	if err := ValidateArgoWorkflowSpec(spec); err != nil {
		return nil, fmt.Errorf("generated invalid Argo workflow spec: %w", err)
	}

	return spec, nil
}

// ArgoToWorkflow syncs Argo workflow status back to database workflow
func ArgoToWorkflow(argoWorkflow map[string]interface{}, workflow *models.Workflow) error {
	if argoWorkflow == nil || workflow == nil {
		return fmt.Errorf("argoWorkflow and workflow cannot be nil")
	}

	// Extract status
	status, ok := argoWorkflow["status"].(map[string]interface{})
	if !ok {
		return nil // No status yet
	}

	// Update workflow phase
	if phase, ok := status["phase"].(string); ok {
		workflow.Phase = phase
		workflow.Status = mapArgoPhaseToStatus(phase)
	}

	// Extract UID
	if metadata, ok := argoWorkflow["metadata"].(map[string]interface{}); ok {
		if uid, ok := metadata["uid"].(string); ok {
			workflow.ArgoUID = uid
		}
	}

	return nil
}

// BuildTemplatesFromSteps converts workflow steps to Argo templates
func BuildTemplatesFromSteps(steps []*models.WorkflowStep) ([]map[string]interface{}, error) {
	templates := make([]map[string]interface{}, 0, len(steps))

	for _, step := range steps {
		template, err := StepToArgoTemplate(step)
		if err != nil {
			return nil, fmt.Errorf("failed to convert step %s: %w", step.StepName, err)
		}
		templates = append(templates, template)
	}

	return templates, nil
}

// StepToArgoTemplate converts a workflow step to an Argo template
func StepToArgoTemplate(step *models.WorkflowStep) (map[string]interface{}, error) {
	if step == nil {
		return nil, fmt.Errorf("step cannot be nil")
	}

	template := map[string]interface{}{
		"name": step.ArgoTemplateName,
	}

	// Handle different step types
	switch step.StepType {
	case "container", "atomic":
		containerSpec, ok := step.ContainerSpec.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid container spec for step %s", step.StepName)
		}

		// Validate container spec before building template
		if err := ValidateContainerSpec(containerSpec); err != nil {
			return nil, fmt.Errorf("step %s: %w", step.StepName, err)
		}

		// Build container template with validated fields
		container := map[string]interface{}{}

		// Image is required (already validated)
		if image, ok := containerSpec["image"].(string); ok {
			container["image"] = image
		}

		// Command is optional
		if command, ok := containerSpec["command"].([]interface{}); ok && len(command) > 0 {
			container["command"] = command
		}

		// Args is optional
		if args, ok := containerSpec["args"].([]interface{}); ok && len(args) > 0 {
			container["args"] = args
		}

		// Environment variables (optional)
		if env, ok := containerSpec["env"].([]interface{}); ok && len(env) > 0 {
			container["env"] = env
		}

		// Working directory (optional)
		if workingDir, ok := containerSpec["workingDir"].(string); ok && workingDir != "" {
			container["workingDir"] = workingDir
		}

		// Resources (use step.Resources if available, otherwise from containerSpec)
		if step.Resources != nil {
			container["resources"] = step.Resources
		} else if resources, ok := containerSpec["resources"].(map[string]interface{}); ok {
			container["resources"] = resources
		}

		// Volume mounts (optional)
		if volumeMounts, ok := containerSpec["volumeMounts"].([]interface{}); ok && len(volumeMounts) > 0 {
			container["volumeMounts"] = volumeMounts
		}

		template["container"] = container

	case "script":
		template["script"] = step.ContainerSpec

	default:
		return nil, fmt.Errorf("unsupported step type: %s", step.StepType)
	}

	// Add inputs
	if step.Inputs != nil {
		template["inputs"] = step.Inputs
	}

	// Add outputs
	if step.Outputs != nil {
		template["outputs"] = step.Outputs
	}

	return template, nil
}

// buildDAGTasks creates DAG tasks from steps with dependencies
func buildDAGTasks(steps []*models.WorkflowStep) []map[string]interface{} {
	tasks := make([]map[string]interface{}, 0, len(steps))

	for _, step := range steps {
		task := map[string]interface{}{
			"name":     step.StepName,
			"template": step.ArgoTemplateName,
		}

		// Add dependencies
		if len(step.Dependencies) > 0 {
			task["dependencies"] = step.Dependencies
		}

		tasks = append(tasks, task)
	}

	return tasks
}

// mapArgoPhaseToStatus maps Argo workflow phase to internal status
func mapArgoPhaseToStatus(phase string) string {
	switch phase {
	case "Pending":
		return "pending"
	case "Running":
		return "running"
	case "Succeeded":
		return "completed"
	case "Failed":
		return "failed"
	case "Error":
		return "error"
	default:
		return "unknown"
	}
}

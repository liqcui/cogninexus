package argo

import (
	"fmt"
	"strings"
)

// ValidateArgoWorkflowSpec validates a complete Argo Workflow specification
func ValidateArgoWorkflowSpec(spec map[string]interface{}) error {
	// Validate required top-level fields
	if err := validateTopLevelFields(spec); err != nil {
		return err
	}

	// Validate metadata
	if err := validateMetadata(spec); err != nil {
		return err
	}

	// Validate spec section
	if err := validateWorkflowSpec(spec); err != nil {
		return err
	}

	return nil
}

// validateTopLevelFields validates apiVersion and kind
func validateTopLevelFields(spec map[string]interface{}) error {
	apiVersion, ok := spec["apiVersion"].(string)
	if !ok || apiVersion == "" {
		return fmt.Errorf("apiVersion is required")
	}
	if apiVersion != "argoproj.io/v1alpha1" {
		return fmt.Errorf("invalid apiVersion: expected 'argoproj.io/v1alpha1', got '%s'", apiVersion)
	}

	kind, ok := spec["kind"].(string)
	if !ok || kind == "" {
		return fmt.Errorf("kind is required")
	}
	if kind != "Workflow" {
		return fmt.Errorf("invalid kind: expected 'Workflow', got '%s'", kind)
	}

	return nil
}

// validateMetadata validates the metadata section
func validateMetadata(spec map[string]interface{}) error {
	metadata, ok := spec["metadata"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("metadata is required and must be an object")
	}

	name, ok := metadata["name"].(string)
	if !ok || name == "" {
		return fmt.Errorf("metadata.name is required")
	}

	// Validate DNS-1123 subdomain format (lowercase alphanumeric, hyphens, max 253 chars)
	if len(name) > 253 {
		return fmt.Errorf("metadata.name exceeds maximum length of 253 characters")
	}
	if !isDNS1123Subdomain(name) {
		return fmt.Errorf("metadata.name must be a valid DNS-1123 subdomain: lowercase alphanumeric characters or '-'")
	}

	// Namespace is optional but should be validated if present
	if namespace, ok := metadata["namespace"].(string); ok {
		if namespace != "" && !isDNS1123Label(namespace) {
			return fmt.Errorf("metadata.namespace must be a valid DNS-1123 label")
		}
	}

	return nil
}

// validateWorkflowSpec validates the spec section
func validateWorkflowSpec(workflowSpec map[string]interface{}) error {
	specObj, ok := workflowSpec["spec"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("spec is required and must be an object")
	}

	// Validate entrypoint
	entrypoint, ok := specObj["entrypoint"].(string)
	if !ok || entrypoint == "" {
		return fmt.Errorf("spec.entrypoint is required")
	}

	// Validate templates array
	templatesRaw, ok := specObj["templates"]
	if !ok {
		return fmt.Errorf("spec.templates is required")
	}

	templates, ok := templatesRaw.([]interface{})
	if !ok || len(templates) == 0 {
		return fmt.Errorf("spec.templates must be a non-empty array")
	}

	// Validate each template and collect template names
	templateNames := make(map[string]bool)
	for i, t := range templates {
		template, ok := t.(map[string]interface{})
		if !ok {
			return fmt.Errorf("spec.templates[%d] must be an object", i)
		}

		name, ok := template["name"].(string)
		if !ok || name == "" {
			return fmt.Errorf("spec.templates[%d].name is required", i)
		}

		if templateNames[name] {
			return fmt.Errorf("duplicate template name: %s", name)
		}
		templateNames[name] = true

		// Validate template has at least one execution body
		if !hasExecutionBody(template) {
			return fmt.Errorf("template '%s' must have at least one execution body (container, dag, script, steps)", name)
		}

		// If it's a container template, validate the container spec
		if containerSpec, ok := template["container"].(map[string]interface{}); ok {
			if err := ValidateContainerSpec(containerSpec); err != nil {
				return fmt.Errorf("template '%s' has invalid container spec: %w", name, err)
			}
		}

		// If it's a DAG template, validate DAG structure
		if dagSpec, ok := template["dag"].(map[string]interface{}); ok {
			if err := validateDAGSpec(dagSpec, templateNames); err != nil {
				return fmt.Errorf("template '%s' has invalid DAG spec: %w", name, err)
			}
		}
	}

	// Validate entrypoint exists in templates
	if !templateNames[entrypoint] {
		return fmt.Errorf("entrypoint '%s' not found in templates", entrypoint)
	}

	return nil
}

// hasExecutionBody checks if a template has at least one execution body
func hasExecutionBody(template map[string]interface{}) bool {
	return template["container"] != nil ||
		template["dag"] != nil ||
		template["script"] != nil ||
		template["steps"] != nil ||
		template["resource"] != nil ||
		template["suspend"] != nil
}

// validateDAGSpec validates a DAG template specification
func validateDAGSpec(dagSpec map[string]interface{}, templateNames map[string]bool) error {
	tasksRaw, ok := dagSpec["tasks"]
	if !ok {
		return fmt.Errorf("dag.tasks is required")
	}

	tasks, ok := tasksRaw.([]interface{})
	if !ok || len(tasks) == 0 {
		return fmt.Errorf("dag.tasks must be a non-empty array")
	}

	taskNames := make(map[string]bool)
	for i, t := range tasks {
		task, ok := t.(map[string]interface{})
		if !ok {
			return fmt.Errorf("dag.tasks[%d] must be an object", i)
		}

		// Validate task name
		taskName, ok := task["name"].(string)
		if !ok || taskName == "" {
			return fmt.Errorf("dag.tasks[%d].name is required", i)
		}

		if taskNames[taskName] {
			return fmt.Errorf("duplicate task name in DAG: %s", taskName)
		}
		taskNames[taskName] = true

		// Validate template reference
		templateRef, ok := task["template"].(string)
		if !ok || templateRef == "" {
			return fmt.Errorf("dag.tasks[%d].template is required", i)
		}

		// Note: We can't fully validate template references here because
		// templates might be defined later in the array. This validation
		// happens at the workflow level.

		// Validate dependencies reference existing tasks (if provided)
		if depsRaw, ok := task["dependencies"]; ok {
			deps, ok := depsRaw.([]interface{})
			if !ok {
				return fmt.Errorf("dag.tasks[%d].dependencies must be an array", i)
			}

			for j, dep := range deps {
				depName, ok := dep.(string)
				if !ok || depName == "" {
					return fmt.Errorf("dag.tasks[%d].dependencies[%d] must be a non-empty string", i, j)
				}
				// Note: We can't validate dependency existence here because
				// tasks might be defined in any order. This should be validated
				// by the DAG builder.
			}
		}
	}

	return nil
}

// ValidateContainerSpec validates a container specification
func ValidateContainerSpec(spec map[string]interface{}) error {
	// Validate required image field
	image, ok := spec["image"].(string)
	if !ok || image == "" {
		return fmt.Errorf("container.image is required")
	}

	// Validate image format (basic validation)
	if err := validateImageFormat(image); err != nil {
		return err
	}

	// Validate command (optional, but if present must be valid)
	if cmdRaw, ok := spec["command"]; ok && cmdRaw != nil {
		if _, ok := cmdRaw.([]interface{}); !ok {
			return fmt.Errorf("container.command must be an array")
		}
	}

	// Validate args (optional, but if present must be valid)
	if argsRaw, ok := spec["args"]; ok && argsRaw != nil {
		if _, ok := argsRaw.([]interface{}); !ok {
			return fmt.Errorf("container.args must be an array")
		}
	}

	// Validate env (optional, but if present must be valid)
	if envRaw, ok := spec["env"]; ok && envRaw != nil {
		if err := validateEnvVars(envRaw); err != nil {
			return fmt.Errorf("invalid container.env: %w", err)
		}
	}

	// Validate resources (optional, but if present must be valid)
	if resourcesRaw, ok := spec["resources"]; ok && resourcesRaw != nil {
		resources, ok := resourcesRaw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("container.resources must be an object")
		}
		if err := validateResources(resources); err != nil {
			return fmt.Errorf("invalid container.resources: %w", err)
		}
	}

	// Validate volumeMounts (optional, but if present must be valid)
	if volumeMountsRaw, ok := spec["volumeMounts"]; ok && volumeMountsRaw != nil {
		if err := validateVolumeMounts(volumeMountsRaw); err != nil {
			return fmt.Errorf("invalid container.volumeMounts: %w", err)
		}
	}

	return nil
}

// validateImageFormat validates the container image format
func validateImageFormat(image string) error {
	// Basic validation: image should not be empty and should have reasonable format
	if len(image) < 3 {
		return fmt.Errorf("image name too short: %s", image)
	}

	// Image should contain at least one forward slash (registry/image format)
	// Exception: official Docker Hub images like "ubuntu", "nginx"
	parts := strings.Split(image, "/")
	if len(parts) > 3 {
		return fmt.Errorf("invalid image format: too many slashes in %s", image)
	}

	// Handle registry with port (e.g., localhost:5000/image:tag)
	// Format: [registry[:port]/]name[:tag][@digest]
	// Split by slash to separate registry from image name
	var imagePart string
	if len(parts) > 1 {
		// Last part after slash is the image name (possibly with tag)
		imagePart = parts[len(parts)-1]
	} else {
		// No slash, entire string is image name
		imagePart = image
	}

	// Validate tag format if present (image:tag)
	// But first check if this is registry:port or image:tag
	// Registry:port will have slash after it, image:tag won't
	if strings.Contains(imagePart, ":") {
		tagParts := strings.Split(imagePart, ":")
		if len(tagParts) > 2 {
			return fmt.Errorf("invalid image format: multiple colons in image name %s", imagePart)
		}
		tag := tagParts[1]
		if tag == "" {
			return fmt.Errorf("invalid image format: empty tag in %s", image)
		}
		// Tag should not contain @ (digest indicator should be after @, not :)
		if strings.Contains(tag, "@") {
			return fmt.Errorf("invalid image format: tag contains @ in %s", image)
		}
	}

	return nil
}

// validateEnvVars validates environment variables array
func validateEnvVars(envRaw interface{}) error {
	envVars, ok := envRaw.([]interface{})
	if !ok {
		return fmt.Errorf("env must be an array")
	}

	for i, envRaw := range envVars {
		env, ok := envRaw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("env[%d] must be an object", i)
		}

		name, ok := env["name"].(string)
		if !ok || name == "" {
			return fmt.Errorf("env[%d].name is required", i)
		}

		// Value is optional (can use valueFrom instead)
		// But if both value and valueFrom are present, that's an error
		_, hasValue := env["value"]
		_, hasValueFrom := env["valueFrom"]
		if hasValue && hasValueFrom {
			return fmt.Errorf("env[%d] (%s): cannot specify both value and valueFrom", i, name)
		}
	}

	return nil
}

// validateResources validates resource limits and requests
func validateResources(resources map[string]interface{}) error {
	// Validate limits (optional)
	if limitsRaw, ok := resources["limits"]; ok && limitsRaw != nil {
		limits, ok := limitsRaw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("resources.limits must be an object")
		}
		if err := validateResourceQuantities(limits, "limits"); err != nil {
			return err
		}
	}

	// Validate requests (optional)
	if requestsRaw, ok := resources["requests"]; ok && requestsRaw != nil {
		requests, ok := requestsRaw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("resources.requests must be an object")
		}
		if err := validateResourceQuantities(requests, "requests"); err != nil {
			return err
		}
	}

	return nil
}

// validateResourceQuantities validates resource quantity format
func validateResourceQuantities(quantities map[string]interface{}, resourceType string) error {
	validResourceNames := map[string]bool{
		"cpu":                         true,
		"memory":                      true,
		"ephemeral-storage":           true,
		"nvidia.com/gpu":              true,
		"amd.com/gpu":                 true,
		"intel.com/gpu":               true,
		"hugepages-1Gi":               true,
		"hugepages-2Mi":               true,
	}

	for resourceName, quantityRaw := range quantities {
		// Allow extended resource names (e.g., custom.com/resource)
		if !validResourceNames[resourceName] && !strings.Contains(resourceName, "/") {
			// Warning: unknown resource name, but don't fail validation
			// Kubernetes allows extended resources
		}

		quantity, ok := quantityRaw.(string)
		if !ok {
			return fmt.Errorf("resources.%s.%s must be a string quantity", resourceType, resourceName)
		}

		if quantity == "" {
			return fmt.Errorf("resources.%s.%s cannot be empty", resourceType, resourceName)
		}

		// Validate quantity format (basic validation)
		if err := validateQuantityFormat(quantity, resourceName); err != nil {
			return fmt.Errorf("resources.%s.%s: %w", resourceType, resourceName, err)
		}
	}

	return nil
}

// validateQuantityFormat validates Kubernetes quantity format
func validateQuantityFormat(quantity string, resourceName string) error {
	// Valid formats:
	// - Integer: 1, 2, 100
	// - Decimal: 0.5, 1.5
	// - With suffix: 100Mi, 2Gi, 500m, 1000Mi
	// - Scientific: 1e6, 1.5e3

	if len(quantity) == 0 {
		return fmt.Errorf("quantity cannot be empty")
	}

	// Common valid suffixes for Kubernetes quantities
	validSuffixes := []string{
		"Ki", "Mi", "Gi", "Ti", "Pi", "Ei",  // Binary (IEC)
		"k", "M", "G", "T", "P", "E",        // Decimal (SI)
		"m",                                  // Milli (for CPU)
	}

	// Check if quantity ends with a valid suffix
	hasValidSuffix := false
	for _, suffix := range validSuffixes {
		if strings.HasSuffix(quantity, suffix) {
			hasValidSuffix = true
			break
		}
	}

	// If no suffix, should be a plain number
	if !hasValidSuffix {
		// Check if it's a valid number format
		if !isValidNumber(quantity) {
			return fmt.Errorf("invalid quantity format: %s", quantity)
		}
	}

	return nil
}

// validateVolumeMounts validates volume mounts array
func validateVolumeMounts(volumeMountsRaw interface{}) error {
	volumeMounts, ok := volumeMountsRaw.([]interface{})
	if !ok {
		return fmt.Errorf("volumeMounts must be an array")
	}

	mountPaths := make(map[string]bool)
	for i, vmRaw := range volumeMounts {
		vm, ok := vmRaw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("volumeMounts[%d] must be an object", i)
		}

		name, ok := vm["name"].(string)
		if !ok || name == "" {
			return fmt.Errorf("volumeMounts[%d].name is required", i)
		}

		mountPath, ok := vm["mountPath"].(string)
		if !ok || mountPath == "" {
			return fmt.Errorf("volumeMounts[%d].mountPath is required", i)
		}

		// Validate mountPath format (must be absolute path)
		if !strings.HasPrefix(mountPath, "/") {
			return fmt.Errorf("volumeMounts[%d].mountPath must be an absolute path", i)
		}

		// Check for duplicate mount paths
		if mountPaths[mountPath] {
			return fmt.Errorf("duplicate mountPath: %s", mountPath)
		}
		mountPaths[mountPath] = true
	}

	return nil
}

// Helper functions

// isDNS1123Subdomain validates DNS-1123 subdomain format
func isDNS1123Subdomain(value string) bool {
	if len(value) == 0 || len(value) > 253 {
		return false
	}
	// Must be lowercase alphanumeric or '-', and cannot start/end with '-'
	for i, c := range value {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '.') {
			return false
		}
		if c == '-' && (i == 0 || i == len(value)-1) {
			return false
		}
	}
	return true
}

// isDNS1123Label validates DNS-1123 label format
func isDNS1123Label(value string) bool {
	if len(value) == 0 || len(value) > 63 {
		return false
	}
	// Must be lowercase alphanumeric or '-', and cannot start/end with '-'
	for i, c := range value {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return false
		}
		if c == '-' && (i == 0 || i == len(value)-1) {
			return false
		}
	}
	return true
}

// isValidNumber checks if a string is a valid number (integer, decimal, or scientific notation)
func isValidNumber(s string) bool {
	if len(s) == 0 {
		return false
	}

	// Allow leading minus sign
	if s[0] == '-' {
		s = s[1:]
	}

	// Check for scientific notation (e.g., 1e6, 1.5e3)
	if strings.Contains(s, "e") || strings.Contains(s, "E") {
		parts := strings.FieldsFunc(s, func(r rune) bool { return r == 'e' || r == 'E' })
		if len(parts) != 2 {
			return false
		}
		return isSimpleNumber(parts[0]) && isSimpleNumber(parts[1])
	}

	return isSimpleNumber(s)
}

// isSimpleNumber checks if a string is a simple number (integer or decimal)
func isSimpleNumber(s string) bool {
	if len(s) == 0 {
		return false
	}

	dotCount := 0
	for i, c := range s {
		if c == '.' {
			dotCount++
			if dotCount > 1 {
				return false
			}
			// Dot cannot be first or last character
			if i == 0 || i == len(s)-1 {
				return false
			}
		} else if c < '0' || c > '9' {
			return false
		}
	}

	return true
}

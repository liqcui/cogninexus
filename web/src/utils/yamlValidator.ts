/**
 * YAML Validator - 实时验证Argo Workflows YAML
 */

import yaml from 'js-yaml';

export interface ValidationError {
  line?: number;
  column?: number;
  message: string;
  severity: 'error' | 'warning' | 'info';
  code?: string;
}

export interface ValidationResult {
  valid: boolean;
  errors: ValidationError[];
  warnings: ValidationError[];
  parsed?: any;
}

/**
 * 验证YAML语法
 */
export function validateYAMLSyntax(yamlContent: string): ValidationResult {
  const errors: ValidationError[] = [];
  const warnings: ValidationError[] = [];
  let parsed: any;

  try {
    parsed = yaml.load(yamlContent);
  } catch (error: any) {
    errors.push({
      line: error.mark?.line,
      column: error.mark?.column,
      message: error.message,
      severity: 'error',
      code: 'YAML_SYNTAX_ERROR',
    });

    return {
      valid: false,
      errors,
      warnings,
    };
  }

  return {
    valid: true,
    errors,
    warnings,
    parsed,
  };
}

/**
 * 验证Argo Workflows结构
 */
export function validateArgoWorkflow(parsed: any): ValidationResult {
  const errors: ValidationError[] = [];
  const warnings: ValidationError[] = [];

  // Check apiVersion
  if (!parsed.apiVersion) {
    errors.push({
      message: 'Missing required field: apiVersion',
      severity: 'error',
      code: 'MISSING_API_VERSION',
    });
  } else if (parsed.apiVersion !== 'argoproj.io/v1alpha1') {
    warnings.push({
      message: `Unexpected apiVersion: ${parsed.apiVersion}. Expected: argoproj.io/v1alpha1`,
      severity: 'warning',
      code: 'UNEXPECTED_API_VERSION',
    });
  }

  // Check kind
  if (!parsed.kind) {
    errors.push({
      message: 'Missing required field: kind',
      severity: 'error',
      code: 'MISSING_KIND',
    });
  } else if (!['Workflow', 'WorkflowTemplate', 'CronWorkflow', 'ClusterWorkflowTemplate'].includes(parsed.kind)) {
    errors.push({
      message: `Invalid kind: ${parsed.kind}. Expected: Workflow, WorkflowTemplate, CronWorkflow, or ClusterWorkflowTemplate`,
      severity: 'error',
      code: 'INVALID_KIND',
    });
  }

  // Check metadata
  if (!parsed.metadata) {
    errors.push({
      message: 'Missing required field: metadata',
      severity: 'error',
      code: 'MISSING_METADATA',
    });
  } else {
    // Check metadata.name or metadata.generateName
    if (!parsed.metadata.name && !parsed.metadata.generateName) {
      errors.push({
        message: 'metadata must have either name or generateName',
        severity: 'error',
        code: 'MISSING_NAME',
      });
    }

    // Check namespace for Workflow (optional for templates)
    if (parsed.kind === 'Workflow' && !parsed.metadata.namespace) {
      warnings.push({
        message: 'metadata.namespace is recommended for Workflow',
        severity: 'warning',
        code: 'MISSING_NAMESPACE',
      });
    }
  }

  // Check spec
  if (!parsed.spec) {
    errors.push({
      message: 'Missing required field: spec',
      severity: 'error',
      code: 'MISSING_SPEC',
    });
    return { valid: errors.length === 0, errors, warnings };
  }

  // Check entrypoint
  if (!parsed.spec.entrypoint) {
    errors.push({
      message: 'spec.entrypoint is required',
      severity: 'error',
      code: 'MISSING_ENTRYPOINT',
    });
  }

  // Check templates
  if (!parsed.spec.templates || !Array.isArray(parsed.spec.templates)) {
    errors.push({
      message: 'spec.templates must be an array',
      severity: 'error',
      code: 'INVALID_TEMPLATES',
    });
    return { valid: errors.length === 0, errors, warnings };
  }

  // Validate each template
  const templateNames = new Set<string>();
  parsed.spec.templates.forEach((template: any, index: number) => {
    if (!template.name) {
      errors.push({
        message: `Template at index ${index} is missing required field: name`,
        severity: 'error',
        code: 'MISSING_TEMPLATE_NAME',
      });
      return;
    }

    // Check for duplicate template names
    if (templateNames.has(template.name)) {
      errors.push({
        message: `Duplicate template name: ${template.name}`,
        severity: 'error',
        code: 'DUPLICATE_TEMPLATE_NAME',
      });
    }
    templateNames.add(template.name);

    // Check that template has at least one execution type
    const hasContainer = !!template.container;
    const hasScript = !!template.script;
    const hasResource = !!template.resource;
    const hasDag = !!template.dag;
    const hasSteps = !!template.steps;
    const hasSuspend = !!template.suspend;

    if (!hasContainer && !hasScript && !hasResource && !hasDag && !hasSteps && !hasSuspend) {
      errors.push({
        message: `Template "${template.name}" must have one of: container, script, resource, dag, steps, or suspend`,
        severity: 'error',
        code: 'MISSING_TEMPLATE_TYPE',
      });
    }

    // Validate DAG tasks
    if (hasDag) {
      if (!template.dag.tasks || !Array.isArray(template.dag.tasks)) {
        errors.push({
          message: `Template "${template.name}": dag.tasks must be an array`,
          severity: 'error',
          code: 'INVALID_DAG_TASKS',
        });
      } else {
        template.dag.tasks.forEach((task: any, taskIndex: number) => {
          if (!task.name) {
            errors.push({
              message: `Template "${template.name}", task ${taskIndex}: missing required field "name"`,
              severity: 'error',
              code: 'MISSING_TASK_NAME',
            });
          }

          if (!task.template) {
            errors.push({
              message: `Template "${template.name}", task "${task.name}": missing required field "template"`,
              severity: 'error',
              code: 'MISSING_TASK_TEMPLATE',
            });
          } else if (!templateNames.has(task.template)) {
            errors.push({
              message: `Template "${template.name}", task "${task.name}": references unknown template "${task.template}"`,
              severity: 'error',
              code: 'UNKNOWN_TEMPLATE_REFERENCE',
            });
          }
        });
      }
    }

    // Validate steps
    if (hasSteps) {
      if (!Array.isArray(template.steps)) {
        errors.push({
          message: `Template "${template.name}": steps must be an array`,
          severity: 'error',
          code: 'INVALID_STEPS',
        });
      }
    }

    // Validate container
    if (hasContainer) {
      if (!template.container.image) {
        errors.push({
          message: `Template "${template.name}": container.image is required`,
          severity: 'error',
          code: 'MISSING_CONTAINER_IMAGE',
        });
      }
    }
  });

  // Validate entrypoint exists
  if (parsed.spec.entrypoint && !templateNames.has(parsed.spec.entrypoint)) {
    errors.push({
      message: `Entrypoint "${parsed.spec.entrypoint}" references unknown template`,
      severity: 'error',
      code: 'UNKNOWN_ENTRYPOINT',
    });
  }

  // Check for circular dependencies in DAG
  parsed.spec.templates.forEach((template: any) => {
    if (template.dag) {
      const visited = new Set<string>();
      const checkCircular = (taskName: string, path: string[] = []) => {
        if (path.includes(taskName)) {
          errors.push({
            message: `Circular dependency detected in template "${template.name}": ${path.join(' -> ')} -> ${taskName}`,
            severity: 'error',
            code: 'CIRCULAR_DEPENDENCY',
          });
          return;
        }

        const task = template.dag.tasks.find((t: any) => t.name === taskName);
        if (!task || !task.dependencies) return;

        task.dependencies.forEach((dep: string) => {
          checkCircular(dep, [...path, taskName]);
        });
      };

      template.dag.tasks.forEach((task: any) => {
        if (!visited.has(task.name)) {
          checkCircular(task.name);
          visited.add(task.name);
        }
      });
    }
  });

  return {
    valid: errors.length === 0,
    errors,
    warnings,
  };
}

/**
 * 完整的YAML验证
 */
export function validateWorkflowYAML(yamlContent: string): ValidationResult {
  // First validate syntax
  const syntaxResult = validateYAMLSyntax(yamlContent);
  if (!syntaxResult.valid) {
    return syntaxResult;
  }

  // Then validate Argo structure
  const structureResult = validateArgoWorkflow(syntaxResult.parsed);

  return {
    valid: structureResult.valid,
    errors: [...syntaxResult.errors, ...structureResult.errors],
    warnings: [...syntaxResult.warnings, ...structureResult.warnings],
    parsed: syntaxResult.parsed,
  };
}

/**
 * 验证参数定义
 */
export function validateParameters(parameters: any[]): ValidationError[] {
  const errors: ValidationError[] = [];

  if (!Array.isArray(parameters)) {
    errors.push({
      message: 'Parameters must be an array',
      severity: 'error',
      code: 'INVALID_PARAMETERS',
    });
    return errors;
  }

  const paramNames = new Set<string>();
  parameters.forEach((param, index) => {
    if (!param.name) {
      errors.push({
        message: `Parameter at index ${index} is missing required field: name`,
        severity: 'error',
        code: 'MISSING_PARAMETER_NAME',
      });
      return;
    }

    if (paramNames.has(param.name)) {
      errors.push({
        message: `Duplicate parameter name: ${param.name}`,
        severity: 'error',
        code: 'DUPLICATE_PARAMETER_NAME',
      });
    }
    paramNames.add(param.name);

    // Validate parameter name format (must be valid identifier)
    if (!/^[a-z0-9]([-a-z0-9]*[a-z0-9])?$/.test(param.name)) {
      errors.push({
        message: `Parameter "${param.name}" has invalid name format. Must be lowercase alphanumeric with hyphens.`,
        severity: 'error',
        code: 'INVALID_PARAMETER_NAME',
      });
    }
  });

  return errors;
}

/**
 * 获取建议/最佳实践
 */
export function getSuggestions(parsed: any): ValidationError[] {
  const suggestions: ValidationError[] = [];

  // Suggest using WorkflowTemplate instead of Workflow for reusability
  if (parsed.kind === 'Workflow' && !parsed.spec.workflowTemplateRef) {
    suggestions.push({
      message: 'Consider using WorkflowTemplate for reusable workflows',
      severity: 'info',
      code: 'SUGGEST_WORKFLOW_TEMPLATE',
    });
  }

  // Suggest resource limits
  parsed.spec.templates?.forEach((template: any) => {
    if (template.container && !template.container.resources) {
      suggestions.push({
        message: `Template "${template.name}": Consider adding resource limits for better resource management`,
        severity: 'info',
        code: 'SUGGEST_RESOURCE_LIMITS',
      });
    }
  });

  // Suggest retry strategy for robustness
  if (!parsed.spec.retryStrategy) {
    suggestions.push({
      message: 'Consider adding retryStrategy for improved reliability',
      severity: 'info',
      code: 'SUGGEST_RETRY_STRATEGY',
    });
  }

  // Suggest timeout to prevent hanging workflows
  parsed.spec.templates?.forEach((template: any) => {
    if (template.container && !template.activeDeadlineSeconds) {
      suggestions.push({
        message: `Template "${template.name}": Consider adding activeDeadlineSeconds to prevent hanging`,
        severity: 'info',
        code: 'SUGGEST_TIMEOUT',
      });
    }
  });

  return suggestions;
}

/**
 * 格式化验证消息用于显示
 */
export function formatValidationMessage(error: ValidationError): string {
  let message = error.message;

  if (error.line !== undefined) {
    message = `Line ${error.line + 1}${error.column !== undefined ? `, Col ${error.column + 1}` : ''}: ${message}`;
  }

  if (error.code) {
    message = `[${error.code}] ${message}`;
  }

  return message;
}

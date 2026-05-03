package argo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateArgoWorkflowSpec(t *testing.T) {
	tests := []struct {
		name    string
		spec    map[string]interface{}
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid minimal workflow",
			spec: map[string]interface{}{
				"apiVersion": "argoproj.io/v1alpha1",
				"kind":       "Workflow",
				"metadata": map[string]interface{}{
					"name":      "test-workflow",
					"namespace": "default",
				},
				"spec": map[string]interface{}{
					"entrypoint": "main",
					"templates": []interface{}{
						map[string]interface{}{
							"name": "main",
							"container": map[string]interface{}{
								"image": "alpine:latest",
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "missing apiVersion",
			spec: map[string]interface{}{
				"kind": "Workflow",
				"metadata": map[string]interface{}{
					"name": "test-workflow",
				},
			},
			wantErr: true,
			errMsg:  "apiVersion is required",
		},
		{
			name: "invalid apiVersion",
			spec: map[string]interface{}{
				"apiVersion": "v1",
				"kind":       "Workflow",
				"metadata": map[string]interface{}{
					"name": "test-workflow",
				},
			},
			wantErr: true,
			errMsg:  "invalid apiVersion",
		},
		{
			name: "missing kind",
			spec: map[string]interface{}{
				"apiVersion": "argoproj.io/v1alpha1",
				"metadata": map[string]interface{}{
					"name": "test-workflow",
				},
			},
			wantErr: true,
			errMsg:  "kind is required",
		},
		{
			name: "missing metadata.name",
			spec: map[string]interface{}{
				"apiVersion": "argoproj.io/v1alpha1",
				"kind":       "Workflow",
				"metadata":   map[string]interface{}{},
			},
			wantErr: true,
			errMsg:  "metadata.name is required",
		},
		{
			name: "invalid DNS name (uppercase)",
			spec: map[string]interface{}{
				"apiVersion": "argoproj.io/v1alpha1",
				"kind":       "Workflow",
				"metadata": map[string]interface{}{
					"name": "Test-Workflow",
				},
			},
			wantErr: true,
			errMsg:  "must be a valid DNS-1123 subdomain",
		},
		{
			name: "missing entrypoint",
			spec: map[string]interface{}{
				"apiVersion": "argoproj.io/v1alpha1",
				"kind":       "Workflow",
				"metadata": map[string]interface{}{
					"name": "test-workflow",
				},
				"spec": map[string]interface{}{
					"templates": []interface{}{},
				},
			},
			wantErr: true,
			errMsg:  "spec.entrypoint is required",
		},
		{
			name: "entrypoint not found in templates",
			spec: map[string]interface{}{
				"apiVersion": "argoproj.io/v1alpha1",
				"kind":       "Workflow",
				"metadata": map[string]interface{}{
					"name": "test-workflow",
				},
				"spec": map[string]interface{}{
					"entrypoint": "main",
					"templates": []interface{}{
						map[string]interface{}{
							"name": "other-template",
							"container": map[string]interface{}{
								"image": "alpine:latest",
							},
						},
					},
				},
			},
			wantErr: true,
			errMsg:  "entrypoint 'main' not found in templates",
		},
		{
			name: "template missing execution body",
			spec: map[string]interface{}{
				"apiVersion": "argoproj.io/v1alpha1",
				"kind":       "Workflow",
				"metadata": map[string]interface{}{
					"name": "test-workflow",
				},
				"spec": map[string]interface{}{
					"entrypoint": "main",
					"templates": []interface{}{
						map[string]interface{}{
							"name": "main",
							// No container, dag, script, or steps
						},
					},
				},
			},
			wantErr: true,
			errMsg:  "must have at least one execution body",
		},
		{
			name: "valid DAG workflow",
			spec: map[string]interface{}{
				"apiVersion": "argoproj.io/v1alpha1",
				"kind":       "Workflow",
				"metadata": map[string]interface{}{
					"name": "test-dag-workflow",
				},
				"spec": map[string]interface{}{
					"entrypoint": "main-dag",
					"templates": []interface{}{
						map[string]interface{}{
							"name": "main-dag",
							"dag": map[string]interface{}{
								"tasks": []interface{}{
									map[string]interface{}{
										"name":     "task1",
										"template": "echo-template",
									},
									map[string]interface{}{
										"name":         "task2",
										"template":     "echo-template",
										"dependencies": []interface{}{"task1"},
									},
								},
							},
						},
						map[string]interface{}{
							"name": "echo-template",
							"container": map[string]interface{}{
								"image": "alpine:latest",
								"command": []interface{}{"echo"},
								"args":    []interface{}{"hello"},
							},
						},
					},
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateArgoWorkflowSpec(tt.spec)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateContainerSpec(t *testing.T) {
	tests := []struct {
		name    string
		spec    map[string]interface{}
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid minimal container",
			spec: map[string]interface{}{
				"image": "alpine:latest",
			},
			wantErr: false,
		},
		{
			name: "valid full container spec",
			spec: map[string]interface{}{
				"image":   "nvidia/cuda:11.8.0-base-ubuntu22.04",
				"command": []interface{}{"python3"},
				"args":    []interface{}{"train.py", "--epochs", "100"},
				"env": []interface{}{
					map[string]interface{}{
						"name":  "MODEL_PATH",
						"value": "/models/bert",
					},
				},
				"resources": map[string]interface{}{
					"limits": map[string]interface{}{
						"memory":       "16Gi",
						"nvidia.com/gpu": "2",
					},
					"requests": map[string]interface{}{
						"memory": "8Gi",
						"cpu":    "4",
					},
				},
				"volumeMounts": []interface{}{
					map[string]interface{}{
						"name":      "data",
						"mountPath": "/data",
					},
				},
			},
			wantErr: false,
		},
		{
			name:    "missing image",
			spec:    map[string]interface{}{},
			wantErr: true,
			errMsg:  "container.image is required",
		},
		{
			name: "empty image",
			spec: map[string]interface{}{
				"image": "",
			},
			wantErr: true,
			errMsg:  "container.image is required",
		},
		{
			name: "invalid image format (too short)",
			spec: map[string]interface{}{
				"image": "ab",
			},
			wantErr: true,
			errMsg:  "image name too short",
		},
		{
			name: "invalid command (not array)",
			spec: map[string]interface{}{
				"image":   "alpine:latest",
				"command": "echo hello",
			},
			wantErr: true,
			errMsg:  "container.command must be an array",
		},
		{
			name: "invalid args (not array)",
			spec: map[string]interface{}{
				"image": "alpine:latest",
				"args":  "hello world",
			},
			wantErr: true,
			errMsg:  "container.args must be an array",
		},
		{
			name: "invalid env var (missing name)",
			spec: map[string]interface{}{
				"image": "alpine:latest",
				"env": []interface{}{
					map[string]interface{}{
						"value": "test",
					},
				},
			},
			wantErr: true,
			errMsg:  "env[0].name is required",
		},
		{
			name: "invalid env var (both value and valueFrom)",
			spec: map[string]interface{}{
				"image": "alpine:latest",
				"env": []interface{}{
					map[string]interface{}{
						"name":      "TEST",
						"value":     "foo",
						"valueFrom": map[string]interface{}{},
					},
				},
			},
			wantErr: true,
			errMsg:  "cannot specify both value and valueFrom",
		},
		{
			name: "invalid resources (not object)",
			spec: map[string]interface{}{
				"image":     "alpine:latest",
				"resources": "invalid",
			},
			wantErr: true,
			errMsg:  "container.resources must be an object",
		},
		{
			name: "invalid resource quantity (not string)",
			spec: map[string]interface{}{
				"image": "alpine:latest",
				"resources": map[string]interface{}{
					"limits": map[string]interface{}{
						"memory": 1024,
					},
				},
			},
			wantErr: true,
			errMsg:  "must be a string quantity",
		},
		{
			name: "valid resource quantities",
			spec: map[string]interface{}{
				"image": "alpine:latest",
				"resources": map[string]interface{}{
					"limits": map[string]interface{}{
						"memory":         "16Gi",
						"cpu":            "8",
						"nvidia.com/gpu": "2",
					},
					"requests": map[string]interface{}{
						"memory":            "8Gi",
						"cpu":               "4000m",
						"ephemeral-storage": "10Gi",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid volume mount (missing name)",
			spec: map[string]interface{}{
				"image": "alpine:latest",
				"volumeMounts": []interface{}{
					map[string]interface{}{
						"mountPath": "/data",
					},
				},
			},
			wantErr: true,
			errMsg:  "volumeMounts[0].name is required",
		},
		{
			name: "invalid volume mount (relative path)",
			spec: map[string]interface{}{
				"image": "alpine:latest",
				"volumeMounts": []interface{}{
					map[string]interface{}{
						"name":      "data",
						"mountPath": "data",
					},
				},
			},
			wantErr: true,
			errMsg:  "must be an absolute path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateContainerSpec(tt.spec)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateImageFormat(t *testing.T) {
	tests := []struct {
		name    string
		image   string
		wantErr bool
	}{
		{"valid official image", "nginx", false},
		{"valid official image with tag", "nginx:1.21", false},
		{"valid registry image", "docker.io/library/nginx", false},
		{"valid private registry", "gcr.io/project/image:v1.0.0", false},
		{"valid nvidia image", "nvidia/cuda:11.8.0-base-ubuntu22.04", false},
		{"valid with port", "localhost:5000/myimage:latest", false},
		{"too short", "ab", true},
		{"empty tag", "nginx:", true},
		{"too many slashes", "a/b/c/d:latest", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateImageFormat(tt.image)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateQuantityFormat(t *testing.T) {
	tests := []struct {
		name         string
		quantity     string
		resourceName string
		wantErr      bool
	}{
		{"integer", "1", "cpu", false},
		{"decimal", "1.5", "cpu", false},
		{"milli CPU", "500m", "cpu", false},
		{"memory with Mi", "512Mi", "memory", false},
		{"memory with Gi", "16Gi", "memory", false},
		{"memory with decimal", "1.5Gi", "memory", false},
		{"GPU count", "2", "nvidia.com/gpu", false},
		{"scientific notation", "1e6", "memory", false},
		{"empty", "", "cpu", true},
		{"invalid", "abc", "cpu", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateQuantityFormat(tt.quantity, tt.resourceName)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsDNS1123Subdomain(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"valid simple", "test-workflow", true},
		{"valid with dots", "my.test.workflow", true},
		{"valid with numbers", "workflow-123", true},
		{"empty", "", false},
		{"uppercase", "TestWorkflow", false},
		{"starts with hyphen", "-workflow", false},
		{"ends with hyphen", "workflow-", false},
		{"too long", string(make([]byte, 254)), false},
		{"underscore", "test_workflow", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isDNS1123Subdomain(tt.value)
			assert.Equal(t, tt.want, got)
		})
	}
}

func BenchmarkValidateArgoWorkflowSpec(b *testing.B) {
	spec := map[string]interface{}{
		"apiVersion": "argoproj.io/v1alpha1",
		"kind":       "Workflow",
		"metadata": map[string]interface{}{
			"name": "benchmark-workflow",
		},
		"spec": map[string]interface{}{
			"entrypoint": "main",
			"templates": []interface{}{
				map[string]interface{}{
					"name": "main",
					"dag": map[string]interface{}{
						"tasks": []interface{}{
							map[string]interface{}{
								"name":     "task1",
								"template": "echo",
							},
						},
					},
				},
				map[string]interface{}{
					"name": "echo",
					"container": map[string]interface{}{
						"image":   "alpine:latest",
						"command": []interface{}{"echo"},
						"args":    []interface{}{"hello"},
					},
				},
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateArgoWorkflowSpec(spec)
	}
}

func BenchmarkValidateContainerSpec(b *testing.B) {
	spec := map[string]interface{}{
		"image":   "nvidia/cuda:11.8.0-base-ubuntu22.04",
		"command": []interface{}{"python3"},
		"args":    []interface{}{"train.py"},
		"resources": map[string]interface{}{
			"limits": map[string]interface{}{
				"memory":         "16Gi",
				"nvidia.com/gpu": "2",
			},
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ValidateContainerSpec(spec)
	}
}

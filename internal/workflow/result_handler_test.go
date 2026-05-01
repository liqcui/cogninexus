package workflow

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/liqcui/cogninexus/pkg/logger"
)

func TestMain(m *testing.M) {
	// Initialize logger for tests
	logger.Init(logger.Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	})
	os.Exit(m.Run())
}

func setupTestEnvironment(t *testing.T) (string, func()) {
	// Create temporary directory for test data
	tmpDir, err := os.MkdirTemp("", "workflow-test-*")
	require.NoError(t, err)

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return tmpDir, cleanup
}

func createTestTrainingMetrics(t *testing.T, tmpDir, workflowID string) {
	// Create workflow directory
	workflowDir := filepath.Join(tmpDir, workflowID)
	err := os.MkdirAll(workflowDir, 0755)
	require.NoError(t, err)

	// Create test metrics.json
	metrics := map[string]interface{}{
		"workflow_name": "test-pytorch-training",
		"job_type":      "pytorch-training",
		"status":        "success",
		"start_time":    "2024-05-15T10:00:00Z",
		"end_time":      "2024-05-15T14:30:00Z",
		"parameters": map[string]interface{}{
			"model_name":    "resnet50",
			"gpu_count":     4,
			"epochs":        100,
			"batch_size":    256,
			"learning_rate": 0.1,
			"optimizer":     "sgd",
		},
		"metrics": map[string]interface{}{
			"final_loss":          0.0234,
			"final_accuracy":      0.9512,
			"best_accuracy":       0.9534,
			"best_epoch":          95,
			"average_epoch_time":  162.5,
			"samples_per_second":  3942.3,
			"loss_history":        []float64{2.3, 1.8, 1.2, 0.8, 0.5, 0.3, 0.2, 0.15, 0.1, 0.08, 0.06, 0.04, 0.03, 0.025, 0.0234},
			"accuracy_history":    []float64{0.35, 0.52, 0.68, 0.78, 0.84, 0.88, 0.91, 0.93, 0.94, 0.945, 0.948, 0.950, 0.951, 0.9512},
		},
	}

	data, err := json.MarshalIndent(metrics, "", "  ")
	require.NoError(t, err)

	metricsPath := filepath.Join(workflowDir, "metrics.json")
	err = os.WriteFile(metricsPath, data, 0644)
	require.NoError(t, err)
}

func createTestBenchmarkSummary(t *testing.T, tmpDir, workflowID string) {
	// Create workflow directory
	workflowDir := filepath.Join(tmpDir, workflowID)
	err := os.MkdirAll(workflowDir, 0755)
	require.NoError(t, err)

	// Create test summary.json
	summary := map[string]interface{}{
		"workflow_id":   workflowID,
		"test_type":     "gpu-benchmark",
		"overall_score": 85.5,
		"gpu_count":     1,
		"system_info": map[string]interface{}{
			"hostname":        "test-node-1",
			"cpu_cores":       32,
			"memory_total_gb": 256,
		},
		"test_results": map[string]interface{}{
			"gpu-performance": map[string]interface{}{
				"gpu_name":      "NVIDIA A100",
				"gpu_memory_mb": 40960,
				"status":        "passed",
			},
			"cpu-stress": map[string]interface{}{
				"cpu_cores":        32,
				"duration_seconds": 60,
				"status":           "passed",
			},
		},
	}

	data, err := json.MarshalIndent(summary, "", "  ")
	require.NoError(t, err)

	summaryPath := filepath.Join(workflowDir, "summary.json")
	err = os.WriteFile(summaryPath, data, 0644)
	require.NoError(t, err)
}

func TestResultHandler_CollectTrainingResult(t *testing.T) {
	// Setup
	tmpDir, cleanup := setupTestEnvironment(t)
	defer cleanup()

	workflowID := "test-workflow-001"
	createTestTrainingMetrics(t, tmpDir, workflowID)

	// Create handler
	collector := NewResultCollector(tmpDir)
	handler := NewResultHandler(collector)

	// Create test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	// Test request
	req, err := http.NewRequest("POST", "/api/v1/results/training/"+workflowID+"/collect", nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var result TrainingResult
	err = json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)

	assert.Equal(t, workflowID, result.WorkflowID)
	assert.Equal(t, "test-pytorch-training", result.WorkflowName)
	assert.Equal(t, "pytorch-training", result.JobType)
	assert.Equal(t, "success", result.Status)
	assert.Equal(t, "resnet50", result.Parameters.ModelName)
	assert.Equal(t, 4, result.Parameters.GPUCount)
	assert.Equal(t, 100, result.Parameters.Epochs)
	assert.Equal(t, 0.0234, result.Metrics.FinalLoss)
	assert.Equal(t, 0.9512, result.Metrics.FinalAccuracy)
	assert.Len(t, result.Metrics.LossHistory, 15)
	assert.Len(t, result.Metrics.AccuracyHistory, 14)

	// Verify result was saved
	savedPath := filepath.Join(tmpDir, workflowID, "analyzed", "training_result.json")
	assert.FileExists(t, savedPath)
}

func TestResultHandler_CollectBenchmarkResult(t *testing.T) {
	// Setup
	tmpDir, cleanup := setupTestEnvironment(t)
	defer cleanup()

	workflowID := "test-benchmark-001"
	createTestBenchmarkSummary(t, tmpDir, workflowID)

	// Create handler
	collector := NewResultCollector(tmpDir)
	handler := NewResultHandler(collector)

	// Create test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	// Test request
	req, err := http.NewRequest("POST", "/api/v1/results/benchmark/"+workflowID+"/collect", nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var result BenchmarkResult
	err = json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)

	assert.Equal(t, workflowID, result.WorkflowID)
	assert.Equal(t, "gpu-benchmark", result.TestType)
	assert.Equal(t, 85.5, result.OverallScore)
	assert.Equal(t, "test-node-1", result.SystemInfo.Hostname)
	assert.Equal(t, 32, result.SystemInfo.CPUCores)
	assert.NotNil(t, result.GPUTest)
	assert.Equal(t, "NVIDIA A100", result.GPUTest.GPUName)
	assert.NotNil(t, result.CPUTest)
	assert.Equal(t, "passed", result.CPUTest.Status)

	// Verify result was saved
	savedPath := filepath.Join(tmpDir, workflowID, "analyzed", "benchmark_result.json")
	assert.FileExists(t, savedPath)
}

func TestResultHandler_GetResult(t *testing.T) {
	// Setup
	tmpDir, cleanup := setupTestEnvironment(t)
	defer cleanup()

	workflowID := "test-workflow-002"
	createTestTrainingMetrics(t, tmpDir, workflowID)

	// Create and save result first
	collector := NewResultCollector(tmpDir)
	result, err := collector.CollectTrainingResult(context.Background(), workflowID)
	require.NoError(t, err)
	err = collector.SaveResult(context.Background(), result)
	require.NoError(t, err)

	// Create handler
	handler := NewResultHandler(collector)

	// Create test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	// Test request
	req, err := http.NewRequest("GET", "/api/v1/results/"+workflowID, nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var retrievedResult TrainingResult
	err = json.Unmarshal(w.Body.Bytes(), &retrievedResult)
	require.NoError(t, err)

	assert.Equal(t, workflowID, retrievedResult.WorkflowID)
	assert.Equal(t, result.WorkflowName, retrievedResult.WorkflowName)
}

func TestResultHandler_GetResult_NotFound(t *testing.T) {
	// Setup
	tmpDir, cleanup := setupTestEnvironment(t)
	defer cleanup()

	collector := NewResultCollector(tmpDir)
	handler := NewResultHandler(collector)

	// Create test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	// Test request for non-existent workflow
	req, err := http.NewRequest("GET", "/api/v1/results/non-existent-workflow", nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusNotFound, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Contains(t, response, "error")
}

func TestResultCollector_CollectTrainingResult_FileNotFound(t *testing.T) {
	// Setup
	tmpDir, cleanup := setupTestEnvironment(t)
	defer cleanup()

	collector := NewResultCollector(tmpDir)

	// Try to collect from non-existent workflow
	_, err := collector.CollectTrainingResult(context.Background(), "non-existent-workflow")

	// Assertions
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "读取训练指标失败")
}

func TestResultCollector_SaveAndGetResult(t *testing.T) {
	// Setup
	tmpDir, cleanup := setupTestEnvironment(t)
	defer cleanup()

	collector := NewResultCollector(tmpDir)

	// Create test result
	result := &TrainingResult{
		WorkflowID:   "test-save-001",
		WorkflowName: "test-training",
		JobType:      "pytorch-training",
		Status:       "success",
		StartTime:    time.Now().Add(-4 * time.Hour),
		EndTime:      time.Now(),
		Duration:     4 * time.Hour,
		Parameters: TrainingParameters{
			ModelName:    "resnet18",
			GPUCount:     2,
			Epochs:       50,
			LearningRate: 0.01,
		},
		Metrics: TrainingMetrics{
			FinalLoss:     0.05,
			FinalAccuracy: 0.92,
		},
		CollectedAt: time.Now(),
	}

	// Save result
	err := collector.SaveResult(context.Background(), result)
	require.NoError(t, err)

	// Get result
	retrieved, err := collector.GetResult(context.Background(), "test-save-001")
	require.NoError(t, err)

	retrievedTraining, ok := retrieved.(*TrainingResult)
	require.True(t, ok)

	assert.Equal(t, result.WorkflowID, retrievedTraining.WorkflowID)
	assert.Equal(t, result.WorkflowName, retrievedTraining.WorkflowName)
	assert.Equal(t, result.Parameters.ModelName, retrievedTraining.Parameters.ModelName)
	assert.Equal(t, result.Metrics.FinalLoss, retrievedTraining.Metrics.FinalLoss)
}

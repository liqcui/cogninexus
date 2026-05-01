package ai

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/liqcui/cogninexus/internal/workflow"
	"github.com/liqcui/cogninexus/pkg/logger"
)

func init() {
	// Initialize logger for tests
	logger.Init(logger.Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	})
}

func TestAnalyzerHandler_AnalyzeTraining(t *testing.T) {
	// Create analyzer (without LLM for testing)
	analyzer := NewTrainingAnalyzer(nil, nil)
	handler := NewAnalyzerHandler(analyzer)

	// Create test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	// Create test training result
	trainingResult := workflow.TrainingResult{
		WorkflowID:   "test-training-001",
		WorkflowName: "resnet50-training",
		JobType:      "pytorch-training",
		StartTime:    time.Now().Add(-4 * time.Hour),
		EndTime:      time.Now(),
		Duration:     4 * time.Hour,
		Status:       "success",
		Parameters: workflow.TrainingParameters{
			ModelName:    "resnet50",
			GPUCount:     4,
			Epochs:       100,
			BatchSize:    256,
			LearningRate: 0.1,
			Optimizer:    "sgd",
		},
		Metrics: workflow.TrainingMetrics{
			FinalLoss:         0.0234,
			FinalAccuracy:     0.9512,
			BestAccuracy:      0.9534,
			BestEpoch:         95,
			AverageEpochTime:  162.5,
			SamplesPerSecond:  3942.3,
			LossHistory:       []float64{2.3, 1.8, 1.2, 0.8, 0.5, 0.3, 0.2, 0.15, 0.1, 0.08, 0.06, 0.04, 0.03, 0.025, 0.0234},
			AccuracyHistory:   []float64{0.35, 0.52, 0.68, 0.78, 0.84, 0.88, 0.91, 0.93, 0.94, 0.945, 0.948, 0.950, 0.951, 0.9512},
		},
		ResourceUsage: workflow.ResourceUsageMetrics{
			AverageGPUUtilization: 85.2,
			PeakGPUUtilization:    98.5,
			AverageGPUMemoryUsed:  20.5,
			PeakGPUMemoryUsed:     22.8,
			GPUMemoryTotal:        24.0,
			AverageCPUUtilization: 45.0,
			PeakCPUUtilization:    78.0,
			AverageMemoryUsed:     32.0,
			PeakMemoryUsed:        48.0,
		},
		CollectedAt: time.Now(),
	}

	// Marshal request body
	reqBody, err := json.Marshal(trainingResult)
	require.NoError(t, err)

	// Test request
	req, err := http.NewRequest("POST", "/api/v1/analysis/training", bytes.NewBuffer(reqBody))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Assertions
	assert.Equal(t, http.StatusOK, w.Code)

	var result AnalysisResult
	err = json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)

	assert.Equal(t, "test-training-001", result.WorkflowID)
	assert.Equal(t, "training", result.AnalysisType)
	assert.Greater(t, result.PerformanceScore, 0.0)
	assert.LessOrEqual(t, result.PerformanceScore, 100.0)
	assert.NotEmpty(t, result.PerformanceLevel)
	assert.GreaterOrEqual(t, len(result.Issues), 0)
	assert.GreaterOrEqual(t, len(result.Recommendations), 0)
}

func TestAnalyzerHandler_AnalyzeTraining_LowGPUUtilization(t *testing.T) {
	// Create analyzer
	analyzer := NewTrainingAnalyzer(nil, nil)
	handler := NewAnalyzerHandler(analyzer)

	// Create test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	// Create test training result with low GPU utilization
	trainingResult := workflow.TrainingResult{
		WorkflowID:   "test-low-gpu-001",
		WorkflowName: "slow-training",
		JobType:      "pytorch-training",
		Status:       "success",
		Parameters: workflow.TrainingParameters{
			ModelName: "simple-model",
			GPUCount:  1,
			Epochs:    10,
			BatchSize: 32,
		},
		Metrics: workflow.TrainingMetrics{
			FinalLoss:     0.5,
			FinalAccuracy: 0.75,
		},
		ResourceUsage: workflow.ResourceUsageMetrics{
			AverageGPUUtilization: 45.0, // Low GPU utilization
			PeakGPUUtilization:    60.0,
			AverageGPUMemoryUsed:  8.0,
			PeakGPUMemoryUsed:     10.0,
			GPUMemoryTotal:        24.0,
		},
		CollectedAt: time.Now(),
	}

	reqBody, err := json.Marshal(trainingResult)
	require.NoError(t, err)

	req, err := http.NewRequest("POST", "/api/v1/analysis/training", bytes.NewBuffer(reqBody))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result AnalysisResult
	err = json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)

	// Should detect low GPU utilization issue
	hasGPUUtilizationIssue := false
	for _, issue := range result.Issues {
		if issue.Category == "gpu_utilization" {
			hasGPUUtilizationIssue = true
			assert.Contains(t, issue.Description, "GPU平均利用率偏低")
			break
		}
	}
	assert.True(t, hasGPUUtilizationIssue, "应该检测到GPU利用率低的问题")

	// Should have recommendation to improve GPU utilization
	hasGPURecommendation := false
	for _, rec := range result.Recommendations {
		if rec.Category == "performance" && rec.Priority == "high" {
			hasGPURecommendation = true
			break
		}
	}
	assert.True(t, hasGPURecommendation, "应该有提升GPU利用率的建议")
}

func TestAnalyzerHandler_AnalyzeBenchmark(t *testing.T) {
	// Create analyzer
	analyzer := NewTrainingAnalyzer(nil, nil)
	handler := NewAnalyzerHandler(analyzer)

	// Create test router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	// Create test benchmark result
	benchmarkResult := workflow.BenchmarkResult{
		WorkflowID:   "test-benchmark-001",
		WorkflowName: "gpu-benchmark",
		TestType:     "gpu-benchmark",
		Status:       "success",
		StartTime:    time.Now().Add(-10 * time.Minute),
		EndTime:      time.Now(),
		Duration:     10 * time.Minute,
		SystemInfo: workflow.SystemInfo{
			Hostname:      "gpu-node-01",
			CPUCores:      32,
			MemoryTotalGB: 256,
			GPUModel:      "NVIDIA A100",
			GPUCount:      4,
		},
		GPUTest: &workflow.GPUTestResult{
			GPUName:         "NVIDIA A100-SXM4-40GB",
			GPUMemoryMB:     40960,
			DriverVersion:   "535.104.05",
			CUDAVersion:     "12.2",
			StressTestPass:  true,
			MemoryBandwidth: 1555.0,
			Status:          "passed",
		},
		CPUTest: &workflow.CPUTestResult{
			CPUCores:        32,
			DurationSeconds: 60,
			TotalOps:        1000000000,
			OpsPerSecond:    16666666.67,
			Status:          "passed",
		},
		OverallScore: 85.5,
		CollectedAt:  time.Now(),
	}

	reqBody, err := json.Marshal(benchmarkResult)
	require.NoError(t, err)

	req, err := http.NewRequest("POST", "/api/v1/analysis/benchmark", bytes.NewBuffer(reqBody))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result AnalysisResult
	err = json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)

	assert.Equal(t, "test-benchmark-001", result.WorkflowID)
	assert.Equal(t, "benchmark", result.AnalysisType)
	assert.Greater(t, result.PerformanceScore, 0.0)
	assert.NotEmpty(t, result.PerformanceLevel)
}

func TestAnalyzerHandler_AnalyzeTraining_InvalidRequest(t *testing.T) {
	analyzer := NewTrainingAnalyzer(nil, nil)
	handler := NewAnalyzerHandler(analyzer)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	// Send invalid JSON
	req, err := http.NewRequest("POST", "/api/v1/analysis/training", bytes.NewBufferString("invalid json"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Contains(t, response, "error")
	assert.Equal(t, "无效的请求数据", response["error"])
}

func TestAnalyzerHandler_AnalyzeBenchmark_InvalidRequest(t *testing.T) {
	analyzer := NewTrainingAnalyzer(nil, nil)
	handler := NewAnalyzerHandler(analyzer)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	v1 := router.Group("/api/v1")
	handler.RegisterRoutes(v1)

	// Send invalid JSON
	req, err := http.NewRequest("POST", "/api/v1/analysis/benchmark", bytes.NewBufferString("{"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAnalysisResult_PerformanceLevel(t *testing.T) {
	testCases := []struct {
		name          string
		gpuUtil       float64
		memoryUtil    float64
		expectedLevel string
		minScore      float64
		maxScore      float64
	}{
		{
			name:          "Excellent performance",
			gpuUtil:       95.0,
			memoryUtil:    85.0,
			expectedLevel: "excellent",
			minScore:      90.0,
			maxScore:      100.0,
		},
		{
			name:          "Good performance",
			gpuUtil:       80.0,
			memoryUtil:    70.0,
			expectedLevel: "good",
			minScore:      75.0,
			maxScore:      90.0,
		},
		{
			name:          "Average performance",
			gpuUtil:       65.0,
			memoryUtil:    60.0,
			expectedLevel: "average",
			minScore:      60.0,
			maxScore:      75.0,
		},
		{
			name:          "Poor performance",
			gpuUtil:       40.0,
			memoryUtil:    30.0,
			expectedLevel: "poor",
			minScore:      0.0,
			maxScore:      60.0,
		},
	}

	analyzer := NewTrainingAnalyzer(nil, nil)

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := workflow.TrainingResult{
				WorkflowID: "test-" + tc.name,
				Status:     "success",
				Parameters: workflow.TrainingParameters{
					GPUCount: 1,
				},
				Metrics: workflow.TrainingMetrics{
					FinalLoss:     0.1,
					FinalAccuracy: 0.85,
				},
				ResourceUsage: workflow.ResourceUsageMetrics{
					AverageGPUUtilization: tc.gpuUtil,
					GPUMemoryTotal:        24.0,
					AverageGPUMemoryUsed:  24.0 * tc.memoryUtil / 100.0,
				},
			}

			analysis, err := analyzer.AnalyzeTraining(nil, &result)
			require.NoError(t, err)

			assert.Equal(t, tc.expectedLevel, analysis.PerformanceLevel)
			assert.GreaterOrEqual(t, analysis.PerformanceScore, tc.minScore)
			assert.LessOrEqual(t, analysis.PerformanceScore, tc.maxScore)
		})
	}
}

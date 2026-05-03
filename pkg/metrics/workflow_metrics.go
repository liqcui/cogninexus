package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	WorkflowSubmissionsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cogninexus_workflow_submissions_total",
			Help: "Total number of workflow submissions",
		},
		[]string{"template", "tenant_id", "status"},
	)

	WorkflowDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "cogninexus_workflow_duration_seconds",
			Help:    "Workflow execution duration in seconds",
			Buckets: prometheus.ExponentialBuckets(60, 2, 10),
		},
		[]string{"template", "tenant_id", "status"},
	)

	AIAnalysisDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "cogninexus_ai_analysis_duration_seconds",
			Help:    "AI analysis duration in seconds",
			Buckets: prometheus.ExponentialBuckets(1, 2, 10),
		},
		[]string{"model", "tenant_id"},
	)

	AIAnalysisCostTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cogninexus_ai_analysis_cost_total",
			Help: "Total AI analysis cost in CNY",
		},
		[]string{"model", "tenant_id"},
	)

	ReportGenerationDurationSeconds = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "cogninexus_report_generation_duration_seconds",
			Help:    "Report generation duration in seconds",
			Buckets: prometheus.ExponentialBuckets(1, 2, 8),
		},
		[]string{"format", "tenant_id"},
	)

	TrainingGPUHoursTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cogninexus_training_gpu_hours_total",
			Help: "Total GPU hours used for training",
		},
		[]string{"gpu_model", "tenant_id"},
	)

	ActiveWorkflowsGauge = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cogninexus_active_workflows",
			Help: "Number of active workflows",
		},
		[]string{"template", "tenant_id", "phase"},
	)
)

func RecordWorkflowSubmission(template, tenantID, status string) {
	WorkflowSubmissionsTotal.WithLabelValues(template, tenantID, status).Inc()
}

func RecordWorkflowDuration(template, tenantID, status string, duration float64) {
	WorkflowDurationSeconds.WithLabelValues(template, tenantID, status).Observe(duration)
}

func RecordAIAnalysis(model, tenantID string, duration, cost float64) {
	AIAnalysisDurationSeconds.WithLabelValues(model, tenantID).Observe(duration)
	AIAnalysisCostTotal.WithLabelValues(model, tenantID).Add(cost)
}

func RecordReportGeneration(format, tenantID string, duration float64) {
	ReportGenerationDurationSeconds.WithLabelValues(format, tenantID).Observe(duration)
}

func RecordTrainingGPUHours(gpuModel, tenantID string, hours float64) {
	TrainingGPUHoursTotal.WithLabelValues(gpuModel, tenantID).Add(hours)
}

func UpdateActiveWorkflows(template, tenantID, phase string, count float64) {
	ActiveWorkflowsGauge.WithLabelValues(template, tenantID, phase).Set(count)
}

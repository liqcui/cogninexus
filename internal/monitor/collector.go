package monitor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// MetricsCollector interfaces with Prometheus/VictoriaMetrics
type MetricsCollector struct {
	prometheusURL string
	httpClient    *http.Client
	logger        *zap.Logger
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(prometheusURL string) *MetricsCollector {
	return &MetricsCollector{
		prometheusURL: prometheusURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger.Get().With(zap.String("component", "metrics-collector")),
	}
}

// PrometheusQueryResult represents a Prometheus query result
type PrometheusQueryResult struct {
	Status string `json:"status"`
	Data   struct {
		ResultType string `json:"resultType"`
		Result     []struct {
			Metric map[string]string `json:"metric"`
			Value  []interface{}     `json:"value"`  // [timestamp, value]
			Values [][]interface{}   `json:"values"` // [[timestamp, value], ...]
		} `json:"result"`
	} `json:"data"`
}

// Query executes a PromQL query
func (c *MetricsCollector) Query(ctx context.Context, query string) ([]MetricsQueryResult, error) {
	c.logger.Debug("Executing Prometheus query", zap.String("query", query))

	// Build query URL
	queryURL := fmt.Sprintf("%s/api/v1/query", c.prometheusURL)
	params := url.Values{}
	params.Add("query", query)

	req, err := http.NewRequestWithContext(ctx, "GET", queryURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("Prometheus query failed", zap.Error(err))
		return nil, fmt.Errorf("prometheus query failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("prometheus returned error status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result PrometheusQueryResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode prometheus response: %w", err)
	}

	if result.Status != "success" {
		return nil, fmt.Errorf("prometheus query failed with status: %s", result.Status)
	}

	// Convert to our format
	results := make([]MetricsQueryResult, len(result.Data.Result))
	for i, r := range result.Data.Result {
		results[i] = MetricsQueryResult{
			Metric: r.Metric,
		}

		// Handle instant query result
		if len(r.Value) > 0 {
			results[i].Values = [][]interface{}{r.Value}
		}

		// Handle range query result
		if len(r.Values) > 0 {
			results[i].Values = r.Values
		}
	}

	return results, nil
}

// QueryRange executes a PromQL range query
func (c *MetricsCollector) QueryRange(ctx context.Context, query string, start, end time.Time, step time.Duration) ([]MetricsQueryResult, error) {
	c.logger.Debug("Executing Prometheus range query",
		zap.String("query", query),
		zap.Time("start", start),
		zap.Time("end", end),
		zap.Duration("step", step),
	)

	// Build query URL
	queryURL := fmt.Sprintf("%s/api/v1/query_range", c.prometheusURL)
	params := url.Values{}
	params.Add("query", query)
	params.Add("start", fmt.Sprintf("%d", start.Unix()))
	params.Add("end", fmt.Sprintf("%d", end.Unix()))
	params.Add("step", fmt.Sprintf("%.0fs", step.Seconds()))

	req, err := http.NewRequestWithContext(ctx, "GET", queryURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("Prometheus range query failed", zap.Error(err))
		return nil, fmt.Errorf("prometheus range query failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("prometheus returned error status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var result PrometheusQueryResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode prometheus response: %w", err)
	}

	if result.Status != "success" {
		return nil, fmt.Errorf("prometheus query failed with status: %s", result.Status)
	}

	// Convert to our format
	results := make([]MetricsQueryResult, len(result.Data.Result))
	for i, r := range result.Data.Result {
		results[i] = MetricsQueryResult{
			Metric: r.Metric,
			Values: r.Values,
		}
	}

	return results, nil
}

// GetGPUMetrics retrieves GPU metrics from DCGM exporter
func (c *MetricsCollector) GetGPUMetrics(ctx context.Context) ([]*GPUMetrics, error) {
	c.logger.Debug("Fetching GPU metrics")

	// Query GPU utilization
	query := `dcgm_gpu_utilization`
	results, err := c.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	metrics := make([]*GPUMetrics, 0)
	for _, result := range results {
		if len(result.Values) == 0 {
			continue
		}

		metric := &GPUMetrics{
			NodeName:  result.Metric["node"],
			GPUID:     result.Metric["gpu"],
			Timestamp: time.Now(),
		}

		// Parse utilization value
		if len(result.Values[0]) >= 2 {
			if val, ok := result.Values[0][1].(string); ok {
				fmt.Sscanf(val, "%f", &metric.Utilization)
			}
		}

		metrics = append(metrics, metric)
	}

	// TODO: Fetch additional GPU metrics (memory, temperature, power, etc.)
	// This would involve multiple Prometheus queries similar to above

	return metrics, nil
}

// GetSystemMetrics retrieves system-level metrics
func (c *MetricsCollector) GetSystemMetrics(ctx context.Context) (*SystemMetrics, error) {
	c.logger.Debug("Fetching system metrics")

	metrics := &SystemMetrics{
		Timestamp: time.Now(),
	}

	// CPU utilization
	query := `100 - (avg(irate(node_cpu_seconds_total{mode="idle"}[5m])) * 100)`
	results, err := c.Query(ctx, query)
	if err == nil && len(results) > 0 && len(results[0].Values) > 0 {
		if val, ok := results[0].Values[0][1].(string); ok {
			fmt.Sscanf(val, "%f", &metrics.CPUUtilization)
		}
	}

	// Memory utilization
	query = `(1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)) * 100`
	results, err = c.Query(ctx, query)
	if err == nil && len(results) > 0 && len(results[0].Values) > 0 {
		if val, ok := results[0].Values[0][1].(string); ok {
			fmt.Sscanf(val, "%f", &metrics.MemoryUtilization)
		}
	}

	// Disk utilization
	query = `(1 - (node_filesystem_avail_bytes{mountpoint="/"} / node_filesystem_size_bytes{mountpoint="/"})) * 100`
	results, err = c.Query(ctx, query)
	if err == nil && len(results) > 0 && len(results[0].Values) > 0 {
		if val, ok := results[0].Values[0][1].(string); ok {
			fmt.Sscanf(val, "%f", &metrics.DiskUtilization)
		}
	}

	return metrics, nil
}

// GetServiceMetrics retrieves service-level metrics
func (c *MetricsCollector) GetServiceMetrics(ctx context.Context, serviceName string) (*ServiceMetrics, error) {
	c.logger.Debug("Fetching service metrics", zap.String("service", serviceName))

	metrics := &ServiceMetrics{
		ServiceName: serviceName,
		Timestamp:   time.Now(),
	}

	// Request count
	query := fmt.Sprintf(`sum(rate(http_requests_total{service="%s"}[5m]))`, serviceName)
	results, err := c.Query(ctx, query)
	if err == nil && len(results) > 0 && len(results[0].Values) > 0 {
		if val, ok := results[0].Values[0][1].(string); ok {
			var rate float64
			fmt.Sscanf(val, "%f", &rate)
			metrics.RequestCount = int64(rate * 300) // 5 minutes
		}
	}

	// Error rate
	query = fmt.Sprintf(`sum(rate(http_requests_total{service="%s",status=~"5.."}[5m])) / sum(rate(http_requests_total{service="%s"}[5m])) * 100`, serviceName, serviceName)
	results, err = c.Query(ctx, query)
	if err == nil && len(results) > 0 && len(results[0].Values) > 0 {
		if val, ok := results[0].Values[0][1].(string); ok {
			fmt.Sscanf(val, "%f", &metrics.ErrorRate)
		}
	}

	// P95 response time
	query = fmt.Sprintf(`histogram_quantile(0.95, rate(http_request_duration_seconds_bucket{service="%s"}[5m])) * 1000`, serviceName)
	results, err = c.Query(ctx, query)
	if err == nil && len(results) > 0 && len(results[0].Values) > 0 {
		if val, ok := results[0].Values[0][1].(string); ok {
			fmt.Sscanf(val, "%f", &metrics.P95ResponseTime)
		}
	}

	// P99 response time
	query = fmt.Sprintf(`histogram_quantile(0.99, rate(http_request_duration_seconds_bucket{service="%s"}[5m])) * 1000`, serviceName)
	results, err = c.Query(ctx, query)
	if err == nil && len(results) > 0 && len(results[0].Values) > 0 {
		if val, ok := results[0].Values[0][1].(string); ok {
			fmt.Sscanf(val, "%f", &metrics.P99ResponseTime)
		}
	}

	return metrics, nil
}

// EvaluateAlertRule evaluates an alert rule against current metrics
func (c *MetricsCollector) EvaluateAlertRule(ctx context.Context, rule *AlertRule) (bool, float64, error) {
	c.logger.Debug("Evaluating alert rule",
		zap.String("rule_id", rule.ID),
		zap.String("query", rule.Query),
	)

	// Execute query
	results, err := c.Query(ctx, rule.Query)
	if err != nil {
		return false, 0, err
	}

	if len(results) == 0 || len(results[0].Values) == 0 {
		return false, 0, nil
	}

	// Get the latest value
	var value float64
	if val, ok := results[0].Values[0][1].(string); ok {
		fmt.Sscanf(val, "%f", &value)
	}

	// Compare with threshold
	triggered := false
	switch rule.Comparison {
	case ">":
		triggered = value > rule.Threshold
	case ">=":
		triggered = value >= rule.Threshold
	case "<":
		triggered = value < rule.Threshold
	case "<=":
		triggered = value <= rule.Threshold
	case "==":
		triggered = value == rule.Threshold
	case "!=":
		triggered = value != rule.Threshold
	}

	return triggered, value, nil
}

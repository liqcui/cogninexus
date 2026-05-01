package monitor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// Notifier handles alert notifications
type Notifier struct {
	httpClient *http.Client
	logger     *zap.Logger
}

// NewNotifier creates a new notifier
func NewNotifier() *Notifier {
	return &Notifier{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger.Get().With(zap.String("component", "notifier")),
	}
}

// SendAlert sends an alert notification through configured channels
func (n *Notifier) SendAlert(ctx context.Context, alert *Alert, channels []*NotificationChannel) error {
	n.logger.Info("Sending alert notification",
		zap.String("alert_id", alert.ID),
		zap.String("severity", string(alert.Severity)),
		zap.Int("channels", len(channels)),
	)

	errors := make([]error, 0)

	for _, channel := range channels {
		if !channel.Enabled {
			continue
		}

		var err error
		switch channel.Type {
		case "webhook":
			err = n.sendWebhook(ctx, alert, channel)
		case "email":
			err = n.sendEmail(ctx, alert, channel)
		case "slack":
			err = n.sendSlack(ctx, alert, channel)
		case "dingtalk":
			err = n.sendDingTalk(ctx, alert, channel)
		default:
			err = fmt.Errorf("unsupported channel type: %s", channel.Type)
		}

		if err != nil {
			n.logger.Error("Failed to send notification",
				zap.String("channel", channel.Name),
				zap.String("type", channel.Type),
				zap.Error(err),
			)
			errors = append(errors, err)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to send to %d channels", len(errors))
	}

	return nil
}

// sendWebhook sends a webhook notification
func (n *Notifier) sendWebhook(ctx context.Context, alert *Alert, channel *NotificationChannel) error {
	webhookURL, ok := channel.Config["url"].(string)
	if !ok {
		return fmt.Errorf("webhook URL not configured")
	}

	// Build webhook payload
	payload := map[string]interface{}{
		"alert_id":    alert.ID,
		"name":        alert.Name,
		"description": alert.Description,
		"severity":    alert.Severity,
		"status":      alert.Status,
		"value":       alert.Value,
		"threshold":   alert.Threshold,
		"starts_at":   alert.StartsAt,
		"labels":      alert.Labels,
		"annotations": alert.Annotations,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Add custom headers if configured
	if headers, ok := channel.Config["headers"].(map[string]interface{}); ok {
		for key, value := range headers {
			if strValue, ok := value.(string); ok {
				req.Header.Set(key, strValue)
			}
		}
	}

	resp, err := n.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("webhook request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("webhook returned error status: %d", resp.StatusCode)
	}

	n.logger.Info("Webhook notification sent",
		zap.String("url", webhookURL),
		zap.String("alert_id", alert.ID),
	)

	return nil
}

// sendEmail sends an email notification
func (n *Notifier) sendEmail(ctx context.Context, alert *Alert, channel *NotificationChannel) error {
	// TODO: Implement email sending via SMTP
	n.logger.Info("Email notification (not implemented)",
		zap.String("alert_id", alert.ID),
	)
	return nil
}

// sendSlack sends a Slack notification
func (n *Notifier) sendSlack(ctx context.Context, alert *Alert, channel *NotificationChannel) error {
	webhookURL, ok := channel.Config["webhook_url"].(string)
	if !ok {
		return fmt.Errorf("Slack webhook URL not configured")
	}

	// Build Slack message
	color := "good"
	switch alert.Severity {
	case AlertSeverityWarning:
		color = "warning"
	case AlertSeverityError, AlertSeverityCritical:
		color = "danger"
	}

	message := map[string]interface{}{
		"attachments": []map[string]interface{}{
			{
				"color":  color,
				"title":  alert.Name,
				"text":   alert.Description,
				"fields": []map[string]interface{}{
					{"title": "Severity", "value": alert.Severity, "short": true},
					{"title": "Status", "value": alert.Status, "short": true},
					{"title": "Value", "value": fmt.Sprintf("%.2f", alert.Value), "short": true},
					{"title": "Threshold", "value": fmt.Sprintf("%.2f", alert.Threshold), "short": true},
				},
				"ts": alert.StartsAt.Unix(),
			},
		},
	}

	payloadBytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal Slack payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := n.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("Slack request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Slack returned error status: %d", resp.StatusCode)
	}

	n.logger.Info("Slack notification sent",
		zap.String("alert_id", alert.ID),
	)

	return nil
}

// sendDingTalk sends a DingTalk notification
func (n *Notifier) sendDingTalk(ctx context.Context, alert *Alert, channel *NotificationChannel) error {
	webhookURL, ok := channel.Config["webhook_url"].(string)
	if !ok {
		return fmt.Errorf("DingTalk webhook URL not configured")
	}

	// Build DingTalk message
	message := map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]interface{}{
			"title": alert.Name,
			"text": fmt.Sprintf(
				"## %s\n\n"+
					"**Description**: %s\n\n"+
					"**Severity**: %s\n\n"+
					"**Status**: %s\n\n"+
					"**Value**: %.2f\n\n"+
					"**Threshold**: %.2f\n\n"+
					"**Time**: %s",
				alert.Name,
				alert.Description,
				alert.Severity,
				alert.Status,
				alert.Value,
				alert.Threshold,
				alert.StartsAt.Format("2006-01-02 15:04:05"),
			),
		},
	}

	payloadBytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal DingTalk payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := n.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("DingTalk request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("DingTalk returned error status: %d", resp.StatusCode)
	}

	n.logger.Info("DingTalk notification sent",
		zap.String("alert_id", alert.ID),
	)

	return nil
}

package email

import (
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestEmailService_buildReportEmailBody(t *testing.T) {
	config := &Config{
		FromAddress: "test@example.com",
		FromName:    "Test",
	}

	service := NewService(config, zap.NewNop())

	body := service.buildReportEmailBody("Test Report", "report-123", time.Now())

	if body == "" {
		t.Error("Expected non-empty email body")
	}

	if !strings.Contains(body, "Test Report") {
		t.Error("Expected email body to contain report name")
	}

	if !strings.Contains(body, "report-123") {
		t.Error("Expected email body to contain report ID")
	}
}

func TestEmailService_buildAlertEmailBody(t *testing.T) {
	config := &Config{
		FromAddress: "test@example.com",
		FromName:    "Test",
	}

	service := NewService(config, zap.NewNop())

	tests := []struct {
		name     string
		severity string
		wantWord string
	}{
		{"critical alert", "critical", "critical"},
		{"warning alert", "warning", "warning"},
		{"info alert", "info", "info"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := service.buildAlertEmailBody("Test Alert", tt.severity, "Test message", time.Now())

			if body == "" {
				t.Error("Expected non-empty email body")
			}

			if !strings.Contains(strings.ToLower(body), tt.wantWord) {
				t.Errorf("Expected email body to contain %s", tt.wantWord)
			}
		})
	}
}

func TestEmailService_buildMessage(t *testing.T) {
	config := &Config{
		FromAddress: "from@example.com",
		FromName:    "Sender",
	}

	service := NewService(config, zap.NewNop())

	to := []string{"recipient@example.com"}
	subject := "Test Subject"
	body := "Test Body"

	msg := service.buildMessage(to, subject, body, false)

	msgStr := string(msg)

	if !strings.Contains(msgStr, "From: Sender <from@example.com>") {
		t.Error("Expected From header in message")
	}

	if !strings.Contains(msgStr, "To: recipient@example.com") {
		t.Error("Expected To header in message")
	}

	if !strings.Contains(msgStr, "Subject: Test Subject") {
		t.Error("Expected Subject header in message")
	}

	if !strings.Contains(msgStr, "Test Body") {
		t.Error("Expected body in message")
	}
}

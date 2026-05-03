package email

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"html/template"
	"net/smtp"
	"strings"
	"time"

	"go.uber.org/zap"
)

// Service handles email sending
type Service struct {
	config *Config
	logger *zap.Logger
}

// Config holds email configuration
type Config struct {
	SMTPHost     string
	SMTPPort     int
	Username     string
	Password     string
	FromAddress  string
	FromName     string
	UseTLS       bool
	UseStartTLS  bool
}

// NewService creates a new email service
func NewService(config *Config, logger *zap.Logger) *Service {
	return &Service{
		config: config,
		logger: logger,
	}
}

// SendEmail sends an email
func (s *Service) SendEmail(ctx context.Context, to []string, subject, body string, isHTML bool) error {
	msg := s.buildMessage(to, subject, body, isHTML)

	auth := smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.SMTPHost)
	addr := fmt.Sprintf("%s:%d", s.config.SMTPHost, s.config.SMTPPort)

	// Use TLS if configured
	if s.config.UseTLS {
		return s.sendWithTLS(addr, auth, to, msg)
	}

	// Use STARTTLS if configured
	if s.config.UseStartTLS {
		return s.sendWithStartTLS(addr, auth, to, msg)
	}

	// Plain SMTP
	return smtp.SendMail(addr, auth, s.config.FromAddress, to, msg)
}

// SendReportEmail sends a report email with attachments
func (s *Service) SendReportEmail(ctx context.Context, recipients []string, reportID, reportName string, attachments []byte) error {
	subject := fmt.Sprintf("Report: %s", reportName)
	body := s.buildReportEmailBody(reportName, reportID, time.Now())

	// For now, send without attachments (can be enhanced later)
	return s.SendEmail(ctx, recipients, subject, body, true)
}

// SendAlertEmail sends an alert notification email
func (s *Service) SendAlertEmail(ctx context.Context, recipients []string, alertName, severity, message string) error {
	subject := fmt.Sprintf("[%s] Alert: %s", strings.ToUpper(severity), alertName)
	body := s.buildAlertEmailBody(alertName, severity, message, time.Now())

	return s.SendEmail(ctx, recipients, subject, body, true)
}

// SendWelcomeEmail sends a welcome email to new users
func (s *Service) SendWelcomeEmail(ctx context.Context, to, username string) error {
	subject := "Welcome to CogniNexus"
	body := s.buildWelcomeEmailBody(username)

	return s.SendEmail(ctx, []string{to}, subject, body, true)
}

// SendPasswordResetEmail sends a password reset email
func (s *Service) SendPasswordResetEmail(ctx context.Context, to, resetToken string) error {
	subject := "Password Reset Request"
	body := s.buildPasswordResetEmailBody(resetToken)

	return s.SendEmail(ctx, []string{to}, subject, body, true)
}

// buildMessage builds the email message
func (s *Service) buildMessage(to []string, subject, body string, isHTML bool) []byte {
	var msg bytes.Buffer

	msg.WriteString(fmt.Sprintf("From: %s <%s>\r\n", s.config.FromName, s.config.FromAddress))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(to, ",")))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-Version: 1.0\r\n")

	if isHTML {
		msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	} else {
		msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	}

	msg.WriteString("\r\n")
	msg.WriteString(body)

	return msg.Bytes()
}

// sendWithTLS sends email using TLS
func (s *Service) sendWithTLS(addr string, auth smtp.Auth, to []string, msg []byte) error {
	tlsConfig := &tls.Config{
		ServerName: s.config.SMTPHost,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("failed to dial with TLS: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, s.config.SMTPHost)
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer client.Close()

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("failed to authenticate: %w", err)
	}

	if err := client.Mail(s.config.FromAddress); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	for _, addr := range to {
		if err := client.Rcpt(addr); err != nil {
			return fmt.Errorf("failed to add recipient %s: %w", addr, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}

	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	return client.Quit()
}

// sendWithStartTLS sends email using STARTTLS
func (s *Service) sendWithStartTLS(addr string, auth smtp.Auth, to []string, msg []byte) error {
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("failed to dial: %w", err)
	}
	defer client.Close()

	if err := client.StartTLS(&tls.Config{ServerName: s.config.SMTPHost}); err != nil {
		return fmt.Errorf("failed to start TLS: %w", err)
	}

	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("failed to authenticate: %w", err)
	}

	if err := client.Mail(s.config.FromAddress); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	for _, addr := range to {
		if err := client.Rcpt(addr); err != nil {
			return fmt.Errorf("failed to add recipient %s: %w", addr, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}

	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	return client.Quit()
}

// buildReportEmailBody builds the report email body
func (s *Service) buildReportEmailBody(reportName, reportID string, generatedAt time.Time) string {
	tmpl := template.Must(template.New("report").Parse(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #1890ff; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background: #f5f5f5; }
        .footer { text-align: center; padding: 20px; font-size: 12px; color: #666; }
        .button { display: inline-block; padding: 10px 20px; background: #1890ff; color: white; text-decoration: none; border-radius: 4px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>CogniNexus Report</h1>
        </div>
        <div class="content">
            <h2>{{.ReportName}}</h2>
            <p><strong>Report ID:</strong> {{.ReportID}}</p>
            <p><strong>Generated At:</strong> {{.GeneratedAt}}</p>
            <p>Your scheduled report has been generated successfully. You can view it in the CogniNexus dashboard.</p>
            <p style="text-align: center; margin-top: 30px;">
                <a href="https://app.cogninexus.com/reports/{{.ReportID}}" class="button">View Report</a>
            </p>
        </div>
        <div class="footer">
            <p>This is an automated email from CogniNexus. Please do not reply.</p>
        </div>
    </div>
</body>
</html>
`))

	var buf bytes.Buffer
	tmpl.Execute(&buf, map[string]string{
		"ReportName":  reportName,
		"ReportID":    reportID,
		"GeneratedAt": generatedAt.Format("2006-01-02 15:04:05"),
	})

	return buf.String()
}

// buildAlertEmailBody builds the alert email body
func (s *Service) buildAlertEmailBody(alertName, severity, message string, timestamp time.Time) string {
	severityColor := map[string]string{
		"critical": "#ff4d4f",
		"warning":  "#faad14",
		"info":     "#1890ff",
	}

	color := severityColor[severity]
	if color == "" {
		color = "#666"
	}

	tmpl := template.Must(template.New("alert").Parse(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: {{.Color}}; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background: #f5f5f5; }
        .alert-box { background: white; padding: 15px; margin: 10px 0; border-left: 4px solid {{.Color}}; }
        .footer { text-align: center; padding: 20px; font-size: 12px; color: #666; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>⚠️ Alert Notification</h1>
        </div>
        <div class="content">
            <div class="alert-box">
                <h2>{{.AlertName}}</h2>
                <p><strong>Severity:</strong> <span style="color: {{.Color}}; text-transform: uppercase;">{{.Severity}}</span></p>
                <p><strong>Time:</strong> {{.Timestamp}}</p>
                <p><strong>Message:</strong></p>
                <p>{{.Message}}</p>
            </div>
            <p style="margin-top: 20px;">Please check the CogniNexus dashboard for more details and take appropriate action.</p>
        </div>
        <div class="footer">
            <p>This is an automated alert from CogniNexus. Please do not reply.</p>
        </div>
    </div>
</body>
</html>
`))

	var buf bytes.Buffer
	tmpl.Execute(&buf, map[string]string{
		"AlertName": alertName,
		"Severity":  severity,
		"Message":   message,
		"Timestamp": timestamp.Format("2006-01-02 15:04:05"),
		"Color":     color,
	})

	return buf.String()
}

// buildWelcomeEmailBody builds the welcome email body
func (s *Service) buildWelcomeEmailBody(username string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h1>Welcome to CogniNexus, %s!</h1>
        <p>Thank you for joining CogniNexus, the enterprise GPU resource management platform.</p>
        <p>Get started by:</p>
        <ul>
            <li>Setting up your first GPU pool</li>
            <li>Creating your first workflow</li>
            <li>Exploring our AI models integration</li>
        </ul>
        <p>If you need help, check our documentation or contact support.</p>
        <p>Best regards,<br>The CogniNexus Team</p>
    </div>
</body>
</html>
`, username)
}

// buildPasswordResetEmailBody builds the password reset email body
func (s *Service) buildPasswordResetEmailBody(resetToken string) string {
	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h1>Password Reset Request</h1>
        <p>You requested to reset your password for your CogniNexus account.</p>
        <p>Click the link below to reset your password (valid for 1 hour):</p>
        <p><a href="https://app.cogninexus.com/reset-password?token=%s" style="display: inline-block; padding: 10px 20px; background: #1890ff; color: white; text-decoration: none; border-radius: 4px;">Reset Password</a></p>
        <p>If you didn't request this, please ignore this email.</p>
        <p>Best regards,<br>The CogniNexus Team</p>
    </div>
</body>
</html>
`, resetToken)
}

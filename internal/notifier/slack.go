package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/dhruv7539/deployiq/internal/agent"
)

// Notifier defines the interface for sending notifications.
type Notifier interface {
	SendDiagnosis(ctx context.Context, diagnosis *agent.Diagnosis, dc DiagnosisContext) error
}

// DiagnosisContext holds context for the notification.
type DiagnosisContext struct {
	Release    string
	Namespace  string
	Image      string
	RunbookURL string
}

// slackNotifier sends structured Slack messages.
type slackNotifier struct {
	webhookURL string
	channel    string
	httpClient *http.Client
	logger     *slog.Logger
}

// NewSlackNotifier creates a Slack notifier.
// TODO(human): Set SLACK_WEBHOOK_URL env var
func NewSlackNotifier(webhookURL, channel string) Notifier {
	if webhookURL == "" {
		slog.Warn("no Slack webhook URL configured, using stdout notifier")
		return NewStdoutNotifier()
	}
	return &slackNotifier{
		webhookURL: webhookURL,
		channel:    channel,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		logger:     slog.Default(),
	}
}

func (n *slackNotifier) SendDiagnosis(ctx context.Context, diagnosis *agent.Diagnosis, dc DiagnosisContext) error {
	color := severityColor(diagnosis.Severity)

	payload := map[string]interface{}{
		"channel": n.channel,
		"attachments": []map[string]interface{}{
			{
				"color": color,
				"title": fmt.Sprintf("DeployIQ Alert: %s in %s", dc.Release, dc.Namespace),
				"fields": []map[string]string{
					{"title": "Severity", "value": diagnosis.Severity, "short": "true"},
					{"title": "Image", "value": dc.Image, "short": "true"},
					{"title": "Summary", "value": diagnosis.Summary, "short": "false"},
					{"title": "Root Cause", "value": diagnosis.RootCause, "short": "false"},
					{"title": "Recommended Action", "value": diagnosis.RecommendedAction, "short": "false"},
				},
				"footer": "DeployIQ",
				"ts":     time.Now().Unix(),
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("slack.SendDiagnosis: marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("slack.SendDiagnosis: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("slack.SendDiagnosis: HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack.SendDiagnosis: unexpected status %d", resp.StatusCode)
	}

	n.logger.Info("slack notification sent", "release", dc.Release, "severity", diagnosis.Severity)
	return nil
}

func severityColor(severity string) string {
	switch severity {
	case "critical":
		return "danger"
	case "warning":
		return "warning"
	default:
		return "good"
	}
}

// stdoutNotifier logs notifications to stdout (for use without Slack credentials).
type stdoutNotifier struct {
	logger *slog.Logger
}

// NewStdoutNotifier creates a notifier that logs to stdout.
func NewStdoutNotifier() Notifier {
	return &stdoutNotifier{logger: slog.Default()}
}

func (n *stdoutNotifier) SendDiagnosis(_ context.Context, diagnosis *agent.Diagnosis, dc DiagnosisContext) error {
	n.logger.Info("DIAGNOSIS",
		"release", dc.Release,
		"namespace", dc.Namespace,
		"severity", diagnosis.Severity,
		"summary", diagnosis.Summary,
		"root_cause", diagnosis.RootCause,
		"recommended_action", diagnosis.RecommendedAction,
		"rollback_performed", diagnosis.RollbackPerformed,
	)
	return nil
}

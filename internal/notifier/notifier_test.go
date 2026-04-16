package notifier

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dhruv7539/deployiq/internal/agent"
)

func TestStdoutNotifier_SendDiagnosis(t *testing.T) {
	n := NewStdoutNotifier()

	tests := []struct {
		name      string
		diagnosis *agent.Diagnosis
		context   DiagnosisContext
	}{
		{
			name: "critical diagnosis",
			diagnosis: &agent.Diagnosis{
				Severity:          "critical",
				Summary:           "Service is down",
				RootCause:         "OOM kill",
				RecommendedAction: "Rollback immediately",
				RollbackPerformed: true,
			},
			context: DiagnosisContext{
				Release:   "api-server",
				Namespace: "production",
				Image:     "ghcr.io/myorg/api:v2.0.0",
			},
		},
		{
			name: "warning diagnosis",
			diagnosis: &agent.Diagnosis{
				Severity:          "warning",
				Summary:           "High latency",
				RootCause:         "Database slow queries",
				RecommendedAction: "Investigate DB",
			},
			context: DiagnosisContext{
				Release:   "web-frontend",
				Namespace: "staging",
				Image:     "ghcr.io/myorg/web:v1.5.0",
			},
		},
		{
			name: "info diagnosis",
			diagnosis: &agent.Diagnosis{
				Severity:          "info",
				Summary:           "Minor CPU spike",
				RootCause:         "Traffic burst",
				RecommendedAction: "Monitor HPA scaling",
			},
			context: DiagnosisContext{
				Release:   "worker",
				Namespace: "default",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := n.SendDiagnosis(context.Background(), tt.diagnosis, tt.context)
			require.NoError(t, err)
		})
	}
}

func TestNewSlackNotifier_FallsBackToStdout(t *testing.T) {
	n := NewSlackNotifier("", "")
	assert.IsType(t, &stdoutNotifier{}, n)
}

func TestSeverityColor(t *testing.T) {
	tests := []struct {
		severity string
		color    string
	}{
		{"critical", "danger"},
		{"warning", "warning"},
		{"info", "good"},
		{"unknown", "good"},
	}

	for _, tt := range tests {
		t.Run(tt.severity, func(t *testing.T) {
			assert.Equal(t, tt.color, severityColor(tt.severity))
		})
	}
}

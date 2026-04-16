package observability

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAppMetrics_Registration(t *testing.T) {
	reg := prometheus.NewRegistry()
	metrics := NewAppMetrics(reg)
	require.NotNil(t, metrics)

	assert.NotNil(t, metrics.DeploysTotal)
	assert.NotNil(t, metrics.DeployDurationSeconds)
	assert.NotNil(t, metrics.RollbacksTotal)
	assert.NotNil(t, metrics.AgentDiagnosesTotal)
	assert.NotNil(t, metrics.HealthCheckFailures)
	assert.NotNil(t, metrics.ActiveDeployments)
}

func TestAppMetrics_RecordDeploy(t *testing.T) {
	reg := prometheus.NewRegistry()
	metrics := NewAppMetrics(reg)

	tests := []struct {
		name      string
		namespace string
		status    string
	}{
		{"success deploy", "production", "success"},
		{"failed deploy", "staging", "failed"},
		{"rolled back", "production", "rolled_back"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Should not panic
			metrics.DeploysTotal.WithLabelValues(tt.namespace, tt.status).Inc()
		})
	}

	// Gather and verify metrics registered
	mfs, err := reg.Gather()
	require.NoError(t, err)
	assert.NotEmpty(t, mfs)
}

func TestAppMetrics_RecordRollback(t *testing.T) {
	reg := prometheus.NewRegistry()
	metrics := NewAppMetrics(reg)

	metrics.RollbacksTotal.WithLabelValues("production", "high_error_rate").Inc()
	metrics.RollbacksTotal.WithLabelValues("production", "oom_kill").Inc()

	mfs, err := reg.Gather()
	require.NoError(t, err)

	var found bool
	for _, mf := range mfs {
		if mf.GetName() == "deployiq_rollbacks_total" {
			found = true
			assert.Len(t, mf.GetMetric(), 2)
		}
	}
	assert.True(t, found, "deployiq_rollbacks_total metric should be registered")
}

func TestAppMetrics_AgentDiagnoses(t *testing.T) {
	reg := prometheus.NewRegistry()
	metrics := NewAppMetrics(reg)

	for _, sev := range []string{"critical", "warning", "info"} {
		metrics.AgentDiagnosesTotal.WithLabelValues(sev).Inc()
	}
	metrics.AgentDiagnosesTotal.WithLabelValues("critical").Inc()

	mfs, err := reg.Gather()
	require.NoError(t, err)

	for _, mf := range mfs {
		if mf.GetName() == "deployiq_agent_diagnoses_total" {
			// critical=2, warning=1, info=1
			assert.Len(t, mf.GetMetric(), 3)
		}
	}
}

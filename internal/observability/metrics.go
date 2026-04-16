package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// AppMetrics holds all custom DeployIQ Prometheus metrics.
type AppMetrics struct {
	DeploysTotal          *prometheus.CounterVec
	DeployDurationSeconds prometheus.ObserverVec
	RollbacksTotal        *prometheus.CounterVec
	AgentDiagnosesTotal   *prometheus.CounterVec
	HealthCheckFailures   *prometheus.CounterVec
	ActiveDeployments     *prometheus.GaugeVec
}

// NewAppMetrics registers and returns all application metrics.
func NewAppMetrics(reg prometheus.Registerer) *AppMetrics {
	factory := promauto.With(reg)

	return &AppMetrics{
		DeploysTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "deployiq_deploys_total",
				Help: "Total number of deployments, by namespace and status.",
			},
			[]string{"namespace", "status"},
		),
		DeployDurationSeconds: factory.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "deployiq_deploy_duration_seconds",
				Help:    "Deployment duration in seconds.",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"namespace"},
		),
		RollbacksTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "deployiq_rollbacks_total",
				Help: "Total number of rollbacks triggered.",
			},
			[]string{"namespace", "reason"},
		),
		AgentDiagnosesTotal: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "deployiq_agent_diagnoses_total",
				Help: "Total LLM agent diagnoses, by severity.",
			},
			[]string{"severity"},
		),
		HealthCheckFailures: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "deployiq_health_check_failures_total",
				Help: "Total post-deploy health check failures.",
			},
			[]string{"namespace", "deployment"},
		),
		ActiveDeployments: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "deployiq_active_deployments",
				Help: "Currently tracked active deployments by namespace.",
			},
			[]string{"namespace"},
		),
	}
}

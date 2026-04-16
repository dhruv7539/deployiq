package k8s

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// K8sMetrics holds Prometheus metrics for K8s operations.
type K8sMetrics struct {
	DeploymentFetches prometheus.Counter
	PodLogFetches     prometheus.Counter
	APIErrors         *prometheus.CounterVec
}

// NewK8sMetrics registers and returns K8s operation metrics.
func NewK8sMetrics(reg prometheus.Registerer) *K8sMetrics {
	factory := promauto.With(reg)
	return &K8sMetrics{
		DeploymentFetches: factory.NewCounter(prometheus.CounterOpts{
			Name: "deployiq_k8s_deployment_fetches_total",
			Help: "Total number of deployment fetch operations",
		}),
		PodLogFetches: factory.NewCounter(prometheus.CounterOpts{
			Name: "deployiq_k8s_pod_log_fetches_total",
			Help: "Total number of pod log fetch operations",
		}),
		APIErrors: factory.NewCounterVec(prometheus.CounterOpts{
			Name: "deployiq_k8s_api_errors_total",
			Help: "Total K8s API errors by operation",
		}, []string{"operation"}),
	}
}

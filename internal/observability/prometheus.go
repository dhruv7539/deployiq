package observability

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	promapi "github.com/prometheus/client_golang/api"
	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	prommodel "github.com/prometheus/common/model"
)

// MetricsQuerier defines the interface for querying Prometheus.
type MetricsQuerier interface {
	GetErrorRate(ctx context.Context, deployment, namespace, window string) (float64, error)
	GetP99Latency(ctx context.Context, deployment, namespace, window string) (float64, error)
	GetP95Latency(ctx context.Context, deployment, namespace, window string) (float64, error)
	GetCPUUsage(ctx context.Context, deployment, namespace string) (float64, error)
	GetMemoryUsage(ctx context.Context, deployment, namespace string) (float64, error)
	GetPodRestarts(ctx context.Context, deployment, namespace, window string) (float64, error)
	QueryInstant(ctx context.Context, query string) (float64, error)
}

// prometheusClient implements MetricsQuerier using the Prometheus HTTP API.
type prometheusClient struct {
	api    promv1.API
	logger *slog.Logger
}

// NewPrometheusClient creates a new Prometheus query client.
func NewPrometheusClient(url string) (MetricsQuerier, error) {
	client, err := promapi.NewClient(promapi.Config{Address: url})
	if err != nil {
		return nil, fmt.Errorf("observability.NewPrometheusClient: %w", err)
	}
	return &prometheusClient{
		api:    promv1.NewAPI(client),
		logger: slog.Default(),
	}, nil
}

func (p *prometheusClient) queryScalar(ctx context.Context, query string) (float64, error) {
	result, warnings, err := p.api.Query(ctx, query, time.Now())
	if err != nil {
		return 0, fmt.Errorf("prometheusClient.queryScalar: %w", err)
	}
	for _, w := range warnings {
		p.logger.Warn("prometheus query warning", "warning", w)
	}

	vector, ok := result.(prommodel.Vector)
	if !ok || len(vector) == 0 {
		return 0, nil
	}
	return float64(vector[0].Value), nil
}

func (p *prometheusClient) QueryInstant(ctx context.Context, query string) (float64, error) {
	return p.queryScalar(ctx, query)
}

func (p *prometheusClient) GetErrorRate(ctx context.Context, deployment, namespace, window string) (float64, error) {
	query := fmt.Sprintf(
		`rate(http_requests_total{deployment="%s",namespace="%s",status=~"5.."}[%s]) / rate(http_requests_total{deployment="%s",namespace="%s"}[%s])`,
		deployment, namespace, window, deployment, namespace, window,
	)
	val, err := p.queryScalar(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("GetErrorRate: %w", err)
	}
	return val, nil
}

func (p *prometheusClient) GetP99Latency(ctx context.Context, deployment, namespace, window string) (float64, error) {
	query := fmt.Sprintf(
		`histogram_quantile(0.99, rate(http_request_duration_seconds_bucket{deployment="%s",namespace="%s"}[%s]))`,
		deployment, namespace, window,
	)
	val, err := p.queryScalar(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("GetP99Latency: %w", err)
	}
	return val, nil
}

func (p *prometheusClient) GetP95Latency(ctx context.Context, deployment, namespace, window string) (float64, error) {
	query := fmt.Sprintf(
		`histogram_quantile(0.95, rate(http_request_duration_seconds_bucket{deployment="%s",namespace="%s"}[%s]))`,
		deployment, namespace, window,
	)
	val, err := p.queryScalar(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("GetP95Latency: %w", err)
	}
	return val, nil
}

func (p *prometheusClient) GetCPUUsage(ctx context.Context, deployment, namespace string) (float64, error) {
	query := fmt.Sprintf(
		`sum(rate(container_cpu_usage_seconds_total{pod=~"%s-.*",namespace="%s"}[5m]))`,
		deployment, namespace,
	)
	val, err := p.queryScalar(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("GetCPUUsage: %w", err)
	}
	return val, nil
}

func (p *prometheusClient) GetMemoryUsage(ctx context.Context, deployment, namespace string) (float64, error) {
	query := fmt.Sprintf(
		`sum(container_memory_working_set_bytes{pod=~"%s-.*",namespace="%s"})`,
		deployment, namespace,
	)
	val, err := p.queryScalar(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("GetMemoryUsage: %w", err)
	}
	return val, nil
}

func (p *prometheusClient) GetPodRestarts(ctx context.Context, deployment, namespace, window string) (float64, error) {
	query := fmt.Sprintf(
		`increase(kube_pod_container_status_restarts_total{pod=~"%s-.*",namespace="%s"}[%s])`,
		deployment, namespace, window,
	)
	val, err := p.queryScalar(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("GetPodRestarts: %w", err)
	}
	return val, nil
}

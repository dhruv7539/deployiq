package deployer

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	corev1 "k8s.io/api/core/v1"

	"github.com/dhruv7539/deployiq/internal/k8s"
)

// HealthChecker validates deployment health after a deploy.
type HealthChecker struct {
	k8sClient k8s.Client
	logger    *slog.Logger
}

// HealthCheckResult holds the outcome of a health check.
type HealthCheckResult struct {
	Healthy      bool
	Message      string
	FailedPods   []string
	RestartCount int32
}

// HealthCheckOptions configures the health check behavior.
type HealthCheckOptions struct {
	DeploymentName string
	Namespace      string
	Timeout        time.Duration
	PollInterval   time.Duration
	MaxRestarts    int32
	MinAvailable   int32
}

// NewHealthChecker creates a new HealthChecker.
func NewHealthChecker(client k8s.Client) *HealthChecker {
	return &HealthChecker{
		k8sClient: client,
		logger:    slog.Default(),
	}
}

// Check polls the deployment until healthy or timeout.
func (h *HealthChecker) Check(ctx context.Context, opts HealthCheckOptions) (*HealthCheckResult, error) {
	if opts.Timeout == 0 {
		opts.Timeout = 3 * time.Minute
	}
	if opts.PollInterval == 0 {
		opts.PollInterval = 5 * time.Second
	}

	deadline := time.Now().Add(opts.Timeout)
	ticker := time.NewTicker(opts.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("healthcheck.Check: context cancelled: %w", ctx.Err())
		case <-ticker.C:
			result, err := h.checkOnce(ctx, opts)
			if err != nil {
				h.logger.Warn("health check error", "error", err)
				continue
			}
			if result.Healthy {
				return result, nil
			}
			h.logger.Info("waiting for deployment to be healthy",
				"deployment", opts.DeploymentName,
				"message", result.Message,
			)
			if time.Now().After(deadline) {
				return &HealthCheckResult{
					Healthy: false,
					Message: fmt.Sprintf("timeout after %s: %s", opts.Timeout, result.Message),
				}, nil
			}
		}
	}
}

func (h *HealthChecker) checkOnce(ctx context.Context, opts HealthCheckOptions) (*HealthCheckResult, error) {
	dep, err := h.k8sClient.GetDeployment(ctx, opts.DeploymentName, opts.Namespace)
	if err != nil {
		return nil, fmt.Errorf("healthcheck.checkOnce: get deployment: %w", err)
	}

	// Check if enough replicas are available
	available := dep.Status.AvailableReplicas
	desired := *dep.Spec.Replicas
	if available < opts.MinAvailable {
		return &HealthCheckResult{
			Healthy: false,
			Message: fmt.Sprintf("only %d/%d replicas available (need %d)", available, desired, opts.MinAvailable),
		}, nil
	}

	// Check pods for crash loops
	pods, err := h.k8sClient.GetPodsForDeployment(ctx, opts.DeploymentName, opts.Namespace)
	if err != nil {
		return nil, fmt.Errorf("healthcheck.checkOnce: get pods: %w", err)
	}

	var failedPods []string
	var totalRestarts int32

	for _, pod := range pods {
		for _, cs := range pod.Status.ContainerStatuses {
			totalRestarts += cs.RestartCount
			if cs.RestartCount > opts.MaxRestarts {
				failedPods = append(failedPods, pod.Name)
			}
			if cs.State.Waiting != nil && cs.State.Waiting.Reason == "CrashLoopBackOff" {
				failedPods = append(failedPods, pod.Name)
			}
		}

		// Check pod phase
		if pod.Status.Phase == corev1.PodFailed {
			failedPods = append(failedPods, pod.Name)
		}
	}

	if len(failedPods) > 0 {
		return &HealthCheckResult{
			Healthy:      false,
			FailedPods:   failedPods,
			RestartCount: totalRestarts,
			Message:      fmt.Sprintf("%d pod(s) failing: %v", len(failedPods), failedPods),
		}, nil
	}

	// Check conditions
	for _, cond := range dep.Status.Conditions {
		if cond.Type == "Available" && cond.Status == "True" {
			return &HealthCheckResult{
				Healthy:      true,
				RestartCount: totalRestarts,
				Message:      "deployment is healthy",
			}, nil
		}
	}

	return &HealthCheckResult{
		Healthy: false,
		Message: "deployment not yet available",
	}, nil
}

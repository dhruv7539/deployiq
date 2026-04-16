package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/dhruv7539/deployiq/internal/deployer"
	"github.com/dhruv7539/deployiq/internal/incidents"
	"github.com/dhruv7539/deployiq/internal/k8s"
	"github.com/dhruv7539/deployiq/internal/observability"
)

// ToolDefinition describes a tool the LLM can call.
type ToolDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

// ToolCall represents a single tool invocation from the LLM.
type ToolCall struct {
	ID    string
	Name  string
	Input json.RawMessage
}

// ToolExecutor handles execution of all agent tools.
type ToolExecutor struct {
	k8sClient     k8s.Client
	metrics       observability.MetricsQuerier
	incidentStore incidents.IncidentStore
	embedder      incidents.EmbeddingGenerator
	deployer      deployer.Deployer
	logger        *slog.Logger
}

// NewToolExecutor creates a ToolExecutor with all required dependencies.
func NewToolExecutor(
	k8sClient k8s.Client,
	metrics observability.MetricsQuerier,
	store incidents.IncidentStore,
	embedder incidents.EmbeddingGenerator,
	dep deployer.Deployer,
) *ToolExecutor {
	return &ToolExecutor{
		k8sClient:     k8sClient,
		metrics:       metrics,
		incidentStore: store,
		embedder:      embedder,
		deployer:      dep,
		logger:        slog.Default(),
	}
}

// Tools returns the set of tool definitions for the LLM.
func (e *ToolExecutor) Tools() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "query_metrics",
			Description: "Query Prometheus metrics for a deployment. Returns current values for error rate, latency percentiles, CPU, memory, and pod restart counts.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"deployment": map[string]interface{}{"type": "string", "description": "Deployment name"},
					"namespace":  map[string]interface{}{"type": "string", "description": "Kubernetes namespace"},
					"metric": map[string]interface{}{
						"type": "string",
						"enum": []string{"error_rate", "p99_latency", "p95_latency", "cpu_usage", "memory_usage", "pod_restarts"},
					},
					"window": map[string]interface{}{"type": "string", "default": "5m", "description": "Time window (e.g. 5m, 15m, 1h)"},
				},
				"required": []string{"deployment", "namespace", "metric"},
			},
		},
		{
			Name:        "read_logs",
			Description: "Read recent logs from pods in a deployment. Returns the last N log lines, optionally filtered by severity.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"deployment": map[string]interface{}{"type": "string"},
					"namespace":  map[string]interface{}{"type": "string"},
					"severity":   map[string]interface{}{"type": "string", "enum": []string{"error", "warn", "all"}, "default": "error"},
					"lines":      map[string]interface{}{"type": "integer", "default": 50},
				},
				"required": []string{"deployment", "namespace"},
			},
		},
		{
			Name:        "search_past_incidents",
			Description: "Search past incidents using semantic similarity. Returns similar historical incidents with their root causes and resolutions.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{"type": "string", "description": "Natural language description of the current issue"},
					"limit": map[string]interface{}{"type": "integer", "default": 3},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "get_deployment_info",
			Description: "Get current deployment state including replicas, image, resource limits, recent events, and rollout status.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"deployment": map[string]interface{}{"type": "string"},
					"namespace":  map[string]interface{}{"type": "string"},
				},
				"required": []string{"deployment", "namespace"},
			},
		},
		{
			Name:        "execute_rollback",
			Description: "Roll back a deployment to a previous revision. Only use when diagnosis confirms the current version is the root cause.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"release":  map[string]interface{}{"type": "string"},
					"revision": map[string]interface{}{"type": "integer"},
					"reason":   map[string]interface{}{"type": "string"},
				},
				"required": []string{"release", "revision", "reason"},
			},
		},
	}
}

// Execute dispatches a tool call and returns the result as a string.
func (e *ToolExecutor) Execute(ctx context.Context, tc ToolCall) (string, error) {
	switch tc.Name {
	case "query_metrics":
		return e.execQueryMetrics(ctx, tc.Input)
	case "read_logs":
		return e.execReadLogs(ctx, tc.Input)
	case "search_past_incidents":
		return e.execSearchIncidents(ctx, tc.Input)
	case "get_deployment_info":
		return e.execGetDeploymentInfo(ctx, tc.Input)
	case "execute_rollback":
		return e.execRollback(ctx, tc.Input)
	default:
		return "", fmt.Errorf("tool.Execute: unknown tool: %s", tc.Name)
	}
}

func (e *ToolExecutor) execQueryMetrics(ctx context.Context, input json.RawMessage) (string, error) {
	var params struct {
		Deployment string `json:"deployment"`
		Namespace  string `json:"namespace"`
		Metric     string `json:"metric"`
		Window     string `json:"window"`
	}
	if err := json.Unmarshal(input, &params); err != nil {
		return "", fmt.Errorf("query_metrics: unmarshal: %w", err)
	}
	if params.Window == "" {
		params.Window = "5m"
	}

	if e.metrics == nil {
		return fmt.Sprintf("metrics unavailable (no Prometheus configured): %s for %s/%s", params.Metric, params.Namespace, params.Deployment), nil
	}

	var (
		val float64
		err error
	)
	switch params.Metric {
	case "error_rate":
		val, err = e.metrics.GetErrorRate(ctx, params.Deployment, params.Namespace, params.Window)
	case "p99_latency":
		val, err = e.metrics.GetP99Latency(ctx, params.Deployment, params.Namespace, params.Window)
	case "p95_latency":
		val, err = e.metrics.GetP95Latency(ctx, params.Deployment, params.Namespace, params.Window)
	case "cpu_usage":
		val, err = e.metrics.GetCPUUsage(ctx, params.Deployment, params.Namespace)
	case "memory_usage":
		val, err = e.metrics.GetMemoryUsage(ctx, params.Deployment, params.Namespace)
	case "pod_restarts":
		val, err = e.metrics.GetPodRestarts(ctx, params.Deployment, params.Namespace, params.Window)
	default:
		return "", fmt.Errorf("query_metrics: unknown metric: %s", params.Metric)
	}
	if err != nil {
		return fmt.Sprintf("Error querying %s: %v", params.Metric, err), nil
	}
	return fmt.Sprintf("%s for %s/%s over %s: %.4f", params.Metric, params.Namespace, params.Deployment, params.Window, val), nil
}

func (e *ToolExecutor) execReadLogs(ctx context.Context, input json.RawMessage) (string, error) {
	var params struct {
		Deployment string `json:"deployment"`
		Namespace  string `json:"namespace"`
		Severity   string `json:"severity"`
		Lines      int64  `json:"lines"`
	}
	if err := json.Unmarshal(input, &params); err != nil {
		return "", fmt.Errorf("read_logs: unmarshal: %w", err)
	}
	if params.Lines == 0 {
		params.Lines = 50
	}

	if e.k8sClient == nil {
		return "k8s client unavailable (no cluster configured)", nil
	}

	pods, err := e.k8sClient.GetPodsForDeployment(ctx, params.Deployment, params.Namespace)
	if err != nil {
		return fmt.Sprintf("Error getting pods: %v", err), nil
	}
	if len(pods) == 0 {
		return "No pods found for deployment", nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Logs for %s/%s (last %d lines):\n\n", params.Namespace, params.Deployment, params.Lines))

	// Read logs from first 3 pods max
	maxPods := 3
	if len(pods) < maxPods {
		maxPods = len(pods)
	}

	for i := 0; i < maxPods; i++ {
		pod := pods[i]
		logs, err := e.k8sClient.GetPodLogs(ctx, pod.Name, params.Namespace, params.Lines)
		if err != nil {
			sb.WriteString(fmt.Sprintf("=== Pod %s: error reading logs: %v ===\n", pod.Name, err))
			continue
		}
		sb.WriteString(fmt.Sprintf("=== Pod %s ===\n%s\n", pod.Name, logs))
	}
	return sb.String(), nil
}

func (e *ToolExecutor) execSearchIncidents(ctx context.Context, input json.RawMessage) (string, error) {
	var params struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if err := json.Unmarshal(input, &params); err != nil {
		return "", fmt.Errorf("search_incidents: unmarshal: %w", err)
	}
	if params.Limit == 0 {
		params.Limit = 3
	}

	embedding, err := e.embedder.Generate(ctx, params.Query)
	if err != nil {
		return fmt.Sprintf("Error generating query embedding: %v", err), nil
	}

	similar, err := e.incidentStore.SearchSimilar(ctx, embedding, params.Limit)
	if err != nil {
		return fmt.Sprintf("Error searching incidents: %v", err), nil
	}

	if len(similar) == 0 {
		return "No similar past incidents found.", nil
	}

	var sb strings.Builder
	sb.WriteString("## Similar Past Incidents\n\n")
	for i, s := range similar {
		sb.WriteString(fmt.Sprintf("### Incident %d (similarity: %.2f)\n", i+1, s.Similarity))
		sb.WriteString(fmt.Sprintf("- Deployment: %s in %s\n", s.Deployment, s.Namespace))
		sb.WriteString(fmt.Sprintf("- Summary: %s\n", s.Summary))
		sb.WriteString(fmt.Sprintf("- Root cause: %s\n", s.RootCause))
		sb.WriteString(fmt.Sprintf("- Resolution: %s\n\n", s.Resolution))
	}
	return sb.String(), nil
}

func (e *ToolExecutor) execGetDeploymentInfo(ctx context.Context, input json.RawMessage) (string, error) {
	var params struct {
		Deployment string `json:"deployment"`
		Namespace  string `json:"namespace"`
	}
	if err := json.Unmarshal(input, &params); err != nil {
		return "", fmt.Errorf("get_deployment_info: unmarshal: %w", err)
	}

	if e.k8sClient == nil {
		return "k8s client unavailable (no cluster configured)", nil
	}

	dep, err := e.k8sClient.GetDeployment(ctx, params.Deployment, params.Namespace)
	if err != nil {
		return fmt.Sprintf("Error getting deployment: %v", err), nil
	}

	events, _ := e.k8sClient.GetEvents(ctx, params.Namespace)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("## Deployment: %s/%s\n\n", params.Namespace, params.Deployment))
	sb.WriteString(fmt.Sprintf("- Desired replicas: %d\n", *dep.Spec.Replicas))
	sb.WriteString(fmt.Sprintf("- Available replicas: %d\n", dep.Status.AvailableReplicas))
	sb.WriteString(fmt.Sprintf("- Ready replicas: %d\n", dep.Status.ReadyReplicas))

	if len(dep.Spec.Template.Spec.Containers) > 0 {
		c := dep.Spec.Template.Spec.Containers[0]
		sb.WriteString(fmt.Sprintf("- Image: %s\n", c.Image))
		if c.Resources.Limits != nil {
			if cpu, ok := c.Resources.Limits["cpu"]; ok {
				sb.WriteString(fmt.Sprintf("- CPU limit: %s\n", cpu.String()))
			}
			if mem, ok := c.Resources.Limits["memory"]; ok {
				sb.WriteString(fmt.Sprintf("- Memory limit: %s\n", mem.String()))
			}
		}
	}

	// Recent events
	sb.WriteString("\n### Recent Events\n")
	count := 0
	for _, ev := range events {
		if ev.InvolvedObject.Name == params.Deployment || strings.HasPrefix(ev.InvolvedObject.Name, params.Deployment+"-") {
			sb.WriteString(fmt.Sprintf("- [%s] %s: %s\n", ev.Type, ev.Reason, ev.Message))
			count++
			if count >= 5 {
				break
			}
		}
	}
	if count == 0 {
		sb.WriteString("- No recent events found\n")
	}

	return sb.String(), nil
}

func (e *ToolExecutor) execRollback(ctx context.Context, input json.RawMessage) (string, error) {
	var params struct {
		Release  string `json:"release"`
		Revision int    `json:"revision"`
		Reason   string `json:"reason"`
	}
	if err := json.Unmarshal(input, &params); err != nil {
		return "", fmt.Errorf("execute_rollback: unmarshal: %w", err)
	}

	e.logger.Info("agent executing rollback",
		"release", params.Release,
		"revision", params.Revision,
		"reason", params.Reason,
	)

	if e.deployer == nil {
		return "deployer unavailable (no Helm configured)", nil
	}

	err := e.deployer.Rollback(ctx, deployer.RollbackOptions{
		ReleaseName: params.Release,
		Revision:    params.Revision,
	})
	if err != nil {
		return fmt.Sprintf("Rollback failed: %v", err), nil
	}
	return fmt.Sprintf("Rollback of %s to revision %d initiated successfully. Reason: %s", params.Release, params.Revision, params.Reason), nil
}

package agent

import "fmt"

// SystemPrompt is the base system prompt for the diagnostic agent.
const SystemPrompt = `You are DeployIQ, an expert SRE diagnostic agent. You are analyzing a
Kubernetes deployment that has triggered an anomaly alert.

Your job:
1. Gather data: query metrics, read logs, check deployment state
2. Cross-reference with similar past incidents
3. Identify the root cause
4. Recommend or execute a remediation action

Rules:
- Always query metrics AND read logs before making a diagnosis
- Always search past incidents for similar patterns
- Only execute_rollback if you're confident the current version caused the issue
- If the root cause is infrastructure (not the deployment), recommend investigation but do NOT rollback
- Provide severity: critical (auto-rollback), warning (human review), info (monitor)
- Be concise in your diagnosis — max 3 sentences for summary, max 5 for root cause
- Format your final diagnosis as JSON with fields: severity, summary, root_cause, recommended_action, rollback_performed`

// Alert represents an incoming anomaly alert.
type Alert struct {
	Release     string
	Namespace   string
	Metric      string
	Value       float64
	Threshold   float64
	AnomalyType string
}

// BuildAlertPrompt creates the user message for the LLM.
func BuildAlertPrompt(alert Alert) string {
	return fmt.Sprintf(`A deployment anomaly has been detected:

**Deployment:** %s
**Namespace:** %s
**Anomaly Type:** %s
**Metric:** %s
**Current Value:** %.4f
**Threshold:** %.4f

Please investigate this issue using the available tools. Start by querying metrics and reading logs,
then search for similar past incidents. Provide a diagnosis with severity level and recommended action.`,
		alert.Release, alert.Namespace, alert.AnomalyType,
		alert.Metric, alert.Value, alert.Threshold,
	)
}

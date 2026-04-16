# LLM Agent Tool Specifications

DeployIQ's diagnostic agent uses Claude API with 5 tool definitions. The agent iterates through a tool-use loop (max 5 iterations) before producing a final JSON diagnosis.

## System Prompt

The agent is instructed to:
1. Always query metrics AND read logs before diagnosing
2. Always search past incidents for similar patterns
3. Only execute rollback when the current version is confidently the root cause
4. Produce structured JSON output with `severity`, `summary`, `root_cause`, `recommended_action`, `rollback_performed`

## Tools

### `query_metrics`
Queries Prometheus for a specific metric.

**Parameters:**
- `deployment` (string, required): Deployment name
- `namespace` (string, required): Kubernetes namespace  
- `metric` (enum, required): `error_rate | p99_latency | p95_latency | cpu_usage | memory_usage | pod_restarts`
- `window` (string, default `5m`): Time window

**Returns:** `{metric} for {namespace}/{deployment} over {window}: {value}`

### `read_logs`
Reads recent pod logs.

**Parameters:**
- `deployment` (string, required)
- `namespace` (string, required)
- `severity` (enum, default `error`): `error | warn | all`
- `lines` (integer, default `50`)

**Returns:** Formatted log output from up to 3 pods

### `search_past_incidents`
Semantic search over past incidents using pgvector.

**Parameters:**
- `query` (string, required): Natural language description of the issue
- `limit` (integer, default `3`)

**Returns:** Top-K similar incidents with similarity scores, root causes, resolutions

### `get_deployment_info`
Gets full deployment state from Kubernetes.

**Parameters:**
- `deployment` (string, required)
- `namespace` (string, required)

**Returns:** Replica counts, image, resource limits, recent K8s events

### `execute_rollback`
Triggers a Helm rollback.

**Parameters:**
- `release` (string, required): Helm release name
- `revision` (integer, required): Target revision number
- `reason` (string, required): Justification for the rollback

**Returns:** Confirmation message or error

## Sample Agent Trace

```
User: High error rate alert: api-server/production, error_rate=0.35, threshold=0.05

→ Tool call: query_metrics(deployment=api-server, namespace=production, metric=error_rate, window=5m)
← Result: error_rate for production/api-server over 5m: 0.3521

→ Tool call: read_logs(deployment=api-server, namespace=production, severity=error, lines=50)
← Result: === Pod api-server-7d9f8b-x2k4p ===
  ERROR 2024-01-15 handler.go:42: NullPointerException in PaymentProcessor
  ERROR 2024-01-15 handler.go:42: NullPointerException in PaymentProcessor
  ...

→ Tool call: search_past_incidents(query="high error rate NullPointerException payment processor")
← Result: ### Incident 1 (similarity: 0.91)
  - Deployment: api-server in production
  - Root cause: Nil pointer in payment processor after introducing optional payment method
  - Resolution: Rolled back to v2.1.4, added nil check in PaymentProcessor.Process()

→ Final diagnosis (no tool calls):
{
  "severity": "critical",
  "summary": "35% error rate on api-server caused by NullPointerException in payment processor",
  "root_cause": "Deploy introduced nil pointer dereference in PaymentProcessor. Matches incident pattern from November (similarity: 0.91). Error began exactly at deploy timestamp.",
  "recommended_action": "Rollback to previous revision immediately. Investigate nil check in PaymentProcessor before re-deploying.",
  "rollback_performed": false
}
```

## Diagnosis Output Schema

```json
{
  "severity": "critical | warning | info",
  "summary": "1-3 sentence description of what's happening",
  "root_cause": "Technical explanation, up to 5 sentences",
  "recommended_action": "Specific next steps",
  "rollback_performed": true | false
}
```

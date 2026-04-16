# DeployIQ Architecture

## System Overview

DeployIQ is structured as a single Go module with clearly separated packages, each with a defined interface boundary for testability.

## Core Components

### 1. CLI (`cmd/deployiq/`)
Built with cobra. Subcommands: `deploy`, `rollback`, `status`, `incidents`, `agent`.
Each command instantiates the required dependencies and delegates to internal packages.

### 2. API Server (`cmd/server/`)
Chi HTTP router exposing REST API and Prometheus metrics endpoint. Serves as the control plane for programmatic integration (e.g. from GitHub Actions).

### 3. Deployer (`internal/deployer/`)
Wraps Helm SDK (`helm.sh/helm/v3`) to perform install/upgrade/rollback operations without shelling out to `helm` binary. Uses Helm's `action` package directly.

Post-deploy health checker polls:
- Deployment available replica count vs desired
- Pod restart counts (crash loop detection)
- Deployment conditions (`Available=True`)

### 4. K8s Client (`internal/k8s/`)
Wraps `client-go` for pod/deployment/event queries. Uses the fake clientset in tests, real config in production. Supports both in-cluster and kubeconfig-based auth.

### 5. Streaming (`internal/streaming/`)
**Producer**: Publishes typed events to Kafka topic `deployiq.events` on deploy lifecycle events.

**Consumer**: Consumer group `deployiq-agent` routes events to registered handlers. On `AnomalyDetected` or `HealthCheckFailed`, triggers the LLM agent.

### 6. Observability (`internal/observability/`)
- **Prometheus client**: Queries Prometheus HTTP API for error rate, latency, CPU/memory, restarts.
- **Grafana client**: Provisions dashboards via Grafana HTTP API. Creates deploy annotations.
- **App metrics**: Custom counters/histograms registered at server startup, exposed on `/metrics`.

### 7. LLM Diagnostic Agent (`internal/agent/`)

The agent follows an **iterative tool-use loop** pattern:

```
Alert received
    → Build context (RAG retrieval of similar past incidents)
    → Send to Claude with tool definitions
    → Claude returns tool calls
    → Execute tools (query_metrics, read_logs, search_incidents, get_deployment_info)
    → Feed results back to Claude
    → Repeat up to 5 iterations
    → Claude returns final JSON diagnosis (no more tool calls)
    → Store incident in pgvector
    → Send Slack notification
```

**Tools available to the agent:**
1. `query_metrics` → Prometheus queries
2. `read_logs` → K8s pod logs
3. `search_past_incidents` → pgvector RAG search
4. `get_deployment_info` → K8s deployment state
5. `execute_rollback` → Helm rollback

**Stub mode**: When `ANTHROPIC_API_KEY` is unset, a `StubLLMClient` replays canned tool-use sequences for development/testing.

### 8. RAG / Incident Store (`internal/incidents/`)

**pgvector storage**: Each incident is embedded (1536 dimensions) and stored in PostgreSQL with an IVFFlat index for sub-linear cosine similarity search.

**Retrieval**: Given a new anomaly description, embed it, search for top-3 most similar past incidents, format as context for the LLM.

**Stub embeddings**: `StubEmbeddingGenerator` returns random normalized vectors when no API key is available, enabling the full flow to run without external dependencies.

## Key Design Decisions

### Interface-first design
Every external dependency (`K8sClient`, `IncidentStore`, `LLMClient`, `MetricsQuerier`, `Notifier`) is defined as an interface. This enables:
- Unit testing with fake/mock implementations
- Swapping LLM providers without changing agent logic
- In-memory store for development without PostgreSQL

### Kind over minikube
`kind` (Kubernetes in Docker) is lighter, CI-friendly, and starts in ~30s vs minikube's 2+ minutes. Used for both local development and integration tests.

### pgvector over dedicated vector DBs
PostgreSQL with pgvector keeps the infrastructure footprint minimal — one database serves both relational data (deploy history, incidents) and vector similarity search. No separate Pinecone/Weaviate instance to manage.

### Kafka for event streaming
Kafka decouples the deployment pipeline from the diagnostic agent. The agent can be restarted independently, and events replay from the consumer group offset. Standard in production SRE tooling, strong resume signal.

### Anthropic Claude for diagnostics
Claude's tool-use API is well-suited for agentic loops: structured tool definitions, parallel tool calls, and explicit stop conditions. `claude-sonnet-4-20250514` balances capability and latency.

## Data Flow

```
deploy command
  │
  ├─→ Helm SDK: install/upgrade release
  │     │
  │     └─→ HealthChecker: poll K8s until ready or timeout
  │           │
  │           ├─(healthy)──→ Kafka: DeployCompleted event
  │           │
  │           └─(failed)───→ Kafka: HealthCheckFailed event
  │                                │
  │                                └─→ Kafka Consumer
  │                                      │
  │                                      └─→ Agent.Diagnose()
  │                                            │
  │                                            ├─→ RAG context
  │                                            ├─→ Claude API (tool loop)
  │                                            ├─→ Store incident (pgvector)
  │                                            └─→ Slack notification
  │
  └─→ Grafana: deploy annotation
```

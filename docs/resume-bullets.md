# Resume Bullets for DeployIQ

## For SWE Roles

- Built an AI-powered K8s deployment pipeline in Go with Cobra CLI, Helm SDK integration, and automated rollback achieving <30s mean-time-to-rollback on anomaly detection.
- Provisioned monitoring infrastructure (Prometheus, Grafana, Alertmanager, Kafka) via Terraform modules with environment-specific configs for local (kind) and cloud (EKS) clusters.
- Implemented an LLM diagnostic agent with 5 tool definitions (query_metrics, read_logs, search_incidents, get_deployment_info, execute_rollback) using Claude API function calling and iterative tool-use loop (max 5 iterations).
- Designed RAG-based incident retrieval using pgvector cosine similarity search over embedded past incidents, providing contextual diagnosis grounded in historical root causes.
- Engineered real-time anomaly detection via Kafka event streaming (segmentio/kafka-go), consuming deployment metrics and triggering agent diagnosis within 10s of threshold breach.

## For ML/AI Roles

- Architected an agentic AI system with iterative tool-use loop, structured tool definitions, and RAG-augmented context for autonomous K8s incident diagnosis and remediation using Anthropic Claude API.
- Built end-to-end RAG pipeline: text embedding generation → pgvector IVFFlat index storage → cosine similarity retrieval → LLM-grounded diagnosis, evaluated on 20+ seeded historical incident scenarios.
- Implemented interface-based LLM abstraction enabling hot-swap between real (Claude) and stub (mock tool-use sequence) clients, achieving 70%+ test coverage without external API dependencies.

## For DevOps/Infra Roles

- Provisioned full observability stack (Prometheus + Grafana + Alertmanager) and Kafka via Terraform modules with Helm provider, including custom ServiceMonitor CRDs, IVFFlat pgvector indexes, and auto-provisioned dashboards.
- Built Go-based K8s deployment tool using client-go and Helm SDK with post-deploy health validation (readiness probes, pod restart count, crash loop detection) and automated rollback on failure.
- Configured multi-stage Docker builds (alpine final image, <20MB), GitHub Actions CI with 80% coverage enforcement, multi-arch GHCR image push (amd64/arm64), and kind-based local K8s dev environment.

## For Data Engineering Roles

- Engineered real-time event streaming pipeline using Kafka (segmentio/kafka-go) with typed event schema (DeployStarted, DeployCompleted, HealthCheckFailed, AnomalyDetected, RollbackInitiated), consumer group management, and graceful context-based shutdown.
- Designed PostgreSQL schema with pgvector extension: IVFFlat index (cosine ops, 100 lists) for sub-linear similarity search over 1536-dimension incident embeddings, with Go pgx/v5 driver integration.

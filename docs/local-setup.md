# Local Development Setup

## Prerequisites

Install these tools:
- [Go 1.22+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/)
- [kind](https://kind.sigs.k8s.io/docs/user/quick-start/#installation) — `brew install kind`
- [kubectl](https://kubernetes.io/docs/tasks/tools/) — `brew install kubectl`
- [Helm](https://helm.sh/docs/intro/install/) — `brew install helm`
- [Terraform](https://developer.hashicorp.com/terraform/install) — `brew install terraform`

## Option A: Automated Setup

```bash
./scripts/setup-local.sh
```

This creates a kind cluster and starts all services.

## Option B: Manual Steps

### 1. Start Docker services (Postgres, Kafka, Prometheus, Grafana)

```bash
make local-up
```

Wait ~30s for services to be healthy. Verify:
```bash
docker-compose ps
```

### 2. Create kind cluster (optional, for K8s integration)

```bash
kind create cluster --name deployiq
```

### 3. Build DeployIQ

```bash
make build
# Produces: ./bin/deployiq and ./bin/deployiq-server
```

### 4. Set API key

```bash
export ANTHROPIC_API_KEY=sk-ant-your-key-here
```

### 5. Seed sample incidents

```bash
make seed
# Requires: postgres running via docker-compose
```

### 6. Run the server

```bash
make run-server
# Server starts at http://localhost:8080
```

### 7. Verify everything works

```bash
# Health check
curl http://localhost:8080/healthz

# List incidents (after seeding)
curl http://localhost:8080/api/v1/incidents | jq '.'

# Trigger a diagnosis (uses stub LLM if no API key)
curl -X POST http://localhost:8080/api/v1/agent/diagnose \
  -H "Content-Type: application/json" \
  -d '{
    "release": "api-server",
    "namespace": "production",
    "metric": "error_rate",
    "value": 0.15,
    "threshold": 0.05,
    "anomaly_type": "high_error_rate"
  }' | jq '.'
```

## Services Reference

| Service | URL | Credentials |
|---------|-----|-------------|
| DeployIQ API | http://localhost:8080 | None (dev mode) |
| Prometheus | http://localhost:9090 | None |
| Grafana | http://localhost:3000 | admin/admin |
| PostgreSQL | localhost:5432 | deployiq/deployiq |
| Kafka | localhost:9092 | None |

## Stopping Services

```bash
make local-down
```

## Troubleshooting

**Postgres not starting**: Check if port 5432 is already in use.
```bash
lsof -i :5432
```

**Kafka not starting**: Check logs.
```bash
docker-compose logs kafka
```

**Build fails**: Ensure Go 1.22+ is installed.
```bash
go version
```

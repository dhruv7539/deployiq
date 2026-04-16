# Contributing to DeployIQ

Thanks for your interest. Here's how to get started.

## Setup

```bash
git clone https://github.com/dhruv7539/deployiq.git
cd deployiq
make local-up   # start Postgres, Kafka, Prometheus, Grafana
make build      # compile binaries
make test       # run all tests (no API key needed — stubs included)
```

## Making Changes

1. Fork the repo and create a branch: `git checkout -b feat/your-feature`
2. Make your changes
3. Run `make test && make lint` — both must pass
4. Submit a PR with a clear description

## Code Style

- Follow standard Go conventions (`gofmt`, `go vet`)
- Interfaces for all external dependencies
- Context propagation everywhere
- Structured logging with `slog` — no `fmt.Println`
- Error wrapping with `%w`
- Table-driven tests

## Areas That Need Help

- **Slack notification integration** — `internal/notifier/` has the interface, needs implementation
- **pgvector production store** — `internal/incidents/store.go` needs real DB wiring
- **Grafana dashboard provisioning** — auto-provision on startup
- **Web UI** — incident timeline viewer
- **More agent tools** — `describe_pod`, `list_events`, `get_hpa_status`

## Running Without API Keys

All tests use stubs. The `StubLLMClient` drives a realistic 4-step tool-use sequence against your real cluster. No `ANTHROPIC_API_KEY` needed for development.

## Questions

Open an issue or start a discussion on GitHub.

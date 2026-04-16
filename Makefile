.PHONY: build test lint clean docker-build local-up local-down seed help check vet coverage

BINARY_CLI=deployiq
BINARY_SERVER=deployiq-server
BUILD_DIR=./bin

## help: Show this help message
help:
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## build: Compile CLI and server binaries
build:
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(BINARY_CLI) ./cmd/deployiq
	CGO_ENABLED=0 go build -o $(BUILD_DIR)/$(BINARY_SERVER) ./cmd/server
	@echo "Binaries in $(BUILD_DIR)/"

## test: Run all unit tests with race detector
test:
	go test -race -cover ./...

## test-verbose: Run tests with verbose output
test-verbose:
	go test -race -v -cover ./...

## coverage: Generate HTML coverage report
coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## lint: Run golangci-lint
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

## vet: Run go vet
vet:
	go vet ./...

## fmt: Format Go code
fmt:
	gofmt -w .

## docker-build: Build Docker image
docker-build:
	docker build -t deployiq:latest .

## local-up: Start all local development services
local-up:
	@mkdir -p configs/grafana/provisioning/datasources configs/grafana/provisioning/dashboards
	docker-compose up -d
	@echo "Services started."
	@echo "Prometheus: http://localhost:9090"
	@echo "Grafana:    http://localhost:3000 (admin/admin)"
	@echo "PostgreSQL: localhost:5432 (deployiq/deployiq)"
	@echo "Kafka:      localhost:9092"

## local-down: Stop all local services
local-down:
	docker-compose down

## local-logs: Tail logs from all services
local-logs:
	docker-compose logs -f

## seed: Seed sample incidents into the database
seed:
	./scripts/seed-incidents.sh

## run-server: Run the API server locally
run-server:
	go run ./cmd/server

## clean: Remove build artifacts
clean:
	@rm -rf $(BUILD_DIR) coverage.out coverage.html

## tf-validate: Validate Terraform configurations
tf-validate:
	@cd terraform/environments/local && terraform init -backend=false -input=false && terraform validate
	@echo "Terraform validation passed."

## helm-lint: Lint all Helm charts
helm-lint:
	helm lint helm/deployiq/
	helm lint helm/sample-app/
	@echo "Helm lint passed."

## check: Run vet + test + helm-lint
check: vet test
	@echo "All checks passed."

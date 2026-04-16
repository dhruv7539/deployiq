#!/bin/bash
set -euo pipefail

echo "=== DeployIQ Local Setup ==="

# Check dependencies
check_cmd() {
    if ! command -v "$1" &> /dev/null; then
        echo "ERROR: $1 is not installed. Please install it first."
        exit 1
    fi
}

check_cmd docker
check_cmd kind
check_cmd kubectl
check_cmd helm
check_cmd go

# 1. Create kind cluster
echo ""
echo "--- Step 1: Creating kind cluster ---"
if kind get clusters 2>/dev/null | grep -q "deployiq"; then
    echo "kind cluster 'deployiq' already exists, skipping..."
else
    cat <<EOF | kind create cluster --name deployiq --config -
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
  - role: control-plane
    kubeadmConfigPatches:
      - |
        kind: InitConfiguration
        nodeRegistration:
          kubeletExtraArgs:
            node-labels: "ingress-ready=true"
    extraPortMappings:
      - containerPort: 80
        hostPort: 8888
        protocol: TCP
  - role: worker
  - role: worker
EOF
fi

# 2. Start supporting services via docker-compose
echo ""
echo "--- Step 2: Starting supporting services (Postgres, Kafka, Prometheus, Grafana) ---"
docker-compose up -d
echo "Waiting 10s for services to initialize..."
sleep 10

# 3. Install monitoring stack in kind cluster
echo ""
echo "--- Step 3: Installing monitoring stack in kind cluster ---"
kubectl config use-context kind-deployiq

# Add Helm repos
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update

# Install kube-prometheus-stack
kubectl create namespace monitoring --dry-run=client -o yaml | kubectl apply -f -
helm upgrade --install kube-prometheus-stack prometheus-community/kube-prometheus-stack \
    --namespace monitoring \
    --set grafana.adminPassword=admin \
    --wait --timeout 5m || echo "kube-prometheus-stack install skipped (may already exist)"

# 4. Build DeployIQ
echo ""
echo "--- Step 4: Building DeployIQ ---"
make build

echo ""
echo "=== Setup complete! ==="
echo ""
echo "Services:"
echo "  Prometheus: http://localhost:9090"
echo "  Grafana:    http://localhost:3000 (admin/admin)"
echo "  PostgreSQL: localhost:5432 (deployiq/deployiq)"
echo "  Kafka:      localhost:9092"
echo ""
echo "Next steps:"
echo "  1. Set ANTHROPIC_API_KEY environment variable"
echo "  2. Run: ./scripts/seed-incidents.sh"
echo "  3. Run: make run-server"
echo "  4. Try: ./bin/deployiq version"

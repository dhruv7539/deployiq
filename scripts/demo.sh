#!/bin/bash
set -euo pipefail

# DeployIQ end-to-end demo script
# Prerequisites: kind cluster running, services up, ANTHROPIC_API_KEY set

NAMESPACE="demo"
RELEASE="sample-app"

echo "=== DeployIQ Demo ==="
echo ""

# Step 1: Deploy healthy version
echo "--- Step 1: Deploying sample-app v1 (healthy) ---"
./bin/deployiq deploy \
    --release "$RELEASE" \
    --namespace "$NAMESPACE" \
    --image ghcr.io/dhruv7539/sample-app:v1.0.0 \
    --chart ./helm/sample-app \
    --wait

echo "v1 deployed. Waiting 30s for metrics to populate..."
sleep 30

# Step 2: Deploy buggy version
echo ""
echo "--- Step 2: Deploying sample-app v2 (buggy - high error rate) ---"
./bin/deployiq deploy \
    --release "$RELEASE" \
    --namespace "$NAMESPACE" \
    --image ghcr.io/dhruv7539/sample-app:v2.0.0-buggy \
    --chart ./helm/sample-app \
    --wait

echo "v2 deployed. Watch for DeployIQ to detect anomaly..."

# Step 3: Trigger agent diagnosis
echo ""
echo "--- Step 3: Triggering LLM diagnostic agent ---"
curl -s -X POST http://localhost:8080/api/v1/agent/diagnose \
    -H "Content-Type: application/json" \
    -d "{
        \"release\": \"$RELEASE\",
        \"namespace\": \"$NAMESPACE\",
        \"metric\": \"error_rate\",
        \"value\": 0.35,
        \"threshold\": 0.05,
        \"anomaly_type\": \"high_error_rate\"
    }" | jq '.'

# Step 4: Show rollback
echo ""
echo "--- Step 4: Checking rollback status ---"
./bin/deployiq status --release "$RELEASE" --namespace "$NAMESPACE"

echo ""
echo "=== Demo complete! ==="
echo ""
echo "Dashboard: http://localhost:3000 (admin/admin)"
echo "Incidents: curl http://localhost:8080/api/v1/incidents | jq '.'"

package agent

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/dhruv7539/deployiq/internal/incidents"
)

func TestRAGRetriever_BuildContext_NoResults(t *testing.T) {
	store := incidents.NewInMemoryStore()
	embedder := incidents.NewStubEmbeddingGenerator()
	rag := NewRAGRetriever(store, embedder)

	ctx, err := rag.BuildContext(context.Background(), "high error rate", 3)
	require.NoError(t, err)
	assert.Contains(t, ctx, "No similar past incidents")
}

func TestRAGRetriever_BuildContext_WithIncidents(t *testing.T) {
	store := incidents.NewInMemoryStore()
	embedder := incidents.NewStubEmbeddingGenerator()
	rag := NewRAGRetriever(store, embedder)

	// Seed a few incidents
	for _, summary := range []string{"OOM kill in production", "High latency after deploy", "Connection pool exhausted"} {
		store.Store(context.Background(), incidents.Incident{
			ID:         uuid.New(),
			Deployment: "api-server",
			Namespace:  "production",
			Severity:   incidents.SeverityWarning,
			Summary:    summary,
			Diagnosis:  "Analysis complete",
			RootCause:  "Root cause identified",
			Resolution: "Issue resolved",
			CreatedAt:  time.Now(),
		})
	}

	ctx, err := rag.BuildContext(context.Background(), "memory leak deployment", 2)
	require.NoError(t, err)
	assert.Contains(t, ctx, "Similar Past Incidents")
	assert.Contains(t, ctx, "api-server")
}

func TestRAGRetriever_BuildContext_FormatsCorrectly(t *testing.T) {
	store := incidents.NewInMemoryStore()
	embedder := incidents.NewStubEmbeddingGenerator()
	rag := NewRAGRetriever(store, embedder)

	store.Store(context.Background(), incidents.Incident{
		ID:         uuid.New(),
		Deployment: "payment-svc",
		Namespace:  "production",
		Severity:   incidents.SeverityCritical,
		Summary:    "High error rate after v2.3 deploy",
		Diagnosis:  "DB schema change broke queries",
		RootCause:  "Backward incompatible migration",
		Resolution: "Rolled back to v2.2",
		CreatedAt:  time.Now(),
	})

	ctx, err := rag.BuildContext(context.Background(), "error rate spike", 1)
	require.NoError(t, err)
	assert.Contains(t, ctx, "payment-svc")
	assert.Contains(t, ctx, "production")
	assert.Contains(t, ctx, "Rolled back to v2.2")
}

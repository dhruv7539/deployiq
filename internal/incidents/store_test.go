package incidents

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStubEmbeddingGenerator(t *testing.T) {
	gen := NewStubEmbeddingGenerator()

	t.Run("generate returns correct dimensions", func(t *testing.T) {
		emb, err := gen.Generate(context.Background(), "test text")
		require.NoError(t, err)
		assert.Len(t, emb, embeddingDimensions)
	})

	t.Run("generate batch returns multiple embeddings", func(t *testing.T) {
		texts := []string{"text one", "text two", "text three"}
		embs, err := gen.GenerateBatch(context.Background(), texts)
		require.NoError(t, err)
		assert.Len(t, embs, 3)
		for _, e := range embs {
			assert.Len(t, e, embeddingDimensions)
		}
	})

	t.Run("embeddings are different for different inputs", func(t *testing.T) {
		emb1, _ := gen.Generate(context.Background(), "first text")
		emb2, _ := gen.Generate(context.Background(), "second text")
		// With random embeddings, they should be different
		assert.NotEqual(t, emb1, emb2)
	})
}

func TestBuildEmbeddingText(t *testing.T) {
	tests := []struct {
		name     string
		incident Incident
		contains []string
	}{
		{
			name: "full incident",
			incident: Incident{
				Summary:    "High latency spike",
				Diagnosis:  "Database connection pool exhausted",
				RootCause:  "Too many concurrent requests",
				Resolution: "Increased pool size",
			},
			contains: []string{"High latency spike", "Database connection pool exhausted", "Too many concurrent requests", "Increased pool size"},
		},
		{
			name: "partial incident",
			incident: Incident{
				Summary:   "OOM kill",
				Diagnosis: "Memory limit reached",
			},
			contains: []string{"OOM kill", "Memory limit reached"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text := BuildEmbeddingText(tt.incident)
			for _, s := range tt.contains {
				assert.Contains(t, text, s)
			}
		})
	}
}

func TestIncidentStruct(t *testing.T) {
	now := time.Now()
	inc := Incident{
		ID:         uuid.New(),
		Deployment: "api-server",
		Namespace:  "production",
		Severity:   SeverityCritical,
		Summary:    "Service degradation",
		Diagnosis:  "High error rate detected",
		RootCause:  "Bad deployment",
		Resolution: "Rollback executed",
		CreatedAt:  now,
	}

	assert.Equal(t, SeverityCritical, inc.Severity)
	assert.Equal(t, "api-server", inc.Deployment)
	assert.NotEqual(t, uuid.Nil, inc.ID)
}

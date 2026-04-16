package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/dhruv7539/deployiq/internal/incidents"
)

// RAGRetriever handles semantic search over past incidents.
type RAGRetriever struct {
	store    incidents.IncidentStore
	embedder incidents.EmbeddingGenerator
}

// NewRAGRetriever creates a new RAGRetriever.
func NewRAGRetriever(store incidents.IncidentStore, embedder incidents.EmbeddingGenerator) *RAGRetriever {
	return &RAGRetriever{store: store, embedder: embedder}
}

// BuildContext retrieves similar past incidents and formats them as LLM context.
func (r *RAGRetriever) BuildContext(ctx context.Context, query string, limit int) (string, error) {
	embedding, err := r.embedder.Generate(ctx, query)
	if err != nil {
		return "", fmt.Errorf("rag.BuildContext: generate embedding: %w", err)
	}

	similar, err := r.store.SearchSimilar(ctx, embedding, limit)
	if err != nil {
		return "", fmt.Errorf("rag.BuildContext: search similar: %w", err)
	}

	if len(similar) == 0 {
		return "No similar past incidents found.", nil
	}

	var sb strings.Builder
	sb.WriteString("## Similar Past Incidents\n\n")

	for i, s := range similar {
		sb.WriteString(fmt.Sprintf("### Incident %d (similarity: %.2f)\n", i+1, s.Similarity))
		sb.WriteString(fmt.Sprintf("- **Deployment:** %s in %s\n", s.Deployment, s.Namespace))
		sb.WriteString(fmt.Sprintf("- **Severity:** %s\n", s.Severity))
		sb.WriteString(fmt.Sprintf("- **Summary:** %s\n", s.Summary))
		if s.RootCause != "" {
			sb.WriteString(fmt.Sprintf("- **Root cause:** %s\n", s.RootCause))
		}
		if s.Resolution != "" {
			sb.WriteString(fmt.Sprintf("- **Resolution:** %s\n", s.Resolution))
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

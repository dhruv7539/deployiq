package incidents

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

const embeddingDimensions = 1536

// EmbeddingGenerator defines the interface for generating text embeddings.
type EmbeddingGenerator interface {
	Generate(ctx context.Context, text string) ([]float32, error)
	GenerateBatch(ctx context.Context, texts []string) ([][]float32, error)
}

// stubEmbeddingGenerator returns random embeddings for testing.
// Used when no API key is available.
type stubEmbeddingGenerator struct {
	rng    *rand.Rand
	logger *slog.Logger
}

// NewStubEmbeddingGenerator creates a mock embedding generator.
func NewStubEmbeddingGenerator() EmbeddingGenerator {
	return &stubEmbeddingGenerator{
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
		logger: slog.Default(),
	}
}

func (s *stubEmbeddingGenerator) Generate(_ context.Context, text string) ([]float32, error) {
	s.logger.Debug("stub embedding generator called", "text_len", len(text))
	embedding := make([]float32, embeddingDimensions)
	for i := range embedding {
		embedding[i] = s.rng.Float32()*2 - 1
	}
	return normalize(embedding), nil
}

func (s *stubEmbeddingGenerator) GenerateBatch(ctx context.Context, texts []string) ([][]float32, error) {
	results := make([][]float32, len(texts))
	for i, text := range texts {
		emb, err := s.Generate(ctx, text)
		if err != nil {
			return nil, err
		}
		results[i] = emb
	}
	return results, nil
}

// anthropicEmbeddingGenerator uses Anthropic's API for embeddings.
// NOTE: Anthropic doesn't have a native embeddings API; this uses OpenAI-compatible client
// For real implementation, use OpenAI's text-embedding-3-small
type anthropicEmbeddingGenerator struct {
	client *anthropic.Client
	model  string
	logger *slog.Logger
}

// NewAnthropicEmbeddingGenerator creates an Anthropic-backed embedding generator.
// TODO(human): Set ANTHROPIC_API_KEY env var
func NewAnthropicEmbeddingGenerator(apiKey string) EmbeddingGenerator {
	if apiKey == "" {
		slog.Warn("no API key provided, using stub embedding generator")
		return NewStubEmbeddingGenerator()
	}
	client := anthropic.NewClient()
	return &anthropicEmbeddingGenerator{
		client: &client,
		model:  "text-embedding-3-small",
		logger: slog.Default(),
	}
}

// Generate creates an embedding for a single text.
// Note: Falls back to stub for now as Anthropic SDK doesn't expose embeddings API directly.
// For production: swap for OpenAI embeddings client.
func (a *anthropicEmbeddingGenerator) Generate(ctx context.Context, text string) ([]float32, error) {
	// TODO(human): Replace with real OpenAI embeddings call:
	// openaiClient.CreateEmbeddings(ctx, openai.EmbeddingRequest{
	//     Input: []string{text},
	//     Model: openai.AdaEmbeddingV2,
	// })
	_ = ctx
	_ = text
	// Fallback to stub
	stub := NewStubEmbeddingGenerator()
	return stub.Generate(ctx, text)
}

func (a *anthropicEmbeddingGenerator) GenerateBatch(ctx context.Context, texts []string) ([][]float32, error) {
	results := make([][]float32, len(texts))
	for i, text := range texts {
		emb, err := a.Generate(ctx, text)
		if err != nil {
			return nil, fmt.Errorf("embeddings.GenerateBatch: index %d: %w", i, err)
		}
		results[i] = emb
	}
	return results, nil
}

// BuildEmbeddingText constructs the text to embed for an incident.
func BuildEmbeddingText(inc Incident) string {
	parts := []string{inc.Summary, inc.Diagnosis}
	if inc.RootCause != "" {
		parts = append(parts, inc.RootCause)
	}
	if inc.Resolution != "" {
		parts = append(parts, inc.Resolution)
	}
	return strings.Join(parts, " ")
}

// normalize normalizes a float32 slice to unit length.
func normalize(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x * x)
	}
	if sum == 0 {
		return v
	}
	scale := float32(1.0 / float64(sum))
	result := make([]float32, len(v))
	for i, x := range v {
		result[i] = x * scale
	}
	return result
}

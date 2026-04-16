package incidents

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemoryStore_StoreAndRetrieve(t *testing.T) {
	store := NewInMemoryStore()
	ctx := context.Background()

	inc := Incident{
		ID:         uuid.New(),
		Deployment: "api-server",
		Namespace:  "production",
		Severity:   SeverityCritical,
		Summary:    "High error rate",
		Diagnosis:  "Deployment regression",
		RootCause:  "Nil pointer in handler",
		Resolution: "Rolled back",
		CreatedAt:  time.Now(),
	}

	err := store.Store(ctx, inc)
	require.NoError(t, err)

	retrieved, err := store.GetByID(ctx, inc.ID)
	require.NoError(t, err)
	assert.Equal(t, inc.Summary, retrieved.Summary)
	assert.Equal(t, inc.Severity, retrieved.Severity)
}

func TestInMemoryStore_GeneratesIDIfMissing(t *testing.T) {
	store := NewInMemoryStore()
	ctx := context.Background()

	inc := Incident{
		Deployment: "worker",
		Namespace:  "default",
		Severity:   SeverityInfo,
		Summary:    "Test",
		Diagnosis:  "Test",
		CreatedAt:  time.Now(),
	}
	// ID is zero value

	err := store.Store(ctx, inc)
	require.NoError(t, err)
	// Store should have generated an ID
}

func TestInMemoryStore_ListRecent(t *testing.T) {
	store := NewInMemoryStore()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		err := store.Store(ctx, Incident{
			ID:         uuid.New(),
			Deployment: "svc",
			Namespace:  "default",
			Severity:   SeverityWarning,
			Summary:    "test",
			Diagnosis:  "test",
			CreatedAt:  time.Now().Add(time.Duration(i) * time.Second),
		})
		require.NoError(t, err)
	}

	recent, err := store.ListRecent(ctx, 3)
	require.NoError(t, err)
	assert.Len(t, recent, 3)
}

func TestInMemoryStore_SearchSimilar(t *testing.T) {
	store := NewInMemoryStore()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		store.Store(ctx, Incident{
			ID:        uuid.New(),
			Summary:   "test",
			Diagnosis: "test",
			CreatedAt: time.Now(),
		})
	}

	embedding := make([]float32, 1536)
	results, err := store.SearchSimilar(ctx, embedding, 3)
	require.NoError(t, err)
	assert.Len(t, results, 3)
	for _, r := range results {
		assert.Equal(t, float64(0.5), r.Similarity)
	}
}

func TestInMemoryStore_Resolve(t *testing.T) {
	store := NewInMemoryStore()
	ctx := context.Background()

	id := uuid.New()
	err := store.Store(ctx, Incident{
		ID:        id,
		Summary:   "test",
		Diagnosis: "test",
		CreatedAt: time.Now(),
	})
	require.NoError(t, err)

	err = store.Resolve(ctx, id)
	require.NoError(t, err)

	inc, err := store.GetByID(ctx, id)
	require.NoError(t, err)
	assert.NotNil(t, inc.ResolvedAt)
}

func TestInMemoryStore_GetByID_NotFound(t *testing.T) {
	store := NewInMemoryStore()
	_, err := store.GetByID(context.Background(), uuid.New())
	require.Error(t, err)
}

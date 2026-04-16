package incidents

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// inMemoryStore is a thread-safe in-memory incident store for testing and development.
type inMemoryStore struct {
	mu        sync.RWMutex
	incidents map[uuid.UUID]Incident
}

// NewInMemoryStore creates a new in-memory incident store.
func NewInMemoryStore() IncidentStore {
	return &inMemoryStore{
		incidents: make(map[uuid.UUID]Incident),
	}
}

func (s *inMemoryStore) Store(_ context.Context, incident Incident) error {
	if incident.ID == uuid.Nil {
		incident.ID = uuid.New()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.incidents[incident.ID] = incident
	return nil
}

func (s *inMemoryStore) SearchSimilar(_ context.Context, _ []float32, limit int) ([]SimilarIncident, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []SimilarIncident
	for _, inc := range s.incidents {
		results = append(results, SimilarIncident{
			Incident:   inc,
			Similarity: 0.5, // stub similarity
		})
	}
	if len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}

func (s *inMemoryStore) ListRecent(_ context.Context, limit int) ([]Incident, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Incident, 0, len(s.incidents))
	for _, inc := range s.incidents {
		result = append(result, inc)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})

	if len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (s *inMemoryStore) GetByID(_ context.Context, id uuid.UUID) (*Incident, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	inc, ok := s.incidents[id]
	if !ok {
		return nil, fmt.Errorf("incident not found: %s", id)
	}
	return &inc, nil
}

func (s *inMemoryStore) Resolve(_ context.Context, id uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	inc, ok := s.incidents[id]
	if !ok {
		return fmt.Errorf("incident not found: %s", id)
	}
	now := time.Now()
	inc.ResolvedAt = &now
	s.incidents[id] = inc
	return nil
}

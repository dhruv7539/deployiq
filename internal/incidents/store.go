package incidents

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pgvector "github.com/pgvector/pgvector-go"
	pgxvec "github.com/pgvector/pgvector-go/pgx"
)

// Severity levels for incidents.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
)

// Incident represents a single deployment incident.
type Incident struct {
	ID              uuid.UUID          `json:"id"`
	Deployment      string             `json:"deployment"`
	Namespace       string             `json:"namespace"`
	Severity        Severity           `json:"severity"`
	Summary         string             `json:"summary"`
	Diagnosis       string             `json:"diagnosis"`
	RootCause       string             `json:"root_cause"`
	Resolution      string             `json:"resolution"`
	MetricsSnapshot map[string]float64 `json:"metrics_snapshot"`
	LogsSnippet     string             `json:"logs_snippet"`
	Embedding       []float32          `json:"embedding,omitempty"`
	CreatedAt       time.Time          `json:"created_at"`
	ResolvedAt      *time.Time         `json:"resolved_at,omitempty"`
}

// SimilarIncident is an Incident with a similarity score.
type SimilarIncident struct {
	Incident
	Similarity float64 `json:"similarity"`
}

// IncidentStore defines the interface for incident persistence.
type IncidentStore interface {
	Store(ctx context.Context, incident Incident) error
	SearchSimilar(ctx context.Context, embedding []float32, limit int) ([]SimilarIncident, error)
	ListRecent(ctx context.Context, limit int) ([]Incident, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Incident, error)
	Resolve(ctx context.Context, id uuid.UUID) error
}

// pgStore implements IncidentStore using PostgreSQL + pgvector.
type pgStore struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

// NewPgStore creates a new PostgreSQL-backed incident store.
func NewPgStore(ctx context.Context, dsn string) (IncidentStore, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("incidents.NewPgStore: parse config: %w", err)
	}

	// Register pgvector type
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		return pgxvec.RegisterTypes(ctx, conn)
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("incidents.NewPgStore: create pool: %w", err)
	}

	return &pgStore{pool: pool, logger: slog.Default()}, nil
}

func (s *pgStore) Store(ctx context.Context, incident Incident) error {
	if incident.ID == uuid.Nil {
		incident.ID = uuid.New()
	}

	var embedding *pgvector.Vector
	if len(incident.Embedding) > 0 {
		v := pgvector.NewVector(incident.Embedding)
		embedding = &v
	}

	_, err := s.pool.Exec(ctx, `
		INSERT INTO incidents (id, deployment, namespace, severity, summary, diagnosis, root_cause, resolution, metrics_snapshot, logs_snippet, embedding)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET
			severity = EXCLUDED.severity,
			summary = EXCLUDED.summary,
			diagnosis = EXCLUDED.diagnosis,
			root_cause = EXCLUDED.root_cause,
			resolution = EXCLUDED.resolution
	`,
		incident.ID,
		incident.Deployment,
		incident.Namespace,
		string(incident.Severity),
		incident.Summary,
		incident.Diagnosis,
		incident.RootCause,
		incident.Resolution,
		incident.MetricsSnapshot,
		incident.LogsSnippet,
		embedding,
	)
	if err != nil {
		return fmt.Errorf("incidents.Store: %w", err)
	}
	return nil
}

func (s *pgStore) SearchSimilar(ctx context.Context, embedding []float32, limit int) ([]SimilarIncident, error) {
	v := pgvector.NewVector(embedding)
	rows, err := s.pool.Query(ctx, `
		SELECT id, deployment, namespace, severity, summary, diagnosis, root_cause, resolution,
		       created_at, 1 - (embedding <=> $1) AS similarity
		FROM incidents
		WHERE embedding IS NOT NULL
		ORDER BY embedding <=> $1
		LIMIT $2
	`, v, limit)
	if err != nil {
		return nil, fmt.Errorf("incidents.SearchSimilar: query: %w", err)
	}
	defer rows.Close()

	var results []SimilarIncident
	for rows.Next() {
		var si SimilarIncident
		if err := rows.Scan(
			&si.ID, &si.Deployment, &si.Namespace, &si.Severity,
			&si.Summary, &si.Diagnosis, &si.RootCause, &si.Resolution,
			&si.CreatedAt, &si.Similarity,
		); err != nil {
			return nil, fmt.Errorf("incidents.SearchSimilar: scan: %w", err)
		}
		results = append(results, si)
	}
	return results, rows.Err()
}

func (s *pgStore) ListRecent(ctx context.Context, limit int) ([]Incident, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, deployment, namespace, severity, summary, diagnosis, root_cause, resolution, created_at, resolved_at
		FROM incidents
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("incidents.ListRecent: query: %w", err)
	}
	defer rows.Close()

	var results []Incident
	for rows.Next() {
		var inc Incident
		if err := rows.Scan(
			&inc.ID, &inc.Deployment, &inc.Namespace, &inc.Severity,
			&inc.Summary, &inc.Diagnosis, &inc.RootCause, &inc.Resolution,
			&inc.CreatedAt, &inc.ResolvedAt,
		); err != nil {
			return nil, fmt.Errorf("incidents.ListRecent: scan: %w", err)
		}
		results = append(results, inc)
	}
	return results, rows.Err()
}

func (s *pgStore) GetByID(ctx context.Context, id uuid.UUID) (*Incident, error) {
	var inc Incident
	err := s.pool.QueryRow(ctx, `
		SELECT id, deployment, namespace, severity, summary, diagnosis, root_cause, resolution, created_at, resolved_at
		FROM incidents WHERE id = $1
	`, id).Scan(
		&inc.ID, &inc.Deployment, &inc.Namespace, &inc.Severity,
		&inc.Summary, &inc.Diagnosis, &inc.RootCause, &inc.Resolution,
		&inc.CreatedAt, &inc.ResolvedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("incidents.GetByID: %w", err)
	}
	return &inc, nil
}

func (s *pgStore) Resolve(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	_, err := s.pool.Exec(ctx, `UPDATE incidents SET resolved_at = $1 WHERE id = $2`, now, id)
	if err != nil {
		return fmt.Errorf("incidents.Resolve: %w", err)
	}
	return nil
}

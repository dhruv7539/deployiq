package streaming

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

// EventType defines the type of a streaming event.
type EventType string

const (
	EventDeployStarted     EventType = "deploy.started"
	EventDeployCompleted   EventType = "deploy.completed"
	EventHealthCheckFailed EventType = "healthcheck.failed"
	EventRollbackInitiated EventType = "rollback.initiated"
	EventAnomalyDetected   EventType = "anomaly.detected"
)

// Event is the envelope for all streaming events.
type Event struct {
	ID        string          `json:"id"`
	Type      EventType       `json:"type"`
	Timestamp time.Time       `json:"timestamp"`
	Version   string          `json:"version"`
	Payload   json.RawMessage `json:"payload"`
}

// DeployStartedPayload is the payload for EventDeployStarted.
type DeployStartedPayload struct {
	Release   string `json:"release"`
	Image     string `json:"image"`
	Namespace string `json:"namespace"`
}

// DeployCompletedPayload is the payload for EventDeployCompleted.
type DeployCompletedPayload struct {
	Release  string        `json:"release"`
	Status   string        `json:"status"`
	Duration time.Duration `json:"duration_ms"`
	Revision int           `json:"revision"`
}

// HealthCheckFailedPayload is the payload for EventHealthCheckFailed.
type HealthCheckFailedPayload struct {
	Release         string             `json:"release"`
	Namespace       string             `json:"namespace"`
	Reason          string             `json:"reason"`
	FailedPods      []string           `json:"failed_pods"`
	MetricsSnapshot map[string]float64 `json:"metrics_snapshot"`
}

// AnomalyDetectedPayload is the payload for EventAnomalyDetected.
type AnomalyDetectedPayload struct {
	Release   string  `json:"release"`
	Namespace string  `json:"namespace"`
	Metric    string  `json:"metric"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
}

// RollbackInitiatedPayload is the payload for EventRollbackInitiated.
type RollbackInitiatedPayload struct {
	Release     string `json:"release"`
	Namespace   string `json:"namespace"`
	Reason      string `json:"reason"`
	InitiatedBy string `json:"initiated_by"`
	ToRevision  int    `json:"to_revision"`
}

// Producer defines the interface for publishing events.
type Producer interface {
	Publish(ctx context.Context, eventType EventType, payload interface{}) error
	Close() error
}

// kafkaProducer implements Producer using kafka-go.
type kafkaProducer struct {
	writer *kafka.Writer
	logger *slog.Logger
}

// NewProducer creates a new Kafka producer.
func NewProducer(brokers []string, topic string) Producer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireOne,
		Async:        false,
	}
	return &kafkaProducer{
		writer: writer,
		logger: slog.Default(),
	}
}

func (p *kafkaProducer) Publish(ctx context.Context, eventType EventType, payload interface{}) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("producer.Publish: marshal payload: %w", err)
	}

	event := Event{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		Type:      eventType,
		Timestamp: time.Now().UTC(),
		Version:   "1.0",
		Payload:   payloadBytes,
	}

	eventBytes, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("producer.Publish: marshal event: %w", err)
	}

	msg := kafka.Message{
		Key:   []byte(string(eventType)),
		Value: eventBytes,
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("producer.Publish: write message: %w", err)
	}

	p.logger.Info("event published", "type", eventType)
	return nil
}

func (p *kafkaProducer) Close() error {
	return p.writer.Close()
}

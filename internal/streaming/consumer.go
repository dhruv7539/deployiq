package streaming

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/segmentio/kafka-go"
)

// Handler is a function that processes an event.
type Handler func(ctx context.Context, event Event) error

// Consumer defines the interface for consuming events.
type Consumer interface {
	Start(ctx context.Context) error
	RegisterHandler(eventType EventType, handler Handler)
	Close() error
}

// kafkaConsumer implements Consumer using kafka-go.
type kafkaConsumer struct {
	reader   *kafka.Reader
	handlers map[EventType]Handler
	logger   *slog.Logger
}

// NewConsumer creates a new Kafka consumer.
func NewConsumer(brokers []string, topic, groupID string) Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
	return &kafkaConsumer{
		reader:   reader,
		handlers: make(map[EventType]Handler),
		logger:   slog.Default(),
	}
}

// RegisterHandler associates an EventType with a handler function.
func (c *kafkaConsumer) RegisterHandler(eventType EventType, handler Handler) {
	c.handlers[eventType] = handler
}

// Start begins consuming messages until context is cancelled.
func (c *kafkaConsumer) Start(ctx context.Context) error {
	c.logger.Info("kafka consumer started")
	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				c.logger.Info("kafka consumer stopping: context cancelled")
				return nil
			}
			return fmt.Errorf("consumer.Start: read message: %w", err)
		}

		if err := c.processMessage(ctx, m); err != nil {
			c.logger.Error("failed to process message",
				"error", err,
				"offset", m.Offset,
				"partition", m.Partition,
			)
			// Continue processing — don't stop on single message failure
		}
	}
}

func (c *kafkaConsumer) processMessage(ctx context.Context, m kafka.Message) error {
	var event Event
	if err := json.Unmarshal(m.Value, &event); err != nil {
		return fmt.Errorf("consumer.processMessage: unmarshal: %w", err)
	}

	handler, ok := c.handlers[event.Type]
	if !ok {
		c.logger.Debug("no handler for event type", "type", event.Type)
		return nil
	}

	c.logger.Info("processing event", "type", event.Type, "id", event.ID)
	return handler(ctx, event)
}

func (c *kafkaConsumer) Close() error {
	return c.reader.Close()
}

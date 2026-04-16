package streaming

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventSerialization(t *testing.T) {
	tests := []struct {
		name      string
		eventType EventType
		payload   interface{}
	}{
		{
			name:      "deploy started",
			eventType: EventDeployStarted,
			payload: DeployStartedPayload{
				Release:   "api-server",
				Image:     "ghcr.io/myorg/api:v1.2.3",
				Namespace: "production",
			},
		},
		{
			name:      "anomaly detected",
			eventType: EventAnomalyDetected,
			payload: AnomalyDetectedPayload{
				Release:   "api-server",
				Namespace: "production",
				Metric:    "error_rate",
				Value:     0.15,
				Threshold: 0.05,
			},
		},
		{
			name:      "rollback initiated",
			eventType: EventRollbackInitiated,
			payload: RollbackInitiatedPayload{
				Release:     "api-server",
				Namespace:   "production",
				Reason:      "high error rate",
				InitiatedBy: "agent",
				ToRevision:  3,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payloadBytes, err := json.Marshal(tt.payload)
			require.NoError(t, err)

			event := Event{
				ID:        "test-123",
				Type:      tt.eventType,
				Timestamp: time.Now().UTC(),
				Version:   "1.0",
				Payload:   payloadBytes,
			}

			// Serialize and deserialize
			data, err := json.Marshal(event)
			require.NoError(t, err)

			var decoded Event
			err = json.Unmarshal(data, &decoded)
			require.NoError(t, err)

			assert.Equal(t, event.Type, decoded.Type)
			assert.Equal(t, event.ID, decoded.ID)
		})
	}
}

func TestHandlerRegistration(t *testing.T) {
	consumer := &kafkaConsumer{
		handlers: make(map[EventType]Handler),
		logger:   nil,
	}

	called := false
	consumer.RegisterHandler(EventAnomalyDetected, func(ctx context.Context, event Event) error {
		called = true
		return nil
	})

	assert.Contains(t, consumer.handlers, EventAnomalyDetected)
	_ = called
}

func TestEventRouting(t *testing.T) {
	var mu sync.Mutex
	receivedEvents := make(map[EventType]int)

	consumer := &kafkaConsumer{
		handlers: make(map[EventType]Handler),
		logger:   nil,
	}

	for _, et := range []EventType{EventDeployStarted, EventAnomalyDetected, EventRollbackInitiated} {
		et := et
		consumer.RegisterHandler(et, func(ctx context.Context, event Event) error {
			mu.Lock()
			receivedEvents[event.Type]++
			mu.Unlock()
			return nil
		})
	}

	// Simulate processing different events
	for _, et := range []EventType{EventDeployStarted, EventAnomalyDetected, EventDeployStarted} {
		payload, _ := json.Marshal(map[string]string{"test": "data"})
		event := Event{Type: et, Payload: payload, ID: "1", Timestamp: time.Now(), Version: "1.0"}
		eventBytes, _ := json.Marshal(event)

		var decoded Event
		json.Unmarshal(eventBytes, &decoded)
		consumer.handlers[decoded.Type](context.Background(), decoded)
	}

	assert.Equal(t, 2, receivedEvents[EventDeployStarted])
	assert.Equal(t, 1, receivedEvents[EventAnomalyDetected])
}

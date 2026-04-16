package streaming

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventTypes(t *testing.T) {
	types := []EventType{
		EventDeployStarted,
		EventDeployCompleted,
		EventHealthCheckFailed,
		EventRollbackInitiated,
		EventAnomalyDetected,
	}

	for _, et := range types {
		t.Run(string(et), func(t *testing.T) {
			assert.NotEmpty(t, string(et))
		})
	}
}

func TestDeployStartedPayload_Serialization(t *testing.T) {
	payload := DeployStartedPayload{
		Release:   "api-server",
		Image:     "ghcr.io/org/api:v1.0.0",
		Namespace: "production",
	}

	data, err := json.Marshal(payload)
	require.NoError(t, err)

	var decoded DeployStartedPayload
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, payload.Release, decoded.Release)
	assert.Equal(t, payload.Image, decoded.Image)
	assert.Equal(t, payload.Namespace, decoded.Namespace)
}

func TestAnomalyDetectedPayload_Serialization(t *testing.T) {
	payload := AnomalyDetectedPayload{
		Release:   "api-server",
		Namespace: "production",
		Metric:    "error_rate",
		Value:     0.35,
		Threshold: 0.05,
	}

	data, err := json.Marshal(payload)
	require.NoError(t, err)

	var decoded AnomalyDetectedPayload
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.InDelta(t, payload.Value, decoded.Value, 0.001)
	assert.InDelta(t, payload.Threshold, decoded.Threshold, 0.001)
}

func TestHealthCheckFailedPayload_Serialization(t *testing.T) {
	payload := HealthCheckFailedPayload{
		Release:    "worker",
		Namespace:  "default",
		Reason:     "CrashLoopBackOff",
		FailedPods: []string{"worker-abc", "worker-def"},
		MetricsSnapshot: map[string]float64{
			"error_rate": 0.5,
			"restarts":   15,
		},
	}

	data, err := json.Marshal(payload)
	require.NoError(t, err)

	var decoded HealthCheckFailedPayload
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Len(t, decoded.FailedPods, 2)
	assert.Equal(t, payload.Reason, decoded.Reason)
}

func TestEvent_Envelope(t *testing.T) {
	payloadData, _ := json.Marshal(DeployStartedPayload{
		Release: "test", Image: "img:v1", Namespace: "default",
	})

	event := Event{
		ID:        "test-id-123",
		Type:      EventDeployStarted,
		Timestamp: time.Now().UTC(),
		Version:   "1.0",
		Payload:   payloadData,
	}

	data, err := json.Marshal(event)
	require.NoError(t, err)

	var decoded Event
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, event.ID, decoded.ID)
	assert.Equal(t, event.Type, decoded.Type)
	assert.Equal(t, event.Version, decoded.Version)
}

func TestConsumer_RegisterAndDispatch(t *testing.T) {
	c := &kafkaConsumer{
		handlers: make(map[EventType]Handler),
	}

	var received []Event
	c.RegisterHandler(EventAnomalyDetected, func(ctx context.Context, e Event) error {
		received = append(received, e)
		return nil
	})

	// Simulate dispatch of two anomaly events and one unregistered event
	events := []Event{
		{Type: EventAnomalyDetected, Payload: json.RawMessage(`{}`), ID: "1", Version: "1.0", Timestamp: time.Now()},
		{Type: EventDeployStarted, Payload: json.RawMessage(`{}`), ID: "2", Version: "1.0", Timestamp: time.Now()},
		{Type: EventAnomalyDetected, Payload: json.RawMessage(`{}`), ID: "3", Version: "1.0", Timestamp: time.Now()},
	}

	for _, ev := range events {
		if h, ok := c.handlers[ev.Type]; ok {
			_ = h(context.Background(), ev)
		}
	}

	assert.Len(t, received, 2)
}

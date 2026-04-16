package agent

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgent_ParseDiagnosis(t *testing.T) {
	a := &Agent{}

	tests := []struct {
		name     string
		content  string
		wantSev  string
		wantSumm string
	}{
		{
			name:     "valid JSON diagnosis",
			content:  `{"severity":"critical","summary":"High error rate","root_cause":"Bad deploy","recommended_action":"Rollback","rollback_performed":true}`,
			wantSev:  "critical",
			wantSumm: "High error rate",
		},
		{
			name:     "plain text fallback",
			content:  "Something went wrong with the deployment",
			wantSev:  "warning",
			wantSumm: "Something went wrong with the deployment",
		},
		{
			name:    "JSON embedded in text",
			content: `Analysis complete. {"severity":"info","summary":"No issues","root_cause":"None","recommended_action":"Monitor","rollback_performed":false}`,
			wantSev: "info",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := a.parseDiagnosis(tt.content)
			require.NotNil(t, d)
			assert.Equal(t, tt.wantSev, d.Severity)
			if tt.wantSumm != "" {
				assert.Equal(t, tt.wantSumm, d.Summary)
			}
		})
	}
}

func TestStubLLMClient_Chat(t *testing.T) {
	stub := NewStubLLMClient()
	ctx := context.Background()

	// First call (0 tool results) should return tool calls
	resp, err := stub.Chat(ctx, []Message{{Role: "user", Content: "**Deployment:** api-server\n**Namespace:** production\n**Anomaly Type:** high_error_rate"}}, nil)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.ToolCalls)

	// After enough tool results, should return a final response
	var finalResp *LLMResponse
	msgs := []Message{
		{Role: "user", Content: "test"},
		{Role: "tool", ToolCallID: "1", Content: "result1"},
		{Role: "tool", ToolCallID: "2", Content: "result2"},
		{Role: "tool", ToolCallID: "3", Content: "result3"},
		{Role: "tool", ToolCallID: "4", Content: "result4"},
		{Role: "tool", ToolCallID: "5", Content: "result5"},
	}
	for i := 0; i < 10; i++ {
		r, err := stub.Chat(ctx, msgs, nil)
		require.NoError(t, err)
		if len(r.ToolCalls) == 0 {
			finalResp = r
			break
		}
	}
	require.NotNil(t, finalResp)

	var diag Diagnosis
	err = json.Unmarshal([]byte(finalResp.Content), &diag)
	require.NoError(t, err)
	assert.NotEmpty(t, diag.Severity)
}

func TestBuildAlertPrompt(t *testing.T) {
	alert := Alert{
		Release:     "api-server",
		Namespace:   "production",
		Metric:      "error_rate",
		Value:       0.15,
		Threshold:   0.05,
		AnomalyType: "high_error_rate",
	}

	prompt := BuildAlertPrompt(alert)
	assert.Contains(t, prompt, "api-server")
	assert.Contains(t, prompt, "production")
	assert.Contains(t, prompt, "error_rate")
	assert.Contains(t, prompt, "0.1500")
}

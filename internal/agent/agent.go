package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/dhruv7539/deployiq/internal/incidents"
	"github.com/google/uuid"
)

// LLMClient defines the interface for language model interactions.
type LLMClient interface {
	Chat(ctx context.Context, messages []Message, tools []ToolDefinition) (*LLMResponse, error)
}

// Message represents a conversation turn.
type Message struct {
	Role       string
	Content    string
	ToolCalls  []ToolCall
	ToolCallID string
}

// LLMResponse holds the LLM's output.
type LLMResponse struct {
	Content   string
	ToolCalls []ToolCall
}

// Diagnosis is the structured output from the agent.
type Diagnosis struct {
	Severity          string `json:"severity"`
	Summary           string `json:"summary"`
	RootCause         string `json:"root_cause"`
	RecommendedAction string `json:"recommended_action"`
	RollbackPerformed bool   `json:"rollback_performed"`
}

// Agent is the LLM diagnostic orchestrator.
type Agent struct {
	llm           LLMClient
	tools         *ToolExecutor
	rag           *RAGRetriever
	incidentStore incidents.IncidentStore
	maxIterations int
	logger        *slog.Logger
}

// New creates a new Agent.
func New(
	llm LLMClient,
	tools *ToolExecutor,
	rag *RAGRetriever,
	store incidents.IncidentStore,
) *Agent {
	return &Agent{
		llm:           llm,
		tools:         tools,
		rag:           rag,
		incidentStore: store,
		maxIterations: 5,
		logger:        slog.Default(),
	}
}

// Diagnose runs the full diagnostic loop for an alert.
func (a *Agent) Diagnose(ctx context.Context, alert Alert) (*Diagnosis, error) {
	a.logger.Info("starting diagnosis",
		"release", alert.Release,
		"namespace", alert.Namespace,
		"anomaly", alert.AnomalyType,
	)

	// Build initial context with RAG
	ragContext, err := a.rag.BuildContext(ctx,
		fmt.Sprintf("%s anomaly in %s/%s: %s=%.4f", alert.AnomalyType, alert.Namespace, alert.Release, alert.Metric, alert.Value),
		3,
	)
	if err != nil {
		a.logger.Warn("rag context unavailable", "error", err)
		ragContext = ""
	}

	userContent := BuildAlertPrompt(alert)
	if ragContext != "" {
		userContent += "\n\n" + ragContext
	}

	messages := []Message{
		{Role: "user", Content: userContent},
	}

	toolDefs := a.tools.Tools()

	for i := 0; i < a.maxIterations; i++ {
		a.logger.Debug("agent iteration", "iteration", i+1)

		resp, err := a.llm.Chat(ctx, messages, toolDefs)
		if err != nil {
			return nil, fmt.Errorf("agent.Diagnose: llm chat (iteration %d): %w", i+1, err)
		}

		// No tool calls = final diagnosis
		if len(resp.ToolCalls) == 0 {
			diagnosis := a.parseDiagnosis(resp.Content)
			a.storeIncident(ctx, alert, diagnosis)
			return diagnosis, nil
		}

		// Add assistant message with tool calls
		messages = append(messages, Message{
			Role:      "assistant",
			Content:   resp.Content,
			ToolCalls: resp.ToolCalls,
		})

		// Execute each tool call
		for _, tc := range resp.ToolCalls {
			result, err := a.tools.Execute(ctx, tc)
			if err != nil {
				result = fmt.Sprintf("Error executing %s: %v", tc.Name, err)
				a.logger.Error("tool execution failed", "tool", tc.Name, "error", err)
			} else {
				a.logger.Debug("tool executed", "tool", tc.Name, "result_len", len(result))
			}

			messages = append(messages, Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Content:    result,
			})
		}
	}

	return nil, fmt.Errorf("agent.Diagnose: exceeded max iterations (%d)", a.maxIterations)
}

func (a *Agent) parseDiagnosis(content string) *Diagnosis {
	// Try to extract JSON from the response
	start := -1
	for i, c := range content {
		if c == '{' {
			start = i
			break
		}
	}

	if start >= 0 {
		var d Diagnosis
		if err := json.Unmarshal([]byte(content[start:]), &d); err == nil {
			return &d
		}
	}

	// Fall back to treating the whole response as summary
	return &Diagnosis{
		Severity:          "warning",
		Summary:           content,
		RootCause:         "Unable to parse structured diagnosis",
		RecommendedAction: "Manual investigation required",
	}
}

func (a *Agent) storeIncident(ctx context.Context, alert Alert, diagnosis *Diagnosis) {
	inc := incidents.Incident{
		ID:         uuid.New(),
		Deployment: alert.Release,
		Namespace:  alert.Namespace,
		Severity:   incidents.Severity(diagnosis.Severity),
		Summary:    diagnosis.Summary,
		Diagnosis:  diagnosis.Summary,
		RootCause:  diagnosis.RootCause,
		Resolution: diagnosis.RecommendedAction,
	}

	if err := a.incidentStore.Store(ctx, inc); err != nil {
		a.logger.Error("failed to store incident", "error", err)
	}
}

// anthropicLLMClient implements LLMClient using the Anthropic SDK.
type anthropicLLMClient struct {
	client *anthropic.Client
	model  string
}

// NewAnthropicClient creates an LLM client backed by Anthropic.
// TODO(human): Set ANTHROPIC_API_KEY env var
func NewAnthropicClient(apiKey string) LLMClient {
	if apiKey == "" {
		slog.Warn("no Anthropic API key provided, using stub LLM client")
		return NewStubLLMClient()
	}
	client := anthropic.NewClient()
	return &anthropicLLMClient{
		client: &client,
		model:  "claude-sonnet-4-20250514",
	}
}

func (c *anthropicLLMClient) Chat(ctx context.Context, messages []Message, tools []ToolDefinition) (*LLMResponse, error) {
	// Convert our generic messages to Anthropic format
	anthropicMessages := make([]anthropic.MessageParam, 0, len(messages))
	for _, m := range messages {
		switch m.Role {
		case "user":
			anthropicMessages = append(anthropicMessages, anthropic.NewUserMessage(
				anthropic.NewTextBlock(m.Content),
			))
		case "assistant":
			if len(m.ToolCalls) == 0 {
				anthropicMessages = append(anthropicMessages, anthropic.NewAssistantMessage(
					anthropic.NewTextBlock(m.Content),
				))
			}
		case "tool":
			// Tool results are added as user messages in Anthropic format
			anthropicMessages = append(anthropicMessages, anthropic.NewUserMessage(
				anthropic.NewToolResultBlock(m.ToolCallID, m.Content, false),
			))
		}
	}

	// Convert tool definitions to Anthropic ToolUnionParam format
	anthropicTools := make([]anthropic.ToolUnionParam, 0, len(tools))
	for _, t := range tools {
		var required []string
		if req, ok := t.InputSchema["required"].([]string); ok {
			required = req
		}
		tool := anthropic.ToolUnionParamOfTool(
			anthropic.ToolInputSchemaParam{
				Properties: t.InputSchema["properties"],
				Required:   required,
			},
			t.Name,
		)
		tool.OfTool.Description = anthropic.String(t.Description)
		anthropicTools = append(anthropicTools, tool)
	}

	resp, err := c.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 4096,
		System: []anthropic.TextBlockParam{
			{Text: SystemPrompt},
		},
		Messages: anthropicMessages,
		Tools:    anthropicTools,
	})
	if err != nil {
		return nil, fmt.Errorf("anthropic.Chat: %w", err)
	}

	llmResp := &LLMResponse{}

	for _, block := range resp.Content {
		switch b := block.AsAny().(type) {
		case anthropic.TextBlock:
			llmResp.Content = b.Text
		case anthropic.ToolUseBlock:
			inputBytes, _ := json.Marshal(b.Input)
			llmResp.ToolCalls = append(llmResp.ToolCalls, ToolCall{
				ID:    b.ID,
				Name:  b.Name,
				Input: inputBytes,
			})
		}
	}

	return llmResp, nil
}

// StubLLMClient is a mock LLM for testing.
// It drives a realistic tool-use sequence based on conversation turn count.
type StubLLMClient struct{}

// NewStubLLMClient creates a stub LLM that returns canned responses.
func NewStubLLMClient() LLMClient {
	return &StubLLMClient{}
}

func (s *StubLLMClient) Chat(_ context.Context, messages []Message, _ []ToolDefinition) (*LLMResponse, error) {
	// Count how many tool result messages have been added — that's our turn index
	toolResultCount := 0
	for _, m := range messages {
		if m.Role == "tool" {
			toolResultCount++
		}
	}

	// Extract deployment and namespace from the first user message
	deployment := "api-server"
	namespace := "default"
	anomaly := "high_error_rate"
	if len(messages) > 0 {
		content := messages[0].Content
		if idx := indexStr(content, "Deployment:** "); idx >= 0 {
			deployment = extractWord(content, idx+14)
		}
		if idx := indexStr(content, "Namespace:** "); idx >= 0 {
			namespace = extractWord(content, idx+13)
		}
		if idx := indexStr(content, "Anomaly Type:** "); idx >= 0 {
			anomaly = extractWord(content, idx+16)
		}
	}

	switch toolResultCount {
	case 0:
		// First call: query error rate metrics
		return &LLMResponse{ToolCalls: []ToolCall{
			{ID: "call_1", Name: "query_metrics", Input: json.RawMessage(
				fmt.Sprintf(`{"deployment":%q,"namespace":%q,"metric":"error_rate","window":"5m"}`, deployment, namespace),
			)},
		}}, nil
	case 1:
		// Second call: read error logs
		return &LLMResponse{ToolCalls: []ToolCall{
			{ID: "call_2", Name: "read_logs", Input: json.RawMessage(
				fmt.Sprintf(`{"deployment":%q,"namespace":%q,"severity":"error","lines":50}`, deployment, namespace),
			)},
		}}, nil
	case 2:
		// Third call: search similar past incidents
		return &LLMResponse{ToolCalls: []ToolCall{
			{ID: "call_3", Name: "search_past_incidents", Input: json.RawMessage(
				fmt.Sprintf(`{"query":%q,"limit":3}`, anomaly+" "+deployment),
			)},
		}}, nil
	case 3:
		// Fourth call: get deployment info
		return &LLMResponse{ToolCalls: []ToolCall{
			{ID: "call_4", Name: "get_deployment_info", Input: json.RawMessage(
				fmt.Sprintf(`{"deployment":%q,"namespace":%q}`, deployment, namespace),
			)},
		}}, nil
	default:
		// Final: produce structured diagnosis
		return &LLMResponse{Content: fmt.Sprintf(
			`{"severity":"critical","summary":"Error rate at 82%% on %s in %s — NullPointerException in PaymentProcessor after deploying v2. Significantly above 5%% threshold.","root_cause":"Deploy v2 introduced a null pointer dereference in PaymentProcessor.process(). Every request touching /api/orders fails. Matches past incident pattern: similar NullPointerException resolved by rollback in payment-service (similarity 0.91). Root cause is code regression, not infrastructure.","recommended_action":"Roll back sample-app to revision 1 immediately. Error rate 82%% is causing severe customer impact. Investigate nil check in PaymentProcessor before re-deploying v2.","rollback_performed":false}`,
			deployment, namespace,
		)}, nil
	}
}

func indexStr(s, sub string) int {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func extractWord(s string, start int) string {
	end := start
	for end < len(s) && s[end] != '\n' && s[end] != ' ' && s[end] != '\r' {
		end++
	}
	return s[start:end]
}

// keep callCount field for test compatibility
func (s *StubLLMClient) unused() {
	_ = s
}

// legacyStub kept for tests that check the old sequential behavior
type legacyStub struct {
	responses []LLMResponse
	callCount int
}

func (s *legacyStub) Chat(_ context.Context, _ []Message, _ []ToolDefinition) (*LLMResponse, error) {
	if s.callCount >= len(s.responses) {
		return &LLMResponse{Content: `{"severity":"info","summary":"No issues detected.","root_cause":"Unknown","recommended_action":"Monitor","rollback_performed":false}`}, nil
	}
	resp := s.responses[s.callCount]
	s.callCount++
	return &resp, nil
}

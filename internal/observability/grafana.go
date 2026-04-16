package observability

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
)

// GrafanaClient manages Grafana dashboards via HTTP API.
type GrafanaClient struct {
	baseURL    string
	username   string
	password   string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
}

// DashboardPayload is the Grafana API request structure.
type DashboardPayload struct {
	Dashboard map[string]interface{} `json:"dashboard"`
	FolderID  int                    `json:"folderId"`
	Overwrite bool                   `json:"overwrite"`
}

// NewGrafanaClient creates a new Grafana API client.
func NewGrafanaClient(baseURL, username, password, apiKey string) *GrafanaClient {
	return &GrafanaClient{
		baseURL:    baseURL,
		username:   username,
		password:   password,
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     slog.Default(),
	}
}

// ProvisionDashboard uploads a dashboard JSON to Grafana.
func (g *GrafanaClient) ProvisionDashboard(ctx context.Context, dashboardPath string) error {
	data, err := os.ReadFile(dashboardPath)
	if err != nil {
		return fmt.Errorf("grafana.ProvisionDashboard: read file: %w", err)
	}

	var dashboard map[string]interface{}
	if err := json.Unmarshal(data, &dashboard); err != nil {
		return fmt.Errorf("grafana.ProvisionDashboard: parse JSON: %w", err)
	}

	// Clear the ID so Grafana creates/updates correctly
	delete(dashboard, "id")
	dashboard["version"] = 0

	payload := DashboardPayload{
		Dashboard: dashboard,
		FolderID:  0,
		Overwrite: true,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("grafana.ProvisionDashboard: marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		g.baseURL+"/api/dashboards/db", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("grafana.ProvisionDashboard: create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if g.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+g.apiKey)
	} else {
		req.SetBasicAuth(g.username, g.password)
	}

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("grafana.ProvisionDashboard: HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("grafana.ProvisionDashboard: unexpected status %d", resp.StatusCode)
	}

	g.logger.Info("dashboard provisioned successfully", "path", dashboardPath)
	return nil
}

// CreateAnnotation adds a deploy event annotation to Grafana.
func (g *GrafanaClient) CreateAnnotation(ctx context.Context, text, release string, t time.Time) error {
	payload := map[string]interface{}{
		"time":     t.UnixMilli(),
		"text":     text,
		"tags":     []string{"deployiq", "deploy", release},
		"isRegion": false,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("grafana.CreateAnnotation: marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		g.baseURL+"/api/annotations", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("grafana.CreateAnnotation: create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if g.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+g.apiKey)
	} else {
		req.SetBasicAuth(g.username, g.password)
	}

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("grafana.CreateAnnotation: HTTP request: %w", err)
	}
	defer resp.Body.Close()

	return nil
}

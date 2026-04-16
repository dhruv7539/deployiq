package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/dhruv7539/deployiq/internal/agent"
	"github.com/dhruv7539/deployiq/internal/deployer"
	"github.com/dhruv7539/deployiq/internal/incidents"
	"github.com/dhruv7539/deployiq/internal/k8s"
	"github.com/dhruv7539/deployiq/internal/observability"
)

// Handlers holds all HTTP handler dependencies.
type Handlers struct {
	k8sClient       k8s.Client
	deployer        deployer.Deployer
	incidentStore   incidents.IncidentStore
	diagnosticAgent *agent.Agent
	metrics         *observability.AppMetrics
	logger          *slog.Logger
}

// NewHandlers creates a new Handlers struct.
func NewHandlers(
	k8sClient k8s.Client,
	dep deployer.Deployer,
	store incidents.IncidentStore,
	a *agent.Agent,
	metrics *observability.AppMetrics,
) *Handlers {
	return &Handlers{
		k8sClient:       k8sClient,
		deployer:        dep,
		incidentStore:   store,
		diagnosticAgent: a,
		metrics:         metrics,
		logger:          slog.Default(),
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// HandleHealth is the liveness probe endpoint.
func (h *Handlers) HandleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// HandleReady is the readiness probe endpoint.
func (h *Handlers) HandleReady(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

// ListDeployments returns all deployments in a namespace.
func (h *Handlers) ListDeployments(w http.ResponseWriter, r *http.Request) {
	if h.k8sClient == nil {
		writeError(w, http.StatusServiceUnavailable, "k8s client not configured")
		return
	}

	ns := r.URL.Query().Get("namespace")
	if ns == "" {
		ns = "default"
	}

	deps, err := h.k8sClient.ListDeployments(r.Context(), ns)
	if err != nil {
		h.logger.Error("list deployments failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to list deployments")
		return
	}

	type depInfo struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
		Ready     int32  `json:"ready_replicas"`
		Desired   int32  `json:"desired_replicas"`
	}

	result := make([]depInfo, 0, len(deps))
	for _, d := range deps {
		result = append(result, depInfo{
			Name:      d.Name,
			Namespace: d.Namespace,
			Ready:     d.Status.ReadyReplicas,
			Desired:   *d.Spec.Replicas,
		})
	}
	writeJSON(w, http.StatusOK, result)
}

// GetDeployment returns a single deployment.
func (h *Handlers) GetDeployment(w http.ResponseWriter, r *http.Request) {
	if h.k8sClient == nil {
		writeError(w, http.StatusServiceUnavailable, "k8s client not configured")
		return
	}

	ns := chi.URLParam(r, "namespace")
	name := chi.URLParam(r, "name")

	dep, err := h.k8sClient.GetDeployment(r.Context(), name, ns)
	if err != nil {
		writeError(w, http.StatusNotFound, "deployment not found")
		return
	}
	writeJSON(w, http.StatusOK, dep)
}

// TriggerDeploy initiates a new deployment.
func (h *Handlers) TriggerDeploy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Release   string                 `json:"release"`
		Chart     string                 `json:"chart"`
		Namespace string                 `json:"namespace"`
		Values    map[string]interface{} `json:"values"`
		Image     string                 `json:"image"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.deployer.Deploy(r.Context(), deployer.DeployOptions{
		ReleaseName: req.Release,
		ChartPath:   req.Chart,
		Namespace:   req.Namespace,
		Values:      req.Values,
		Wait:        true,
	})
	if err != nil {
		h.logger.Error("deploy failed", "error", err)
		if h.metrics != nil {
			h.metrics.DeploysTotal.WithLabelValues(req.Namespace, "failed").Inc()
		}
		writeError(w, http.StatusInternalServerError, "deployment failed: "+err.Error())
		return
	}
	if h.metrics != nil {
		h.metrics.DeploysTotal.WithLabelValues(req.Namespace, "success").Inc()
	}
	writeJSON(w, http.StatusCreated, result)
}

// ListIncidents returns recent incidents.
func (h *Handlers) ListIncidents(w http.ResponseWriter, r *http.Request) {
	incs, err := h.incidentStore.ListRecent(r.Context(), 50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list incidents")
		return
	}
	writeJSON(w, http.StatusOK, incs)
}

// GetIncident returns a single incident.
func (h *Handlers) GetIncident(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid incident ID")
		return
	}

	inc, err := h.incidentStore.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "incident not found")
		return
	}
	writeJSON(w, http.StatusOK, inc)
}

// ResolveIncident marks an incident as resolved.
func (h *Handlers) ResolveIncident(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid incident ID")
		return
	}

	if err := h.incidentStore.Resolve(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to resolve incident")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "resolved"})
}

// TriggerDiagnosis runs the agent on a deployment.
func (h *Handlers) TriggerDiagnosis(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Release     string  `json:"release"`
		Namespace   string  `json:"namespace"`
		Metric      string  `json:"metric"`
		Value       float64 `json:"value"`
		Threshold   float64 `json:"threshold"`
		AnomalyType string  `json:"anomaly_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	diagnosis, err := h.diagnosticAgent.Diagnose(r.Context(), agent.Alert{
		Release:     req.Release,
		Namespace:   req.Namespace,
		Metric:      req.Metric,
		Value:       req.Value,
		Threshold:   req.Threshold,
		AnomalyType: req.AnomalyType,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "diagnosis failed: "+err.Error())
		return
	}

	// Increment metrics
	if h.metrics != nil {
		h.metrics.AgentDiagnosesTotal.WithLabelValues(diagnosis.Severity).Inc()
		if diagnosis.RollbackPerformed {
			h.metrics.RollbacksTotal.WithLabelValues(req.Namespace, "agent").Inc()
		}
	}

	writeJSON(w, http.StatusOK, diagnosis)
}

// GetReleaseHistory returns the Helm release history.
func (h *Handlers) GetReleaseHistory(w http.ResponseWriter, r *http.Request) {
	ns := chi.URLParam(r, "namespace")
	release := chi.URLParam(r, "release")

	history, err := h.deployer.History(r.Context(), release, ns)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get history")
		return
	}
	writeJSON(w, http.StatusOK, history)
}

// RollbackRelease triggers a Helm rollback.
func (h *Handlers) RollbackRelease(w http.ResponseWriter, r *http.Request) {
	ns := chi.URLParam(r, "namespace")
	release := chi.URLParam(r, "release")

	var req struct {
		Revision int    `json:"revision"`
		Reason   string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.deployer.Rollback(r.Context(), deployer.RollbackOptions{
		ReleaseName: release,
		Namespace:   ns,
		Revision:    req.Revision,
		Wait:        true,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, "rollback failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "rollback initiated"})
}

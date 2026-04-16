package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewRouter creates and configures the HTTP router.
func NewRouter(h *Handlers) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))

	// Health endpoints
	r.Get("/healthz", h.HandleHealth)
	r.Get("/readyz", h.HandleReady)

	// Prometheus metrics
	r.Handle("/metrics", promhttp.Handler())

	// API v1
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(h.AuthMiddleware)

		r.Route("/deployments", func(r chi.Router) {
			r.Get("/", h.ListDeployments)
			r.Get("/{namespace}/{name}", h.GetDeployment)
			r.Post("/", h.TriggerDeploy)
		})

		r.Route("/incidents", func(r chi.Router) {
			r.Get("/", h.ListIncidents)
			r.Get("/{id}", h.GetIncident)
			r.Put("/{id}/resolve", h.ResolveIncident)
		})

		r.Route("/agent", func(r chi.Router) {
			r.Post("/diagnose", h.TriggerDiagnosis)
		})

		r.Route("/releases", func(r chi.Router) {
			r.Get("/{namespace}/{release}/history", h.GetReleaseHistory)
			r.Post("/{namespace}/{release}/rollback", h.RollbackRelease)
		})
	})

	return r
}

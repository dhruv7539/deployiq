package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dhruv7539/deployiq/internal/agent"
	"github.com/dhruv7539/deployiq/internal/api"
	"github.com/dhruv7539/deployiq/internal/config"
	"github.com/dhruv7539/deployiq/internal/deployer"
	"github.com/dhruv7539/deployiq/internal/incidents"
	"github.com/dhruv7539/deployiq/internal/k8s"
	"github.com/dhruv7539/deployiq/internal/observability"
	"github.com/prometheus/client_golang/prometheus"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Try to connect to K8s — optional, falls back to nil (tools degrade gracefully)
	kubeconfig := cfg.K8s.Kubeconfig
	if kubeconfig == "" {
		if home, err2 := os.UserHomeDir(); err2 == nil {
			kubeconfig = home + "/.kube/config"
		}
	}
	var k8sClient k8s.Client
	k8sClient, err = k8s.New(kubeconfig, cfg.K8s.InCluster)
	if err != nil {
		slog.Warn("K8s client unavailable, log/deployment tools will return stubs", "error", err)
		k8sClient = nil
	} else {
		slog.Info("K8s client connected", "kubeconfig", kubeconfig)
	}

	// Register custom metrics into the default Prometheus registry
	appMetrics := observability.NewAppMetrics(prometheus.DefaultRegisterer)
	_ = appMetrics

	// Seed initial zero values so metrics appear immediately in /metrics
	appMetrics.DeploysTotal.WithLabelValues("default", "success")
	appMetrics.RollbacksTotal.WithLabelValues("default", "agent")
	appMetrics.AgentDiagnosesTotal.WithLabelValues("info")
	appMetrics.HealthCheckFailures.WithLabelValues("default", "none")
	appMetrics.ActiveDeployments.WithLabelValues("default")

	slog.Info("metrics registered",
		"deploys_total", "deployiq_deploys_total",
		"rollbacks_total", "deployiq_rollbacks_total",
	)

	dep := deployer.New()
	embedder := incidents.NewAnthropicEmbeddingGenerator(cfg.LLM.APIKey)
	llmClient := agent.NewAnthropicClient(cfg.LLM.APIKey)
	store := incidents.NewInMemoryStore()

	ragRetriever := agent.NewRAGRetriever(store, embedder)
	toolExec := agent.NewToolExecutor(k8sClient, nil, store, embedder, dep)
	diagnosticAgent := agent.New(llmClient, toolExec, ragRetriever, store)

	handlers := api.NewHandlers(k8sClient, dep, store, diagnosticAgent, appMetrics)
	router := api.NewRouter(handlers)

	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
		<-sigCh
		slog.Info("shutting down server")
		cancel()
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutCancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			slog.Error("server shutdown error", "error", err)
		}
	}()

	slog.Info("server starting", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}

	_ = ctx
}

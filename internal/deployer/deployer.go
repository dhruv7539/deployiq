package deployer

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/release"
)

// Deployer defines the interface for Helm-based deployments.
type Deployer interface {
	Deploy(ctx context.Context, opts DeployOptions) (*DeployResult, error)
	Rollback(ctx context.Context, opts RollbackOptions) error
	Status(ctx context.Context, release, namespace string) (*ReleaseStatus, error)
	History(ctx context.Context, release, namespace string) ([]ReleaseRevision, error)
}

// DeployOptions holds parameters for a deployment.
type DeployOptions struct {
	ReleaseName string
	ChartPath   string
	Namespace   string
	Values      map[string]interface{}
	DryRun      bool
	Wait        bool
	Timeout     time.Duration
	Image       string
	ImageTag    string
}

// DeployResult holds the outcome of a deployment.
type DeployResult struct {
	ReleaseName string
	Revision    int
	Status      string
	Notes       string
	Duration    time.Duration
}

// RollbackOptions holds parameters for a rollback.
type RollbackOptions struct {
	ReleaseName string
	Namespace   string
	Revision    int
	Wait        bool
	Timeout     time.Duration
}

// ReleaseStatus holds current release state.
type ReleaseStatus struct {
	Name      string
	Namespace string
	Status    string
	Revision  int
	Updated   time.Time
}

// ReleaseRevision represents a single history entry.
type ReleaseRevision struct {
	Revision    int
	Updated     time.Time
	Status      string
	Chart       string
	AppVersion  string
	Description string
}

// helmDeployer implements Deployer using Helm SDK.
type helmDeployer struct {
	settings *cli.EnvSettings
	logger   *slog.Logger
}

// New creates a new Helm-based deployer.
func New() Deployer {
	return &helmDeployer{
		settings: cli.New(),
		logger:   slog.Default(),
	}
}

func (d *helmDeployer) actionConfig(namespace string) (*action.Configuration, error) {
	cfg := new(action.Configuration)
	if err := cfg.Init(d.settings.RESTClientGetter(), namespace, "secrets", func(format string, v ...interface{}) {
		d.logger.Debug(fmt.Sprintf(format, v...))
	}); err != nil {
		return nil, fmt.Errorf("deployer.actionConfig: %w", err)
	}
	return cfg, nil
}

func (d *helmDeployer) Deploy(ctx context.Context, opts DeployOptions) (*DeployResult, error) {
	start := time.Now()
	d.logger.Info("starting deployment",
		"release", opts.ReleaseName,
		"chart", opts.ChartPath,
		"namespace", opts.Namespace,
	)

	cfg, err := d.actionConfig(opts.Namespace)
	if err != nil {
		return nil, fmt.Errorf("deployer.Deploy: action config: %w", err)
	}

	chart, err := loader.Load(opts.ChartPath)
	if err != nil {
		return nil, fmt.Errorf("deployer.Deploy: load chart: %w", err)
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 5 * time.Minute
	}

	// Check if release exists; install vs upgrade
	histClient := action.NewHistory(cfg)
	histClient.Max = 1
	_, err = histClient.Run(opts.ReleaseName)

	var rel *release.Release
	if err != nil {
		// Fresh install
		installClient := action.NewInstall(cfg)
		installClient.ReleaseName = opts.ReleaseName
		installClient.Namespace = opts.Namespace
		installClient.DryRun = opts.DryRun
		installClient.Wait = opts.Wait
		installClient.Timeout = timeout

		rel, err = installClient.RunWithContext(ctx, chart, opts.Values)
		if err != nil {
			return nil, fmt.Errorf("deployer.Deploy: helm install: %w", err)
		}
	} else {
		// Upgrade existing
		upgradeClient := action.NewUpgrade(cfg)
		upgradeClient.Namespace = opts.Namespace
		upgradeClient.DryRun = opts.DryRun
		upgradeClient.Wait = opts.Wait
		upgradeClient.Timeout = timeout
		upgradeClient.ReuseValues = true

		rel, err = upgradeClient.RunWithContext(ctx, opts.ReleaseName, chart, opts.Values)
		if err != nil {
			return nil, fmt.Errorf("deployer.Deploy: helm upgrade: %w", err)
		}
	}

	result := &DeployResult{
		ReleaseName: rel.Name,
		Revision:    rel.Version,
		Status:      rel.Info.Status.String(),
		Notes:       rel.Info.Notes,
		Duration:    time.Since(start),
	}

	d.logger.Info("deployment complete",
		"release", result.ReleaseName,
		"revision", result.Revision,
		"status", result.Status,
		"duration", result.Duration,
	)

	return result, nil
}

func (d *helmDeployer) Rollback(_ context.Context, opts RollbackOptions) error {
	d.logger.Info("initiating rollback",
		"release", opts.ReleaseName,
		"namespace", opts.Namespace,
		"revision", opts.Revision,
	)

	cfg, err := d.actionConfig(opts.Namespace)
	if err != nil {
		return fmt.Errorf("deployer.Rollback: action config: %w", err)
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 5 * time.Minute
	}

	client := action.NewRollback(cfg)
	client.Version = opts.Revision
	client.Wait = opts.Wait
	client.Timeout = timeout

	if err := client.Run(opts.ReleaseName); err != nil {
		return fmt.Errorf("deployer.Rollback: helm rollback: %w", err)
	}

	d.logger.Info("rollback complete", "release", opts.ReleaseName)
	return nil
}

func (d *helmDeployer) Status(_ context.Context, releaseName, namespace string) (*ReleaseStatus, error) {
	cfg, err := d.actionConfig(namespace)
	if err != nil {
		return nil, fmt.Errorf("deployer.Status: action config: %w", err)
	}

	client := action.NewStatus(cfg)
	rel, err := client.Run(releaseName)
	if err != nil {
		return nil, fmt.Errorf("deployer.Status: helm status: %w", err)
	}

	return &ReleaseStatus{
		Name:      rel.Name,
		Namespace: rel.Namespace,
		Status:    rel.Info.Status.String(),
		Revision:  rel.Version,
		Updated:   rel.Info.LastDeployed.Time,
	}, nil
}

func (d *helmDeployer) History(_ context.Context, releaseName, namespace string) ([]ReleaseRevision, error) {
	cfg, err := d.actionConfig(namespace)
	if err != nil {
		return nil, fmt.Errorf("deployer.History: action config: %w", err)
	}

	client := action.NewHistory(cfg)
	client.Max = 20
	releases, err := client.Run(releaseName)
	if err != nil {
		return nil, fmt.Errorf("deployer.History: helm history: %w", err)
	}

	revisions := make([]ReleaseRevision, 0, len(releases))
	for _, r := range releases {
		revisions = append(revisions, ReleaseRevision{
			Revision:    r.Version,
			Updated:     r.Info.LastDeployed.Time,
			Status:      r.Info.Status.String(),
			Chart:       r.Chart.Metadata.Name + "-" + r.Chart.Metadata.Version,
			AppVersion:  r.Chart.Metadata.AppVersion,
			Description: r.Info.Description,
		})
	}
	return revisions, nil
}

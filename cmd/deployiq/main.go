package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/dhruv7539/deployiq/internal/config"
	"github.com/dhruv7539/deployiq/internal/deployer"
)

var (
	cfgFile   string
	namespace string
	verbose   bool
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "deployiq",
		Short: "AI-powered Kubernetes deployment pipeline",
		Long: `DeployIQ is an AI-powered Kubernetes deployment pipeline with
observability, intelligent diagnostics, and auto-rollback capabilities.`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			level := slog.LevelInfo
			if verbose {
				level = slog.LevelDebug
			}
			slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))
		},
	}

	root.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: deployiq.yaml)")
	root.PersistentFlags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	root.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	root.AddCommand(
		deployCmd(),
		rollbackCmd(),
		statusCmd(),
		incidentsCmd(),
		agentCmd(),
		versionCmd(),
	)

	return root
}

func deployCmd() *cobra.Command {
	var (
		image   string
		chart   string
		release string
		dryRun  bool
		wait    bool
		timeout time.Duration
	)

	cmd := &cobra.Command{
		Use:   "deploy",
		Short: "Deploy a new version of an application",
		Example: `  deployiq deploy --release api-server --image ghcr.io/myorg/api:v1.2.3 --chart ./helm/sample-app
  deployiq deploy --release api-server --image ghcr.io/myorg/api:v1.2.3 --namespace production --dry-run`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("deploy: load config: %w", err)
			}
			_ = cfg

			dep := deployer.New()
			ctx := context.Background()

			slog.Info("deploying",
				"release", release,
				"image", image,
				"namespace", namespace,
				"chart", chart,
			)

			values := map[string]interface{}{}
			if image != "" {
				values["image"] = map[string]interface{}{
					"repository": image,
				}
			}

			result, err := dep.Deploy(ctx, deployer.DeployOptions{
				ReleaseName: release,
				ChartPath:   chart,
				Namespace:   namespace,
				Values:      values,
				DryRun:      dryRun,
				Wait:        wait,
				Timeout:     timeout,
			})
			if err != nil {
				return fmt.Errorf("deploy: %w", err)
			}

			slog.Info("deployment successful",
				"release", result.ReleaseName,
				"revision", result.Revision,
				"status", result.Status,
				"duration", result.Duration,
			)
			return nil
		},
	}

	cmd.Flags().StringVar(&image, "image", "", "Docker image to deploy (required)")
	cmd.Flags().StringVar(&chart, "chart", "./helm/sample-app", "Helm chart path")
	cmd.Flags().StringVar(&release, "release", "", "Helm release name (required)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simulate deployment without changes")
	cmd.Flags().BoolVar(&wait, "wait", true, "Wait for deployment to complete")
	cmd.Flags().DurationVar(&timeout, "timeout", 5*time.Minute, "Deployment timeout")
	cmd.MarkFlagRequired("release")

	return cmd
}

func rollbackCmd() *cobra.Command {
	var (
		release  string
		revision int
	)

	cmd := &cobra.Command{
		Use:   "rollback",
		Short: "Roll back a deployment to a previous revision",
		Example: `  deployiq rollback --release api-server --revision 3
  deployiq rollback --release api-server --revision 3 --namespace production`,
		RunE: func(cmd *cobra.Command, args []string) error {
			dep := deployer.New()
			ctx := context.Background()

			slog.Info("rolling back", "release", release, "revision", revision, "namespace", namespace)

			if err := dep.Rollback(ctx, deployer.RollbackOptions{
				ReleaseName: release,
				Namespace:   namespace,
				Revision:    revision,
				Wait:        true,
			}); err != nil {
				return fmt.Errorf("rollback: %w", err)
			}

			slog.Info("rollback complete", "release", release, "revision", revision)
			return nil
		},
	}

	cmd.Flags().StringVar(&release, "release", "", "Helm release name (required)")
	cmd.Flags().IntVar(&revision, "revision", 0, "Revision to roll back to (0 = previous)")
	cmd.MarkFlagRequired("release")

	return cmd
}

func statusCmd() *cobra.Command {
	var release string

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show status of a release",
		RunE: func(cmd *cobra.Command, args []string) error {
			dep := deployer.New()
			ctx := context.Background()

			status, err := dep.Status(ctx, release, namespace)
			if err != nil {
				return fmt.Errorf("status: %w", err)
			}

			fmt.Printf("Release:   %s\n", status.Name)
			fmt.Printf("Namespace: %s\n", status.Namespace)
			fmt.Printf("Status:    %s\n", status.Status)
			fmt.Printf("Revision:  %d\n", status.Revision)
			fmt.Printf("Updated:   %s\n", status.Updated.Format(time.RFC3339))
			return nil
		},
	}

	cmd.Flags().StringVar(&release, "release", "", "Helm release name (required)")
	cmd.MarkFlagRequired("release")
	return cmd
}

func incidentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "incidents",
		Short: "Manage deployment incidents",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List recent incidents",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Listing recent incidents...")
			fmt.Println("(Connect to database to view live incidents — run 'make local-up' first)")
			return nil
		},
	}

	searchCmd := &cobra.Command{
		Use:   "search",
		Short: "Semantic search over past incidents",
		RunE: func(cmd *cobra.Command, args []string) error {
			query, _ := cmd.Flags().GetString("query")
			fmt.Printf("Searching for incidents matching: %q\n", query)
			fmt.Println("(Connect to database to search — run 'make local-up' first)")
			return nil
		},
	}
	searchCmd.Flags().String("query", "", "Search query")
	searchCmd.MarkFlagRequired("query")

	cmd.AddCommand(listCmd, searchCmd)
	return cmd
}

func agentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agent",
		Short: "Interact with the LLM diagnostic agent",
	}

	diagnoseCmd := &cobra.Command{
		Use:   "diagnose",
		Short: "Run the diagnostic agent on a deployment",
		RunE: func(cmd *cobra.Command, args []string) error {
			deployment, _ := cmd.Flags().GetString("deployment")
			fmt.Printf("Running diagnosis on deployment: %s/%s\n", namespace, deployment)
			fmt.Println("(Requires ANTHROPIC_API_KEY and running services — see docs/local-setup.md)")
			return nil
		},
	}
	diagnoseCmd.Flags().String("deployment", "", "Deployment name")
	diagnoseCmd.MarkFlagRequired("deployment")

	cmd.AddCommand(diagnoseCmd)
	return cmd
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print DeployIQ version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("deployiq v0.1.0")
		},
	}
}

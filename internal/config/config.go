package config

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all application configuration.
type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Kafka      KafkaConfig
	Prometheus PrometheusConfig
	Grafana    GrafanaConfig
	LLM        LLMConfig
	Slack      SlackConfig
	K8s        K8sConfig
}

type ServerConfig struct {
	Host string
	Port int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode)
}

type KafkaConfig struct {
	Brokers []string
	Topic   string
	GroupID string
}

type PrometheusConfig struct {
	URL string
}

type GrafanaConfig struct {
	URL      string
	Username string
	Password string
	APIKey   string
}

type LLMConfig struct {
	Provider   string // anthropic or openai
	APIKey     string // TODO(human): Set ANTHROPIC_API_KEY env var
	Model      string
	MaxTokens  int
	EmbedModel string
}

type SlackConfig struct {
	WebhookURL string // TODO(human): Set SLACK_WEBHOOK_URL env var
	Channel    string
}

type K8sConfig struct {
	Kubeconfig string
	InCluster  bool
}

// Load reads configuration from environment variables and config files.
func Load() (*Config, error) {
	v := viper.New()

	// Set defaults
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "deployiq")
	v.SetDefault("database.password", "deployiq")
	v.SetDefault("database.name", "deployiq")
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("kafka.brokers", []string{"localhost:9092"})
	v.SetDefault("kafka.topic", "deployiq.events")
	v.SetDefault("kafka.groupid", "deployiq-agent")
	v.SetDefault("prometheus.url", "http://localhost:9090")
	v.SetDefault("grafana.url", "http://localhost:3000")
	v.SetDefault("grafana.username", "admin")
	v.SetDefault("grafana.password", "admin")
	v.SetDefault("llm.provider", "anthropic")
	v.SetDefault("llm.model", "claude-sonnet-4-20250514")
	v.SetDefault("llm.maxtokens", 4096)
	v.SetDefault("llm.embedmodel", "text-embedding-3-small")

	// Env var support
	v.SetEnvPrefix("DEPLOYIQ")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Also bind specific env vars
	_ = v.BindEnv("llm.apikey", "ANTHROPIC_API_KEY")
	_ = v.BindEnv("slack.webhookurl", "SLACK_WEBHOOK_URL")
	_ = v.BindEnv("database.password", "DB_PASSWORD")

	// Config file (optional)
	v.SetConfigName("deployiq")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("$HOME/.deployiq")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("config.Load: reading config file: %w", err)
		}
		slog.Debug("no config file found, using env vars and defaults")
	}

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("config.Load: unmarshaling config: %w", err)
	}

	return cfg, nil
}

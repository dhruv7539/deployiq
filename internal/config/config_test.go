package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Defaults(t *testing.T) {
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, "deployiq.events", cfg.Kafka.Topic)
}

func TestLoad_EnvOverrides(t *testing.T) {
	os.Setenv("DEPLOYIQ_SERVER_PORT", "9090")
	defer os.Unsetenv("DEPLOYIQ_SERVER_PORT")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 9090, cfg.Server.Port)
}

func TestDatabaseConfig_DSN(t *testing.T) {
	tests := []struct {
		name string
		cfg  DatabaseConfig
		want string
	}{
		{
			name: "default config",
			cfg: DatabaseConfig{
				Host:     "localhost",
				Port:     5432,
				User:     "deployiq",
				Password: "secret",
				Name:     "deployiq",
				SSLMode:  "disable",
			},
			want: "host=localhost port=5432 user=deployiq password=secret dbname=deployiq sslmode=disable",
		},
		{
			name: "production config",
			cfg: DatabaseConfig{
				Host:     "db.prod.internal",
				Port:     5432,
				User:     "app",
				Password: "prod-secret",
				Name:     "deployiq_prod",
				SSLMode:  "require",
			},
			want: "host=db.prod.internal port=5432 user=app password=prod-secret dbname=deployiq_prod sslmode=require",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.cfg.DSN())
		})
	}
}

func TestLoad_AnthropicAPIKey(t *testing.T) {
	os.Setenv("ANTHROPIC_API_KEY", "test-key-123")
	defer os.Unsetenv("ANTHROPIC_API_KEY")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "test-key-123", cfg.LLM.APIKey)
}

package app_test

import (
	"testing"
	"time"

	sharedconfig "github.com/krackl1n/careeria/config"
	"github.com/krackl1n/careeria/services/vacancy/internal/config"
)

func serviceEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("VACANCY_LOGGER_LEVEL", "info")
	t.Setenv("VACANCY_LOGGER_FORMAT", "json")
	t.Setenv("VACANCY_LOGGER_SERVICE", "vacancy")
	t.Setenv("VACANCY_GRPC_SERVER_ADDR", "127.0.0.1:51054")
	t.Setenv("VACANCY_POSTGRES_CONNECTION_HOST", "vacancy-db")
	t.Setenv("VACANCY_POSTGRES_CONNECTION_PORT", "5432")
	t.Setenv("VACANCY_POSTGRES_CONNECTION_DATABASE", "vacancy")
	t.Setenv("VACANCY_POSTGRES_CONNECTION_USER", "vacancy")
	t.Setenv("VACANCY_POSTGRES_CONNECTION_PASSWORD", "vacancy")
	t.Setenv("VACANCY_POSTGRES_CONNECTION_SSL_MODE", "disable")
	t.Setenv("VACANCY_POSTGRES_MAX_CONNS", "10")
	t.Setenv("VACANCY_POSTGRES_MIN_CONNS", "1")
	t.Setenv("VACANCY_POSTGRES_MAX_CONN_LIFETIME", "1h")
	t.Setenv("VACANCY_POSTGRES_MAX_CONN_IDLE_TIME", "30m")
	t.Setenv("VACANCY_POSTGRES_HEALTH_CHECK_PERIOD", "1m")
	t.Setenv("VACANCY_SHUTDOWN_TIMEOUT", "20s")
	t.Setenv("VACANCY_AUTHORIZATION_CLIENT_TARGET", "openfga:8081")
	t.Setenv("VACANCY_AUTHORIZATION_CLIENT_INSECURE", "true")
	t.Setenv("VACANCY_AUTHORIZATION_STORE_ID", "store")
	t.Setenv("VACANCY_AUTHORIZATION_AUTHORIZATION_MODEL_ID", "model")
	t.Setenv("VACANCY_AUTHORIZATION_TIMEOUT", "5s")

}

func TestLoadEnv(t *testing.T) {
	for _, tc := range []struct {
		name  string
		key   string
		value string
		valid bool
	}{
		{
			name:  "configured",
			valid: true,
		},
		{
			name:  "empty postgres password",
			key:   "VACANCY_POSTGRES_CONNECTION_PASSWORD",
			valid: true,
		},
		{
			name: "missing store",
			key:  "VACANCY_AUTHORIZATION_STORE_ID",
		},
		{
			name: "missing model",
			key:  "VACANCY_AUTHORIZATION_AUTHORIZATION_MODEL_ID",
		},
		{
			name:  "invalid timeout",
			key:   "VACANCY_AUTHORIZATION_TIMEOUT",
			value: "0s",
		},
		{
			name: "missing authorization target",
			key:  "VACANCY_AUTHORIZATION_CLIENT_TARGET",
		},
		{
			name:  "invalid shutdown",
			key:   "VACANCY_SHUTDOWN_TIMEOUT",
			value: "0s",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			serviceEnvironment(t)
			if tc.key != "" {
				t.Setenv(tc.key, tc.value)
			}
			var cfg config.Config
			err := sharedconfig.LoadEnv("VACANCY", &cfg)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v, error=%v", tc.valid, err)
			}
			if err != nil {
				return
			}
			if cfg.GRPCServer.Addr != "127.0.0.1:51054" || cfg.GRPCServer.EnableHealth || cfg.Postgres.Connection.Host != "vacancy-db" || cfg.Postgres.MaxConns != 10 || cfg.Authorization.Timeout != 5*time.Second || cfg.Shutdown.Timeout != 20*time.Second {
				t.Fatal("effective environment values lost")
			}
		})
	}
}

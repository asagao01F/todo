package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// LoadConfig は ./config を相対パスで読むため、リポジトリのルートに移動して実行する。
// 存在しない環境名を指定して、環境別 YAML がない状態（docker compose 相当）を再現する。
func TestLoadConfig_EnvOverridesKeysMissingFromYAML(t *testing.T) {
	t.Chdir("..")
	t.Setenv("TODO_APP_ENV", "envtest-no-such-file")
	t.Setenv("TODO_DATABASE_POSTGRES_HOST", "postgres-db")
	t.Setenv("TODO_DATABASE_POSTGRES_USER", "test")
	t.Setenv("TODO_DATABASE_POSTGRES_PASSWORD", "password")
	t.Setenv("TODO_DATABASE_POSTGRES_DBNAME", "todo")

	cfg, err := LoadConfig()
	require.NoError(t, err)

	// config.yaml にないキーが環境変数から入ること
	assert.Equal(t, "postgres-db", cfg.Database.Postgres.Host)
	assert.Equal(t, "test", cfg.Database.Postgres.User)
	assert.Equal(t, "password", cfg.Database.Postgres.Password)
	// config.yaml にあるキーも環境変数で上書きされること
	assert.Equal(t, "todo", cfg.Database.Postgres.DBName)
	// 環境変数を指定していないキーは config.yaml の値のままであること
	assert.Equal(t, 5432, cfg.Database.Postgres.Port)
	assert.Equal(t, 8080, cfg.API.Port)
}

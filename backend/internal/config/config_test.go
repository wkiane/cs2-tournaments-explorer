package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/config"
)

func setEnv(t *testing.T, kv map[string]string) {
	t.Helper()
	for _, k := range []string{"APP_PORT", "DATABASE_URL", "REDIS_ADDR", "REDIS_PREFIX", "CORS_ORIGINS", "OPENCODE_API_KEY", "OPENCODE_BASE_URL", "LLM_MODEL"} {
		t.Setenv(k, "")
	}
	for k, v := range kv {
		t.Setenv(k, v)
	}
}

func TestLoad_LeTodasAsVariaveis(t *testing.T) {
	setEnv(t, map[string]string{
		"APP_PORT":     "4000",
		"DATABASE_URL": "postgres://u:p@localhost:5432/db",
		"REDIS_ADDR":   "localhost:6379",
		"REDIS_PREFIX": "proj",
		"CORS_ORIGINS": "http://a.test, http://b.test",
	})

	cfg, err := config.Load()

	require.NoError(t, err)
	assert.Equal(t, "4000", cfg.Port)
	assert.Equal(t, "postgres://u:p@localhost:5432/db", cfg.DatabaseURL)
	assert.Equal(t, "localhost:6379", cfg.RedisAddr)
	assert.Equal(t, "proj", cfg.RedisPrefix)
	assert.Equal(t, []string{"http://a.test", "http://b.test"}, cfg.CORSOrigins)
}

func TestLoad_UsaPadroesQuandoOpcionaisFaltam(t *testing.T) {
	setEnv(t, map[string]string{
		"DATABASE_URL": "postgres://u:p@localhost:5432/db",
		"REDIS_ADDR":   "localhost:6379",
	})

	cfg, err := config.Load()

	require.NoError(t, err)
	assert.Equal(t, "3000", cfg.Port)
	assert.Equal(t, []string{"http://localhost:5173"}, cfg.CORSOrigins)
}

func TestLoad_ErroQuandoObrigatoriaFalta(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{"sem DATABASE_URL", map[string]string{"REDIS_ADDR": "localhost:6379"}},
		{"sem REDIS_ADDR", map[string]string{"DATABASE_URL": "postgres://x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)

			_, err := config.Load()

			assert.Error(t, err)
		})
	}
}

func TestLoad_CORSOriginsVazioUsaPadrao(t *testing.T) {
	for _, v := range []string{" ", ",", " , ,  "} {
		t.Run("CORS_ORIGINS="+v, func(t *testing.T) {
			setEnv(t, map[string]string{
				"DATABASE_URL": "postgres://u:p@localhost:5432/db",
				"REDIS_ADDR":   "localhost:6379",
				"CORS_ORIGINS": v,
			})

			cfg, err := config.Load()

			require.NoError(t, err)
			assert.Equal(t, []string{"http://localhost:5173"}, cfg.CORSOrigins)
		})
	}
}

func TestLoad_CORSOriginsCuringaEhRecusado(t *testing.T) {
	setEnv(t, map[string]string{
		"DATABASE_URL": "postgres://u:p@localhost:5432/db",
		"REDIS_ADDR":   "localhost:6379",
		"CORS_ORIGINS": "http://localhost:5173,*",
	})

	_, err := config.Load()

	assert.Error(t, err)
}

func TestLoad_LeCitoAPIKey(t *testing.T) {
	setEnv(t, map[string]string{"DATABASE_URL": "postgres://x", "REDIS_ADDR": "localhost:6379", "CITO_API_KEY": "k"})

	cfg, err := config.Load()

	require.NoError(t, err)
	assert.Equal(t, "k", cfg.CitoAPIKey)
}

func TestLoad_LeConfigDoLLM(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "REDIS_ADDR": "localhost:6379"}

	setEnv(t, base)
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Empty(t, cfg.OpenCodeAPIKey)
	assert.Equal(t, "https://opencode.ai/inference/go/openai/v1", cfg.OpenCodeBaseURL)
	assert.Equal(t, "glm-5.3-flash", cfg.LLMModel)

	setEnv(t, map[string]string{"DATABASE_URL": "postgres://x", "REDIS_ADDR": "localhost:6379",
		"OPENCODE_API_KEY": "k", "OPENCODE_BASE_URL": "http://llm.test", "LLM_MODEL": "m"})
	cfg, err = config.Load()
	require.NoError(t, err)
	assert.Equal(t, "k", cfg.OpenCodeAPIKey)
	assert.Equal(t, "http://llm.test", cfg.OpenCodeBaseURL)
	assert.Equal(t, "m", cfg.LLMModel)
}

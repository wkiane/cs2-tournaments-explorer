package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"cs2-tournaments-explorer/internal/config"
)

func setEnv(t *testing.T, kv map[string]string) {
	t.Helper()
	for _, k := range []string{"APP_HOST", "APP_PORT", "DATABASE_URL", "REDIS_ADDR", "REDIS_PREFIX", "CORS_ORIGINS", "OPENCODE_API_KEY", "OPENCODE_BASE_URL", "LLM_MODEL"} {
		t.Setenv(k, "")
	}
	for k, v := range kv {
		t.Setenv(k, v)
	}
}

func TestLoad_LeTodasAsVariaveis(t *testing.T) {
	setEnv(t, map[string]string{
		"APP_HOST":     "0.0.0.0",
		"APP_PORT":     "4000",
		"DATABASE_URL": "postgres://u:p@localhost:5432/db",
		"REDIS_ADDR":   "localhost:6379",
		"REDIS_PREFIX": "proj",
		"CORS_ORIGINS": "http://a.test, http://b.test",
	})

	cfg, err := config.Load()

	require.NoError(t, err)
	assert.Equal(t, "0.0.0.0", cfg.Host)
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
	assert.Equal(t, "127.0.0.1", cfg.Host)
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

func TestLoad_LimitesDoChat(t *testing.T) {
	base := map[string]string{"DATABASE_URL": "postgres://x", "REDIS_ADDR": "localhost:6379"}

	setEnv(t, base)
	cfg, err := config.Load()
	require.NoError(t, err)
	assert.Equal(t, 10, cfg.ChatLimitPerMinute)
	assert.Equal(t, 200, cfg.ChatLimitPerDay)
	assert.Equal(t, 1000, cfg.ChatLimitGlobalPerDay)

	setEnv(t, base)
	t.Setenv("CHAT_LIMIT_PER_MINUTE", "3")
	t.Setenv("CHAT_LIMIT_PER_DAY", "4")
	t.Setenv("CHAT_LIMIT_GLOBAL_PER_DAY", "5")
	cfg, err = config.Load()
	require.NoError(t, err)
	assert.Equal(t, 3, cfg.ChatLimitPerMinute)
	assert.Equal(t, 4, cfg.ChatLimitPerDay)
	assert.Equal(t, 5, cfg.ChatLimitGlobalPerDay)
}

func TestLoad_LimitesDoChatInvalidosDaoErro(t *testing.T) {
	for _, key := range []string{"CHAT_LIMIT_PER_MINUTE", "CHAT_LIMIT_PER_DAY", "CHAT_LIMIT_GLOBAL_PER_DAY"} {
		for _, v := range []string{"0", "-1", "abc", "1.5"} {
			t.Run(key+"="+v, func(t *testing.T) {
				setEnv(t, map[string]string{"DATABASE_URL": "postgres://x", "REDIS_ADDR": "localhost:6379"})
				t.Setenv(key, v)

				_, err := config.Load()

				assert.Error(t, err)
			})
		}
	}
}

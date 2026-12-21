// Package config lê a configuração da aplicação a partir de variáveis de ambiente.
package config

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

const (
	defaultPort        = "3000"
	defaultCORSOrigins = "http://localhost:5173"
	defaultLLMBaseURL  = "https://opencode.ai/inference/go/openai/v1"
	defaultLLMModel    = "glm-5.3-flash"
)

type Config struct {
	Port        string
	DatabaseURL string
	RedisAddr   string
	RedisPrefix string
	CORSOrigins []string
	CitoAPIKey  string

	OpenCodeAPIKey  string // vazia = chat responde 503
	OpenCodeBaseURL string
	LLMModel        string
}

// Load monta a Config a partir do ambiente. DATABASE_URL e REDIS_ADDR são obrigatórias.
func Load() (*Config, error) {
	cfg := &Config{
		Port:        getenv("APP_PORT", defaultPort),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisAddr:   os.Getenv("REDIS_ADDR"),
		RedisPrefix: os.Getenv("REDIS_PREFIX"),
		CORSOrigins: splitList(os.Getenv("CORS_ORIGINS")),
		CitoAPIKey:  os.Getenv("CITO_API_KEY"),

		OpenCodeAPIKey:  os.Getenv("OPENCODE_API_KEY"),
		OpenCodeBaseURL: getenv("OPENCODE_BASE_URL", defaultLLMBaseURL),
		LLMModel:        getenv("LLM_MODEL", defaultLLMModel),
	}
	if len(cfg.CORSOrigins) == 0 {
		cfg.CORSOrigins = []string{defaultCORSOrigins}
	}
	if slices.Contains(cfg.CORSOrigins, "*") {
		return nil, fmt.Errorf("config: CORS_ORIGINS não aceita \"*\"; liste as origens")
	}
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("config: DATABASE_URL obrigatória")
	}
	if cfg.RedisAddr == "" {
		return nil, fmt.Errorf("config: REDIS_ADDR obrigatória")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

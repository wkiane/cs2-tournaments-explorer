package database

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// ConnectRedis cria o cliente Redis. A conexão é preguiçosa: use RedisPinger para checar.
// ContextTimeoutEnabled faz os comandos respeitarem o deadline do contexto
// (por padrão o go-redis usa só os próprios timeouts de leitura, de 3s+).
func ConnectRedis(addr string) *redis.Client {
	return redis.NewClient(&redis.Options{Addr: addr, ContextTimeoutEnabled: true})
}

// RedisPinger checa se o Redis responde.
type RedisPinger struct {
	Client *redis.Client
}

func (p RedisPinger) Ping(ctx context.Context) error {
	return p.Client.Ping(ctx).Err()
}

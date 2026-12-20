package database_test

import (
	"context"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/database"
)

func ctx(t *testing.T) context.Context {
	c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)
	return c
}

func TestConnectPostgres_PingOK(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, url, "TEST_DATABASE_URL vazio: rode via `make test`")

	db, err := database.ConnectPostgres(url)
	require.NoError(t, err)
	t.Cleanup(func() { database.ClosePostgres(db) })

	assert.NoError(t, database.PostgresPinger{DB: db}.Ping(ctx(t)))
}

func TestConnectPostgres_BancoForaDoArNaoImpedeSubida(t *testing.T) {
	db, err := database.ConnectPostgres("postgres://u:p@127.0.0.1:1/x?sslmode=disable&connect_timeout=1")
	require.NoError(t, err, "a API deve subir mesmo com o Postgres fora do ar")
	t.Cleanup(func() { database.ClosePostgres(db) })

	assert.Error(t, database.PostgresPinger{DB: db}.Ping(ctx(t)))
}

func TestConnectPostgres_URLMalformadaFalha(t *testing.T) {
	_, err := database.ConnectPostgres("postgres://%zz")

	assert.Error(t, err)
}

func TestPostgresPinger_ConexaoFechadaFalha(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, url, "TEST_DATABASE_URL vazio: rode via `make test`")
	db, err := database.ConnectPostgres(url)
	require.NoError(t, err)
	database.ClosePostgres(db)

	assert.Error(t, database.PostgresPinger{DB: db}.Ping(ctx(t)))
}

func TestRedisPinger_PingOK(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	require.NotEmpty(t, addr, "REDIS_ADDR vazio: rode via `make test`")
	client := database.ConnectRedis(addr)
	t.Cleanup(func() { client.Close() })

	assert.NoError(t, database.RedisPinger{Client: client}.Ping(ctx(t)))
}

func TestRedisPinger_ServidorForaDoArFalha(t *testing.T) {
	client := database.ConnectRedis("127.0.0.1:1")
	t.Cleanup(func() { client.Close() })

	assert.Error(t, database.RedisPinger{Client: client}.Ping(ctx(t)))
}

// silentListener aceita conexões TCP e nunca responde.
func silentListener(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			c.Close()
		}
	})
	return ln.Addr().String()
}

func TestRedisPinger_RespeitaTimeoutDoContexto(t *testing.T) {
	client := database.ConnectRedis(silentListener(t))
	t.Cleanup(func() { client.Close() })
	c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	start := time.Now()
	err := database.RedisPinger{Client: client}.Ping(c)
	elapsed := time.Since(start)

	assert.Error(t, err)
	assert.Less(t, elapsed, 2500*time.Millisecond, "ping demorou %s", elapsed)
}

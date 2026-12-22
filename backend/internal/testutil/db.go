package testutil

import (
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	poolOnce sync.Once
	pool     *gorm.DB
	poolErr  error
)

// Pool devolve a conexão sem transação, para testes com servidor de verdade (gravação em paralelo).
// O teste precisa apagar o que criar.
func Pool(t *testing.T) *gorm.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, url, "TEST_DATABASE_URL vazio: rode via `make test`")

	poolOnce.Do(func() {
		pool, poolErr = gorm.Open(postgres.Open(url), &gorm.Config{})
	})
	require.NoError(t, poolErr)
	return pool
}

// DB devolve uma transação no banco de teste que sofre rollback no fim do teste.
// O pool de conexões é aberto uma vez e compartilhado entre os testes.
func DB(t *testing.T) *gorm.DB {
	t.Helper()
	tx := Pool(t).Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { tx.Rollback() })
	return tx
}

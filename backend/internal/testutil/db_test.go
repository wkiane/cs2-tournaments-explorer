package testutil_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

func TestDB_FazRollbackNoFimDoTeste(t *testing.T) {
	t.Run("cria tabela", func(t *testing.T) {
		tx := testutil.DB(t)
		require.NoError(t, tx.Exec("CREATE TABLE testutil_probe (id int)").Error)
		assert.True(t, tx.Migrator().HasTable("testutil_probe"))
	})

	tx := testutil.DB(t)
	assert.False(t, tx.Migrator().HasTable("testutil_probe"), "a tabela deveria ter sumido no rollback")
}

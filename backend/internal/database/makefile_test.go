package database_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Erros de URL do Go citam a própria URL; o Makefile não pode mostrar a senha.
func TestMakeMigrate_ErroNaoMostraSenha(t *testing.T) {
	for name, url := range map[string]string{
		"conexão recusada": "postgres://u:S3nhaFalsa@127.0.0.1:1/x?sslmode=disable",
		"porta inválida":   "postgres://u:S3nhaFalsa@127.0.0.1:porta/x",
		"# na senha":       "postgres://u:S3nha#Falsa@127.0.0.1:1/x",
	} {
		for target, env := range map[string]string{"migrate-up": "DATABASE_URL", "migrate-test": "TEST_DATABASE_URL"} {
			t.Run(target+" "+name, func(t *testing.T) {
				out, err := exec.Command("make", "-C", "../..", target, env+"="+url).CombinedOutput()

				assert.Error(t, err, "o make deve falhar")
				assert.Contains(t, string(out), "error:")
				assert.NotContains(t, string(out), "S3nha")
			})
		}
	}
}

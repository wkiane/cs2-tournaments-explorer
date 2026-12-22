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
		"aspas na senha":   `postgres://u:S3nha"Falsa@127.0.0.1:1/x`,
		"crase na senha":   "postgres://u:S3nha`Falsa@127.0.0.1:1/x",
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

// make -n imprime a receita: a URL tem de vir do ambiente, não colada no texto.
func TestMakeMigrate_SimulacaoNaoMostraSenha(t *testing.T) {
	for target, env := range map[string]string{"migrate-up": "DATABASE_URL", "migrate-test": "TEST_DATABASE_URL"} {
		t.Run(target, func(t *testing.T) {
			out, err := exec.Command("make", "-n", "-C", "../..", target, env+"=postgres://u:S3nhaFalsa@127.0.0.1:1/x").CombinedOutput()

			assert.NoError(t, err)
			assert.Contains(t, string(out), "$"+env)
			assert.NotContains(t, string(out), "S3nha")
		})
	}
}

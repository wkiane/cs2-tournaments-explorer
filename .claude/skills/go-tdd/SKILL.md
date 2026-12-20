---
name: go-tdd
description: Ciclo TDD do backend Go + Fiber + GORM deste projeto, com modelos de teste para models (transação com rollback) e controllers (app.Test). Use ANTES de escrever qualquer model, controller ou regra de negócio em backend/.
---

# TDD no backend

Ordem obrigatória por funcionalidade. Um commit por fase.

## 1. Red: teste primeiro

1. Escreva o teste em `<pacote>/<arquivo>_test.go`.
2. Rode `make test` e confirme que **falha pelo motivo certo** (função não existe, ou retorno errado). Erro de setup não conta.
3. Commit: `backend: teste <feature>`

## 2. Green: mínimo para passar

1. Implemente o mínimo.
2. `make test` passando.
3. Commit: `backend: <feature>`

## 3. Refactor

Limpe com os testes verdes. Se mudou algo, commit: `backend: refatora <feature>`.

---

## Infra de teste (crie uma vez se não existir)

`internal/testutil/db.go`:

```go
package testutil

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB devolve uma transação no banco de teste que sofre rollback no fim do teste.
func DB(t *testing.T) *gorm.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	require.NotEmpty(t, url, "TEST_DATABASE_URL vazio: rode via `make test`")
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{})
	require.NoError(t, err)
	tx := db.Begin()
	t.Cleanup(func() { tx.Rollback() })
	return tx
}
```

`Makefile` em `backend/` (carrega o `.env` e aplica migrations no banco de teste):

```make
include .env
export

MIGRATE = go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

test:
	$(MIGRATE) -path migrations -database "$(TEST_DATABASE_URL)" up
	go test ./... -count=1

migrate-up:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" up

run:
	go run ./cmd/api
```

---

## Modelo: teste de model

Models são funções que recebem `*gorm.DB`. Assim o teste injeta a transação.

```go
package models_test

func TestCreateUser(t *testing.T) {
	db := testutil.DB(t)

	u := &models.User{Name: "Ana", Email: "ana@example.com"}
	err := models.CreateUser(db, u)

	require.NoError(t, err)
	assert.NotZero(t, u.ID)
}

func TestCreateUser_EmailDuplicado(t *testing.T) {
	db := testutil.DB(t)
	require.NoError(t, models.CreateUser(db, &models.User{Name: "Ana", Email: "ana@example.com"}))

	err := models.CreateUser(db, &models.User{Name: "Outra", Email: "ana@example.com"})

	assert.ErrorIs(t, err, models.ErrEmailTaken)
}
```

Cubra em todo método público: caminho feliz, not found, violação de regra (duplicado, inválido).

## Modelo: teste de controller

Controller é uma struct com dependências. Fiber v3: handler é `func(c fiber.Ctx) error`.

```go
package controllers_test

func TestUserController_Create(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"válido", `{"name":"Ana","email":"ana@example.com"}`, http.StatusCreated},
		{"email faltando", `{"name":"Ana"}`, http.StatusUnprocessableEntity},
		{"json quebrado", `{`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := testutil.DB(t)
			app := fiber.New()
			ctrl := &controllers.UserController{DB: db}
			app.Post("/api/users", ctrl.Create)

			req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)

			require.NoError(t, err)
			assert.Equal(t, tt.status, resp.StatusCode)
		})
	}
}
```

Em toda rota, cubra: sucesso, input inválido, not found (quando há ID) e o formato de erro do contrato:
`{ "error": { "code": "...", "message": "..." } }`

## Regras

- Testes de model e controller usam o banco real de teste (`TEST_DATABASE_URL`), nunca mock de banco.
- Nada de `t.Skip` para fazer passar.
- Teste nomeado pelo comportamento: `TestCreateUser_EmailDuplicado`, não `TestCreateUser2`.

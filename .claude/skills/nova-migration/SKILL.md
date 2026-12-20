---
name: nova-migration
description: Cria migration SQL com golang-migrate no backend deste projeto (up e down em par) e aplica nos bancos de dev e teste. Use sempre que precisar criar ou alterar tabela, coluna, índice ou constraint.
---

# Nova migration

## Passos

1. Crie o par de arquivos dentro de `backend/`:
   ```bash
   go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest \
     create -ext sql -dir migrations -seq <nome_em_snake_case>
   ```
   Gera `migrations/00000N_<nome>.up.sql` e `.down.sql`.
2. Escreva o `up`. Escreva o `down` que desfaz exatamente o `up`.
3. Teste ida e volta no banco de teste:
   ```bash
   set -a; source .env; set +a
   M='go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest -path migrations'
   $M -database "$TEST_DATABASE_URL" up
   $M -database "$TEST_DATABASE_URL" down 1
   $M -database "$TEST_DATABASE_URL" up
   ```
4. Aplique no banco de dev: `make migrate-up`.

## Regras

- Nunca edite uma migration que já foi para o `main`. Crie uma nova.
- Nomes: `create_users`, `add_phone_to_users`, `add_index_users_email`.
- Toda tabela: `id BIGSERIAL PRIMARY KEY`, `created_at TIMESTAMPTZ NOT NULL DEFAULT now()`, `updated_at TIMESTAMPTZ NOT NULL DEFAULT now()`.
- Foreign key sempre com índice e com `ON DELETE` explícito.
- Coluna `NOT NULL` nova em tabela existente: inclua `DEFAULT` ou faça em duas migrations.
- O schema vem só das migrations. Não use `AutoMigrate` do GORM.

## Bancos

- Dev: banco com o nome da pasta raiz do repositório (ex: `claude_tempplate`).
- Teste: mesmo nome + `_test`.
- Ambos no container Postgres `6bb186599caa`. URLs em `backend/.env`.

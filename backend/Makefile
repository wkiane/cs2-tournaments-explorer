-include .env
export

MIGRATE = go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
# golang-migrate falha com a pasta vazia; só roda se houver migrations.
HAS_MIGRATIONS = $(wildcard migrations/*.up.sql)

.PHONY: eval import-event run test vet migrate-up migrate-test

run:
	go run ./cmd/api

test: migrate-test
	# -p 1: os pacotes dividem o hltv_rag_test e usam LOCK TABLE; em paralelo dão deadlock
	go test -p 1 ./... -count=1

vet:
	go vet ./...

migrate-test:
ifneq ($(HAS_MIGRATIONS),)
	$(MIGRATE) -path migrations -database "$(TEST_DATABASE_URL)" up
endif

migrate-up:
ifneq ($(HAS_MIGRATIONS),)
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" up
endif

# Importa eventos da Cito: make import-event EVENT=slug1,slug2 [REFRESH=1]
import-event:
	go run ./cmd/import-event "$(EVENT)"

# Mede as respostas do chat com o LLM real (gasta cota): make eval [MODEL=a,b] [CASE=id]
eval:
	go run ./cmd/eval -model "$(MODEL)" -case "$(CASE)"

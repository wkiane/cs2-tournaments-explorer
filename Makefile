SHELL := /bin/bash

.PHONY: setup dev services install test

## make setup: primeira vez. Cria o backend/.env (sem sobrescrever), sobe os bancos e aplica as migrations.
setup:
	@[ -f backend/.env ] || cp backend/.env.example backend/.env
	@$(MAKE) --no-print-directory services install
	@cd backend && $(MAKE) --no-print-directory migrate-up
	@echo "Pronto. Se quiser dados e chat, coloque as chaves no backend/.env (passo 3 do README). Depois rode: make dev"

## make dev: sobe Postgres/Redis, API (:3000) e frontend (:5173). Ctrl+C para tudo.
dev: services install
	@for p in 3000 5173; do \
	  if ss -ltn "sport = :$$p" | grep -q LISTEN; then \
	    echo "Porta $$p já está em uso. Pare o processo antigo (ex: ss -ltnp | grep :$$p) e rode de novo."; exit 1; \
	  fi; \
	done
	@echo "API: http://localhost:3000/api/health | Front: http://localhost:5173 | Ctrl+C para parar"
	@trap 'trap - INT TERM EXIT; kill 0 2>/dev/null' INT TERM EXIT; \
	( cd backend && $(MAKE) --no-print-directory run ) & \
	( cd frontend && npm run dev ) & \
	wait -n

## make services: sobe Postgres (:5433) e Redis (:6380) do docker-compose.yml e espera ficarem prontos
services:
	@docker compose up -d --wait

## make install: instala dependências do frontend se faltarem
install:
	@[ -d frontend/node_modules ] || ( cd frontend && npm install )

## make test: testes do backend e do frontend
test: services install
	cd backend && $(MAKE) --no-print-directory test
	cd frontend && npm test

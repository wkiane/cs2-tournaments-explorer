# hltv-rag

Base de um projeto web: API em Go + Fiber (MVC) e interface em React + TypeScript + Tailwind. Hoje existe `GET /api/health`, rotas de dados de CS2 e telas de classificação, partidas e equipe.

## Estrutura

- `backend/`: API (`cmd/api`, `internal/{config,database,controllers,middleware,routes,models,jobs,testutil}`, `migrations/`).
- `frontend/`: Vite + React + TS + Tailwind.
- `docs/api-contract.md`: contrato da API entre os dois lados.

## Pré-requisitos

- Go, Node.js com npm e Docker.
- Postgres rodando no container `6bb186599caa` (porta 5432). Bancos: `hltv_rag` (dev) e `hltv_rag_test` (testes).
- Redis rodando no container `ad6df7a21933` (porta 6379).

## Como subir

1. Crie o `backend/.env` só se ele ainda não existir (`-n` não sobrescreve):

   ```bash
   cp -n backend/.env.example backend/.env
   ```

   Na primeira vez, troque `SENHA` pela senha real do Postgres em `DATABASE_URL` e em `TEST_DATABASE_URL`. Para ver a senha:

   ```bash
   docker exec 6bb186599caa printenv POSTGRES_PASSWORD
   ```

   Nunca rode `cp` sem `-n` com o `.env` já preenchido: ele volta para a senha `SENHA` e a API passa a reportar banco fora do ar.

   | Variável | Para quê |
   |---|---|
   | `APP_PORT` | porta da API (3000) |
   | `DATABASE_URL` | banco de dev |
   | `TEST_DATABASE_URL` | banco de testes |
   | `REDIS_ADDR` | endereço do Redis |
   | `REDIS_PREFIX` | prefixo de chaves e filas |
   | `CORS_ORIGINS` | opcional; lista separada por vírgula; padrão `http://localhost:5173`; `*` é recusado |

2. Na raiz, suba tudo de uma vez:

   ```bash
   make dev
   ```

   O comando liga os containers Postgres e Redis, instala as dependências do frontend se faltarem e sobe a API (http://localhost:3000) e o frontend (http://localhost:5173) juntos. Ctrl+C para os dois; se um cair, o outro também para. Se a porta 3000 ou 5173 já estiver em uso, ele avisa e não sobe.

   Alternativa, em dois terminais:

   ```bash
   docker start 6bb186599caa ad6df7a21933   # ou: make services
   cd backend && make run                   # API
   cd frontend && npm install && npm run dev  # frontend
   ```

   A API sobe mesmo com o Postgres fora do ar; nesse caso `/api/health` responde 503. Para apontar o frontend para outra API, copie `frontend/.env.example` para `frontend/.env` e ajuste `VITE_API_URL` (padrão `http://localhost:3000/api`).

3. Confira:

   ```bash
   curl -i http://localhost:3000/api/health
   ```

   Esperado: `200` com `{"status":"ok","checks":{"database":"ok","redis":"ok"}}`. Se Postgres ou Redis cair, vem `503` com `"status":"degraded"` (cada check tem timeout de 2s). A tela `/status` mostra: ok, degradada (com a dependência que caiu) ou fora do ar.

## Problemas comuns

- `/api/health` com `database: down` e o Postgres no ar: a senha no `backend/.env` está errada (provavelmente ainda `SENHA`). Teste com `cd backend && set -a && . ./.env && set +a && psql "$DATABASE_URL" -c 'select 1'`.
- "Porta já em uso" no `make dev`: pare o processo antigo. Descubra qual é com `ss -ltnp | grep :5173` (ou `:3000`).

## Importar dados de CS2 (Cito API)

Pré-requisito:

- `CITO_API_KEY` em `backend/.env` (chave grátis em https://citoapi.com/signup).
- Opcional: `CITO_MAX_CALLS` (padrão 20), limite de chamadas por execução.

Comandos, dentro de `backend/`:

```bash
make migrate-up
make import-event EVENT=pgl-major-singapore-2026,pgl-major-singapore-2026-stage-1,pgl-major-singapore-2026-stage-2
```

Custo:

- 2 chamadas por evento. Plano Free: 500 chamadas/mês, ~10/min.
- Respostas ficam em cache na tabela `api_raw`. Rodar de novo custa 0.
- `REFRESH=1` ignora o cache e busca de novo (gasta chamadas).

Tabelas:

- `events`: eventos.
- `teams`: equipes.
- `event_teams`: seed, colocação e prêmio por evento.
- `matches`: partidas.
- `match_maps`: placar em rounds e quem escolheu o mapa.
- `api_raw`: cache das respostas da API.

Já importado: PGL Major Singapore 2026 completo (3 eventos, 32 equipes, 107 partidas, 208 mapas).

## Consultar dados de CS2

Com a API no ar (`make dev`, base `http://localhost:3000/api`). Estas rotas leem só o banco; não chamam a Cito.

- `GET /events/:slug/standings`: classificação por faixa de colocação.
  Ex: http://localhost:3000/api/events/pgl-major-singapore-2026/standings
- `GET /matches?event=&team=&page=&perPage=`: histórico, mais recente primeiro, com mapas, placar e vencedor.
  Paginação: `page` (padrão 1) e `perPage` (1 a 100, padrão 20). A resposta traz `total`, `page`, `perPage` e `totalPages`.
  Ex: http://localhost:3000/api/matches?team=furia&page=1&perPage=20
- `GET /events`: eventos importados.
  Ex: http://localhost:3000/api/events
- `GET /teams/:slug`: equipe, vitórias/derrotas, colocações e partidas.
  Ex: http://localhost:3000/api/teams/furia

Campos de cada resposta: [docs/api-contract.md](docs/api-contract.md), seção CS2.

## Telas

Com `make dev` no ar, abra no navegador (http://localhost:5173):

- http://localhost:5173/ : classificação, com seletor de evento.
- http://localhost:5173/matches : partidas, com filtro por evento e 10/20/50 por página.
- http://localhost:5173/teams/furia : equipe, com V-D, colocações e partidas.
- http://localhost:5173/status : status da API (antiga tela `/`).

## Como testar

Na raiz, backend e frontend juntos:

```bash
make test
```

Separados:

Backend (em `backend/`):

```bash
make test         # aplica migrations no banco de teste (se houver) e roda go test
make vet
make migrate-up   # aplica migrations no banco de dev
```

Frontend (em `frontend/`):

```bash
npm test
npm run lint
npm run typecheck
npm run build
```

## Agentes e skills

Os agentes e as skills ficam em `.claude/`. Frontend e backend usam a skill `ponytail` (menor mudança completa) em `.claude/skills/`, e a revisão usa `ponytail-review`.

## Contrato da API

Formato de respostas, erros e endpoints: [docs/api-contract.md](docs/api-contract.md).

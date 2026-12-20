# claude_tempplate

Base de um projeto web: API em Go + Fiber (MVC) e interface em React + TypeScript + Tailwind. Hoje existe um endpoint, `GET /api/health`, e uma tela `/` que mostra o status da API.

## Estrutura

- `backend/`: API (`cmd/api`, `internal/{config,database,controllers,middleware,routes,models,jobs,testutil}`, `migrations/`).
- `frontend/`: Vite + React + TS + Tailwind.
- `docs/api-contract.md`: contrato da API entre os dois lados.

## Pré-requisitos

- Go, Node.js com npm e Docker.
- Postgres rodando no container `6bb186599caa` (porta 5432). Bancos: `claude_tempplate` (dev) e `claude_tempplate_test` (testes).
- Redis rodando no container `ad6df7a21933` (porta 6379).

## Como subir

1. Suba os containers (se já estiverem rodando, o comando não faz nada):

   ```bash
   docker start 6bb186599caa ad6df7a21933
   ```

2. Crie o `.env` do backend e troque `SENHA` pela senha do Postgres:

   ```bash
   cp backend/.env.example backend/.env
   ```

   | Variável | Para quê |
   |---|---|
   | `APP_PORT` | porta da API (3000) |
   | `DATABASE_URL` | banco de dev |
   | `TEST_DATABASE_URL` | banco de testes |
   | `REDIS_ADDR` | endereço do Redis |
   | `REDIS_PREFIX` | prefixo de chaves e filas |
   | `CORS_ORIGINS` | opcional; lista separada por vírgula; padrão `http://localhost:5173`; `*` é recusado |

3. Rode o backend (API em http://localhost:3000):

   ```bash
   cd backend
   make run
   ```

   A API sobe mesmo com o Postgres fora do ar; nesse caso `/api/health` responde 503.

4. Em outro terminal, rode o frontend (http://localhost:5173):

   ```bash
   cd frontend
   npm install
   npm run dev
   ```

   Para apontar para outra API, copie `frontend/.env.example` para `frontend/.env` e ajuste `VITE_API_URL` (padrão `http://localhost:3000/api`).

5. Confira:

   ```bash
   curl -i http://localhost:3000/api/health
   ```

   Esperado: `200` com `{"status":"ok","checks":{"database":"ok","redis":"ok"}}`. Se Postgres ou Redis cair, vem `503` com `"status":"degraded"` (cada check tem timeout de 2s). A tela `/` mostra: ok, degradada (com a dependência que caiu) ou fora do ar.

## Como testar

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

## Contrato da API

Formato de respostas, erros e endpoints: [docs/api-contract.md](docs/api-contract.md).

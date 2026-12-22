# cs2-tournaments-explorer

Explora resultados de torneios de CS2: classificação, partidas e equipes. Tem um chat com IA que responde em português, consultando o Postgres por ferramentas.

## O que tem de interessante

- **Agente com tool calling.** O modelo consulta 4 ferramentas só de leitura no Postgres, em até 5 rodadas.
- **Respostas em streaming (SSE).** Você vê as ferramentas sendo consultadas e o texto chegando aos poucos.
- **Eval com 22 perguntas.** 18/22 com `glm-5.3-flash`, em uma execução. [Detalhes](docs/eval.md).
- **Tokens por conversa.** Cada conversa mostra quanto gastou no modelo.
- **Rate limit atômico no Redis.** Um script Lua conta as três janelas de uma vez. Se o Redis cair, o chat bloqueia (fail-closed).
- **Testes no backend e no frontend.** O backend segue TDD. Frontend com Vitest.

Stack: Go 1.27 com Fiber v3 e GORM, Postgres, Redis, React, TypeScript, Tailwind e Vite.

## Como rodar na sua máquina

### Pré-requisitos

- Git.
- Docker com Compose (`docker compose version` deve funcionar).
- Go 1.27 ou mais novo. O projeto pede 1.27.5, que o Go baixa sozinho na primeira vez.
- Node.js 20.19 ou mais novo, ou 22.12 ou mais novo, com npm. A exigência vem do Vite (`frontend/package-lock.json`).
- `make`.
- `curl` e `jq`, só para os exemplos dos guias.

Testado no Linux. No macOS, `make dev` pode falhar, porque usa `ss` e `wait -n`. Use a alternativa de dois terminais, abaixo.

### Passo a passo

```bash
git clone https://github.com/wkiane/cs2-tournaments-explorer.git
cd cs2-tournaments-explorer
make setup
make dev
```

- `make setup` (só na primeira vez): cria `backend/.env`, sobe Postgres e Redis no Docker, instala as dependências do frontend e cria as tabelas.
- `make dev`: sobe a API e o frontend. `Ctrl+C` para os dois.
- Abra http://localhost:5173.

Alternativa sem `make dev` (depois do `make setup`). Use dois terminais, e rode os comandos a partir da raiz do projeto.

Terminal 1, banco e API:

```bash
make services
make -C backend run
```

Terminal 2, frontend:

```bash
npm --prefix frontend install
npm --prefix frontend run dev
```

### Confira se a API está no ar

```bash
curl -i http://localhost:3000/api/health
```

Esperado: `200` com `{"status":"ok","checks":{"database":"ok","redis":"ok"}}`. Se Postgres ou Redis estiverem fora, vem `503` com `"status":"degraded"`.

### Para parar

- `Ctrl+C` no terminal do `make dev` (ou nos dois terminais da alternativa).
- Para desligar os bancos: `docker compose down`. Os dados ficam guardados.
- `docker compose down -v` apaga os dados do Postgres e do Redis.

### Carregar os dados

Sem dados importados, as telas ficam vazias. Preencha `CITO_API_KEY` em `backend/.env` e rode, a partir da raiz:

```bash
make -C backend import-event EVENT=pgl-major-singapore-2026,pgl-major-singapore-2026-stage-1,pgl-major-singapore-2026-stage-2
```

A chave da Cito é grátis e sai em https://citoapi.com/signup.

São 2 chamadas por evento (6 no total). Rodar de novo usa o cache e não gasta chamadas. Detalhes em [configuração](docs/configuracao.md#importação-de-dados-cito-api).

### Ligar o chat

Preencha `OPENCODE_API_KEY` em `backend/.env` e reinicie a API (`Ctrl+C` e `make dev` de novo). Sem a chave, o resto funciona e o chat responde `503`.

A chave é do OpenCode, o serviço que fornece o LLM: https://opencode.ai. O uso pode ser cobrado pelo OpenCode.

| Falta | Funciona | Não funciona |
|---|---|---|
| `CITO_API_KEY` | telas, rotas e chat, com os dados que já estão no banco | `make import-event` (para com `CITO_API_KEY obrigatória`) |
| `OPENCODE_API_KEY` | telas e rotas de consulta | enviar perguntas no chat (`503`) |
| dados importados | API e chat sobem | telas vazias |

### Problemas comuns

- **Porta em uso.** As portas são 3000 (API), 5173 (frontend), 5433 (Postgres) e 6380 (Redis). `make dev` checa só 3000 e 5173. Para ver quem usa uma porta: `ss -ltnp | grep -E ':(3000|5173|5433|6380) '`. Feche esse programa.
- **Docker desligado.** Se aparecer "Cannot connect to the Docker daemon", abra o Docker e rode `make services` de novo.
- **Banco fora do ar.** `/api/health` mostra `"database":"down"`. Confira com `docker compose ps` e suba com `make services`. Confira também `DATABASE_URL` no `backend/.env` (compare com o `backend/.env.example`). A API sobe mesmo sem o banco; só `/api/health` responde `503`.
- **Front ou banco quebrado depois de puxar mudanças.** O `make dev` só instala dependências se `frontend/node_modules` não existir. Rode `npm --prefix frontend install`. Se houver migration nova, rode `make -C backend migrate-up`.

## Testes

Na raiz, backend e frontend juntos. Precisa do Docker instalado e ligado. Na primeira vez, precisa de internet, porque o Go baixa o migrate e as dependências.

```bash
make test
```

`make test` não chama o LLM e não gasta cota. Para rodar cada parte:

```bash
make -C backend test       # migrations no banco de teste e go test -p 1 ./...
make -C backend vet
npm --prefix frontend test
npm --prefix frontend run lint
npm --prefix frontend run typecheck
npm --prefix frontend run build
```

## Estrutura

- `backend/`: API em Go (`cmd/`, `internal/`, `migrations/`).
- `frontend/`: interface em React, com Vite.
- `docs/`: guias e contrato da API.
- `docker-compose.yml`: Postgres e Redis para desenvolvimento.

## Documentação

- [Configuração](docs/configuracao.md): variáveis, importação, rotas de consulta e telas.
- [Chat com IA](docs/chat.md): streaming, tokens, rate limit e problemas comuns.
- [Eval do chat](docs/eval.md): como medir o chat e o resultado atual.
- [Contrato da API](docs/api-contract.md): formato das respostas, erros e endpoints.
- [Melhorias e pendências](docs/melhorias.md): o que falta, inclusive antes de um deploy.

## Aviso de uso local

A API não tem login. Por isso ela só escuta em `127.0.0.1` (`APP_HOST`), e quem acessa a API vê todas as conversas. Não coloque o app na internet antes das pendências da seção "Antes do deploy" em [docs/melhorias.md](docs/melhorias.md).

## Desenvolvimento com agentes

Os agentes e as skills que ajudaram a construir o projeto ficam em `.claude/`: papéis, regras e roteiros de tarefa.

## Licença

MIT. Veja [LICENSE](LICENSE). Os dados de CS2 vêm da Cito API e não estão no repositório.

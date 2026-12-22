# Configuração

Guia de referência: execução, variáveis do `backend/.env`, importação de dados, rotas de consulta e telas. Para subir o projeto, siga o [README](../README.md#como-rodar).

## Execução

O projeto foi testado no Linux. Os exemplos com `curl` e `jq` dos guias precisam desses dois programas instalados.

O projeto pede Go 1.27.5. Se o seu Go 1.27 for anterior, ele baixa essa versão sozinho na primeira vez.

### Rodar em dois terminais

Alternativa ao `make dev`, depois do `make setup`. No macOS, `make dev` pode falhar, porque usa `ss` e `wait -n`. Rode tudo a partir da raiz do projeto.

Terminal 1, bancos e API:

```bash
make services
make -C backend run
```

Terminal 2, frontend:

```bash
npm --prefix frontend install
npm --prefix frontend run dev
```

Para parar, `Ctrl+C` nos dois terminais.

### Conferir se a API está no ar

```bash
curl -i http://localhost:3000/api/health
```

Esperado: `200` com `{"status":"ok","checks":{"database":"ok","redis":"ok"}}`. Se Postgres ou Redis estiverem fora, vem `503` com `"status":"degraded"`.

A API sobe mesmo sem o banco. Se aparecer `"database":"down"`:

1. Veja os containers com `docker compose ps`.
2. Suba os bancos com `make services`.
3. Compare a `DATABASE_URL` do `backend/.env` com a do `backend/.env.example`.

### Desligar os bancos

`Ctrl+C` para a API e o frontend, mas os bancos continuam ligados no Docker. Para desligar, na raiz:

```bash
docker compose down
```

Os dados ficam guardados. Já `docker compose down -v` apaga os dados do Postgres e do Redis. Depois do `-v`, rode `make setup` para criar as tabelas de novo e refaça a importação.

### Portas

| Porta | Quem usa |
|---|---|
| 3000 | API |
| 5173 | frontend |
| 5433 | Postgres |
| 6380 | Redis |

`make dev` checa só 3000 e 5173. Para ver quem usa cada uma:

```bash
ss -ltnp | grep -E ':(3000|5173|5433|6380) '
```

### Depois de atualizar o projeto

`make dev` só instala dependências do frontend se `frontend/node_modules` não existir, e não aplica migrations. Depois de um `git pull`, rode na raiz:

```bash
npm --prefix frontend install
make -C backend migrate-up
```

## Variáveis do backend

O arquivo `backend/.env` nasce de `backend/.env.example` (o `make setup` cria). Ele fica fora do git.

| Variável | Padrão | Para quê |
|---|---|---|
| `APP_HOST` | `127.0.0.1` | endereço da API. `127.0.0.1` só aceita conexão da própria máquina. `0.0.0.0` abre para a rede, mas a API não tem login: não faça isso sem proteção |
| `APP_PORT` | `3000` | porta da API |
| `DATABASE_URL` | no `.env.example` | banco de dev (`hltv_rag`) |
| `TEST_DATABASE_URL` | no `.env.example` | banco de testes (`hltv_rag_test`), usado por `make test` |
| `REDIS_ADDR` | `127.0.0.1:6380` no `.env.example` | endereço do Redis. Obrigatória |
| `REDIS_PREFIX` | `hltv_rag` | prefixo das chaves do Redis. Separa as chaves deste projeto |
| `CORS_ORIGINS` | `http://localhost:5173` | origens do frontend, separadas por vírgula. `*` é recusado |
| `CITO_API_KEY` | vazia | chave da Cito API, usada só por `make import-event` |
| `CITO_MAX_CALLS` | `20` | máximo de chamadas à Cito por execução |
| `OPENCODE_API_KEY` | vazia | chave do LLM do chat. Sem ela, o envio de perguntas responde `503` |
| `OPENCODE_BASE_URL` | `https://opencode.ai/inference/go/openai/v1` | API do LLM (compatível com OpenAI) |
| `LLM_MODEL` | `glm-5.3-flash` | modelo usado pelo chat e pelo eval |
| `CHAT_LIMIT_PER_MINUTE` | `10` | perguntas por IP por minuto |
| `CHAT_LIMIT_PER_DAY` | `200` | perguntas por IP por dia (UTC) |
| `CHAT_LIMIT_GLOBAL_PER_DAY` | `1000` | perguntas de todos os IPs por dia (UTC) |

Os três limites precisam ser inteiros maiores que zero. Valor inválido ou `0` impede a API de subir, com a mensagem `config: CHAT_LIMIT_... deve ser um inteiro > 0`.

Na `DATABASE_URL`, se a senha tiver `$` ou `#`, escreva-os como `%24` e `%23`.

Regras de `APP_HOST`: aceita IPv4 ou nome de host. IPv6 não.

Mudou o `.env`? Reinicie a API (`Ctrl+C` e `make dev` de novo, ou `make run` em `backend/`).

### Frontend

Arquivo `frontend/.env`, criado a partir de `frontend/.env.example`. Só é preciso se a API estiver em outro endereço.

| Variável | Padrão | Para quê |
|---|---|---|
| `VITE_API_URL` | `http://localhost:3000/api` | base das chamadas do frontend à API |

## Importação de dados (Cito API)

Sem dados importados, as telas ficam vazias. Sem a chave, a importação para com `CITO_API_KEY obrigatória`, mas as telas, as rotas e o chat funcionam com os dados que já estão no banco.

Pré-requisito: `CITO_API_KEY` preenchida em `backend/.env`. Chave em https://citoapi.com/signup.

Dentro de `backend/`:

```bash
make import-event EVENT=pgl-major-singapore-2026,pgl-major-singapore-2026-stage-1,pgl-major-singapore-2026-stage-2
```

`EVENT` aceita um ou mais slugs, separados por vírgula.

Custo e cache:

- São 2 chamadas por evento: partidas e participantes. Os 3 eventos acima somam 6 chamadas.
- Limites do plano Free da Cito, como anotados no projeto: 500 chamadas por mês e cerca de 10 por minuto. Confira no site da Cito, porque o plano pode mudar. O importador espera 6 s entre chamadas.
- As respostas ficam em cache na tabela `api_raw`. Rodar de novo com o cache cheio não gasta chamadas.
- `REFRESH=1` ignora o cache e busca de novo (gasta chamadas): `make import-event REFRESH=1 EVENT=...`.
- `CITO_MAX_CALLS` limita as chamadas por execução. Se o limite for atingido, a importação para com erro.
- O importador não pagina. Se a Cito responder com `hasNext`, a importação para com erro.

Tabelas que a importação preenche:

| Tabela | Conteúdo |
|---|---|
| `events` | eventos |
| `teams` | equipes |
| `event_teams` | seed, colocação e prêmio por evento |
| `matches` | partidas |
| `match_maps` | placar em rounds e quem escolheu o mapa |
| `api_raw` | cache das respostas da Cito |

As migrations (`make migrate-up` em `backend/`, também feito pelo `make setup`) criam essas tabelas e as tabelas do chat (`conversations` e `chat_messages`).

Referência de uma importação anterior, não reconferida nesta revisão: PGL Major Singapore 2026, com 3 eventos, 32 equipes, 107 partidas e 208 mapas.

## Rotas de consulta (CS2)

Estas rotas leem só o banco. Nenhuma chama a Cito. Com a API no ar, a base é `http://localhost:3000/api`.

- `GET /events`: eventos importados.
  - Ex.: http://localhost:3000/api/events
- `GET /events/:slug/standings`: classificação por faixa de colocação.
  - Ex.: http://localhost:3000/api/events/pgl-major-singapore-2026/standings
- `GET /matches?event=&team=&page=&perPage=`: histórico, mais recente primeiro, com mapas, placar e vencedor.
  - `page` (padrão 1) e `perPage` (1 a 100, padrão 20). Valor fora da faixa responde `422`.
  - A resposta traz `total`, `page`, `perPage` e `totalPages`.
  - Ex.: http://localhost:3000/api/matches?team=furia&page=1&perPage=20
- `GET /teams/:slug`: equipe, vitórias e derrotas, colocações e partidas.
  - Ex.: http://localhost:3000/api/teams/furia

Formato de cada resposta: [contrato da API](api-contract.md), seção CS2.

Outras rotas: `GET /api/health` (veja [Conferir se a API está no ar](#conferir-se-a-api-está-no-ar)) e as rotas do chat, em [docs/chat.md](chat.md#endpoints).

## Telas

Com `make dev` no ar, abra no navegador:

| Endereço | O que mostra |
|---|---|
| http://localhost:5173/ | classificação, com seletor de evento |
| http://localhost:5173/events/pgl-major-singapore-2026 | a mesma classificação, direto num evento |
| http://localhost:5173/matches | partidas, com filtro por evento e 10, 20 ou 50 por página |
| http://localhost:5173/teams/furia | equipe, com V-D, colocações e partidas |
| http://localhost:5173/chat | chat com IA e lista de conversas salvas |
| http://localhost:5173/chat/:id | uma conversa salva |
| http://localhost:5173/status | status da API: ok, degradada (com a dependência que caiu) ou fora do ar |

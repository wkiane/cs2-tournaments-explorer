# Configuração

Guia de referência: variáveis do `backend/.env`, importação de dados, rotas de consulta e telas. Para subir o projeto, veja o [README](../README.md).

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

Sem dados importados, as telas ficam vazias.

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

Outras rotas: `GET /api/health` (veja o [README](../README.md#confira-se-a-api-está-no-ar)) e as rotas do chat, em [docs/chat.md](chat.md#endpoints).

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

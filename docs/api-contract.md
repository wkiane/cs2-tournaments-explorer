# Contrato da API

Fonte da verdade entre frontend e backend. Só o líder edita.

Base URL (dev): `http://localhost:3000/api`

## Formato de erro padrão

```json
{ "error": { "code": "STRING_CODE", "message": "texto legível" } }
```

## Endpoints

### GET /health

Verifica se a API está no ar e se as dependências (Postgres e Redis) respondem. Sem autenticação, sem parâmetros.

Request: nenhum corpo.

Respostas:
- `200`: tudo ok
  ```json
  { "status": "ok", "checks": { "database": "ok", "redis": "ok" } }
  ```
- `503`: alguma dependência falhou (o corpo segue o mesmo formato, não o formato de erro padrão)
  ```json
  { "status": "degraded", "checks": { "database": "ok", "redis": "down" } }
  ```

Regras:
- `status`: `"ok"` se todos os checks forem `"ok"`, senão `"degraded"`.
- Cada check é `"ok"` ou `"down"`. Timeout de cada check: 2s.
- Não expõe mensagens de erro internas nem dados de conexão.

---

## CS2 (dados já importados da Cito; nenhuma rota chama a API externa)

### Objetos comuns

`Team` (resumo):
```json
{ "slug": "furia", "name": "FURIA", "tag": "FURIA", "logoUrl": "https://…", "countryCode": "BR" }
```

`Match`:
```json
{
  "id": 12,
  "event": { "slug": "pgl-major-singapore-2026", "name": "PGL Major Singapore 2026" },
  "stage": "Grand final",
  "bestOf": 5,
  "startsAt": "2026-12-13T09:00:00Z",
  "team1": { "...": "Team" },
  "team2": { "...": "Team" },
  "team1Score": 1,
  "team2Score": 3,
  "winner": "furia",
  "maps": [
    { "number": 1, "name": "Dust2", "team1Score": 5, "team2Score": 13, "winner": "furia", "pickedBy": "natus-vincere" }
  ]
}
```
- `winner` e `maps[].winner`: slug da equipe vencedora ou `null`.
- `maps[].pickedBy`: slug de quem escolheu o mapa ou `null` (decider).
- `maps` ordenado por `number`. Só mapas jogados.
- `startsAt`: ISO 8601 UTC ou `null`.

### GET /events

Lista os eventos importados.

Respostas:
- `200`:
  ```json
  { "events": [ { "slug": "pgl-major-singapore-2026", "name": "PGL Major Singapore 2026", "startsAt": "…", "endsAt": "…", "location": "Singapore", "prizePool": 1170000, "currency": "USD" } ] }
  ```

Regras: ordena por `startsAt` desc (nulos por último), desempate por `name`. Sem paginação.

### GET /events/:slug/standings

Classificação final do evento, agrupada por faixa de colocação (equipes empatadas na mesma faixa ficam juntas).

Respostas:
- `200`:
  ```json
  {
    "event": { "slug": "pgl-major-singapore-2026", "name": "PGL Major Singapore 2026", "startsAt": "…", "endsAt": "…", "location": "Singapore", "prizePool": 1170000, "currency": "USD" },
    "standings": [
      { "placement": "1st", "placementFrom": 1, "placementTo": 1, "prize": 500000, "currency": "USD", "teams": [ { "...": "Team" } ] },
      { "placement": "5-8th", "placementFrom": 5, "placementTo": 8, "prize": 45000, "currency": "USD", "teams": [ { "...": "Team" }, { "...": "Team" } ] }
    ]
  }
  ```
- `404` `EVENT_NOT_FOUND`: slug inexistente

Regras: `standings` ordenado por `placementFrom` crescente; dentro da faixa, `teams` por `name`. Equipe sem colocação vai num grupo final com `placement: ""`, `placementFrom: null`, `placementTo: null`.

### GET /matches

Histórico de partidas, da mais recente para a mais antiga.

Query (todos opcionais):
- `event`: slug do evento
- `team`: slug da equipe (partidas em que ela jogou)
- `page`: inteiro ≥ 1, padrão 1
- `perPage`: inteiro 1-100, padrão 20

Respostas:
- `200`: `{ "matches": [ Match ], "total": 107, "page": 1, "perPage": 20, "totalPages": 6 }`
  - `total` = total com os filtros (ignora paginação); `totalPages` = ceil(total / perPage), `0` se `total` = 0
  - `page` além da última: `200` com `matches: []`
- `404` `EVENT_NOT_FOUND` / `TEAM_NOT_FOUND`: filtro com slug inexistente
- `422` `VALIDATION_ERROR`: `page` ou `perPage` inválido

Regras: ordena por `startsAt` desc (nulos por último), desempate por `id` desc.

### GET /teams/:slug

Equipe, colocações por evento e todas as suas partidas.

Respostas:
- `200`:
  ```json
  {
    "team": { "...": "Team" },
    "record": { "wins": 14, "losses": 4 },
    "events": [
      { "slug": "pgl-major-singapore-2026", "name": "PGL Major Singapore 2026", "placement": "1st", "placementFrom": 1, "placementTo": 1, "prize": 500000, "currency": "USD" }
    ],
    "matches": [ Match ]
  }
  ```
- `404` `TEAM_NOT_FOUND`: slug inexistente

Regras: `record` conta séries (partidas), não mapas; partida sem vencedor não conta. `events` ordenado por `startsAt` desc do evento. `matches` na mesma ordem de `GET /matches`, sem paginação (para lista paginada, use `GET /matches?team=:slug`). Jogadores ainda não existem no banco: fora desta versão.

---

## Chat (agente com ferramentas sobre os dados CS2, conversas salvas no Postgres)

O backend chama um LLM (OpenCode, API compatível com OpenAI) que pode consultar ferramentas só de leitura sobre o banco: `list_events`, `get_standings(event)`, `search_matches(event?, team?, stage?, limit?)`, `get_team(team)`. As conversas ficam salvas no servidor. Não há usuários: todas as conversas são visíveis a quem acessa a API (uso local).

### Objetos comuns

`ConversationSummary`:
```json
{ "id": "3f2b8c1e-6a4d-4e1b-9c3a-2b7d1e0f5a91", "title": "Quanto foi a final do major?", "createdAt": "2026-12-21T14:00:00Z", "updatedAt": "2026-12-21T14:02:10Z", "usage": { "inputTokens": 3223, "outputTokens": 134 } }
```
- `id`: UUID gerado pelo servidor.
- `title`: `"Nova conversa"` até a primeira pergunta; depois, a primeira pergunta do usuário cortada em 60 caracteres (com `…` se cortada).
- `updatedAt`: muda a cada mensagem nova.
- `usage`: tokens gastos na conversa, somados desde a criação. Sempre presente, inteiros ≥ 0.
  - `inputTokens`: tudo que foi enviado ao modelo (prompt, histórico e resultados das ferramentas), em todas as chamadas de cada pergunta. `outputTokens`: tudo que o modelo gerou.
  - Inclui perguntas que terminaram em `AI_ERROR`, com os tokens que o provedor chegou a informar.
  - Não conta o que foi gasto antes deste campo existir: conversas antigas começam em `0`.
  - Também não conta chamada cortada por timeout (o provedor não informa os tokens) nem pergunta cuja gravação falhou depois da resposta (`INTERNAL_ERROR`).

`ChatMessage`:
```json
{
  "id": 41,
  "role": "assistant",
  "content": "A final do PGL Major Singapore 2026 terminou FURIA 3x1 Natus Vincere.",
  "toolCalls": [ { "name": "search_matches", "input": { "event": "pgl-major-singapore-2026", "stage": "Grand final" } } ],
  "createdAt": "2026-12-21T14:02:10Z"
}
```
- `role`: `"user"` ou `"assistant"`. `toolCalls`: sempre `[]` em mensagens de `user`; `input` é sempre um objeto.

### GET /conversations

Lista as conversas, da mais recente para a mais antiga.

Respostas:
- `200`: `{ "conversations": [ ConversationSummary ] }`

Regras: ordena por `updatedAt` desc, desempate por `createdAt` desc. No máximo 100 (as mais recentes). Sem paginação.

### POST /conversations

Cria uma conversa vazia. Request: nenhum corpo.

Respostas:
- `201`: `ConversationSummary` com `title: "Nova conversa"`

### GET /conversations/:id

Conversa com todas as mensagens.

Respostas:
- `200`: `{ "conversation": ConversationSummary, "messages": [ ChatMessage ] }` (mensagens por `createdAt` asc, desempate por `id` asc)
- `404` `CONVERSATION_NOT_FOUND`: id inexistente ou não é UUID

### DELETE /conversations/:id

Apaga a conversa e as mensagens.

Respostas:
- `204`: sem corpo
- `404` `CONVERSATION_NOT_FOUND`: id inexistente ou não é UUID

### POST /conversations/:id/messages

Envia uma pergunta. O servidor carrega o histórico salvo, roda o agente, transmite a resposta aos poucos (SSE) e grava a pergunta e a resposta no fim.

Request:
```json
{ "content": "string, obrigatório, 1-2000 caracteres (após trim)" }
```

Respostas:
- `200` `Content-Type: text/event-stream`: a pergunta foi aceita. O resultado, inclusive erro do LLM, vem nos eventos abaixo.
- `404` `CONVERSATION_NOT_FOUND`: id inexistente ou não é UUID
- `422` `VALIDATION_ERROR`: `content` inválido
- `503` `AI_UNAVAILABLE`: chave do LLM não configurada
- `429` `RATE_LIMITED`: limite de perguntas atingido (ver "Rate limit"). Header `Retry-After`: segundos inteiros até liberar (≥ 1). `message` diz qual limite foi atingido, sem expor o IP.
- `503` `RATE_LIMIT_UNAVAILABLE`: o Redis do rate limit não respondeu. A pergunta é bloqueada (fail-closed).

Os erros 4xx/5xx acima vêm antes de o stream começar, em JSON, no formato de erro padrão.

Eventos do stream: cada um é `event: <nome>`, uma linha `data: <JSON>` e uma linha em branco. Ordem: zero ou mais `tool`/`delta`, depois exatamente um `done` ou `error`, e o servidor encerra a conexão.

- `tool`: o agente vai consultar uma ferramenta. O texto recebido em `delta` até aqui era rascunho: o front descarta.
  ```
  event: tool
  data: {"name":"search_matches","input":{"event":"pgl-major-singapore-2026"}}
  ```
- `delta`: pedaço de texto da resposta, para juntar ao anterior.
  ```
  event: delta
  data: {"text":"A final do "}
  ```
- `done`: tudo gravado. É a versão oficial: substitui o que foi montado com `tool` e `delta`.
  ```
  event: done
  data: {"conversation": ConversationSummary, "messages": [ ChatMessage, ChatMessage ]}
  ```
  - `messages`: exatamente as duas mensagens criadas, a do `user` e a do `assistant`, nessa ordem.
  - `conversation`: já com `title`, `updatedAt` e `usage` atualizados.
- `error`: a pergunta falhou e nenhuma mensagem foi gravada. O front descarta o texto parcial. Mesmo formato do erro padrão.
  ```
  event: error
  data: {"error":{"code":"AI_ERROR","message":"o assistente não conseguiu responder"}}
  ```
  - `AI_ERROR`: o LLM falhou, recusou a chave, devolveu resposta vazia, estourou o tempo ou o limite de 5 iterações de ferramentas
  - `CONVERSATION_NOT_FOUND`: a conversa foi apagada durante a resposta
  - `INTERNAL_ERROR`: a resposta chegou, mas não pôde ser gravada

O cliente ignora eventos de nome desconhecido e linhas de comentário (começam com `:`). Conexão encerrada sem `done` nem `error` é falha de rede: a pergunta pode ter sido gravada.

Rate limit:
- Checado antes de qualquer outra coisa (antes de 404, 422 e de chamar o LLM). Toda requisição que passa na checagem conta, mesmo que depois falhe (404, 422 ou evento `error`).
- Três janelas fixas, valores configuráveis no backend:
  - por IP (IPv6 agrupado por /64), por minuto: padrão 10 (janela = minuto UTC atual)
  - por IP, por dia: padrão 200 (janela = dia UTC atual)
  - global, por dia: padrão 1000 (janela = dia UTC atual)
- Ao estourar qualquer uma, responde 429 e não chama o LLM nem grava nada. `Retry-After` = segundos até o fim da janela estourada (se mais de uma, a maior).
- Redis indisponível ou lento (timeout 1s): 503 `RATE_LIMIT_UNAVAILABLE`, nada é chamado nem gravado.
- As outras rotas de `/conversations` não têm limite.

Regras:
- Se o LLM falhar, nem a pergunta nem a resposta são gravadas. No `AI_ERROR`, só o `usage` da conversa é somado (`title` e `updatedAt` não mudam). O front mantém o texto para tentar de novo.
- O LLM recebe as últimas 20 mensagens salvas + a pergunta nova.
- O id da conversa é usado como sessão no LLM (`x-opencode-session`).
- Timeout total da pergunta: 60s, contando o stream. A gravação no fim tem mais 5s próprios.
- O stream sai com `Cache-Control: no-cache` e `X-Accel-Buffering: no`, para proxies não segurarem os eventos.
- Se o cliente desconectar no meio, o servidor termina a pergunta e grava o resultado.
- Mensagens de erro não expõem a chave nem o corpo da resposta do LLM.

`POST /chat` (sem estado) foi removido; use os endpoints acima.

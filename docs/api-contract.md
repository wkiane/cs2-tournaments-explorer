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

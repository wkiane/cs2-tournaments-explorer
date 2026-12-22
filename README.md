# hltv-rag

Base de um projeto web: API em Go + Fiber (MVC) e interface em React + TypeScript + Tailwind. Hoje existe `GET /api/health`, rotas de dados de CS2, telas de classificação, partidas e equipe, e um chat com IA sobre esses dados, com conversas salvas no Postgres.

## Estrutura

- `backend/`: API (`cmd/api`, `internal/{config,database,controllers,middleware,routes,models,jobs,testutil}`, `migrations/`).
- `frontend/`: Vite + React + TS + Tailwind.
- `docs/api-contract.md`: contrato da API entre os dois lados.

## Pré-requisitos

- Go, Node.js com npm e Docker.
- `jq` e `curl` (os exemplos de teste usam `jq` para ler o JSON).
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
   | `OPENCODE_API_KEY` | chave do LLM do chat; sem ela o chat responde `503` |
   | `OPENCODE_BASE_URL` | API do LLM; padrão `https://opencode.ai/inference/go/openai/v1` |
   | `LLM_MODEL` | modelo do chat; padrão `glm-5.3-flash` |
   | `CHAT_LIMIT_PER_MINUTE` | perguntas por IP por minuto; padrão `10` |
   | `CHAT_LIMIT_PER_DAY` | perguntas por IP por dia (UTC); padrão `200` |
   | `CHAT_LIMIT_GLOBAL_PER_DAY` | perguntas de todos os IPs por dia (UTC); padrão `1000` |

   Os três limites precisam ser inteiros maiores que zero. Valor inválido ou `0` impede a API de subir, com a mensagem `config: CHAT_LIMIT_... deve ser um inteiro > 0`.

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
- http://localhost:5173/chat : chat com IA e lista de conversas salvas; conversa aberta em `/chat/:id`.

## Chat com IA

Pergunte em português sobre os dados de CS2 importados. Exemplos: "Quanto foi a final do major?", "E quem ficou em segundo?".

Na tela `/chat`, as conversas salvas aparecem numa sidebar (até 100, as mais recentes primeiro). Cada conversa tem URL própria (`/chat/:id`). "Nova conversa" abre uma conversa vazia, e o botão de apagar pede confirmação. Em tela estreita, a sidebar vira o painel "Conversas", que pode ser recolhido. Cada resposta mostra os chips das ferramentas que o agente consultou.

A conversa só é criada quando você envia a primeira pergunta. O título é essa pergunta, cortada em 60 caracteres; se for maior, ganha "…" no fim (61 caracteres no total).

Se a API recusar a pergunta (503, 429) ou o modelo falhar durante a resposta (evento `error`), nada é gravado e o texto fica disponível para "Tentar de novo". Se a falha for de rede, timeout ou conexão cortada, a conversa vazia criada para a pergunta pode ficar na sidebar: o front só apaga a conversa vazia quando a API respondeu 429 ou 5xx. Apague-a pelo botão da sidebar.

### Streaming

As respostas chegam aos poucos. Você vê:

- os chips das ferramentas, assim que o agente consulta uma;
- o texto crescendo;
- a versão final, quando a resposta termina. Ela troca o texto parcial, e o total de tokens atualiza.

A API manda eventos no formato SSE (`text/event-stream`). São 4 tipos:

| Evento | Quando chega | O que a tela faz |
|---|---|---|
| `tool` | o agente vai consultar uma ferramenta | mostra o chip; o texto até ali some (era rascunho) |
| `delta` | um pedaço do texto | junta ao texto que já está na tela |
| `done` | a resposta foi gravada | troca o texto parcial pela versão oficial |
| `error` | a pergunta falhou | some o texto parcial e aparece a mensagem, com "Tentar de novo" |

Formato de cada evento e códigos de erro: [docs/api-contract.md](docs/api-contract.md), seção Chat.

Se algo falha no meio:

- Evento `error`: o texto parcial some e nada é gravado.
- Conexão cortada, sem `done` nem `error`: a tela pede para recarregar a página. A pergunta pode ter sido gravada. Recarregar mostra o que ficou salvo.
- Fechar a aba ou sair da página: o servidor termina a resposta e grava. Na tela, o texto parcial some. Ao voltar, a resposta já está salva.

### Formatação das respostas

As respostas do assistente aparecem em markdown: negrito, listas, tabelas, código e links. Sua pergunta aparece em texto puro.

A resposta vem do modelo, então não é confiável. Por isso:

- HTML cru aparece como texto. Não é executado.
- Imagens não carregam. Só o texto alternativo aparece.
- Links perigosos (`javascript:` etc.) não ficam clicáveis.

Atualizando o projeto? Instale as dependências novas do frontend (`react-markdown` e `remark-gfm`):

```bash
cd frontend && npm install
```

O `make dev` só instala dependências se `frontend/node_modules` não existir. Se a pasta já existe, ele não instala o que é novo.

### Tokens por conversa

Cada conversa mostra quanto gastou no modelo. Campos da API: [docs/api-contract.md](docs/api-contract.md), seção Chat.

- Onde aparece: numa linha acima das mensagens, com o total, a entrada e a saída. Exemplo: `3.357 tokens · 3.223 de entrada · 134 de saída`.
- Na sidebar, aparece só o total, mais curto. Exemplo: `3,4 mil tokens`.
- Se o total for zero, a linha não aparece.
- Entrada = tudo que o modelo leu: sua pergunta, o histórico e o resultado das ferramentas.
- Saída = o que o modelo escreveu.
- Uma pergunta pode chamar o modelo até 5 vezes. Todas as chamadas contam.
- Pergunta que falhou com `AI_ERROR` também conta. Em conversa que já existia, a tela relê a conversa logo depois da falha, então o total já inclui esse gasto.

O que não conta:

- Gasto anterior a este recurso. Conversa antiga começa em zero.
- Chamada cortada por timeout. O provedor não informa os tokens.
- Pergunta cuja gravação falhou (`INTERNAL_ERROR`).

Atenção: se a primeira pergunta de uma conversa nova falhar com `AI_ERROR`, o front apaga a conversa vazia. O gasto some junto.

Migration: as tabelas `conversations` e `chat_messages` vêm da `000002`. A `000003` acrescenta as colunas de tokens (`input_tokens` e `output_tokens`). Aplique as duas com `make migrate-up` dentro de `backend/`. Quem já tem o projeto precisa aplicar a migration e reiniciar a API.

### Como funciona

- O backend Go roda um loop de tool calling: no máximo 5 iterações e timeout de 60s por pergunta.
- O LLM vem do OpenCode Go (API compatível com OpenAI, SDK `openai-go/v3`).
- Ferramentas só de leitura sobre o Postgres: `list_events`, `get_standings`, `search_matches`, `get_team`.
- O histórico fica no servidor: o backend envia ao modelo as últimas 20 mensagens salvas mais a pergunta nova. Por isso perguntas de acompanhamento funcionam.
- Configuração: `OPENCODE_API_KEY`, `OPENCODE_BASE_URL` e `LLM_MODEL` em `backend/.env` (ver [Como subir](#como-subir)).

### Endpoints

Base `http://localhost:3000/api`:

- `GET /conversations`: lista as conversas, da mais recente para a mais antiga.
- `POST /conversations`: cria uma conversa vazia (`201`).
- `GET /conversations/:id`: conversa com todas as mensagens.
- `DELETE /conversations/:id`: apaga a conversa e as mensagens (`204`).
- `POST /conversations/:id/messages`: envia uma pergunta `{"content": "..."}`. Responde um stream SSE (`200`, `text/event-stream`) e grava pergunta e resposta no fim. Erros de validação vêm antes, em JSON.

`POST /api/chat` foi removido. Formato, erros e regras: [docs/api-contract.md](docs/api-contract.md), seção Chat.

Teste rápido com a API no ar. O `-N` desliga o buffer do curl, para ver os eventos chegando:

```bash
ID=$(curl -s -X POST http://localhost:3000/api/conversations | jq -r .id)
curl -N -s -X POST http://localhost:3000/api/conversations/$ID/messages -H 'Content-Type: application/json' -d '{"content":"Quanto foi a final do major?"}'
```

### Rate limit

`POST /api/conversations/:id/messages` tem limite no Redis, para o chat não gastar a cota do OpenCode num ataque. São três janelas fixas em UTC:

| Janela | Variável | Padrão |
|---|---|---|
| por IP, por minuto | `CHAT_LIMIT_PER_MINUTE` | 10 |
| por IP, por dia | `CHAT_LIMIT_PER_DAY` | 200 |
| global, por dia | `CHAT_LIMIT_GLOBAL_PER_DAY` | 1000 |

- IPv6 é agrupado por /64, porque um cliente costuma ter o bloco inteiro.
- O limite é checado antes de tudo. Pergunta bloqueada não chama o LLM e não grava nada.
- Toda requisição que passa na checagem conta, mesmo se depois falhar (404, 422 ou evento `error`).
- Ao estourar uma janela, a API responde `429 RATE_LIMITED` com `Retry-After` (segundos até liberar). Se o Redis estiver fora ou não responder em 1 s, responde `503 RATE_LIMIT_UNAVAILABLE`: fail-closed, de propósito. Detalhes em [docs/api-contract.md](docs/api-contract.md), seção Rate limit.

Na tela `/chat`, o 429 mostra "Muitas perguntas seguidas. Tente de novo em X", com contagem regressiva. Enviar, "Tentar de novo" e as sugestões ficam desabilitados em todas as conversas até liberar. A pergunta fica no aviso de erro e é reenviada por "Tentar de novo".

Para zerar os limites em dev, apague as chaves `hltv_rag:ratelimit:*` no Redis. `hltv_rag` é o valor atual de `REDIS_PREFIX`; se você mudar o prefixo, troque no comando:

```bash
docker exec ad6df7a21933 sh -c "redis-cli --scan --pattern 'hltv_rag:ratelimit:*' | xargs -r redis-cli del"
```

### Modelos testados

A tabela vem de um teste manual com 6 perguntas.

| Modelo | Resultado |
|---|---|
| `glm-5.3-flash` (padrão) | 6/6 corretas, 2-9 s |
| `hy4-flash` | 5/6, mais barato |
| `mimo-v2.6-flash` | 5/6, mais lento |

### Problemas comuns

- `503` `AI_UNAVAILABLE` ("chave do LLM não configurada"): a `OPENCODE_API_KEY` está vazia ou ausente no `backend/.env`.
- `503` `RATE_LIMIT_UNAVAILABLE`: o Redis está fora ou não respondeu em 1 s. O texto "temporariamente indisponível" é do front, não da API. Confira com `curl -s http://localhost:3000/api/health | jq .checks.redis` (deve ser `"ok"`) e suba o Redis com `make services` na raiz.
- `429` `RATE_LIMITED`: limite atingido. "Muitas perguntas seguidas" é texto do front, não da API. Espere o tempo indicado; para zerar em dev, veja [Rate limit](#rate-limit).
- Evento `error` com `AI_ERROR` (chega dentro de uma resposta `200`) mesmo com a chave certa no `.env`: se a API subiu com `go run ./cmd/api` direto, uma `OPENCODE_API_KEY` exportada no shell pode ter prioridade sobre o `.env`. Rode `env -u OPENCODE_API_KEY go run ./cmd/api` dentro de `backend/`. Com `make run` ou `make dev`, o `.env` prevalece sobre o shell.
- "A API respondeu em um formato antigo": a API não foi reiniciada depois da atualização. Pare o processo antigo e suba de novo (`make dev` na raiz, ou `make run` em `backend/`).
- A resposta chega toda de uma vez, sem os pedaços: um proxy (nginx, Cloudflare) está segurando o stream. A API já manda `X-Accel-Buffering: no`. Se o proxy ignorar esse header, desligue o buffer dele. No nginx: `proxy_buffering off;` na rota da API.

### Limitações

- Sem login: todas as conversas são visíveis a quem acessa a API (uso local).
- Atrás de proxy (nginx, Cloudflare, PaaS), todos os visitantes chegam com o IP do proxy e dividem um limite por IP só. Isso protege a cota, mas incomoda os usuários. Para usar o IP real, configure no `fiber.Config` (`backend/internal/routes/routes.go`, hoje sem nada disso):
  - `TrustProxy: true`
  - `TrustProxyConfig: fiber.TrustProxyConfig{Proxies: []string{"<IP/CIDR do proxy>"}}`
  - `ProxyHeader` com um header que o proxy SOBRESCREVE com o IP do cliente (ex.: `X-Real-IP`, com `proxy_set_header X-Real-IP $remote_addr` no nginx, ou `CF-Connecting-IP` no Cloudflare)
  - `EnableIPValidation: true`

  Não use `X-Forwarded-For` se o proxy só acrescenta valores a ele: o cliente controla o primeiro valor e contorna o limite por IP. Liste em `Proxies` só os IPs do proxy, sem faixas largas como `Private`/`Loopback`.
- Conexão cortada no meio pode deixar a pergunta gravada, sem a tela saber. Recarregue a página antes de perguntar de novo.

Pendências e próximos passos do chat: [docs/melhorias.md](docs/melhorias.md).

## Eval do chat

Eval é uma prova para o chat. Tem 22 perguntas com resposta certa já conhecida (o gabarito). O comando faz cada pergunta ao agente real e compara a resposta com o gabarito escrito em `cases.json`. O gabarito foi montado a partir do banco. Se os dados importados mudarem, confira o gabarito de novo.

### Como rodar

Dentro de `backend/`:

```bash
make eval                      # todos os casos, com o modelo LLM_MODEL
make eval MODEL=a,b            # compara modelos (um por vez, separados por vírgula)
make eval CASE=final-placar    # roda só um caso
```

- Isso gasta cota do OpenCode. Cada pergunta chama o LLM, e cada modelo repete as 22.
- `make test` não chama o LLM. Ele usa um modelo falso. Não gasta cota.

Pré-requisitos:

1. Postgres no ar (o `make eval` usa o banco de dev, `DATABASE_URL`).
2. `OPENCODE_API_KEY` preenchida em `backend/.env`.
3. `REDIS_ADDR` preenchida em `backend/.env`. O eval não usa o Redis, mas a configuração exige a variável.
4. Evento `pgl-major-singapore-2026` importado (veja [Importar dados de CS2](#importar-dados-de-cs2-cito-api)).

Se o evento faltar, o comando para antes de gastar cota.

### Como ler o resultado

Cada caso sai numa linha. Exemplo (formato real, tempos inventados):

```
OK    final-placar    4.2s
FALHA navi-campanha   6.1s
      faltou um de: ["5x3" "5 vitorias" ...]
      resposta: "..."
```

- **OK**: a resposta passou no gabarito.
- **FALHA**: o modelo respondeu, mas errou. Ou não deu resposta final (vazia, ou passou do limite de 5 rodadas de ferramentas).
- **ERRO**: a chamada falhou (rede, cota, timeout de 60 s). O modelo nem respondeu.

**FERRAMENTA** não é um status por linha. É uma coluna da tabela final (`FERRAMENTA`, por modelo). Ela conta só os casos com `tools` em que o modelo deu resposta final, e mostra quantos usaram uma das ferramentas esperadas. Por isso o baseline tem 17 e não 18: `mapa-mais-jogado` terminou com resposta vazia, então não entrou na conta.

No fim sai uma tabela com acertos, ferramenta, erros, tempo médio e tokens. Depois, uma tabela por categoria.

Código de saída:

- Falha de configuração ou infra (caso inválido, banco fora, evento faltando, variável vazia, todos os casos com ERRO) sai com código diferente de zero.
- Resposta errada (FALHA) não. É resultado da medição, e o comando sai com código zero.

### Como adicionar um caso

Os casos ficam em `backend/internal/eval/cases.json`.

1. Confira a resposta certa no banco antes de escrever o caso:

   ```bash
   docker exec 6bb186599caa psql -U postgres -d hltv_rag -c "select m.stage_name, t1.name, m.team1_score, t2.name, m.team2_score from matches m join events e on e.id=m.event_id join teams t1 on t1.id=m.team1_id join teams t2 on t2.id=m.team2_id where e.slug='pgl-major-singapore-2026' and m.stage_name ilike '%final%';"
   ```

2. Acrescente um objeto no JSON:

   ```json
   {
     "id": "final-placar-exemplo",
     "category": "partidas",
     "question": "Qual foi o placar da grande final no PGL Major Singapore 2026 (evento principal, sem contar os Stages 1 e 2)?",
     "facts": [["furia"], ["natus vincere", "navi"], ["3x1", "1x3"]],
     "forbidden": ["re:\\b(natus vincere|navi) (venceu|derrotou|bateu)( a| o)? (furia)\\b"],
     "tools": ["search_matches"]
   }
   ```

Campos:

| Campo | Obrigatório | Para quê |
|---|---|---|
| `id` | sim | nome único do caso |
| `category` | sim | agrupa no resumo (ex.: `partidas`) |
| `question` | sim | a pergunta |
| `facts` | sim | lista de grupos. A resposta precisa ter **um** item de **cada** grupo |
| `forbidden` | não | se algum item aparecer, o caso falha |
| `tools` | não | ferramentas esperadas. Vazio = não mede ferramenta. Valores válidos: `list_events`, `get_standings`, `search_matches`, `get_team` |
| `history` | não | conversa anterior (`[{"role": "user", "content": "..."}, ...]`), para perguntas de acompanhamento |

Regras dos itens de `facts` e `forbidden`:

- Texto normal: "furia" acha "FURIA". Não diferencia maiúscula nem acento.
- `*` no fim: radical. `"nao encontr*"` acha "não encontrei" e "não encontrado".
- `re:` no começo: regex sobre o texto já normalizado (minúsculo, sem acento). Ex.: `"re:\\b(navi) (venceu)\\b"`.
- Placar: "3-1", "3 a 1" e "3 x 1" viram "3x1". Escreva o placar como `3x1`.

Se o JSON tiver erro (campo digitado errado, regex inválida, ferramenta que não existe), o comando nem roda. Ele avisa antes de gastar cota.

### Limites do corretor

- Ele compara texto. Não entende a frase.
- Passa mesmo com negação: "não foi 3x1" passa em `3x1`.
- Não converte número por extenso. Se a resposta diz "cinco" e o gabarito só tem "5", falha. Alguns casos listam as duas formas ("5" e "cinco") para não reprovar resposta certa.
- O resultado varia entre execuções. Uma rodada não prova nada sozinha.

### Baseline (2026-12-21)

Uma execução, modelo `glm-5.3-flash`.

- Acertos: **18/22**.
- Ferramenta: **17/17**.
- Erros (ERRO): **0**.
- Tempo médio: **5,4 s**.
- Tokens: **72350** de entrada, **3527** de saída.

Por categoria:

| Categoria | Acertos |
|---|---|
| partidas | 5/5 |
| classificacao | 3/3 |
| acompanhamento | 3/3 |
| sem-resposta | 4/4 |
| campanha | 1/2 |
| estatistica | 2/5 |

Falhas: `navi-campanha`, `furia-mapas-vencidos`, `navi-mirage`, `mapa-mais-jogado`. As quatro são perguntas de contagem. Por isso a próxima ferramenta é de estatística (ver [docs/melhorias.md](docs/melhorias.md)).

## Como testar

Na raiz, backend e frontend juntos:

```bash
make test
```

Separados:

Backend (em `backend/`):

```bash
make test         # aplica migrations no banco de teste e roda go test -p 1 (pacotes compartilham hltv_rag_test)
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

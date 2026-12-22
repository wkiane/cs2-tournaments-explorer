# Chat com IA

O chat responde em português sobre os dados de CS2 importados. O modelo consulta o Postgres por ferramentas de leitura e cita o que encontrou. Para subir o projeto, veja o [README](../README.md#como-rodar).

## Como usar

Pergunte em português. Exemplos:

- "Quanto foi a final do major?"
- "E quem ficou em segundo?" (pergunta de acompanhamento: o chat lembra da conversa)

Na tela `/chat`, as conversas salvas aparecem numa sidebar (até 100, as mais recentes primeiro). Cada conversa tem URL própria (`/chat/:id`).

- "Nova conversa" abre uma conversa vazia.
- O botão de apagar pede confirmação.
- Em tela estreita, a sidebar vira o painel "Conversas", que pode ser recolhido.
- Cada resposta mostra os chips das ferramentas que o agente consultou.

A conversa só é criada quando você envia a primeira pergunta. O título é essa pergunta, cortada em 60 caracteres. Se for maior, ganha "…" no fim (61 caracteres no total).

Se a API recusar a pergunta (503, 429) ou o modelo falhar durante a resposta (evento `error`), nada é gravado e o texto fica disponível para "Tentar de novo". Se a falha for de rede, timeout ou conexão cortada, a conversa vazia criada para a pergunta pode ficar na sidebar. O front só apaga a conversa vazia quando a API respondeu 429 ou 5xx. Apague-a pelo botão da sidebar.

## Streaming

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

Formato de cada evento e códigos de erro: [contrato da API](api-contract.md), seção Chat.

Se algo falha no meio:

- Evento `error`: o texto parcial some e nada é gravado.
- Conexão cortada, sem `done` nem `error`: a tela pede para recarregar a página. A pergunta pode ter sido gravada. Recarregar mostra o que ficou salvo.
- Fechar a aba ou sair da página: o servidor termina a resposta e grava. Na tela, o texto parcial some. Ao voltar, a resposta já está salva.

## Formatação das respostas

As respostas do assistente aparecem em markdown: negrito, listas, tabelas, código e links. Sua pergunta aparece em texto puro.

A resposta vem do modelo, então não é confiável. Por isso:

- HTML cru aparece como texto. Não é executado.
- Imagens não carregam. Só o texto alternativo aparece.
- Links para `https://`, `http://` ou `mailto:` são clicáveis. Eles abrem em outra aba e mostram o destino ao passar o mouse. Um endereço solto como `www.hltv.org` também vira link.
- Link em markdown com destino relativo, como `[HLTV](www.hltv.org)` ou `[partidas](/matches)`, aparece só como texto.
- Links perigosos (`javascript:` etc.) não ficam clicáveis.

## Tokens por conversa

Cada conversa mostra quanto gastou no modelo. Campos da API: [contrato da API](api-contract.md), seção Chat.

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

Tabelas: `conversations` e `chat_messages` (migration `000002`). As colunas de tokens, `input_tokens` e `output_tokens`, vêm da `000003`.

## Como funciona

- O backend Go roda um loop de tool calling: no máximo 5 rodadas e timeout de 60 s por pergunta.
- O LLM vem do OpenCode Go (API compatível com OpenAI, SDK `openai-go/v3`).
- Ferramentas só de leitura sobre o Postgres: `list_events`, `get_standings`, `search_matches`, `get_team`.
- O histórico fica no servidor: o backend envia ao modelo as últimas 20 mensagens salvas mais a pergunta nova. Por isso perguntas de acompanhamento funcionam.
- Configuração: `OPENCODE_API_KEY`, `OPENCODE_BASE_URL` e `LLM_MODEL` em `backend/.env`. Lista completa em [configuração](configuracao.md#variáveis-do-backend).

## Endpoints

Base `http://localhost:3000/api`:

- `GET /conversations`: lista as conversas, da mais recente para a mais antiga (até 100).
- `POST /conversations`: cria uma conversa vazia (`201`).
- `GET /conversations/:id`: conversa com todas as mensagens.
- `DELETE /conversations/:id`: apaga a conversa e as mensagens (`204`).
- `POST /conversations/:id/messages`: envia uma pergunta `{"content": "..."}`. Responde um stream SSE (`200`, `text/event-stream`) e grava pergunta e resposta no fim. Erros de validação vêm antes, em JSON.

Teste rápido com a API no ar. O `-N` desliga o buffer do curl, para ver os eventos chegando:

```bash
ID=$(curl -s -X POST http://localhost:3000/api/conversations | jq -r .id)
curl -N -s -X POST http://localhost:3000/api/conversations/$ID/messages -H 'Content-Type: application/json' -d '{"content":"Quanto foi a final do major?"}'
```

Formato, erros e regras: [contrato da API](api-contract.md), seção Chat.

## Rate limit

`POST /api/conversations/:id/messages` tem limite no Redis, para o chat não gastar a cota do OpenCode num ataque. São três janelas fixas em UTC:

| Janela | Variável | Padrão |
|---|---|---|
| por IP, por minuto | `CHAT_LIMIT_PER_MINUTE` | 10 |
| por IP, por dia | `CHAT_LIMIT_PER_DAY` | 200 |
| global, por dia | `CHAT_LIMIT_GLOBAL_PER_DAY` | 1000 |

- O limite roda num script Lua no Redis, de forma atômica. Pergunta bloqueada não gasta cota.
- IPv6 é agrupado por /64, porque um cliente costuma ter o bloco inteiro.
- O limite é checado antes de tudo. Pergunta bloqueada não chama o LLM e não grava nada.
- Toda requisição que passa na checagem conta, mesmo se depois falhar (404, 422 ou evento `error`).
- Ao estourar uma janela, a API responde `429 RATE_LIMITED` com `Retry-After` (segundos até liberar).
- Se o Redis estiver fora ou não responder em 1 s, responde `503 RATE_LIMIT_UNAVAILABLE`. É fail-closed, de propósito: sem Redis, o chat não aceita perguntas.

Na tela `/chat`, o 429 mostra "Muitas perguntas seguidas. Tente de novo em X", com contagem regressiva. Enviar, "Tentar de novo" e as sugestões ficam desabilitados em todas as conversas até liberar. A pergunta fica no aviso de erro e é reenviada por "Tentar de novo".

Para zerar os limites em dev, apague as chaves `hltv_rag:ratelimit:*` no Redis. `hltv_rag` é o valor padrão de `REDIS_PREFIX`; se você mudou o prefixo, troque no comando. Rode na raiz do projeto, com os containers no ar:

```bash
docker compose exec redis sh -c "redis-cli --scan --pattern 'hltv_rag:ratelimit:*' | xargs -r redis-cli del"
```

Detalhes em [contrato da API](api-contract.md), seção Rate limit.

## Modelos testados

A tabela vem de um teste manual com 6 perguntas. Não foi refeito nesta revisão.

| Modelo | Resultado |
|---|---|
| `glm-5.3-flash` (padrão) | 6/6 corretas, 2-9 s |
| `hy4-flash` | 5/6, mais barato |
| `mimo-v2.6-flash` | 5/6, mais lento |

Para medir de forma repetível, use o [eval](eval.md).

## Problemas comuns

- `503` `AI_UNAVAILABLE` ("chave do LLM não configurada"): a `OPENCODE_API_KEY` está vazia ou ausente no `backend/.env`.
- `503` `RATE_LIMIT_UNAVAILABLE`: o Redis está fora ou não respondeu em 1 s. O texto "temporariamente indisponível" é do front, não da API. Confira com `curl -s http://localhost:3000/api/health | jq .checks.redis` (deve ser `"ok"`). Suba o Redis com `make services` na raiz.
- `429` `RATE_LIMITED`: limite atingido. "Muitas perguntas seguidas" é texto do front, não da API. Espere o tempo indicado. Para zerar em dev, veja [Rate limit](#rate-limit).
- Evento `error` com `AI_ERROR` (chega dentro de uma resposta `200`) mesmo com a chave certa no `.env`: uma `OPENCODE_API_KEY` exportada no shell pode ter prioridade sobre o `.env` quando a API sobe com `go run ./cmd/api` direto. Use `make run` (ou `make dev`), em que o `.env` prevalece. Se precisar do `go run`, rode `env -u OPENCODE_API_KEY go run ./cmd/api` dentro de `backend/`.
- "A API respondeu em um formato antigo": a API não foi reiniciada depois da atualização. Pare o processo antigo e suba de novo (`make dev` na raiz, ou `make run` em `backend/`).
- A resposta chega toda de uma vez, sem os pedaços: um proxy (nginx, Cloudflare) está segurando o stream. A API já manda `X-Accel-Buffering: no`. Se o proxy ignorar esse header, desligue o buffer dele. No nginx: `proxy_buffering off;` na rota da API.

## Limitações

- Sem login: todas as conversas são visíveis a quem acessa a API. Por isso a API só escuta em `127.0.0.1` por padrão. Pendências em [melhorias](melhorias.md).
- Atrás de proxy (nginx, Cloudflare, PaaS), todos os visitantes chegam com o IP do proxy e dividem um limite por IP só. Isso protege a cota, mas incomoda os usuários. Para usar o IP real, configure no `fiber.Config` (`backend/internal/routes/routes.go`, hoje sem nada disso):
  - `TrustProxy: true`
  - `TrustProxyConfig: fiber.TrustProxyConfig{Proxies: []string{"<IP/CIDR do proxy>"}}`
  - `ProxyHeader` com um header que o proxy SOBRESCREVE com o IP do cliente (ex.: `X-Real-IP`, com `proxy_set_header X-Real-IP $remote_addr` no nginx, ou `CF-Connecting-IP` no Cloudflare)
  - `EnableIPValidation: true`

  Não use `X-Forwarded-For` se o proxy só acrescenta valores a ele: o cliente controla o primeiro valor e contorna o limite por IP. Liste em `Proxies` só os IPs do proxy, sem faixas largas como `Private`/`Loopback`.
- Conexão cortada no meio pode deixar a pergunta gravada, sem a tela saber. Recarregue a página antes de perguntar de novo.

Pendências e próximos passos do chat: [melhorias](melhorias.md).

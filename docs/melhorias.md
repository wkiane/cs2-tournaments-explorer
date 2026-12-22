# Melhorias e pendências

Aqui fica só o que está pendente ou não foi iniciado. O que ficou pronto sai daqui.

## Não iniciado

Em ordem de prioridade.

1. **Ferramenta de estatística agregada. PRÓXIMA.** Vitórias e derrotas por equipe e evento, aproveitamento por mapa, mapas mais jogados.
   - Motivo: 4 falhas de contagem no baseline do `make eval`: `navi-campanha`, `furia-mapas-vencidos`, `navi-mirage`, `mapa-mais-jogado`. O agente soma a partir de listas de partidas e erra.
   - Meta: passar de 18/22. A categoria `estatistica` está em 2/5 e precisa subir.
   - Eval pausado. Este é o ponto de retomada.

2. **BYOK (chave do próprio usuário).** Depende do login (ver "Antes do deploy").
   - Quem usa a própria chave provavelmente não deve contar no teto global de 1000/dia (ver o item dos 5 IPs, em "Antes do deploy").

3. **LLM como juiz no eval.** O corretor compara texto. Passa com negação ("não foi 3x1") e não converte número por extenso.
   - Custo: mais uma chamada paga por caso.

4. **Carregar o markdown só ao abrir o chat.** Bundle em cerca de 140 kB gzip.
   - Fazer: import dinâmico.

## Antes do deploy

Itens que devem ser resolvidos antes de colocar o app na internet.

- Login: hoje um visitante também APAGA e ESCREVE em qualquer conversa, e o que ele escreve vai para o modelo. **Fazer:** checar o dono em GET, POST e DELETE de conversas e mensagens. Pode ser login de verdade, ou um id anônimo por navegador (cookie) como passo menor. `conversation_controller.go`.
- Proxy/TrustProxy: sem isso, todos os visitantes dividem um limite por IP só. **Fazer:** seguir a nota de TrustProxy em [chat.md, Limitações](chat.md#limitações) (`TrustProxy`, `TrustProxyConfig.Proxies`, `ProxyHeader` sobrescrito pelo proxy, `EnableIPValidation`) e atualizar o comentário em `rate_limit.go`, que cita só `TrustProxy`. `routes.go`, `rate_limit.go`.
- Paginação da sidebar: `GET /conversations` devolve no máximo 100 conversas, sem paginação. Depois de 100, a sidebar some com o histórico. **Fazer:** mexer no contrato (`docs/api-contract.md`, do líder) e no backend. `conversation_controller.go`.
- O limite conta perguntas, não custo: uma resposta do modelo pode pedir centenas de ferramentas, cada resultado com até 8 KB. **Fazer:** teto de ferramentas por rodada, limite do total de bytes, `MaxCompletionTokens`, e depois cota por tokens. `agent.go`, `openai.go`.
- 5 IPs com 200 perguntas esgotam o teto global de 1000 do dia para todos. **Fazer:** rever os tetos quando houver login. `rate_limit.go`.
- Outras rotas sem limite: `POST /conversations` enche o banco, e o pool de conexões não tem teto. **Fazer:** limite por IP, `SetMaxOpenConns`, `statement_timeout`. `routes.go`, `postgres.go`.
- Sem `ReadTimeout` nem `IdleTimeout` (conexão lenta fica aberta). Só há `WriteTimeout` (70 s), e o `BodyLimit` não está configurado (padrão do Fiber, 4 MB). **Fazer:** `ReadTimeout` 10 s, `IdleTimeout` 60 s e `BodyLimit` 32 KB. `routes.go`.
- Outros sites conseguem criar conversas na API local: POST com `Origin` estranho é aceito, e qualquer `Host` é aceito. **Fazer:** recusar `Origin` fora de `CORS_ORIGINS` em POST e DELETE, e validar `Host`. `routes.go`.
- Redis sem opção de senha ou TLS: `ConnectRedis` só recebe o endereço. **Fazer:** `REDIS_URL` com `redis.ParseURL`. `redis.go`.
- Logs guardam pergunta e resposta em erro ou query lenta, e aceitam linha forjada. **Fazer:** `ParameterizedQueries` e `IgnoreRecordNotFoundError`. `postgres.go`.
- Fontes do Google e logos externos mostram o IP do visitante a terceiros. **Fazer:** hospedar as fontes, definir CSP. `index.html`, `TeamLogo.tsx`.

## Bugs e ajustes pendentes

Do mais visível ao menos visível. Cada item: o problema, o que fazer, e o arquivo.

### Tela

- Sair do chat durante a resposta perde o acompanhamento ao vivo: ao voltar, o texto só aparece depois que termina. **Fazer:** manter o envio em andamento fora da página do chat. `useChatTurns.ts`.
- Depois de conexão cortada, a releitura imediata vem sem a resposta, e o cache não é marcado como velho. **Fazer:** marcar `stale` em toda falha. `useChatTurns.ts`.
- Conversa recém-criada fica vazia se o envio falhar por rede, timeout ou conexão cortada. Hoje só é apagada em 429/5xx e em `AI_ERROR`. **Fazer:** reler a conversa e só apagar se ela continuar vazia depois do prazo da pergunta (~65 s). `useChatTurns.ts`.
- Texto digitado na tela nova some do campo (e fica em "Nova conversa") quando a conversa é criada por "Tentar de novo" ou por sugestão. **Fazer:** levar o rascunho junto. `ChatPage.tsx`.
- Apagar uma conversa e trocar para outra antes de a exclusão terminar joga o usuário para `/chat`. **Fazer:** comparar com a conversa aberta no momento, não com a do clique. `ChatPage.tsx`.
- `2*1 e 3*0` vira itálico, e "2026. Foi" vira lista numerada. É o comportamento padrão do markdown, não erro de detecção. **Fazer:** escapar esses casos antes de renderizar, se incomodar. `Markdown.tsx`.
- `<br>` sozinho na linha faz as quebras seguintes sumirem. **Fazer:** corrigir a quebra de linha. `remarkBreaks.ts`.
- Imagem sem texto alternativo some. **Fazer:** mostrar `[imagem]`. `MarkdownImage.tsx`.
- Tabela e código curto viram parada de Tab sem precisar. **Fazer:** usar `tabIndex` só quando houver rolagem. `MarkdownTable.tsx`, `MarkdownCodeBlock.tsx`.
- Enter durante composição de texto (IME) pode enviar antes da hora. Não foi testado. **Fazer:** checar `isComposing`. `ChatInput.tsx`.
- Notas de rodapé repetem ids entre mensagens. **Fazer:** usar `clobberPrefix` por mensagem. `Markdown.tsx`.
- Lista aninhada com milhares de níveis deixa a página em branco. **Fazer:** error boundary que mostra o texto puro. `Markdown.tsx`.
- No desktop, com a lista lateral mais alta que a conversa, se o texto encolhe durante a resposta (o rascunho é apagado quando chega uma ferramenta), a tela não sobe e pode mostrar espaço vazio; e quem desce pela lista pode ter a tela movida quando a resposta cresce. É raro. **Fazer:** rolar também para cima quando a coluna encolher, e soltar quando a coluna estiver acima da janela. `useFollowBottom.ts`.

### API

- `finish_reason` `length` ou `content_filter` é gravado como resposta completa (qualquer valor conta). **Fazer:** só o fim normal conta como completo; o resto marca a resposta como incompleta. `openai.go`.
- Tool call sem `index` se mistura com outra. **Fazer:** só se um provedor mandar assim; separar pelo `id`, ou tratar como erro. `openai.go`.
- Keep-alive com `data:` vazio derruba a resposta. **Fazer:** ignorar `data:` vazio. `openai.go`.
- Cliente que para de ler uma resposta de vários MB pode travar a pergunta até o prazo, porque o envio é síncrono dentro do agente. **Fazer:** decidir como desacoplar o envio do agente. `conversation_controller.go`.
- Desligar o servidor no meio pode perder resposta cujo cliente já saiu. **Fazer:** esperar as perguntas em andamento antes de encerrar. `cmd/api/main.go`.
- Se `PickTeamID` apontar para time fora dos dois da partida, `pickedBy` sai `""` em vez de "decider". Dado inconsistente, e não há teste. **Fazer:** tratar esse caso e cobrir com teste. `internal/agent/tools.go`.
- Retorno do script Redis com tamanho inesperado gera o log "rate limit: <nil>". O 503 está certo. **Fazer:** trocar o texto do log. `internal/middleware/rate_limit.go`.
- A última iteração do agente vai sem `tools`. Alguns provedores exigem as definições quando o histórico tem tool calls. **Fazer:** manter `tools` com `tool_choice: "none"`. `internal/agent/agent.go`.

- `GET /matches?team=%00` e `GET /conversations/urn:uuid:<uuid>` respondem 500 (valor não tratado; não reproduzido nesta revisão, sem servidor). **Fazer:** rejeitar NUL e usar o valor normalizado de `uuid.Parse`. `cs2_controller.go`, `models/conversation.go`.
- Caractere inválido (`\u0000`) na resposta do modelo ou nas ferramentas impede gravar, e os tokens não contam. **Fazer:** limpar antes de gravar. `models/conversation.go`.
- Suspeita, não confirmada: o cliente da Cito pode mandar a chave a outro domínio se houver redirecionamento, e lê a resposta sem limite. **Fazer:** não seguir redirect para outro host e usar `io.LimitReader`. `cito/client.go`.

### Projeto

- O teste das migrations (`makefile_test.go`) depende de internet. **Fazer:** rodar o `migrate` já baixado, ou separar o teste. `database/makefile_test.go`.
- `make dev` usa `ss` e `wait -n`, que não existem no macOS padrão. **Fazer:** trocar por algo portátil. `Makefile`.

### Eval

- `deepseek-v4.1-flash` não foi medido. Falta comparar com o `glm-5.3-flash`. **Fazer:** em `backend/`, rodar `make eval MODEL=glm-5.3-flash,deepseek-v4.1-flash`. Gasta cota do OpenCode.
- O baseline veio de uma única execução, e a nota varia. **Fazer:** rodar umas 3 vezes antes de comparar mudanças.
- O modelo pode inverter o placar de um mapa. Numa pergunta sobre os playoffs da FURIA, o `deepseek-v4.1-flash` escreveu Ancient 13-10 contra a Spirit, mas a FURIA perdeu por 10-13 (o placar da série, 2x1, estava certo). **Fazer:** criar um caso no eval com placar de mapa perdido numa série vencida, e avaliar mandar o placar já com o nome do vencedor. `backend/internal/eval/cases.json`, `backend/internal/agent/tools.go`.

# Pendências do chat

Só o que está pendente ou não foi iniciado. O que ficou pronto sai daqui.

## Não iniciado

Em ordem de prioridade.

1. **Ferramenta de estatística agregada. PRÓXIMA.** Vitórias e derrotas por equipe e evento, aproveitamento por mapa, mapas mais jogados.
   - Motivo: 4 falhas de contagem no baseline do `make eval`: `navi-campanha`, `furia-mapas-vencidos`, `navi-mirage`, `mapa-mais-jogado`. O agente soma a partir de listas de partidas e erra.
   - Meta: passar de 18/22. A categoria `estatistica` está em 2/5 e precisa subir.
   - Eval pausado. Este é o ponto de retomada.

2. **Login ou separação de conversas por usuário.** Obrigatório antes de publicar. Hoje todas as conversas aparecem para quem abre o app.
   - Opções: login de verdade, ou um id anônimo por navegador (cookie) como passo menor.

3. **BYOK (chave do próprio usuário).** Depende do item 2.
   - Quem usa a própria chave provavelmente não deve contar no teto global de 1000/dia. Rever o rate limit.

4. **LLM como juiz no eval.** O corretor compara texto. Passa com negação ("não foi 3x1") e não converte número por extenso.
   - Custo: mais uma chamada paga por caso.

5. **Carregar o markdown só ao abrir o chat.** Bundle em cerca de 140 kB gzip.
   - Fazer: import dinâmico.

## Antes do deploy

1. **Proxy/TrustProxy.** Sem isso, todos os visitantes dividem um limite por IP só.
   - Fazer: seguir a nota do README (`TrustProxy`, `TrustProxyConfig.Proxies`, `ProxyHeader` sobrescrito pelo proxy, `EnableIPValidation`). Atualizar o comentário em `backend/internal/middleware/rate_limit.go`, que cita só `TrustProxy`.

2. **Paginação da sidebar.** `GET /conversations` devolve no máximo 100 conversas, sem paginação. Depois de 100, a sidebar some com o histórico.
   - Fazer: mexer no contrato (`docs/api-contract.md`, do líder) e no backend.

## Bugs e ajustes pendentes

Do mais visível ao menos visível. Cada item: o problema, o que fazer, e o arquivo.

### Tela

- Apagar uma conversa e trocar para outra antes de a exclusão terminar joga o usuário para `/chat`. **Fazer:** comparar com a conversa aberta no momento, não com a do clique. **Arquivo:** `ChatPage.tsx`.
- Texto digitado na tela nova some do campo (e fica em "Nova conversa") quando a conversa é criada por "Tentar de novo" ou por sugestão. **Fazer:** levar o rascunho junto. **Arquivo:** `ChatPage.tsx`.
- Sair do chat durante a resposta perde o texto parcial na tela (streaming). O servidor grava, mas a tela só mostra ao recarregar. **Fazer:** ao voltar para a conversa, mostrar a resposta gravada sem recarregar. **Arquivo:** a confirmar.
- Depois de conexão cortada, a releitura imediata vem sem a resposta, e o cache não é marcado como velho (streaming). **Fazer:** marcar `stale` em toda falha. **Arquivo:** `useChatTurns.ts`.
- No desktop, com a lista de conversas mais alta que a janela, a tela não acompanha o texto. **Fazer:** medir o fim da conversa, não o fim da página inteira. **Arquivo:** `useFollowBottom.ts`.
- Conversa recém-criada fica vazia se o envio falhar por rede, timeout ou conexão cortada. Hoje só é apagada em 429/5xx e em `AI_ERROR` (chega como 502). **Fazer:** apagar também nas falhas de rede. **Arquivo:** a confirmar.
- Enter durante composição de texto (IME) pode enviar antes da hora. Não foi testado. **Fazer:** checar `isComposing`. **Arquivo:** `ChatInput.tsx`.
- Links só devem ser clicáveis em `http:`, `https:` e `mailto:`. Hoje `[HLTV](www.hltv.org)` abre página errada do próprio app. **Fazer:** só esses protocolos viram link; mostrar o destino com `title={href}`. **Arquivo:** `MarkdownLink.tsx`.
- Lista aninhada com milhares de níveis deixa a página em branco. **Fazer:** error boundary que mostra o texto puro. **Arquivo:** `Markdown.tsx`.
- `2*1 e 3*0` vira itálico, e "2026. Foi" vira lista numerada. **Fazer:** corrigir a detecção. **Arquivo:** `Markdown.tsx` (a confirmar).
- `<br>` sozinho na linha faz as quebras seguintes sumirem, e imagem sem texto alternativo some. **Fazer:** corrigir os dois casos. **Arquivo:** `Markdown.tsx` (a confirmar).
- Tabela e código curto viram parada de Tab sem precisar. **Fazer:** usar `tabIndex` só quando houver rolagem. **Arquivo:** `Markdown.tsx` (a confirmar).
- Notas de rodapé repetem ids entre mensagens. **Fazer:** usar `clobberPrefix` por mensagem. **Arquivo:** `Markdown.tsx` (a confirmar).

### API

- `openai.go`: `finish_reason` `length` ou `content_filter` é gravado como resposta completa (qualquer valor conta). **Fazer:** só o fim normal conta como completo; o resto marca a resposta como incompleta (streaming).
- `openai.go`: tool calls sem `index` se misturam (streaming). **Fazer:** montar cada tool call pelo `index`, sem misturar.
- `openai.go`: keep-alive com `data:` vazio derruba a resposta (streaming). **Fazer:** ignorar `data:` vazio.
- Cliente que para de ler uma resposta de vários MB pode travar a pergunta até o prazo, porque o envio é síncrono dentro do agente (streaming). Desligar o servidor no meio pode perder resposta cujo cliente já saiu. **Fazer:** decidir como desacoplar o envio do agente. **Arquivo:** a confirmar (agente e stream).
- `internal/agent/tools.go`: se `PickTeamID` apontar para time fora dos dois da partida, `pickedBy` sai `""` em vez de "decider". Dado inconsistente, e não há teste. **Fazer:** tratar esse caso e cobrir com teste.
- `internal/middleware/rate_limit.go`: retorno do script Redis com tamanho inesperado gera o log "rate limit: <nil>". O 503 está certo. **Fazer:** trocar o texto do log.
- `internal/agent/agent.go`: a última iteração do agente vai sem `tools`. Alguns provedores exigem as definições quando o histórico tem tool calls. **Fazer:** manter `tools` com `tool_choice: "none"`.

### Eval

- `deepseek-v4.1-flash` não foi medido. Ele é o `LLM_MODEL` do `.env` local, mas o baseline foi só com `glm-5.3-flash`. **Fazer:** em `backend/`, rodar `make eval MODEL=glm-5.3-flash,deepseek-v4.1-flash`. Gasta cota do OpenCode. **Arquivo:** `backend/` (`make eval`).
- O baseline veio de uma única execução, e a nota varia. **Fazer:** rodar umas 3 vezes antes de comparar mudanças. **Arquivo:** `backend/` (`make eval`).
